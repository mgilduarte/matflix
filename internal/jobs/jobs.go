// Package jobs runs library scans in the background and exposes their state.
// Scans are deduplicated per library and survive the HTTP request that started
// them, while still being cancellable when a library is edited or deleted.
package jobs

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"

	"github.com/mgilduarte/matflix/internal/store"
)

// Scanner is the subset of scanner.Service used by the job manager.
type Scanner interface {
	ScanLibrary(ctx context.Context, libraryID int64) (store.ScanStats, error)
}

type jobState struct {
	job    store.Job
	cancel context.CancelFunc
	done   chan struct{}
}

// Manager owns all running and recent scan jobs.
type Manager struct {
	mu      sync.Mutex
	store   *store.Store
	scanner Scanner
	baseCtx context.Context
	states  map[string]*jobState
	active  map[int64]*jobState
	order   []string
	seq     atomic.Uint64
	wg      sync.WaitGroup
	maxJobs int
}

// NewManager creates a manager whose jobs live until baseCtx is cancelled.
func NewManager(baseCtx context.Context, st *store.Store, scanner Scanner) *Manager {
	return &Manager{
		store: st, scanner: scanner, baseCtx: baseCtx,
		states: make(map[string]*jobState), active: make(map[int64]*jobState),
		maxJobs: 30,
	}
}

// Start launches a scan for libraryID, or returns the already running job for
// that library. The returned job is a snapshot.
func (m *Manager) Start(libraryID int64) (*store.Job, error) {
	m.mu.Lock()
	if active := m.active[libraryID]; active != nil {
		cp := active.job
		m.mu.Unlock()
		return &cp, nil
	}
	m.mu.Unlock()

	lib, err := m.store.GetLibrary(m.baseCtx, libraryID)
	if err != nil {
		return nil, err
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	if active := m.active[libraryID]; active != nil {
		cp := active.job
		return &cp, nil
	}
	id := fmt.Sprintf("job-%d-%d", time.Now().UnixMilli(), m.seq.Add(1))
	jctx, cancel := context.WithCancel(m.baseCtx)
	js := &jobState{
		job: store.Job{
			ID: id, LibraryID: lib.ID, LibraryName: lib.Name, Status: "running",
			StartedAt: time.Now().UTC().Format(time.RFC3339Nano),
		},
		cancel: cancel,
		done:   make(chan struct{}),
	}
	m.states[id] = js
	m.active[lib.ID] = js
	m.order = append(m.order, id)
	m.pruneLocked()
	cp := js.job
	m.wg.Add(1)
	go m.run(jctx, js)
	return &cp, nil
}

func (m *Manager) run(ctx context.Context, js *jobState) {
	defer m.wg.Done()
	defer close(js.done)

	markCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	_ = m.store.MarkLibraryScanStarted(markCtx, js.job.LibraryID)
	cancel()

	stats, err := m.scanner.ScanLibrary(ctx, js.job.LibraryID)
	status := "success"
	errMsg := ""
	if err != nil {
		if errors.Is(err, context.Canceled) || ctx.Err() != nil {
			status = "cancelled"
			errMsg = "Escaneo cancelado"
		} else {
			status = "error"
			errMsg = err.Error()
			slog.Error("escaneo fallido", "library_id", js.job.LibraryID, "error", err)
		}
	}

	if status != "cancelled" {
		finishCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		if e := m.store.MarkLibraryScanFinished(finishCtx, js.job.LibraryID, status, errMsg); e != nil {
			slog.Error("no se pudo guardar el estado del escaneo", "library_id", js.job.LibraryID, "error", e)
		}
		cancel()
	}

	m.mu.Lock()
	js.job.Status = status
	js.job.Stats = stats
	js.job.Error = errMsg
	js.job.FinishedAt = time.Now().UTC().Format(time.RFC3339Nano)
	if m.active[js.job.LibraryID] == js {
		delete(m.active, js.job.LibraryID)
	}
	m.mu.Unlock()
}

// CancelAndWait cancels a running scan (if any) and waits until it has fully
// stopped. Callers can safely reset or delete the library afterward.
func (m *Manager) CancelAndWait(libraryID int64) {
	m.mu.Lock()
	js := m.active[libraryID]
	m.mu.Unlock()
	if js == nil {
		return
	}
	js.cancel()
	<-js.done
}

// Wait blocks until all running scan goroutines exit. Used on shutdown.
func (m *Manager) Wait() { m.wg.Wait() }

// Get returns a snapshot of one job.
func (m *Manager) Get(id string) (*store.Job, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	js, ok := m.states[id]
	if !ok {
		return nil, false
	}
	cp := js.job
	return &cp, true
}

// List returns recent jobs, newest first.
func (m *Manager) List(limit int) []store.Job {
	if limit <= 0 {
		limit = 20
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]store.Job, 0, limit)
	for i := len(m.order) - 1; i >= 0 && len(out) < limit; i-- {
		if js, ok := m.states[m.order[i]]; ok {
			out = append(out, js.job)
		}
	}
	return out
}

func (m *Manager) pruneLocked() {
	for len(m.order) > m.maxJobs {
		removed := false
		for i, id := range m.order {
			js := m.states[id]
			if js == nil || m.active[js.job.LibraryID] != js {
				delete(m.states, id)
				m.order = append(m.order[:i], m.order[i+1:]...)
				removed = true
				break
			}
		}
		if !removed {
			return
		}
	}
}

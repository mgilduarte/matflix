package scanner

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/mgilduarte/matflix/internal/store"
)

// ignoredDirs are NAS/OS metadata folders that never contain user media.
var ignoredDirs = map[string]struct{}{
	"@eaDir": {}, "#recycle": {}, "$RECYCLE.BIN": {}, "System Volume Information": {},
	"lost+found": {}, "node_modules": {}, "@Recycle": {}, ".Trash": {}, ".Trashes": {},
	"@Recently-Snapshot": {}, "#snapshot": {}, "sample": {}, "samples": {},
}

// sampleFileRe detects extras such as "Movie.2024.sample.mkv" or "sample-01.mp4".
// El guion se escapa dentro de la clase de caracteres: sin "\-" RE2 interpreta
// la clase de forma distinta y la expresión deja de coincidir.
var sampleFileRe = regexp.MustCompile(`(?i)(^|[ ._\-\[\(])samples?([ ._\-\]\)]|$)`)

// IsSampleFile reports whether a video filename looks like a trailer/sample
// extra that should be hidden from both scanning and the folder browser.
func IsSampleFile(name string) bool { return sampleFileRe.MatchString(name) }

// Service performs incremental, concurrency-bounded library scans.
type Service struct {
	store       *store.Store
	ffprobePath string
	artWorkers  int
}

// New creates a scan service. If ffprobePath is not found the scan still works
// and simply stores filename-derived metadata.
func New(st *store.Store, ffprobePath string, workers int) *Service {
	if workers <= 0 {
		workers = runtime.NumCPU()
		if workers < 2 {
			workers = 2
		}
		if workers > 4 {
			workers = 4
		}
	}
	resolved := ""
	if strings.TrimSpace(ffprobePath) != "" {
		if p, err := exec.LookPath(ffprobePath); err == nil {
			resolved = p
		} else {
			slog.Warn("ffprobe no disponible; el escaneo guardará metadatos básicos", "error", err)
		}
	}
	return &Service{store: st, ffprobePath: resolved, artWorkers: workers}
}

// ProbeAvailable reports whether technical metadata probing is enabled.
func (s *Service) ProbeAvailable() bool { return s.ffprobePath != "" }

type pendingFile struct {
	path, relPath string
	size, mtime   int64
	fingerprint   string
	existingID    int64
}

type buildResult struct {
	media    store.Media
	probed   bool
	probeErr bool
}

// ScanLibrary indexes one library incrementally: unchanged files are skipped
// (except cheap artwork revalidation), removed files are deleted and only new
// or changed files invoke ffprobe.
func (s *Service) ScanLibrary(ctx context.Context, libraryID int64) (store.ScanStats, error) {
	started := time.Now()
	var stats store.ScanStats

	lib, err := s.store.GetLibrary(ctx, libraryID)
	if err != nil {
		return stats, fmt.Errorf("cargar biblioteca: %w", err)
	}
	rootInfo, err := os.Stat(lib.Path)
	if err != nil {
		return stats, fmt.Errorf("la carpeta %s no está disponible: %w", lib.Path, err)
	}
	if !rootInfo.IsDir() {
		return stats, fmt.Errorf("%s no es una carpeta", lib.Path)
	}

	existing, err := s.store.ExistingMediaByLibrary(ctx, lib.ID)
	if err != nil {
		return stats, fmt.Errorf("leer índice actual: %w", err)
	}

	seen := make(map[string]struct{}, len(existing))
	pending := make([]pendingFile, 0)
	walkErrors := 0

	walkErr := filepath.WalkDir(lib.Path, func(path string, d fs.DirEntry, walkErr error) error {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if walkErr != nil {
			if path == lib.Path {
				return walkErr
			}
			walkErrors++
			slog.Warn("carpeta ilegible durante el escaneo", "path", path, "error", walkErr)
			if d != nil && d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		name := d.Name()
		if d.IsDir() {
			if path == lib.Path {
				return nil
			}
			if strings.HasPrefix(name, ".") {
				return filepath.SkipDir
			}
			if _, skip := ignoredDirs[name]; skip {
				return filepath.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() {
			return nil // do not follow symlinks
		}
		if strings.HasPrefix(name, ".") || !IsVideoFile(name) || sampleFileRe.MatchString(name) {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			walkErrors++
			slog.Warn("no se pudo leer archivo", "path", path, "error", err)
			return nil
		}
		rel, err := filepath.Rel(lib.Path, path)
		if err != nil || strings.HasPrefix(rel, "..") {
			return nil
		}
		fp := fmt.Sprintf("%d:%d", info.Size(), info.ModTime().UnixNano())
		seen[path] = struct{}{}
		if ex, ok := existing[path]; ok && ex.Fingerprint == fp {
			stats.Unchanged++
			return nil
		}
		id := int64(0)
		if ex, ok := existing[path]; ok {
			id = ex.ID
		}
		pending = append(pending, pendingFile{
			path: path, relPath: filepath.ToSlash(rel), size: info.Size(), mtime: info.ModTime().UnixNano(),
			fingerprint: fp, existingID: id,
		})
		return nil
	})
	if walkErr != nil {
		return stats, fmt.Errorf("recorrer %s: %w", lib.Path, walkErr)
	}
	stats.Found = len(seen)
	stats.Errors = walkErrors

	// Phase 1: parse + ffprobe only new/changed files using a bounded pool.
	results := make([]buildResult, len(pending))
	if len(pending) > 0 {
		work := make(chan int)
		var wg sync.WaitGroup
		for w := 0; w < s.artWorkers; w++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for i := range work {
					if ctx.Err() != nil {
						return
					}
					results[i] = s.buildMedia(ctx, lib, pending[i])
				}
			}()
		}
	feed:
		for i := range pending {
			select {
			case <-ctx.Done():
				break feed
			case work <- i:
			}
		}
		close(work)
		wg.Wait()
	}
	if err := ctx.Err(); err != nil {
		return stats, err
	}

	upserts := make([]store.Media, 0, len(pending))
	for _, r := range results {
		if r.media.Path == "" {
			continue
		}
		upserts = append(upserts, r.media)
		if r.probed {
			stats.Probed++
		}
		if r.probeErr {
			stats.Errors++
		}
	}

	ids, added, updated, removed, err := s.store.ApplyLibraryScan(ctx, lib.ID, upserts, seen)
	if err != nil {
		return stats, fmt.Errorf("guardar índice: %w", err)
	}
	stats.Added, stats.Updated, stats.Removed = added, updated, removed

	// Phase 2: revalidate artwork for every present file. Only changed image
	// files are decoded; shared folder.jpg files are stored once.
	var artUpdated, artErrors int64
	tasks := make(chan struct {
		id   int64
		path string
	})
	var awg sync.WaitGroup
	for w := 0; w < s.artWorkers; w++ {
		awg.Add(1)
		go func() {
			defer awg.Done()
			for t := range tasks {
				if ctx.Err() != nil {
					return
				}
				u, e := syncArtwork(ctx, s.store, t.id, t.path, lib.Path, lib.Type == "series")
				atomic.AddInt64(&artUpdated, int64(u))
				atomic.AddInt64(&artErrors, int64(e))
			}
		}()
	}
sendLoop:
	for path := range seen {
		id, ok := ids[path]
		if !ok {
			continue
		}
		select {
		case <-ctx.Done():
			break sendLoop
		case tasks <- struct {
			id   int64
			path string
		}{id: id, path: path}:
		}
	}
	close(tasks)
	awg.Wait()
	if err := ctx.Err(); err != nil {
		return stats, err
	}
	stats.ArtworkUpdated += int(atomic.LoadInt64(&artUpdated))
	stats.Errors += int(atomic.LoadInt64(&artErrors))

	if err := s.store.PruneArtworks(ctx); err != nil {
		slog.Warn("no se pudieron depurar carátulas huérfanas", "error", err)
	}
	stats.DurationMs = time.Since(started).Milliseconds()
	return stats, nil
}

func (s *Service) buildMedia(ctx context.Context, lib *store.Library, pf pendingFile) buildResult {
	name := filepath.Base(pf.path)
	parsed := ParseFile(pf.relPath, name, lib.Name, lib.Type)
	container := strings.TrimPrefix(strings.ToLower(filepath.Ext(name)), ".")
	m := store.Media{
		ID: pf.existingID, LibraryID: lib.ID, Path: pf.path, RelPath: pf.relPath,
		Title: parsed.Title, SortTitle: parsed.SortTitle, Year: parsed.Year,
		Season: parsed.Season, Episode: parsed.Episode, Kind: parsed.Kind,
		SeriesKey: parsed.SeriesKey, SeriesTitle: parsed.SeriesTitle,
		Container: container, SizeBytes: pf.size, Mtime: pf.mtime, Fingerprint: pf.fingerprint,
	}
	res := buildResult{media: m}
	if s.ffprobePath == "" {
		return res
	}
	probe, err := runFFprobe(ctx, s.ffprobePath, pf.path)
	if err != nil {
		if !errors.Is(err, context.Canceled) {
			res.probeErr = true
			slog.Debug("ffprobe falló", "path", pf.path, "error", err)
		}
		return res
	}
	res.probed = true
	m.DurationSec = probe.DurationSec
	m.Width = probe.Width
	m.Height = probe.Height
	m.VideoCodec = probe.VideoCodec
	m.AudioCodec = probe.AudioCodec
	res.media = m
	return res
}

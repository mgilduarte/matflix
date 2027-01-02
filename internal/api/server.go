// Package api exposes Matflix's JSON API, media streaming and embedded SPA.
package api

import (
	"context"
	"io/fs"
	"log/slog"
	"net/http"
	"runtime/debug"
	"time"

	"github.com/mgilduarte/matflix/internal/config"
	"github.com/mgilduarte/matflix/internal/fsguard"
	"github.com/mgilduarte/matflix/internal/jobs"
	"github.com/mgilduarte/matflix/internal/store"
)

// Options are the dependencies required by the HTTP server.
type Options struct {
	Config     config.Config
	Store      *store.Store
	Roots      *fsguard.Guard
	Jobs       *jobs.Manager
	Static     fs.FS
	Version    string
	TMDB       interface{ IsAvailable() bool; EnrichMedia(context.Context, *store.Media) error } // optional
}

// Server wires HTTP handlers to the store, filesystem guard and scan manager.
type Server struct {
	cfg     config.Config
	store   *store.Store
	roots   *fsguard.Guard
	jobs    *jobs.Manager
	static  fs.FS
	version string
	started time.Time
	tmdb    interface{ IsAvailable() bool; EnrichMedia(context.Context, *store.Media) error } // optional
}

// New builds a Server.
func New(opts Options) *Server {
	ver := opts.Version
	if ver == "" {
		ver = "dev"
	}
	return &Server{
		cfg: opts.Config, store: opts.Store, roots: opts.Roots, jobs: opts.Jobs,
		static: opts.Static, version: ver, started: time.Now(), tmdb: opts.TMDB,
	}
}

// Handler returns the complete HTTP handler (API + SPA + middleware).
func (s *Server) Handler() http.Handler {
	api := http.NewServeMux()

	api.HandleFunc("GET /api/health", s.handleHealth)
	api.HandleFunc("GET /api/system/info", s.handleSystemInfo)

	api.HandleFunc("GET /api/fs/roots", s.handleFSRoots)
	api.HandleFunc("GET /api/fs/browse", s.handleFSBrowse)

	api.HandleFunc("GET /api/libraries", s.handleListLibraries)
	api.HandleFunc("POST /api/libraries", s.handleCreateLibrary)
	api.HandleFunc("POST /api/libraries/scan-all", s.handleScanAll)
	api.HandleFunc("GET /api/libraries/{id}", s.handleGetLibrary)
	api.HandleFunc("PATCH /api/libraries/{id}", s.handleUpdateLibrary)
	api.HandleFunc("DELETE /api/libraries/{id}", s.handleDeleteLibrary)
	api.HandleFunc("POST /api/libraries/{id}/scan", s.handleScanLibrary)
	api.HandleFunc("GET /api/libraries/{id}/items", s.handleLibraryItems)

	api.HandleFunc("GET /api/jobs", s.handleListJobs)
	api.HandleFunc("GET /api/jobs/{id}", s.handleGetJob)

	api.HandleFunc("GET /api/home", s.handleHome)
	api.HandleFunc("GET /api/search", s.handleSearch)

	api.HandleFunc("GET /api/media/{id}", s.handleGetMedia)
	api.HandleFunc("PUT /api/media/{id}/identify", s.handleIdentifyMedia)
	api.HandleFunc("GET /api/tmdb/search", s.handleTMDBSearch)
	api.HandleFunc("GET /api/tmdb/search/tv", s.handleTMDBSearchSeries)
	api.HandleFunc("GET /api/media/{id}/stream", s.handleStreamMedia)
	api.HandleFunc("GET /api/artwork/media/{id}/{kind}", s.handleMediaArtwork)
	api.HandleFunc("GET /api/series/{key}", s.handleGetSeries)
	api.HandleFunc("POST /api/series/{key}/identify", s.handleSeriesIdentify)
	api.HandleFunc("GET /api/series/{key}/artwork/{kind}", s.handleSeriesArtwork)

	api.HandleFunc("GET /api/profiles", s.handleListProfiles)
	api.HandleFunc("POST /api/profiles", s.handleCreateProfile)
	api.HandleFunc("PATCH /api/profiles/{id}", s.handleUpdateProfile)
	api.HandleFunc("DELETE /api/profiles/{id}", s.handleDeleteProfile)

	api.HandleFunc("GET /api/progress", s.handleGetProgress)
	api.HandleFunc("PUT /api/progress", s.handlePutProgress)
	api.HandleFunc("DELETE /api/progress", s.handleDeleteProgress)

	api.HandleFunc("GET /api/collections", s.handleListCollections)
	api.HandleFunc("POST /api/collections", s.handleCreateCollection)
	api.HandleFunc("GET /api/collections/{id}", s.handleGetCollection)
	api.HandleFunc("PATCH /api/collections/{id}", s.handleUpdateCollection)
	api.HandleFunc("DELETE /api/collections/{id}", s.handleDeleteCollection)
	api.HandleFunc("POST /api/collections/{id}/items", s.handleAddCollectionItem)
	api.HandleFunc("DELETE /api/collections/{id}/items/{mediaId}", s.handleRemoveCollectionItem)

	api.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		writeError(w, http.StatusNotFound, "Ruta de API no encontrada")
	})

	root := http.NewServeMux()
	root.Handle("/api/", api)
	root.Handle("/", http.HandlerFunc(s.handleStatic))

	return s.recoverer(s.accessLog(s.securityHeaders(root)))
}

type statusRecorder struct {
	http.ResponseWriter
	status int
	bytes  int64
}

func (sr *statusRecorder) WriteHeader(code int) {
	if sr.status == 0 {
		sr.status = code
	}
	sr.ResponseWriter.WriteHeader(code)
}

func (sr *statusRecorder) Write(b []byte) (int, error) {
	if sr.status == 0 {
		sr.status = http.StatusOK
	}
	n, err := sr.ResponseWriter.Write(b)
	sr.bytes += int64(n)
	return n, err
}

// Unwrap lets http.ResponseController access the underlying writer (Flusher).
func (sr *statusRecorder) Unwrap() http.ResponseWriter { return sr.ResponseWriter }

func (s *Server) accessLog(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w}
		next.ServeHTTP(rec, r)
		if r.URL.Path == "/api/health" {
			return
		}
		status := rec.status
		if status == 0 {
			status = http.StatusOK
		}
		slog.Info("http", "method", r.Method, "path", r.URL.Path, "status", status, "bytes", rec.bytes, "ms", time.Since(start).Milliseconds())
	})
}

func (s *Server) recoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				slog.Error("panic recuperado", "panic", rec, "path", r.URL.Path, "stack", string(debug.Stack()))
				writeError(w, http.StatusInternalServerError, "Error interno del servidor")
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func (s *Server) securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "SAMEORIGIN")
		h.Set("Referrer-Policy", "same-origin")
		h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		h.Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data: blob:; media-src 'self' blob:; style-src 'self' 'unsafe-inline'; script-src 'self'; font-src 'self' data:; connect-src 'self'; frame-ancestors 'self'")
		next.ServeHTTP(w, r)
	})
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := s.store.Ping(ctx); err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{"status": "error", "error": "base de datos no disponible"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"status":      "ok",
		"version":     s.version,
		"uptime_sec":  int64(time.Since(s.started).Seconds()),
		"direct_play": true,
		"transcoding": false,
	})
}

// Command matflix is the single-binary Matflix media server: JSON API, media
// streaming, library scanner, SQLite cache and embedded React frontend.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/mgilduarte/matflix/internal/api"
	"github.com/mgilduarte/matflix/internal/config"
	"github.com/mgilduarte/matflix/internal/fsguard"
	"github.com/mgilduarte/matflix/internal/jobs"
	"github.com/mgilduarte/matflix/internal/scanner"
	"github.com/mgilduarte/matflix/internal/store"
	"github.com/mgilduarte/matflix/internal/tmdb"
	"github.com/mgilduarte/matflix/web"
)

// version is overridden at build time via -ldflags "-X main.version=...".
var version = "0.1.0-mvp"

func main() {
	level := slog.LevelInfo
	if os.Getenv("MATFLIX_DEBUG") == "1" {
		level = slog.LevelDebug
	}
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: level})))
	if err := run(); err != nil {
		slog.Error("Matflix no pudo iniciar", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("configuración: %w", err)
	}

	guardRoots := make([]fsguard.Root, 0, len(cfg.MediaRoots))
	for _, r := range cfg.MediaRoots {
		guardRoots = append(guardRoots, fsguard.Root{Path: r.Path, Label: r.Label})
	}
	roots, err := fsguard.New(guardRoots)
	if err != nil {
		return fmt.Errorf("rutas de medios: %w", err)
	}

	st, err := store.Open(cfg.DBPath)
	if err != nil {
		return fmt.Errorf("base de datos: %w", err)
	}
	defer st.Close()

	// TMDB service (opcional)
	tmdbService := tmdb.NewService(cfg.TMDBAPIKey, cfg.TMDBLang)
	tlog := "no configurado"
	if tmdbService != nil {
		tlog = "configurado"
		// Initialize the global TMDB client with API key for direct API calls
		tmdb.Init(cfg.TMDBAPIKey, 10_000)
	}
	slog.Info("TMDB: " + tlog, "lang", cfg.TMDBLang)

	scanService := scanner.New(st, cfg.FFprobePath, cfg.Workers)
	appCtx, appCancel := context.WithCancel(context.Background())
	defer appCancel()
	manager := jobs.NewManager(appCtx, st, scanService)

	server := api.New(api.Options{
		Config: cfg, Store: st, Roots: roots, Jobs: manager, Static: web.Dist(), Version: version, TMDB: tmdbService,
	})
	httpServer := &http.Server{
		Addr:              cfg.Addr,
		Handler:           server.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		IdleTimeout:       120 * time.Second,
		MaxHeaderBytes:    1 << 20,
		// WriteTimeout stays 0 so large Direct Play streams are not cut off.
	}

	// Automatic scans: one shortly after boot and then periodically. Both are
	// skipped while no library is configured, and the job manager deduplicates
	// scans if the user clicks "Escanear" at the same time.
	if cfg.ScanOnStart {
		go func() {
			timer := time.NewTimer(5 * time.Second)
			defer timer.Stop()
			select {
			case <-appCtx.Done():
				return
			case <-timer.C:
				startAllScans(appCtx, st, manager, "inicio")
			}
		}()
	}
	if cfg.ScanInterval > 0 {
		go func() {
			ticker := time.NewTicker(cfg.ScanInterval)
			defer ticker.Stop()
			for {
				select {
				case <-appCtx.Done():
					return
				case <-ticker.C:
					startAllScans(appCtx, st, manager, "programado")
				}
			}
		}()
	}

	rootPaths := make([]string, 0, len(cfg.MediaRoots))
	for _, r := range cfg.MediaRoots {
		rootPaths = append(rootPaths, r.Path)
	}
	slog.Info("Matflix iniciado",
		"version", version, "addr", cfg.Addr, "data_dir", cfg.DataDir, "media_roots", rootPaths,
		"ffprobe", scanService.ProbeAvailable(), "tmdb", tlog,
		"scan_interval", cfg.ScanInterval.String(), "scan_on_start", cfg.ScanOnStart)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 1)
	go func() {
		err := httpServer.ListenAndServe()
		if errors.Is(err, http.ErrServerClosed) {
			err = nil
		}
		errCh <- err
	}()

	select {
	case <-ctx.Done():
		slog.Info("apagando Matflix de forma ordenada")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		if err := httpServer.Shutdown(shutdownCtx); err != nil {
			slog.Warn("apagado HTTP incompleto; forzando cierre", "error", err)
			_ = httpServer.Close()
		}
		appCancel()
		manager.Wait()
		return nil
	case err := <-errCh:
		appCancel()
		manager.Wait()
		if err != nil {
			return fmt.Errorf("servidor HTTP: %w", err)
		}
		return nil
	}
}

func startAllScans(ctx context.Context, st *store.Store, manager *jobs.Manager, reason string) {
	libs, err := st.ListLibraries(ctx)
	if err != nil {
		slog.Warn("no se pudieron listar bibliotecas para el escaneo automático", "reason", reason, "error", err)
		return
	}
	started := 0
	for _, lib := range libs {
		if _, err := manager.Start(lib.ID); err != nil {
			slog.Warn("no se pudo iniciar escaneo automático", "library_id", lib.ID, "error", err)
			continue
		}
		started++
	}
	if started > 0 {
		slog.Info("escaneo automático iniciado", "reason", reason, "libraries", started)
	}
}

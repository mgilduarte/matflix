// Package store contains the SQLite persistence layer. All metadata, settings
// and cached artwork live in one small WAL-mode database file.
package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	_ "modernc.org/sqlite" // Pure-Go SQLite driver: no CGO, easy multi-arch builds.
)

// Store wraps the SQLite connection pool.
type Store struct {
	db      *sql.DB
	dataDir string
	writeMu sync.Mutex
}

// Open creates parent directories, opens the database, applies migrations and
// seeds the default profile on first run.
func Open(path string) (*Store, error) {
	if path == "" {
		return nil, errors.New("ruta de base de datos vacía")
	}
	if path != ":memory:" {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return nil, fmt.Errorf("crear carpeta de datos: %w", err)
		}
	}
	db, err := sql.Open("sqlite", dsnForPath(path))
	if err != nil {
		return nil, fmt.Errorf("abrir sqlite: %w", err)
	}
	if path == ":memory:" {
		db.SetMaxOpenConns(1)
	} else {
		db.SetMaxOpenConns(4)
	}
	db.SetMaxIdleConns(4)

	// Determinar dataDir para downloads de artwork
	dataDir := filepath.Dir(path)

	s := &Store{db: db, dataDir: dataDir}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("conectar sqlite: %w", err)
	}
	if err := s.migrate(ctx); err != nil {
		db.Close()
		return nil, err
	}
	// Asegurar que las columnas TMDB existen (para bases de datos antiguas)
	if err := s.ensureMediaColumns(ctx); err != nil {
		slog.Warn("no se pudieron verificar/agregar columnas TMDB, continuando", "error", err)
	}
	if err := s.seed(ctx); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

// Close releases the database handles.
func (s *Store) Close() error { return s.db.Close() }

// DataDir returns the data directory for storing downloaded artwork.
func (s *Store) DataDir() string { return s.dataDir }

// ExecContext executes a statement in the store with transaction handling.
func (s *Store) ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error) {
	return s.db.ExecContext(ctx, query, args...)
}

// NowString returns the current UTC timestamp in Matflix format.
func NowString() string { return time.Now().UTC().Format(TimeLayout) }

// Ping verifies the database connection for health checks.
func (s *Store) Ping(ctx context.Context) error { return s.db.PingContext(ctx) }

func dsnForPath(path string) string {
	if path == ":memory:" {
		return "file:matflix-memory?mode=memory&cache=shared&_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)"
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		abs = path
	}
	// En Windows la ruta absoluta es "C:/..."; anteponer "/" produce una URL
	// file:///C:/... válida. Sin esto, el driver interpreta "C:" como autoridad.
	p := filepath.ToSlash(abs)
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	u := &url.URL{Scheme: "file", Path: p}
	q := u.Query()
	q.Add("_pragma", "busy_timeout(5000)")
	q.Add("_pragma", "foreign_keys(1)")
	q.Add("_pragma", "journal_mode(WAL)")
	q.Add("_pragma", "synchronous(NORMAL)")
	u.RawQuery = q.Encode()
	return u.String()
}

func (s *Store) migrate(ctx context.Context) error {
	var version int
	if err := s.db.QueryRowContext(ctx, `PRAGMA user_version`).Scan(&version); err != nil {
		return fmt.Errorf("leer versión de esquema: %w", err)
	}
	for i := version; i < len(migrations); i++ {
		tx, err := s.db.BeginTx(ctx, nil)
		if err != nil {
			return fmt.Errorf("iniciar migración %d: %w", i+1, err)
		}
		if _, err := tx.ExecContext(ctx, migrations[i]); err != nil {
			tx.Rollback()
			return fmt.Errorf("aplicar migración %d: %w", i+1, err)
		}
		if _, err := tx.ExecContext(ctx, fmt.Sprintf(`PRAGMA user_version = %d`, i+1)); err != nil {
			tx.Rollback()
			return fmt.Errorf("guardar versión de esquema %d: %w", i+1, err)
		}
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("confirmar migración %d: %w", i+1, err)
		}
	}
	return nil
}

func (s *Store) seed(ctx context.Context) error {
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM profiles`).Scan(&count); err != nil {
		return fmt.Errorf("contar perfiles: %w", err)
	}
	if count > 0 {
		return nil
	}
	now := TimeLayout
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO profiles (name, avatar_color, is_admin, preferences, created_at, updated_at) VALUES (?, ?, 1, ?, ?, ?)`,
		"Principal", "#7c5cff", defaultPreferencesJSON, now, now)
	if err != nil {
		return fmt.Errorf("crear perfil inicial: %w", err)
	}
	return nil
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func nullInt(n int) any {
	if n <= 0 {
		return nil
	}
	return n
}

func nullIntPtr(p *int) any {
	if p == nil {
		return nil
	}
	return *p
}

// ensureMediaColumns ensures the media table has all required TMDB columns.
func (s *Store) ensureMediaColumns(ctx context.Context) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}

	// Check and add each column if needed
	columns := []struct {
		name string
		def  string
	}{
		{"tmdb_id", "INTEGER DEFAULT NULL"},
		{"poster_path_local", "TEXT DEFAULT ''"},
		{"backdrop_path_local", "TEXT DEFAULT ''"},
		{"vote_average", "REAL DEFAULT 0"},
	}

	for _, col := range columns {
		var exists int
		err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM pragma_table_info('media') WHERE name = ?`, col.name).Scan(&exists)
		if err != nil {
			tx.Rollback()
			return err
		}
		if exists == 0 {
			_, err = tx.ExecContext(ctx, fmt.Sprintf("ALTER TABLE media ADD COLUMN %s %s", col.name, col.def))
			if err != nil {
				tx.Rollback()
				return err
			}
		}
	}

	return tx.Commit()
}

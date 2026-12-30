package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

const librarySelect = `
SELECT l.id, l.name, l.type, l.path, l.created_at, l.updated_at,
       l.last_scan_at, l.last_scan_status, l.last_scan_error,
       (SELECT COUNT(*) FROM media m WHERE m.library_id = l.id),
       (SELECT COUNT(DISTINCT m.series_key) FROM media m WHERE m.library_id = l.id AND m.kind = 'episode' AND m.series_key <> '')
FROM libraries l`

func scanLibrary(row interface{ Scan(dest ...any) error }) (*Library, error) {
	var l Library
	if err := row.Scan(&l.ID, &l.Name, &l.Type, &l.Path, &l.CreatedAt, &l.UpdatedAt,
		&l.LastScanAt, &l.LastScanStatus, &l.LastScanError, &l.ItemCount, &l.SeriesCount); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &l, nil
}

// ListLibraries returns configured libraries with live item counts.
func (s *Store) ListLibraries(ctx context.Context) ([]Library, error) {
	rows, err := s.db.QueryContext(ctx, librarySelect+` ORDER BY l.name COLLATE NOCASE ASC, l.id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Library, 0)
	for rows.Next() {
		l, err := scanLibrary(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *l)
	}
	return out, rows.Err()
}

// GetLibrary returns one library or ErrNotFound.
func (s *Store) GetLibrary(ctx context.Context, id int64) (*Library, error) {
	return scanLibrary(s.db.QueryRowContext(ctx, librarySelect+` WHERE l.id = ?`, id))
}

// LibraryPathTaken reports whether another library already uses path.
func (s *Store) LibraryPathTaken(ctx context.Context, path string, excludeID int64) (bool, error) {
	var count int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM libraries WHERE path = ? AND id <> ?`, path, excludeID).Scan(&count)
	return count > 0, err
}

// CreateLibrary inserts a library.
func (s *Store) CreateLibrary(ctx context.Context, name, typ, path string) (*Library, error) {
	now := NowString()
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO libraries (name, type, path, created_at, updated_at) VALUES (?, ?, ?, ?, ?)`,
		name, typ, path, now, now)
	if err != nil {
		return nil, fmt.Errorf("crear biblioteca: %w", err)
	}
	id, _ := res.LastInsertId()
	return s.GetLibrary(ctx, id)
}

// UpdateLibrary replaces the editable fields of a library.
func (s *Store) UpdateLibrary(ctx context.Context, id int64, name, typ, path string) (*Library, error) {
	now := NowString()
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	res, err := s.db.ExecContext(ctx,
		`UPDATE libraries SET name = ?, type = ?, path = ?, updated_at = ? WHERE id = ?`,
		name, typ, path, now, id)
	if err != nil {
		return nil, fmt.Errorf("actualizar biblioteca: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil, ErrNotFound
	}
	return s.GetLibrary(ctx, id)
}

// DeleteLibrary removes a library. Media, progress and collection links cascade.
func (s *Store) DeleteLibrary(ctx context.Context, id int64) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	res, err := s.db.ExecContext(ctx, `DELETE FROM libraries WHERE id = ?`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// MarkLibraryScanStarted flags a library as being scanned.
func (s *Store) MarkLibraryScanStarted(ctx context.Context, id int64) error {
	_, err := s.db.ExecContext(ctx,
		`UPDATE libraries SET last_scan_status = 'scanning', last_scan_error = '', updated_at = ? WHERE id = ?`,
		NowString(), id)
	return err
}

// MarkLibraryScanFinished records the final scan state and timestamp.
func (s *Store) MarkLibraryScanFinished(ctx context.Context, id int64, status, errMsg string) error {
	now := NowString()
	_, err := s.db.ExecContext(ctx,
		`UPDATE libraries SET last_scan_status = ?, last_scan_error = ?, last_scan_at = ?, updated_at = ? WHERE id = ?`,
		status, errMsg, now, now, id)
	return err
}

// ResetLibraryMedia deletes all media of a library (used when its type or path
// changes so stale rows never leak into the new configuration).
func (s *Store) ResetLibraryMedia(ctx context.Context, id int64) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	_, err := s.db.ExecContext(ctx, `DELETE FROM media WHERE library_id = ?`, id)
	return err
}

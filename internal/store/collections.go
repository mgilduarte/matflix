package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

const collectionSelect = `SELECT c.id, c.name, c.description, c.created_at, c.updated_at,
	(SELECT COUNT(*) FROM collection_items ci WHERE ci.collection_id = c.id),
	COALESCE((SELECT ci.media_id FROM collection_items ci WHERE ci.collection_id = c.id ORDER BY ci.position ASC, ci.added_at ASC LIMIT 1), 0)
	FROM collections c`

func scanCollection(row rowScanner, withContains bool) (*Collection, error) {
	var c Collection
	var coverID int64
	var contains int
	dest := []any{&c.ID, &c.Name, &c.Description, &c.CreatedAt, &c.UpdatedAt, &c.ItemCount, &coverID}
	if withContains {
		dest = append(dest, &contains)
	}
	if err := row.Scan(dest...); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if coverID > 0 {
		c.CoverURL = fmt.Sprintf("/api/artwork/media/%d/poster", coverID)
	}
	c.ContainsMedia = contains != 0
	return &c, nil
}

// ListCollections lists collections alphabetically. When mediaID > 0 each
// collection reports whether it contains that item.
func (s *Store) ListCollections(ctx context.Context, mediaID int64) ([]Collection, error) {
	query := collectionSelect + ` ORDER BY c.name COLLATE NOCASE ASC, c.id ASC`
	var rows *sql.Rows
	var err error
	if mediaID > 0 {
		query = `SELECT c.id, c.name, c.description, c.created_at, c.updated_at,
			(SELECT COUNT(*) FROM collection_items ci WHERE ci.collection_id = c.id),
			COALESCE((SELECT ci.media_id FROM collection_items ci WHERE ci.collection_id = c.id ORDER BY ci.position ASC, ci.added_at ASC LIMIT 1), 0),
			EXISTS(SELECT 1 FROM collection_items x WHERE x.collection_id = c.id AND x.media_id = ?)
			FROM collections c ORDER BY c.name COLLATE NOCASE ASC, c.id ASC`
		rows, err = s.db.QueryContext(ctx, query, mediaID)
	} else {
		rows, err = s.db.QueryContext(ctx, query)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Collection, 0)
	for rows.Next() {
		c, err := scanCollection(rows, mediaID > 0)
		if err != nil {
			return nil, err
		}
		out = append(out, *c)
	}
	return out, rows.Err()
}

// GetCollection returns one collection or ErrNotFound.
func (s *Store) GetCollection(ctx context.Context, id int64) (*Collection, error) {
	return scanCollection(s.db.QueryRowContext(ctx, collectionSelect+` WHERE c.id = ?`, id), false)
}

// ListCollectionItems returns the media inside a collection in curated order.
func (s *Store) ListCollectionItems(ctx context.Context, collectionID int64) ([]Media, error) {
	return queryMedia(ctx, s, `SELECT `+mediaCols+` FROM collection_items ci
		JOIN media m ON m.id = ci.media_id
		JOIN libraries l ON l.id = m.library_id
		WHERE ci.collection_id = ?
		ORDER BY ci.position ASC, ci.added_at ASC`, collectionID)
}

// CreateCollection inserts a collection.
func (s *Store) CreateCollection(ctx context.Context, name, description string) (*Collection, error) {
	now := NowString()
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	res, err := s.db.ExecContext(ctx, `INSERT INTO collections (name, description, created_at, updated_at) VALUES (?, ?, ?, ?)`,
		name, description, now, now)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	return s.GetCollection(ctx, id)
}

// UpdateCollection renames a collection and/or changes its description.
func (s *Store) UpdateCollection(ctx context.Context, id int64, name, description string) (*Collection, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	res, err := s.db.ExecContext(ctx, `UPDATE collections SET name = ?, description = ?, updated_at = ? WHERE id = ?`,
		name, description, NowString(), id)
	if err != nil {
		return nil, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil, ErrNotFound
	}
	return s.GetCollection(ctx, id)
}

// DeleteCollection removes a collection. Media files are untouched.
func (s *Store) DeleteCollection(ctx context.Context, id int64) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	res, err := s.db.ExecContext(ctx, `DELETE FROM collections WHERE id = ?`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// AddCollectionItem appends a media item to a collection if not already there.
func (s *Store) AddCollectionItem(ctx context.Context, collectionID, mediaID int64) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var n int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM collections WHERE id = ?`, collectionID).Scan(&n); err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM media WHERE id = ?`, mediaID).Scan(&n); err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	var pos int
	if err := tx.QueryRowContext(ctx, `SELECT COALESCE(MAX(position), 0) + 1 FROM collection_items WHERE collection_id = ?`, collectionID).Scan(&pos); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO collection_items (collection_id, media_id, position, added_at) VALUES (?, ?, ?, ?)`,
		collectionID, mediaID, pos, NowString()); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE collections SET updated_at = ? WHERE id = ?`, NowString(), collectionID); err != nil {
		return err
	}
	return tx.Commit()
}

// RemoveCollectionItem removes a media item from a collection.
func (s *Store) RemoveCollectionItem(ctx context.Context, collectionID, mediaID int64) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	if _, err := s.db.ExecContext(ctx, `DELETE FROM collection_items WHERE collection_id = ? AND media_id = ?`, collectionID, mediaID); err != nil {
		return err
	}
	_, err := s.db.ExecContext(ctx, `UPDATE collections SET updated_at = ? WHERE id = ?`, NowString(), collectionID)
	return err
}

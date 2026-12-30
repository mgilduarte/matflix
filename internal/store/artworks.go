package store

import (
	"context"
	"database/sql"
	"errors"
)

const artworkCols = `a.id, a.cache_key, a.source_path, a.etag, a.mime, a.width, a.height, a.data, a.updated_at`

func scanArtwork(row rowScanner) (*Artwork, error) {
	var a Artwork
	if err := row.Scan(&a.ID, &a.CacheKey, &a.SourcePath, &a.ETag, &a.MIME, &a.Width, &a.Height, &a.Data, &a.UpdatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &a, nil
}

// GetMediaArtwork returns the cached artwork mapped to a media item.
func (s *Store) GetMediaArtwork(ctx context.Context, mediaID int64, kind string) (*Artwork, error) {
	return scanArtwork(s.db.QueryRowContext(ctx, `SELECT `+artworkCols+`
		FROM media_artwork ma JOIN artworks a ON a.id = ma.artwork_id
		WHERE ma.media_id = ? AND ma.kind = ?`, mediaID, kind))
}

// GetSeriesArtwork returns cached artwork from any episode of a series.
func (s *Store) GetSeriesArtwork(ctx context.Context, seriesKey, kind string) (*Artwork, error) {
	return scanArtwork(s.db.QueryRowContext(ctx, `SELECT `+artworkCols+`
		FROM media m
		JOIN media_artwork ma ON ma.media_id = m.id
		JOIN artworks a ON a.id = ma.artwork_id
		WHERE m.series_key = ? AND ma.kind = ?
		ORDER BY CASE WHEN m.season IS NULL OR m.season = 0 THEN 1 ELSE 0 END, m.season ASC, m.episode ASC, m.id ASC
		LIMIT 1`, seriesKey, kind))
}

// GetSeriesTitle returns the display title used for placeholder artwork.
func (s *Store) GetSeriesTitle(ctx context.Context, seriesKey string) (string, error) {
	var title string
	err := s.db.QueryRowContext(ctx, `SELECT series_title FROM media WHERE series_key = ? LIMIT 1`, seriesKey).Scan(&title)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	return title, err
}

// GetArtworkByCacheKey is used by the scanner to avoid re-decoding unchanged
// poster/fanart files.
func (s *Store) GetArtworkByCacheKey(ctx context.Context, cacheKey string) (*Artwork, error) {
	return scanArtwork(s.db.QueryRowContext(ctx, `SELECT `+artworkCols+` FROM artworks a WHERE a.cache_key = ?`, cacheKey))
}

// UpsertArtwork stores a compressed JPEG blob and returns its ID.
func (s *Store) UpsertArtwork(ctx context.Context, cacheKey, sourcePath, etag, mime string, width, height int, data []byte) (int64, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	var id int64
	err := s.db.QueryRowContext(ctx, `INSERT INTO artworks (cache_key, source_path, etag, mime, width, height, data, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(cache_key) DO UPDATE SET
			source_path = excluded.source_path, etag = excluded.etag, mime = excluded.mime,
			width = excluded.width, height = excluded.height, data = excluded.data, updated_at = excluded.updated_at
		RETURNING id`,
		cacheKey, sourcePath, etag, mime, width, height, data, NowString()).Scan(&id)
	return id, err
}

// SetMediaArtwork maps cached artwork to a media row and kind.
func (s *Store) SetMediaArtwork(ctx context.Context, mediaID int64, kind string, artworkID int64) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO media_artwork (media_id, kind, artwork_id) VALUES (?, ?, ?)
		ON CONFLICT(media_id, kind) DO UPDATE SET artwork_id = excluded.artwork_id`, mediaID, kind, artworkID)
	return err
}

// UnsetMediaArtwork removes the mapping when a local image disappears.
func (s *Store) UnsetMediaArtwork(ctx context.Context, mediaID int64, kind string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM media_artwork WHERE media_id = ? AND kind = ?`, mediaID, kind)
	return err
}

// PruneArtworks removes blobs no longer referenced by any media item.
func (s *Store) PruneArtworks(ctx context.Context) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	_, err := s.db.ExecContext(ctx, `DELETE FROM artworks WHERE id NOT IN (SELECT artwork_id FROM media_artwork)`)
	return err
}

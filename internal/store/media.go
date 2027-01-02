package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	
	"strings"
)

const mediaCols = `m.id, m.library_id, l.name, l.type, m.path, m.rel_path, m.title, m.sort_title,
	m.year, m.season, m.episode, m.kind, m.series_key, m.series_title, m.overview,
	m.duration_sec, m.width, m.height, m.video_codec, m.audio_codec, m.container,
	m.size_bytes, m.mtime, m.added_at, m.updated_at, m.tmdb_id, m.vote_average`

const mediaFrom = ` FROM media m JOIN libraries l ON l.id = m.library_id`

type rowScanner interface {
	Scan(dest ...any) error
}

func scanMediaRow(sc rowScanner, extra ...any) (*Media, error) {
	var m Media
	var year, season, episode sql.NullInt64
	var tmdbID sql.NullInt64
	dest := []any{
		&m.ID, &m.LibraryID, &m.LibraryName, &m.LibraryType, &m.Path, &m.RelPath, &m.Title, &m.SortTitle,
		&year, &season, &episode, &m.Kind, &m.SeriesKey, &m.SeriesTitle, &m.Overview,
		&m.DurationSec, &m.Width, &m.Height, &m.VideoCodec, &m.AudioCodec, &m.Container,
		&m.SizeBytes, &m.Mtime, &m.AddedAt, &m.UpdatedAt,
		&tmdbID, &m.VoteAverage,
	}
	dest = append(dest, extra...)
	if err := sc.Scan(dest...); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if year.Valid {
		m.Year = int(year.Int64)
	}
	if season.Valid {
		v := int(season.Int64)
		m.Season = &v
	}
	if episode.Valid {
		v := int(episode.Int64)
		m.Episode = &v
	}
	if tmdbID.Valid {
		m.TMDBID = int(tmdbID.Int64)
	}
	enrichMedia(&m)
	return &m, nil
}

func enrichMedia(m *Media) {
	m.PosterURL = fmt.Sprintf("/api/artwork/media/%d/poster", m.ID)
	m.BackdropURL = fmt.Sprintf("/api/artwork/media/%d/backdrop", m.ID)
	if m.Kind != "" {
		m.StreamURL = fmt.Sprintf("/api/media/%d/stream", m.ID)
	}
}

func enrichSeries(s *SeriesCard) {
	key := url.PathEscape(s.Key)
	s.PosterURL = "/api/series/" + key + "/artwork/poster"
	s.BackdropURL = "/api/series/" + key + "/artwork/backdrop"
}

func escapeLike(v string) string {
	v = strings.ReplaceAll(v, `\`, `\\`)
	v = strings.ReplaceAll(v, `%`, `\%`)
	v = strings.ReplaceAll(v, `_`, `\_`)
	return v
}

func clampLimit(limit int) int {
	if limit <= 0 {
		return 24
	}
	if limit > 200 {
		return 200
	}
	return limit
}

func clampOffset(offset int) int {
	if offset < 0 {
		return 0
	}
	return offset
}

func queryMedia(ctx context.Context, s *Store, query string, args ...any) ([]Media, error) {
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Media, 0)
	for rows.Next() {
		m, err := scanMediaRow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *m)
	}
	return out, rows.Err()
}

// ListRecent returns the latest added playable media.
func (s *Store) ListRecent(ctx context.Context, limit int) ([]Media, error) {
	return queryMedia(ctx, s, `SELECT `+mediaCols+mediaFrom+` ORDER BY m.added_at DESC, m.id DESC LIMIT ?`, clampLimit(limit))
}

// ListMovies returns recently added movies.
func (s *Store) ListMovies(ctx context.Context, limit int) ([]Media, error) {
	return queryMedia(ctx, s, `SELECT `+mediaCols+mediaFrom+` WHERE m.kind = 'movie' ORDER BY m.added_at DESC, m.id DESC LIMIT ?`, clampLimit(limit))
}

// ListContinueWatching returns in-progress items for a profile.
func (s *Store) ListContinueWatching(ctx context.Context, profileID int64, limit int) ([]Media, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+mediaCols+`, p.position_sec, p.duration_sec, p.played, p.updated_at`+mediaFrom+`
		JOIN playback_progress p ON p.media_id = m.id AND p.profile_id = ?
		WHERE p.played = 0 AND p.position_sec > 5 AND (p.duration_sec <= 0 OR p.position_sec < p.duration_sec * 0.95)
		ORDER BY p.updated_at DESC LIMIT ?`, profileID, clampLimit(limit))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Media, 0)
	for rows.Next() {
		var pos, dur float64
		var played int
		var updated string
		m, err := scanMediaRow(rows, &pos, &dur, &played, &updated)
		if err != nil {
			return nil, err
		}
		m.Progress = &Progress{PositionSec: pos, DurationSec: dur, Played: played != 0, UpdatedAt: updated}
		out = append(out, *m)
	}
	return out, rows.Err()
}

// ListMediaByLibrary lists non-series media with optional search, sorting and
// pagination. It returns the page and the total number of matches.
func (s *Store) ListMediaByLibrary(ctx context.Context, libraryID int64, q, sort string, limit, offset int) ([]Media, int, error) {
	limit = clampLimit(limit)
	offset = clampOffset(offset)
	where := ` WHERE m.library_id = ?`
	args := []any{libraryID}
	if q = strings.TrimSpace(strings.ToLower(q)); q != "" {
		where += ` AND (LOWER(m.title) LIKE ? ESCAPE '\' OR LOWER(m.series_title) LIKE ? ESCAPE '\' OR m.sort_title LIKE ? ESCAPE '\')`
		pat := "%" + escapeLike(q) + "%"
		args = append(args, pat, pat, pat)
	}
	var total int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*)`+mediaFrom+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	orderBy := ` ORDER BY m.added_at DESC, m.id DESC`
	switch sort {
	case "title":
		orderBy = ` ORDER BY m.sort_title COLLATE NOCASE ASC, m.id ASC`
	case "year":
		orderBy = ` ORDER BY COALESCE(m.year, 0) DESC, m.sort_title COLLATE NOCASE ASC, m.id ASC`
	}
	query := `SELECT ` + mediaCols + mediaFrom + where + orderBy + ` LIMIT ? OFFSET ?`
	args = append(args, limit, offset)
	items, err := queryMedia(ctx, s, query, args...)
	if err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

// ListSeries aggregates episodes into show cards.
func (s *Store) ListSeries(ctx context.Context, libraryID int64, q, sort string, limit, offset int) ([]SeriesCard, int, error) {
	limit = clampLimit(limit)
	offset = clampOffset(offset)
	where := ` WHERE m.kind = 'episode' AND m.series_key <> ''`
	args := make([]any, 0, 4)
	if libraryID > 0 {
		where += ` AND m.library_id = ?`
		args = append(args, libraryID)
	}
	if q = strings.TrimSpace(strings.ToLower(q)); q != "" {
		where += ` AND LOWER(m.series_title) LIKE ? ESCAPE '\'`
		args = append(args, "%"+escapeLike(q)+"%")
	}
	var total int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(DISTINCT m.series_key) FROM media m`+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	orderBy := ` ORDER BY MAX(m.added_at) DESC, MAX(m.series_title) COLLATE NOCASE ASC`
	switch sort {
	case "title":
		orderBy = ` ORDER BY MAX(m.series_title) COLLATE NOCASE ASC`
	case "year":
		orderBy = ` ORDER BY COALESCE(MAX(m.year), 0) DESC, MAX(m.series_title) COLLATE NOCASE ASC`
	}
	query := `SELECT m.series_key, MAX(m.series_title), COALESCE(MAX(m.year), 0), COUNT(*),
		COUNT(DISTINCT CASE WHEN m.season IS NOT NULL THEN m.season END), MAX(m.added_at)
		FROM media m` + where + ` GROUP BY m.series_key` + orderBy + ` LIMIT ? OFFSET ?`
	queryArgs := append(append([]any{}, args...), limit, offset)
	rows, err := s.db.QueryContext(ctx, query, queryArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := make([]SeriesCard, 0)
	for rows.Next() {
		var c SeriesCard
		if err := rows.Scan(&c.Key, &c.Title, &c.Year, &c.EpisodeCount, &c.SeasonCount, &c.AddedAt); err != nil {
			return nil, 0, err
		}
		enrichSeries(&c)
		out = append(out, c)
	}
	return out, total, rows.Err()
}

// GetSeries returns a show with seasons and episodes.
func (s *Store) GetSeries(ctx context.Context, key string, profileID int64) (*SeriesDetail, error) {
	var c SeriesCard
	err := s.db.QueryRowContext(ctx, `SELECT m.series_key, MAX(m.series_title), COALESCE(MAX(m.year), 0), COUNT(*),
		COUNT(DISTINCT CASE WHEN m.season IS NOT NULL THEN m.season END), MAX(m.added_at)
		FROM media m WHERE m.kind = 'episode' AND m.series_key = ? GROUP BY m.series_key`, key).
		Scan(&c.Key, &c.Title, &c.Year, &c.EpisodeCount, &c.SeasonCount, &c.AddedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	enrichSeries(&c)

	eps, err := queryMedia(ctx, s, `SELECT `+mediaCols+mediaFrom+` WHERE m.kind = 'episode' AND m.series_key = ?
		ORDER BY CASE WHEN m.season IS NULL OR m.season = 0 THEN 1 ELSE 0 END, m.season ASC, COALESCE(m.episode, 0) ASC, m.sort_title ASC, m.id ASC`, key)
	if err != nil {
		return nil, err
	}
	seasons := make([]Season, 0)
	seasonIdx := make(map[int]int)
	for i := range eps {
		ep := eps[i]
		if profileID > 0 {
			if p, err := s.GetProgress(ctx, profileID, ep.ID); err == nil {
				ep.Progress = p
			}
		}
		num := 0
		if ep.Season != nil {
			num = *ep.Season
		}
		if idx, ok := seasonIdx[num]; ok {
			seasons[idx].Episodes = append(seasons[idx].Episodes, ep)
		} else {
			seasonIdx[num] = len(seasons)
			seasons = append(seasons, Season{Number: num, Episodes: []Media{ep}})
		}
	}
	return &SeriesDetail{SeriesCard: c, Seasons: seasons}, nil
}

// Search finds media and series by title.
func (s *Store) Search(ctx context.Context, q string, limit int) ([]Media, []SeriesCard, error) {
	q = strings.TrimSpace(strings.ToLower(q))
	if q == "" {
		return []Media{}, []SeriesCard{}, nil
	}
	limit = clampLimit(limit)
	pat := "%" + escapeLike(q) + "%"
	media, err := queryMedia(ctx, s, `SELECT `+mediaCols+mediaFrom+`
		WHERE LOWER(m.title) LIKE ? ESCAPE '\' OR LOWER(m.series_title) LIKE ? ESCAPE '\' OR m.sort_title LIKE ? ESCAPE '\'
		ORDER BY m.sort_title COLLATE NOCASE ASC, m.id ASC LIMIT ?`, pat, pat, pat, limit)
	if err != nil {
		return nil, nil, err
	}
	series, _, err := s.ListSeries(ctx, 0, q, "title", limit, 0)
	if err != nil {
		return nil, nil, err
	}
	return media, series, nil
}

// ExistingMedia describes a previously indexed file for incremental scans.
type ExistingMedia struct {
	ID          int64
	Fingerprint string
}

// ExistingMediaByLibrary returns indexed files keyed by absolute path.
func (s *Store) ExistingMediaByLibrary(ctx context.Context, libraryID int64) (map[string]ExistingMedia, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, path, fingerprint FROM media WHERE library_id = ?`, libraryID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make(map[string]ExistingMedia)
	for rows.Next() {
		var id int64
		var path, fp string
		if err := rows.Scan(&id, &path, &fp); err != nil {
			return nil, err
		}
		out[path] = ExistingMedia{ID: id, Fingerprint: fp}
	}
	return out, rows.Err()
}

// GetMedia returns one playable item, optionally with a profile's progress.
func (s *Store) GetMedia(ctx context.Context, id, profileID int64) (*Media, error) {
	m, err := scanMediaRow(s.db.QueryRowContext(ctx, `SELECT `+mediaCols+mediaFrom+` WHERE m.id = ?`, id))
	if err != nil {
		return nil, err
	}
	if profileID > 0 {
		if p, err := s.GetProgress(ctx, profileID, id); err == nil {
			m.Progress = p
		}
	}
	return m, nil
}

// GetMediaSource returns the file path, title and library root needed to
// stream an item. The library root lets the handler re-verify containment.
func (s *Store) GetMediaSource(ctx context.Context, id int64) (path, title, libraryPath string, err error) {
	err = s.db.QueryRowContext(ctx, `SELECT m.path, m.title, l.path FROM media m JOIN libraries l ON l.id = m.library_id WHERE m.id = ?`, id).
		Scan(&path, &title, &libraryPath)
	if errors.Is(err, sql.ErrNoRows) {
		return "", "", "", ErrNotFound
	}
	return path, title, libraryPath, err
}

// GetMediaTitle returns only the title (used for SVG placeholders).
func (s *Store) GetMediaTitle(ctx context.Context, id int64) (string, error) {
	var title string
	err := s.db.QueryRowContext(ctx, `SELECT title FROM media WHERE id = ?`, id).Scan(&title)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	return title, err
}

// GetMediaArtworkPath returns the local file path for poster or backdrop if available.
func (s *Store) GetMediaArtworkPath(ctx context.Context, id int64, kind string) (string, error) {
	query := `SELECT poster_path_local FROM media WHERE id = ?`
	if kind == "backdrop" {
		query = `SELECT backdrop_path_local FROM media WHERE id = ?`
	}
	var path string
	err := s.db.QueryRowContext(ctx, query, id).Scan(&path)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", err
	}
	return path, nil
}

// ApplyLibraryScan atomically merges scan results and removes vanished files.
// upserts contains only new or changed files; seen must contain every video
// path found during the walk. It returns the media IDs keyed by path.
func (s *Store) ApplyLibraryScan(ctx context.Context, libraryID int64, upserts []Media, seen map[string]struct{}) (map[string]int64, int, int, int, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, 0, 0, 0, err
	}
	defer tx.Rollback()

	added, updated, removed := 0, 0, 0
	for i := range upserts {
		up := &upserts[i]
		now := NowString()
		if up.ID == 0 {
			_, err = tx.ExecContext(ctx, `INSERT INTO media
				(library_id, path, rel_path, title, sort_title, year, season, episode, kind, series_key, series_title, overview,
				 duration_sec, width, height, video_codec, audio_codec, container, size_bytes, mtime, fingerprint, added_at, updated_at)
				VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
				libraryID, up.Path, up.RelPath, up.Title, up.SortTitle, nullInt(up.Year), nullIntPtr(up.Season), nullIntPtr(up.Episode),
				up.Kind, up.SeriesKey, up.SeriesTitle, up.Overview, up.DurationSec, up.Width, up.Height,
				up.VideoCodec, up.AudioCodec, up.Container, up.SizeBytes, up.Mtime, up.Fingerprint, now, now)
			if err != nil {
				return nil, 0, 0, 0, fmt.Errorf("insertar %s: %w", up.Path, err)
			}
			added++
		} else {
			res, err := tx.ExecContext(ctx, `UPDATE media SET
				library_id = ?, path = ?, rel_path = ?, title = ?, sort_title = ?, year = ?, season = ?, episode = ?, kind = ?,
				series_key = ?, series_title = ?, overview = ?, duration_sec = ?, width = ?, height = ?, video_codec = ?,
				audio_codec = ?, container = ?, size_bytes = ?, mtime = ?, fingerprint = ?, updated_at = ?
				WHERE id = ?`,
				libraryID, up.Path, up.RelPath, up.Title, up.SortTitle, nullInt(up.Year), nullIntPtr(up.Season), nullIntPtr(up.Episode),
				up.Kind, up.SeriesKey, up.SeriesTitle, up.Overview, up.DurationSec, up.Width, up.Height,
				up.VideoCodec, up.AudioCodec, up.Container, up.SizeBytes, up.Mtime, up.Fingerprint, now, up.ID)
			if err != nil {
				return nil, 0, 0, 0, fmt.Errorf("actualizar %s: %w", up.Path, err)
			}
			if n, _ := res.RowsAffected(); n == 0 {
				return nil, 0, 0, 0, fmt.Errorf("el medio %d desapareció durante el escaneo", up.ID)
			}
			updated++
		}
	}

	rows, err := tx.QueryContext(ctx, `SELECT id, path FROM media WHERE library_id = ?`, libraryID)
	if err != nil {
		return nil, 0, 0, 0, err
	}
	type row struct {
		id   int64
		path string
	}
	existing := make([]row, 0)
	for rows.Next() {
		var r row
		if err := rows.Scan(&r.id, &r.path); err != nil {
			rows.Close()
			return nil, 0, 0, 0, err
		}
		existing = append(existing, r)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, 0, 0, 0, err
	}
	rows.Close()

	ids := make(map[string]int64, len(existing))
	for _, r := range existing {
		if _, ok := seen[r.path]; !ok {
			if _, err := tx.ExecContext(ctx, `DELETE FROM media WHERE id = ?`, r.id); err != nil {
				return nil, 0, 0, 0, err
			}
			removed++
			continue
		}
		ids[r.path] = r.id
	}

	if err := tx.Commit(); err != nil {
		return nil, 0, 0, 0, err
	}
	return ids, added, updated, removed, nil
}

// ListEpisodesBySeriesKey returns all episode media items for a given series_key.
func (s *Store) ListEpisodesBySeriesKey(ctx context.Context, seriesKey string) ([]Media, error) {
	return queryMedia(ctx, s, `SELECT `+mediaCols+mediaFrom+` WHERE m.kind = 'episode' AND m.series_key = ? ORDER BY m.season ASC, m.episode ASC`, seriesKey)
}

// normalizeSortTitleID normalizes a title for sorting.
func normalizeSortTitleID(title string, year int) string {
	t := strings.ToLower(title)
	t = strings.ReplaceAll(t, "el ", "")
	t = strings.ReplaceAll(t, "la ", "")
	t = strings.ReplaceAll(t, "los ", "")
	t = strings.ReplaceAll(t, "las ", "")
	return strings.TrimSpace(t)
}

// normalizeSortTitleSeries normalizes a title for series sorting.
func normalizeSortTitleSeries(title string, year int) string {
	t := strings.ToLower(title)
	t = strings.ReplaceAll(t, "el ", "")
	t = strings.ReplaceAll(t, "la ", "")
	t = strings.ReplaceAll(t, "los ", "")
	t = strings.ReplaceAll(t, "las ", "")
	if year > 0 {
		t = fmt.Sprintf("%s %d", t, year)
	}
	return strings.TrimSpace(t)
}

// UpdateEpisodeMetadata updates title, overview, and tmdb_id for an episode by its series_key, season and episode number.
func (s *Store) UpdateEpisodeMetadata(ctx context.Context, seriesKey string, season, episode int, title, overview string, tmdbID int) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	result, err := tx.ExecContext(ctx, `UPDATE media SET
		title = ?, sort_title = ?, overview = ?, tmdb_id = ?, updated_at = ?
		WHERE series_key = ? AND season = ? AND episode = ? AND kind = 'episode'`,
		title, normalizeSortTitleID(title, 0), overview, tmdbID, NowString(),
		seriesKey, season, episode)
	if err != nil {
		return fmt.Errorf("actualizar episodio %dS%E: %w", season, episode, err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return fmt.Errorf("episodio %dS%E no encontrado", season, episode)
	}

	return tx.Commit()
}

// UpdateSeriesMetadata updates series-level metadata.
func (s *Store) UpdateSeriesMetadata(ctx context.Context, seriesKey, title, overview string, year int, tmdbID int) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, `UPDATE media SET
		series_title = ?, sort_title = ?, year = ?, tmdb_id = ?, overview = ?, updated_at = ?
		WHERE series_key = ? AND season IS NULL AND episode IS NULL AND kind = 'episode'`,
		title, normalizeSortTitleID(title, year), year, tmdbID, overview, NowString(), seriesKey)
	if err != nil {
		return fmt.Errorf("actualizar serie: %w", err)
	}

	return tx.Commit()
}

// GetSeriesArtworkPath returns the local file path for poster or backdrop of a series.
func (s *Store) GetSeriesArtworkPath(ctx context.Context, seriesKey, kind string) (string, error) {
	query := `SELECT poster_path_local FROM media WHERE series_key = ? AND season IS NULL AND episode IS NULL AND kind = 'episode' LIMIT 1`
	if kind == "backdrop" {
		query = `SELECT backdrop_path_local FROM media WHERE series_key = ? AND season IS NULL AND episode IS NULL AND kind = 'episode' LIMIT 1`
	}
	var path string
	err := s.db.QueryRowContext(ctx, query, seriesKey).Scan(&path)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", err
	}
	return path, nil
}

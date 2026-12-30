package store

import (
	"context"
	"database/sql"
	"errors"
)

// UpsertProgress stores a profile's playback position. Watching an item again
// resets played to false unless the client explicitly marks it as finished.
func (s *Store) UpsertProgress(ctx context.Context, profileID, mediaID int64, position, duration float64, played bool) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO playback_progress
		(profile_id, media_id, position_sec, duration_sec, played, updated_at)
		VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT(profile_id, media_id) DO UPDATE SET
			position_sec = excluded.position_sec,
			duration_sec = excluded.duration_sec,
			played = excluded.played,
			updated_at = excluded.updated_at`,
		profileID, mediaID, position, duration, boolToInt(played), NowString())
	return err
}

// GetProgress returns ErrNotFound when the profile has not played the item.
func (s *Store) GetProgress(ctx context.Context, profileID, mediaID int64) (*Progress, error) {
	var p Progress
	var played int
	err := s.db.QueryRowContext(ctx, `SELECT position_sec, duration_sec, played, updated_at
		FROM playback_progress WHERE profile_id = ? AND media_id = ?`, profileID, mediaID).
		Scan(&p.PositionSec, &p.DurationSec, &played, &p.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	p.Played = played != 0
	return &p, nil
}

// DeleteProgress removes an item from continue-watching for a profile.
func (s *Store) DeleteProgress(ctx context.Context, profileID, mediaID int64) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM playback_progress WHERE profile_id = ? AND media_id = ?`, profileID, mediaID)
	return err
}

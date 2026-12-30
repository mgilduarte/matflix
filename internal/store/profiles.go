package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

const profileCols = `id, name, avatar_color, is_admin, preferences, created_at, updated_at`

func scanProfile(row interface{ Scan(dest ...any) error }) (*Profile, error) {
	var p Profile
	var admin int
	var prefs []byte
	if err := row.Scan(&p.ID, &p.Name, &p.AvatarColor, &admin, &prefs, &p.CreatedAt, &p.UpdatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	p.IsAdmin = admin != 0
	p.Preferences = RawJSON(append([]byte(nil), prefs...))
	if len(p.Preferences) == 0 {
		p.Preferences = RawJSON(defaultPreferencesJSON)
	}
	return &p, nil
}

// ListProfiles returns profiles, admin first.
func (s *Store) ListProfiles(ctx context.Context) ([]Profile, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+profileCols+` FROM profiles ORDER BY is_admin DESC, id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Profile, 0)
	for rows.Next() {
		p, err := scanProfile(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *p)
	}
	return out, rows.Err()
}

// GetProfile returns one profile or ErrNotFound.
func (s *Store) GetProfile(ctx context.Context, id int64) (*Profile, error) {
	return scanProfile(s.db.QueryRowContext(ctx, `SELECT `+profileCols+` FROM profiles WHERE id = ?`, id))
}

// CreateProfile inserts a profile. Empty preferences use Matflix defaults.
func (s *Store) CreateProfile(ctx context.Context, name, color string, prefs RawJSON) (*Profile, error) {
	if len(prefs) == 0 {
		prefs = RawJSON(defaultPreferencesJSON)
	}
	now := NowString()
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO profiles (name, avatar_color, is_admin, preferences, created_at, updated_at) VALUES (?, ?, 0, ?, ?, ?)`,
		name, color, []byte(prefs), now, now)
	if err != nil {
		return nil, fmt.Errorf("crear perfil: %w", err)
	}
	id, _ := res.LastInsertId()
	return s.GetProfile(ctx, id)
}

// UpdateProfile modifies only the supplied fields. Nil means "keep current".
func (s *Store) UpdateProfile(ctx context.Context, id int64, name, color *string, prefs RawJSON) (*Profile, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	current, err := s.GetProfile(ctx, id)
	if err != nil {
		return nil, err
	}
	if name != nil {
		current.Name = *name
	}
	if color != nil {
		current.AvatarColor = *color
	}
	if len(prefs) > 0 {
		current.Preferences = prefs
	}
	now := NowString()
	_, err = s.db.ExecContext(ctx,
		`UPDATE profiles SET name = ?, avatar_color = ?, preferences = ?, updated_at = ? WHERE id = ?`,
		current.Name, current.AvatarColor, []byte(current.Preferences), now, id)
	if err != nil {
		return nil, fmt.Errorf("actualizar perfil: %w", err)
	}
	return s.GetProfile(ctx, id)
}

// DeleteProfile removes a profile unless it is the last one.
func (s *Store) DeleteProfile(ctx context.Context, id int64) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	if _, err := s.GetProfile(ctx, id); err != nil {
		return err
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM profiles`).Scan(&count); err != nil {
		return err
	}
	if count <= 1 {
		return ErrLastProfile
	}
	res, err := s.db.ExecContext(ctx, `DELETE FROM profiles WHERE id = ?`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

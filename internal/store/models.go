package store

import (
	"encoding/json"
	"errors"
)

var (
	// ErrNotFound is returned when a requested row does not exist.
	ErrNotFound = errors.New("not found")
	// ErrLastProfile protects the final profile from deletion.
	ErrLastProfile = errors.New("at least one profile is required")
)

// Fixed-width UTC timestamps sort lexicographically and remain valid RFC3339.
const TimeLayout = "2006-01-02T15:04:05.000000Z"

// Profile is a user profile with independent visual preferences.
type Profile struct {
	ID          int64   `json:"id"`
	Name        string  `json:"name"`
	AvatarColor string  `json:"avatar_color"`
	IsAdmin     bool    `json:"is_admin"`
	Preferences RawJSON `json:"preferences"`
	CreatedAt   string  `json:"created_at"`
	UpdatedAt   string  `json:"updated_at"`
}

// RawJSON stores arbitrary JSON (preferences) and marshals as a JSON value
// instead of the base64 encoding encoding/json uses for plain []byte.
type RawJSON json.RawMessage

// MarshalJSON returns the raw JSON bytes.
func (j RawJSON) MarshalJSON() ([]byte, error) {
	if len(j) == 0 {
		return []byte("{}"), nil
	}
	return json.RawMessage(j).MarshalJSON()
}

// UnmarshalJSON copies a JSON value.
func (j *RawJSON) UnmarshalJSON(data []byte) error {
	*j = append((*j)[:0], data...)
	return nil
}

// Library is a configured folder that Matflix indexes.
type Library struct {
	ID             int64  `json:"id"`
	Name           string `json:"name"`
	Type           string `json:"type"`
	Path           string `json:"path"`
	CreatedAt      string `json:"created_at"`
	UpdatedAt      string `json:"updated_at"`
	LastScanAt     string `json:"last_scan_at,omitempty"`
	LastScanStatus string `json:"last_scan_status"`
	LastScanError  string `json:"last_scan_error,omitempty"`
	ItemCount      int    `json:"item_count"`
	SeriesCount    int    `json:"series_count"`
}

// Progress is a profile's playback position for one media file.
type Progress struct {
	PositionSec float64 `json:"position_sec"`
	DurationSec float64 `json:"duration_sec"`
	Played      bool    `json:"played"`
	UpdatedAt   string  `json:"updated_at"`
}

// Media is one playable file. Series episodes are individual rows grouped by
// SeriesKey when the UI lists shows.
type Media struct {
	ID          int64     `json:"id"`
	LibraryID   int64     `json:"library_id"`
	LibraryName string    `json:"library_name,omitempty"`
	LibraryType string    `json:"library_type,omitempty"`
	Path        string    `json:"-"`
	RelPath     string    `json:"rel_path,omitempty"`
	Title       string    `json:"title"`
	SortTitle   string    `json:"sort_title,omitempty"`
	Year        int       `json:"year,omitempty"`
	Season      *int      `json:"season,omitempty"`
	Episode     *int      `json:"episode,omitempty"`
	Kind        string    `json:"kind"`
	SeriesKey   string    `json:"series_key,omitempty"`
	SeriesTitle string    `json:"series_title,omitempty"`
	Overview    string    `json:"overview,omitempty"`
	DurationSec float64   `json:"duration_sec,omitempty"`
	Width       int       `json:"width,omitempty"`
	Height      int       `json:"height,omitempty"`
	VideoCodec  string    `json:"video_codec,omitempty"`
	AudioCodec  string    `json:"audio_codec,omitempty"`
	Container   string    `json:"container,omitempty"`
	SizeBytes   int64     `json:"size_bytes,omitempty"`
	Mtime       int64     `json:"-"`
	Fingerprint string    `json:"-"`
	AddedAt     string    `json:"added_at"`
	UpdatedAt   string    `json:"updated_at,omitempty"`
	PosterURL   string    `json:"poster_url"`
	BackdropURL string    `json:"backdrop_url"`
	StreamURL   string    `json:"stream_url,omitempty"`
	Progress    *Progress `json:"progress,omitempty"`
	posterPathLocal string `json:"poster_path_local,omitempty"`
	backdropPathLocal string `json:"backdrop_path_local,omitempty"`
	TMDBID       int    `json:"tmdb_id,omitempty"`
	Tagline      string `json:"tagline,omitempty"`
	Genres       []int  `json:"genres,omitempty"`
	TMDBOverview string `json:"tmdb_overview,omitempty"`
	VoteAverage  float64 `json:"vote_average,omitempty"`
}

// SeriesCard is an aggregate of episodes sharing SeriesKey.
type SeriesCard struct {
	Key          string `json:"key"`
	Title        string `json:"title"`
	Year         int    `json:"year,omitempty"`
	PosterURL    string `json:"poster_url"`
	BackdropURL  string `json:"backdrop_url"`
	EpisodeCount int    `json:"episode_count"`
	SeasonCount  int    `json:"season_count"`
	AddedAt      string `json:"added_at"`
	// TMDB metadata
	TMDBID   int    `json:"tmdb_id,omitempty"`
	Overview string `json:"overview,omitempty"`
}

// Season groups episodes inside a series detail response.
type Season struct {
	Number   int     `json:"number"`
	Episodes []Media `json:"episodes"`
}

// SeriesDetail is returned by GET /api/series/{key}.
type SeriesDetail struct {
	SeriesCard
	Seasons []Season `json:"seasons"`
}

// Collection is a user-curated list of media.
type Collection struct {
	ID            int64   `json:"id"`
	Name          string  `json:"name"`
	Description   string  `json:"description,omitempty"`
	ItemCount     int     `json:"item_count"`
	CoverURL      string  `json:"cover_url,omitempty"`
	ContainsMedia bool    `json:"contains_media,omitempty"`
	Items         []Media `json:"items,omitempty"`
	CreatedAt     string  `json:"created_at,omitempty"`
	UpdatedAt     string  `json:"updated_at,omitempty"`
}

// Artwork is a processed poster/backdrop cached as a JPEG blob in SQLite.
type Artwork struct {
	ID         int64
	CacheKey   string
	SourcePath string
	ETag       string
	MIME       string
	Width      int
	Height     int
	Data       []byte
	UpdatedAt  string
}

// ScanStats is the result of one library scan.
type ScanStats struct {
	Found          int   `json:"found"`
	Added          int   `json:"added"`
	Updated        int   `json:"updated"`
	Removed        int   `json:"removed"`
	Unchanged      int   `json:"unchanged"`
	Probed         int   `json:"probed"`
	ArtworkUpdated int   `json:"artwork_updated"`
	Errors         int   `json:"errors"`
	DurationMs     int64 `json:"duration_ms"`
}

// Job is a scan job exposed by the API.
type Job struct {
	ID          string    `json:"id"`
	LibraryID   int64     `json:"library_id"`
	LibraryName string    `json:"library_name"`
	Status      string    `json:"status"`
	StartedAt   string    `json:"started_at"`
	FinishedAt  string    `json:"finished_at,omitempty"`
	Stats       ScanStats `json:"stats"`
	Error       string    `json:"error,omitempty"`
}

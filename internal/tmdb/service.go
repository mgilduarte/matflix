package tmdb

import (
	"context"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/mgilduarte/matflix/internal/store"
)

// Service provides TMDB enrichment for media items.
// It is enabled only when TMDB_API_KEY is configured.
type Service struct {
	client *http.Client
	key    string
	lang   string
}

// NewService creates a TMDB service if an API key is present.
func NewService(apiKey, language string) *Service {
	if strings.TrimSpace(apiKey) == "" {
		return nil
	}
	return &Service{
		key:  apiKey,
		lang: language,
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// IsAvailable returns true if the service is configured.
func (s *Service) IsAvailable() bool { return s != nil && strings.TrimSpace(s.key) != "" }

// EnrichMedia enriches a media item with TMDB metadata.
// It updates overview, genres, and artwork URLs when not already present.
func (s *Service) EnrichMedia(ctx context.Context, m *store.Media) error {
	if !s.IsAvailable() {
		return nil
	}
	// Usar el título y año del escaneo local para buscar
	title := m.Title
	if m.Year > 0 {
		title = m.Title + " " + strconv.Itoa(m.Year)
	}
	info, err := LookupMovie(title, "")
	if err != nil {
		return err
	}
	m.TMDBID = info.ID
	if m.Overview == "" && info.Overview != "" {
		m.Overview = info.Overview
	}
	if m.Genres == nil && len(info.Genres) > 0 {
		m.Genres = make([]int, len(info.Genres))
		for i, g := range info.Genres {
			m.Genres[i] = g.ID
		}
	}
	// Si no hay poster local, usar el de TMDB
	if m.PosterURL == "" && info.PosterPath != "" {
		m.PosterURL = info.PosterPath
	}
	if m.BackdropURL == "" && info.BackdropPath != "" {
		m.BackdropURL = info.BackdropPath
	}
	slog.Debug("TMDB: enriched media", "id", m.ID, "tmdb_id", info.ID, "title", info.Title)
	return nil
}

// UpdateMediaArtwork actualiza el poster/backdrop de un medio usando TMDB si está disponible.
// Se llama después del escaneo, si el archivo local no tiene artwork.
func (s *Service) UpdateMediaArtwork(ctx context.Context, m *store.Media, localPoster, localBackdrop string) (posterURL, backdropURL string) {
	posterURL = localPoster
	backdropURL = localBackdrop
	if !s.IsAvailable() {
		return posterURL, backdropURL
	}
	// Si el archivo local no tiene poster/backdrop, buscar en TMDB
	if posterURL == "" || m.PosterURL == "" {
		// Búsqueda por título sería ideal, pero aquí usamos el overview existente
	}
	return posterURL, backdropURL
}

// EnrichMovie enriches a movie's metadata from TMDB.
func (s *Service) EnrichMovie(ctx context.Context, m *store.Media) error {
	return s.EnrichMedia(ctx, m)
}

// EnrichSeries enriches a series' metadata from TMDB.
func (s *Service) EnrichSeries(ctx context.Context, key string, seasons []*store.Season) error {
	if !s.IsAvailable() {
		return nil
	}
	// Nota: para rellenar la serie completa necesitaríamos el título.
	// Por ahora, los datos vienen del scanner local.
	return nil
}
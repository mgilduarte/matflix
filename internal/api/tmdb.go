package api

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/mgilduarte/matflix/internal/store"
	"github.com/mgilduarte/matflix/internal/tmdb"
)

// IdentifyRequest es el payload para identificar un medio
type IdentifyRequest struct {
	TMDBID int `json:"tmdb_id"`
}

// SearchResponse es la respuesta para buscar películas
type SearchResponse struct {
	Results []tmdb.SearchMovieResult `json:"results"`
	Total   int                      `json:"total"`
}

func (s *Server) handleTMDBSearch(w http.ResponseWriter, r *http.Request) {
	if !s.tmdbAvailable() {
		writeError(w, http.StatusForbidden, "TMDB no está configurado (TMDB_API_KEY)")
		return
	}
	query := strings.TrimSpace(r.URL.Query().Get("q"))
	if query == "" {
		writeError(w, http.StatusBadRequest, "Parámetro 'q' es obligatorio")
		return
	}
	year := strings.TrimSpace(r.URL.Query().Get("year"))

	results, err := tmdb.SearchMovies(r.Context(), query, year)
	if err != nil {
		if err == tmdb.ErrNoAPIKey {
			writeError(w, http.StatusForbidden, err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, "Error buscando en TMDB: "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, SearchResponse{
		Results: results,
		Total:   len(results),
	})
}

func (s *Server) handleTMDBSearchSeries(w http.ResponseWriter, r *http.Request) {
	if !s.tmdbAvailable() {
		writeError(w, http.StatusForbidden, "TMDB no está configurado (TMDB_API_KEY)")
		return
	}
	query := strings.TrimSpace(r.URL.Query().Get("q"))
	if query == "" {
		writeError(w, http.StatusBadRequest, "Parámetro 'q' es obligatorio")
		return
	}
	year := strings.TrimSpace(r.URL.Query().Get("year"))

	results, err := tmdb.SearchSeries(r.Context(), query, year)
	if err != nil {
		if err == tmdb.ErrNoAPIKey {
			writeError(w, http.StatusForbidden, err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, "Error buscando series en TMDB: "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"results": results,
		"total":   len(results),
	})
}

func (s *Server) handleIdentifyMedia(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	var req IdentifyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "JSON inválido")
		return
	}
	if req.TMDBID <= 0 {
		writeError(w, http.StatusBadRequest, "tmdb_id debe ser un número positivo")
		return
	}
	if !s.tmdbAvailable() {
		writeError(w, http.StatusForbidden, "TMDB no está configurado (TMDB_API_KEY)")
		return
	}

	// Obtener detalles de TMDB
	movie, err := tmdb.GetMovieDetails(r.Context(), req.TMDBID)
	if err != nil {
		if err == tmdb.ErrNotFound {
			writeError(w, http.StatusNotFound, "Película no encontrada en TMDB")
			return
		}
		writeError(w, http.StatusInternalServerError, "Error obteniendo detalles de TMDB: "+err.Error())
		return
	}

	// Actualizar metadatos en la base de datos
	m, err := s.updateMediaWithTMDB(r.Context(), id, movie)
	if err != nil {
		s.handleStoreError(w, err, "Error actualizando metadatos")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{"media": m})
}

func (s *Server) tmdbAvailable() bool {
	return s.cfg.TMDBAPIKey != ""
}

func (s *Server) updateMediaWithTMDB(ctx context.Context, mediaID int64, info *tmdb.MovieInfo) (*store.Media, error) {
	// Calcular nuevos campos
	title := info.Title
	if info.OriginalTitle != "" {
		title = info.OriginalTitle
	}
	year := 0
	if len(info.ReleaseDate) >= 4 {
		y, _ := strconv.Atoi(info.ReleaseDate[:4])
		year = y
	}

	// Descargar poster y backdrop a disco local
	var posterLocal, backdropLocal string

	if info.PosterPath != "" {
		posterLocal = filepath.Join(s.store.DataDir(), "artwork", strconv.FormatInt(mediaID, 10)+"_poster.jpg")
		if err := downloadArtworkToFile(info.PosterPath, posterLocal); err != nil {
			slog.Warn("error descargando poster de TMDB, usando URL directa", "media_id", mediaID, "error", err)
			posterLocal = ""
		}
	}
	if info.BackdropPath != "" {
		backdropLocal = filepath.Join(s.store.DataDir(), "artwork", strconv.FormatInt(mediaID, 10)+"_backdrop.jpg")
		if err := downloadArtworkToFile(info.BackdropPath, backdropLocal); err != nil {
			slog.Warn("error descargando backdrop de TMDB, usando URL directa", "media_id", mediaID, "error", err)
			backdropLocal = ""
		}
	}

	// Actualizar el registro en SQLite
	_, err := s.store.ExecContext(ctx, `UPDATE media SET
		title = ?, sort_title = ?, year = ?, overview = ?, vote_average = ?,
		tmdb_id = ?, poster_path_local = ?, backdrop_path_local = ?, updated_at = ?
		WHERE id = ?`,
		title,
		normalizeSortTitleID(title, year),
		year,
		info.Overview,
		info.VoteAverage,
		info.ID,
		posterLocal,
		backdropLocal,
		store.NowString(),
		mediaID,
	)
	if err != nil {
		slog.Error("error actualizando metadatos TMDB", "media_id", mediaID, "error", err)
		return nil, err
	}

	// Construir URLs de respuesta
	posterURL := ""
	backdropURL := ""
	if posterLocal != "" {
		posterURL = "/api/artwork/media/" + strconv.FormatInt(mediaID, 10) + "/poster"
	} else if info.PosterPath != "" {
		posterURL = info.PosterPath
	}
	if backdropLocal != "" {
		backdropURL = "/api/artwork/media/" + strconv.FormatInt(mediaID, 10) + "/backdrop"
	} else if info.BackdropPath != "" {
		backdropURL = info.BackdropPath
	}

	// Recargar el media
	m, err := s.store.GetMedia(ctx, mediaID, 0)
	if err != nil {
		slog.Error("error obteniendo media despues de identificacion", "media_id", mediaID, "error", err)
		return nil, err
	}

	// Establecer URLs correctas
	m.PosterURL = posterURL
	m.BackdropURL = backdropURL

	return m, nil
}

func downloadArtworkToFile(url, dest string) error {
	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return fmt.Errorf("error descargando artwork: %d", resp.StatusCode)
	}

	os.MkdirAll(filepath.Dir(dest), 0755)
	out, err := os.Create(dest)
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, resp.Body)
	return err
}

func normalizeSortTitleID(title string, year int) string {
	t := strings.ToLower(title)
	t = strings.ReplaceAll(t, "el ", "")
	t = strings.ReplaceAll(t, "la ", "")
	t = strings.ReplaceAll(t, "los ", "")
	t = strings.ReplaceAll(t, "las ", "")
	return strings.TrimSpace(t)
}

// SeriesIdentifyRequest is the payload for identifying a TV series.
type SeriesIdentifyRequest struct {
	TMDBID int `json:"tmdb_id"`
}

// SeriesInfo is returned by the identify endpoint.
type SeriesIdentifyResponse struct {
	Series store.SeriesDetail `json:"series"`
}

func (s *Server) handleSeriesIdentify(w http.ResponseWriter, r *http.Request) {
	key := strings.TrimSpace(r.PathValue("key"))
	if key == "" {
		writeError(w, http.StatusBadRequest, "Serie inválida")
		return
	}

	var req SeriesIdentifyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "JSON inválido")
		return
	}
	if req.TMDBID <= 0 {
		writeError(w, http.StatusBadRequest, "tmdb_id debe ser un número positivo")
		return
	}
	if !s.tmdbAvailable() {
		writeError(w, http.StatusForbidden, "TMDB no está configurado (TMDB_API_KEY)")
		return
	}

	// Get series details from TMDB
	seriesInfo, err := tmdb.GetSeriesDetails(r.Context(), req.TMDBID)
	if err != nil {
		if err == tmdb.ErrNotFound {
			writeError(w, http.StatusNotFound, "Serie no encontrada en TMDB")
			return
		}
		writeError(w, http.StatusInternalServerError, "Error obteniendo detalles de TMDB: "+err.Error())
		return
	}

	// Get existing episodes for this series
	existingEpisodes, err := s.store.ListEpisodesBySeriesKey(r.Context(), key)
	if err != nil {
		slog.Error("error listando episodios existentes", "series_key", key, "error", err)
		s.handleStoreError(w, err, "Error obteniendo episodios existentes")
		return
	}

	// Download series artwork
	var posterLocal, backdropLocal string

	if seriesInfo.PosterPath != "" {
		posterLocal = filepath.Join(s.store.DataDir(), "artwork", fmt.Sprintf("%s_poster.jpg", key))
		if err := downloadArtworkToFile(seriesInfo.PosterPath, posterLocal); err != nil {
			slog.Warn("error descargando poster de TMDB para serie", "series_key", key, "error", err)
			posterLocal = ""
		}
	}
	if seriesInfo.BackdropPath != "" {
		backdropLocal = filepath.Join(s.store.DataDir(), "artwork", fmt.Sprintf("%s_backdrop.jpg", key))
		if err := downloadArtworkToFile(seriesInfo.BackdropPath, backdropLocal); err != nil {
			slog.Warn("error descargando backdrop de TMDB para serie", "series_key", key, "error", err)
			backdropLocal = ""
		}
	}

	// Update series metadata
	if err := s.store.UpdateSeriesMetadata(r.Context(), key, seriesInfo.Name, seriesInfo.Overview, 
		extractYear(seriesInfo.FirstAirDate), req.TMDBID); err != nil {
		slog.Error("error actualizando metadatos de serie", "series_key", key, "error", err)
	}

	// Update episodes by matching season/episode with TMDB data
	// Build a map of existing episodes by (season, episode)
	existingBySeasonEpisode := make(map[int]map[int]int64)
	for _, ep := range existingEpisodes {
		if ep.Season != nil && ep.Episode != nil {
			if _, ok := existingBySeasonEpisode[*ep.Season]; !ok {
				existingBySeasonEpisode[*ep.Season] = make(map[int]int64)
			}
			existingBySeasonEpisode[*ep.Season][*ep.Episode] = ep.ID
		}
	}

	// Fetch episode details from TMDB for each season
	for seasonNum := 1; seasonNum <= len(seriesInfo.Seasons); seasonNum++ {
		// Check if we already have episodes for this season
		if _, ok := existingBySeasonEpisode[seasonNum]; !ok {
			continue
		}

		// Get episodes from TMDB for this season
		tmdbEpisodes, err := tmdb.GetSeasonEpisodes(r.Context(), req.TMDBID, seasonNum)
		if err != nil {
			slog.Warn("error obteniendo episodios de TMDB", "series_key", key, "season", seasonNum, "error", err)
			continue
		}

		for _, tmdbEp := range tmdbEpisodes {
			epID, ok := existingBySeasonEpisode[seasonNum][tmdbEp.Episode]
			if !ok {
				continue
			}

			// Build still URL if available
			stillURL := ""
			if tmdbEp.StillPath != "" {
				stillURL = fmt.Sprintf("https://image.tmdb.org/t/p/w300%s", tmdbEp.StillPath)
			}

			// Update episode metadata
			if err := s.store.UpdateEpisodeMetadata(r.Context(), key, tmdbEp.Season, tmdbEp.Episode,
				tmdbEp.Name, tmdbEp.Overview, tmdbEp.ID); err != nil {
				slog.Warn("error actualizando episodio en TMDB", "series_key", key, "season", tmdbEp.Season, "episode", tmdbEp.Episode, "error", err)
			}

			// Try to download still image
			if stillURL != "" {
				stillLocal := filepath.Join(s.store.DataDir(), "artwork", fmt.Sprintf("%d_%d_still.jpg", epID, tmdbEp.Episode))
				if err := downloadArtworkToFile(stillURL, stillLocal); err != nil {
					slog.Warn("error descargando still de episodio", "series_key", key, "season", tmdbEp.Season, "episode", tmdbEp.Episode, "error", err)
				}
			}
		}
	}

	// Get updated series
	series, err := s.store.GetSeries(r.Context(), key, 0)
	if err != nil {
		slog.Error("error obteniendo serie actualizada", "series_key", key, "error", err)
		s.handleStoreError(w, err, "Error obteniendo serie")
		return
	}

	slog.Info("serie identificada con éxito", "series_key", key, "tmdb_id", req.TMDBID)
	writeJSON(w, http.StatusOK, SeriesIdentifyResponse{Series: *series})
}

func extractYear(dateStr string) int {
	if len(dateStr) >= 4 {
		y, err := strconv.Atoi(dateStr[:4])
		if err == nil {
			return y
		}
	}
	return 0
}
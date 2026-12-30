package api

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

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
	timestamp := time.Now().UnixMilli()
	var posterLocal, backdropLocal string

	if info.PosterPath != "" {
		posterLocal = filepath.Join(s.store.DataDir(), "artwork", strconv.FormatInt(mediaID, 10)+"_poster.jpg")
		if err := downloadArtworkToFile(info.PosterPath, posterLocal); err != nil {
			posterLocal = ""
		}
	}
	if info.BackdropPath != "" {
		backdropLocal = filepath.Join(s.store.DataDir(), "artwork", strconv.FormatInt(mediaID, 10)+"_backdrop.jpg")
		if err := downloadArtworkToFile(info.BackdropPath, backdropLocal); err != nil {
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
		return nil, err
	}

	// Recargar el media
	m, err := s.store.GetMedia(ctx, mediaID, 0)
	if err != nil {
		return nil, err
	}

	// Establecer URLs correctas con cache-buster
	if posterLocal != "" {
		m.PosterURL = "/api/artwork/media/" + strconv.FormatInt(mediaID, 10) + "/poster?t=" + strconv.FormatInt(timestamp, 10)
	}
	if backdropLocal != "" {
		m.BackdropURL = "/api/artwork/media/" + strconv.FormatInt(mediaID, 10) + "/backdrop?t=" + strconv.FormatInt(timestamp, 10)
	} else if info.BackdropPath != "" {
		m.BackdropURL = info.BackdropPath
	}

	return m, nil
}

func downloadArtworkToFile(url, dest string) error {
	resp, err := http.Get(url + "?api_version=3&language=es-ES")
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
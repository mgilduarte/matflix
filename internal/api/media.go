package api

import (
	"crypto/sha1"
	"encoding/hex"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/mgilduarte/matflix/internal/artwork"
	"github.com/mgilduarte/matflix/internal/store"
)

func (s *Server) handleGetMedia(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	profileID, _, err := optionalQueryID(r, "profile_id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	m, err := s.store.GetMedia(r.Context(), id, profileID)
	if err != nil {
		s.handleStoreError(w, err, "Medio no encontrado")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"media": m})
}

func (s *Server) handleGetSeries(w http.ResponseWriter, r *http.Request) {
	key := strings.TrimSpace(r.PathValue("key"))
	if key == "" {
		writeError(w, http.StatusBadRequest, "Serie inválida")
		return
	}
	profileID, _, err := optionalQueryID(r, "profile_id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	series, err := s.store.GetSeries(r.Context(), key, profileID)
	if err != nil {
		s.handleStoreError(w, err, "Serie no encontrada")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"series": series})
}

func (s *Server) handleSearch(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if q == "" {
		writeJSON(w, http.StatusOK, map[string]any{"query": "", "media": []store.Media{}, "series": []store.SeriesCard{}})
		return
	}
	limit := queryInt(r, "limit", 40, 1, 100)
	media, series, err := s.store.Search(r.Context(), q, limit)
	if err != nil {
		s.handleStoreError(w, err, "Sin resultados")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"query": q, "media": media, "series": series})
}

var mimeByExt = map[string]string{
	".mp4": "video/mp4", ".m4v": "video/x-m4v", ".mkv": "video/x-matroska",
	".webm": "video/webm", ".avi": "video/x-msvideo", ".mov": "video/quicktime",
	".wmv": "video/x-ms-wmv", ".flv": "video/x-flv", ".mpg": "video/mpeg",
	".mpeg": "video/mpeg", ".ts": "video/mp2t", ".m2ts": "video/mp2t", ".mts": "video/mp2t",
	".ogv": "video/ogg", ".ogm": "video/ogg", ".3gp": "video/3gpp", ".vob": "video/mpeg",
	".divx": "video/x-msvideo",
}

// handleStreamMedia serves the original file with full HTTP Range support via
// http.ServeContent: this is the Direct Play path, with zero transcoding cost.
func (s *Server) handleStreamMedia(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	path, _, libraryPath, err := s.store.GetMediaSource(r.Context(), id)
	if err != nil {
		s.handleStoreError(w, err, "Medio no encontrado")
		return
	}
	if !isPathWithin(libraryPath, path) {
		slog.Error("ruta de medio fuera de su biblioteca", "media_id", id, "path", path)
		writeError(w, http.StatusForbidden, "El archivo ha cambiado de ubicación; vuelve a escanear la biblioteca")
		return
	}
	file, err := os.Open(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			writeError(w, http.StatusNotFound, "El archivo ya no está disponible en disco")
			return
		}
		slog.Warn("no se pudo abrir archivo para streaming", "path", path, "error", err)
		writeError(w, http.StatusForbidden, "No se pudo leer el archivo")
		return
	}
	defer file.Close()
	st, err := file.Stat()
	if err != nil || !st.Mode().IsRegular() {
		writeError(w, http.StatusNotFound, "El archivo no es válido")
		return
	}
	ext := strings.ToLower(filepath.Ext(path))
	contentType, ok := mimeByExt[ext]
	if !ok {
		contentType = "application/octet-stream"
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Cache-Control", "private, max-age=0, must-revalidate")
	w.Header().Set("Content-Disposition", "inline")
	http.ServeContent(w, r, filepath.Base(path), st.ModTime(), file)
}

func validArtworkKind(kind string) bool { return kind == "poster" || kind == "backdrop" }

func hashTag(parts ...string) string {
	h := sha1.New()
	for _, p := range parts {
		_, _ = h.Write([]byte(p))
		_, _ = h.Write([]byte{0})
	}
	return `"` + hex.EncodeToString(h.Sum(nil)) + `"`
}

func etagMatches(r *http.Request, etag string) bool {
	return strings.Contains(r.Header.Get("If-None-Match"), etag)
}

func serveArtworkBlob(w http.ResponseWriter, r *http.Request, a *store.Artwork) {
	etag := hashTag("art", strconv.FormatInt(a.ID, 10), a.ETag, a.UpdatedAt)
	w.Header().Set("ETag", etag)
	w.Header().Set("Cache-Control", "public, max-age=86400")
	if etagMatches(r, etag) {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	contentType := a.MIME
	if contentType == "" {
		contentType = "image/jpeg"
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Content-Length", strconv.Itoa(len(a.Data)))
	w.WriteHeader(http.StatusOK)
	if r.Method != http.MethodHead {
		_, _ = w.Write(a.Data)
	}
}

func servePlaceholder(w http.ResponseWriter, r *http.Request, title, kind string) {
	data := artwork.Placeholder(title, kind)
	etag := hashTag("placeholder", kind, title)
	w.Header().Set("ETag", etag)
	w.Header().Set("Cache-Control", "public, max-age=300")
	if etagMatches(r, etag) {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	w.Header().Set("Content-Type", "image/svg+xml; charset=utf-8")
	w.Header().Set("Content-Length", strconv.Itoa(len(data)))
	w.WriteHeader(http.StatusOK)
	if r.Method != http.MethodHead {
		_, _ = w.Write(data)
	}
}

func (s *Server) handleMediaArtwork(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	kind := r.PathValue("kind")
	if !validArtworkKind(kind) {
		writeError(w, http.StatusBadRequest, "Tipo de imagen inválido")
		return
	}
	// Primero, intentar obtener artwork desde la tabla media_artwork
	art, err := s.store.GetMediaArtwork(r.Context(), id, kind)
	if err == nil {
		slog.Info("Sirviendo artwork desde media_artwork", "media_id", id, "kind", kind)
		serveArtworkBlob(w, r, art)
		return
	}
	if !errors.Is(err, store.ErrNotFound) {
		slog.Error("error obteniendo artwork de media_artwork", "media_id", id, "kind", kind, "error", err)
		s.handleStoreError(w, err, "Medio no encontrado")
		return
	}
	// No hay en media_artwork, verificar si hay poster_path_local o backdrop_path_local
	localPath, err := s.store.GetMediaArtworkPath(r.Context(), id, kind)
	if err == nil && localPath != "" {
		// Verificar que el archivo existe y es accesible
		if info, statErr := os.Stat(localPath); statErr == nil && info.Mode().IsRegular() {
			slog.Info("Sirviendo artwork local", "media_id", id, "kind", kind, "path", localPath)
			file, err := os.Open(localPath)
			if err == nil {
				defer file.Close()
				w.Header().Set("Content-Type", "image/jpeg")
				w.Header().Set("Cache-Control", "public, max-age=86400")
				http.ServeContent(w, r, filepath.Base(localPath), info.ModTime(), file)
				return
			} else {
				slog.Warn("error abriendo archivo local", "media_id", id, "kind", kind, "path", localPath, "error", err)
			}
		} else {
			slog.Warn("archivo local no existe o no es válido", "media_id", id, "kind", kind, "path", localPath, "stat_error", statErr)
		}
	}
	// Fallback al placeholder
	title, err := s.store.GetMediaTitle(r.Context(), id)
	if err != nil {
		s.handleStoreError(w, err, "Medio no encontrado")
		return
	}
	slog.Info("Sirviendo placeholder por falta de artwork", "media_id", id, "kind", kind)
	servePlaceholder(w, r, title, kind)
}

func (s *Server) handleSeriesArtwork(w http.ResponseWriter, r *http.Request) {
	key := strings.TrimSpace(r.PathValue("key"))
	if key == "" {
		writeError(w, http.StatusBadRequest, "Serie inválida")
		return
	}
	kind := r.PathValue("kind")
	if !validArtworkKind(kind) {
		writeError(w, http.StatusBadRequest, "Tipo de imagen inválido")
		return
	}

	// First, try to get artwork from media_artwork table
	art, err := s.store.GetSeriesArtwork(r.Context(), key, kind)
	if err == nil {
		slog.Info("Sirviendo artwork de serie desde media_artwork", "series_key", key, "kind", kind)
		serveArtworkBlob(w, r, art)
		return
	}
	if !errors.Is(err, store.ErrNotFound) {
		s.handleStoreError(w, err, "Error obteniendo artwork de serie")
		return
	}

	// Try to get local file path
	localPath, err := s.store.GetSeriesArtworkPath(r.Context(), key, kind)
	if err == nil && localPath != "" {
		if info, statErr := os.Stat(localPath); statErr == nil && info.Mode().IsRegular() {
			slog.Info("Sirviendo artwork local de serie", "series_key", key, "kind", kind, "path", localPath)
			file, err := os.Open(localPath)
			if err == nil {
				defer file.Close()
				w.Header().Set("Content-Type", "image/jpeg")
				w.Header().Set("Cache-Control", "public, max-age=86400")
				http.ServeContent(w, r, filepath.Base(localPath), info.ModTime(), file)
				return
			}
		}
	}

	// Fallback to placeholder
	title, err := s.store.GetSeriesTitle(r.Context(), key)
	if err != nil {
		s.handleStoreError(w, err, "Serie no encontrada")
		return
	}
	slog.Info("Sirviendo placeholder por falta de artwork de serie", "series_key", key, "kind", kind)
	servePlaceholder(w, r, title, kind)
}

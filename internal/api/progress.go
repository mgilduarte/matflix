package api

import (
	"errors"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"

	"github.com/mgilduarte/matflix/internal/store"
)

type progressPutRequest struct {
	ProfileID   int64   `json:"profile_id"`
	MediaID     int64   `json:"media_id"`
	PositionSec float64 `json:"position_sec"`
	DurationSec float64 `json:"duration_sec"`
	Played      bool    `json:"played"`
}

func requiredQueryID(r *http.Request, key string) (int64, error) {
	raw := strings.TrimSpace(r.URL.Query().Get(key))
	if raw == "" {
		return 0, fmt.Errorf("falta el parámetro %s", key)
	}
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		return 0, fmt.Errorf("parámetro %s inválido", key)
	}
	return id, nil
}

func (s *Server) handleGetProgress(w http.ResponseWriter, r *http.Request) {
	profileID, err := requiredQueryID(r, "profile_id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	mediaID, err := requiredQueryID(r, "media_id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	progress, err := s.store.GetProgress(r.Context(), profileID, mediaID)
	if errors.Is(err, store.ErrNotFound) {
		writeJSON(w, http.StatusOK, map[string]any{"progress": nil})
		return
	}
	if err != nil {
		s.handleStoreError(w, err, "Progreso no encontrado")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"progress": progress})
}

func (s *Server) handlePutProgress(w http.ResponseWriter, r *http.Request) {
	var req progressPutRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.ProfileID <= 0 || req.MediaID <= 0 {
		writeError(w, http.StatusBadRequest, "profile_id y media_id son obligatorios")
		return
	}
	if math.IsNaN(req.PositionSec) || math.IsInf(req.PositionSec, 0) || math.IsNaN(req.DurationSec) || math.IsInf(req.DurationSec, 0) {
		writeError(w, http.StatusBadRequest, "Posición o duración inválidas")
		return
	}
	if _, err := s.store.GetProfile(r.Context(), req.ProfileID); err != nil {
		s.handleStoreError(w, err, "Perfil no encontrado")
		return
	}
	media, err := s.store.GetMedia(r.Context(), req.MediaID, 0)
	if err != nil {
		s.handleStoreError(w, err, "Medio no encontrado")
		return
	}
	position := math.Max(0, req.PositionSec)
	duration := req.DurationSec
	if duration <= 0 {
		duration = media.DurationSec
	}
	if duration > 0 {
		if position > duration {
			position = duration
		}
	}
	played := req.Played || (duration > 0 && position >= duration*0.95)
	if err := s.store.UpsertProgress(r.Context(), req.ProfileID, req.MediaID, position, duration, played); err != nil {
		s.handleStoreError(w, err, "No se pudo guardar el progreso")
		return
	}
	progress, err := s.store.GetProgress(r.Context(), req.ProfileID, req.MediaID)
	if err != nil {
		s.handleStoreError(w, err, "No se pudo leer el progreso")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"progress": progress})
}

func (s *Server) handleDeleteProgress(w http.ResponseWriter, r *http.Request) {
	profileID, err := requiredQueryID(r, "profile_id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	mediaID, err := requiredQueryID(r, "media_id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.store.DeleteProgress(r.Context(), profileID, mediaID); err != nil {
		s.handleStoreError(w, err, "No se pudo eliminar el progreso")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

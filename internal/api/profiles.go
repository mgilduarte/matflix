package api

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/mgilduarte/matflix/internal/store"
)

var profileColors = []string{"#7c5cff", "#22d3ee", "#f472b6", "#f59e0b", "#34d399", "#fb7185", "#60a5fa", "#a78bfa"}

type profileCreateRequest struct {
	Name        string          `json:"name"`
	AvatarColor string          `json:"avatar_color"`
	Preferences json.RawMessage `json:"preferences"`
}

type profilePatchRequest struct {
	Name        *string         `json:"name"`
	AvatarColor *string         `json:"avatar_color"`
	Preferences json.RawMessage `json:"preferences"`
}

func (s *Server) handleListProfiles(w http.ResponseWriter, r *http.Request) {
	profiles, err := s.store.ListProfiles(r.Context())
	if err != nil {
		s.handleStoreError(w, err, "Perfiles no encontrados")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"profiles": profiles})
}

func (s *Server) handleCreateProfile(w http.ResponseWriter, r *http.Request) {
	var req profileCreateRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	name, err := cleanDisplayName(req.Name, 40)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	color := strings.TrimSpace(req.AvatarColor)
	if color == "" {
		existing, _ := s.store.ListProfiles(r.Context())
		color = profileColors[len(existing)%len(profileColors)]
	}
	if !isHexColor(color) {
		writeError(w, http.StatusBadRequest, "El color de avatar debe tener formato hexadecimal #RRGGBB")
		return
	}
	if err := validatePreferences(req.Preferences); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	var prefs store.RawJSON
	if len(req.Preferences) > 0 {
		prefs = store.RawJSON(req.Preferences)
	}
	profile, err := s.store.CreateProfile(r.Context(), name, color, prefs)
	if err != nil {
		s.handleStoreError(w, err, "Perfil no encontrado")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"profile": profile})
}

func (s *Server) handleUpdateProfile(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	var req profilePatchRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.Name != nil {
		name, err := cleanDisplayName(*req.Name, 40)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		req.Name = &name
	}
	if req.AvatarColor != nil {
		color := strings.TrimSpace(*req.AvatarColor)
		if !isHexColor(color) {
			writeError(w, http.StatusBadRequest, "El color de avatar debe tener formato hexadecimal #RRGGBB")
			return
		}
		req.AvatarColor = &color
	}
	if err := validatePreferences(req.Preferences); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	var prefs store.RawJSON
	if len(req.Preferences) > 0 {
		prefs = store.RawJSON(req.Preferences)
	}
	profile, err := s.store.UpdateProfile(r.Context(), id, req.Name, req.AvatarColor, prefs)
	if err != nil {
		s.handleStoreError(w, err, "Perfil no encontrado")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"profile": profile})
}

func (s *Server) handleDeleteProfile(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.store.DeleteProfile(r.Context(), id); err != nil {
		s.handleStoreError(w, err, "Perfil no encontrado")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

package api

import (
	"errors"
	"net/http"
	"strings"
	"unicode"
	"unicode/utf8"
)

type collectionCreateRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type collectionPatchRequest struct {
	Name        *string `json:"name"`
	Description *string `json:"description"`
}

type collectionItemRequest struct {
	MediaID int64 `json:"media_id"`
}

func cleanDescription(raw string, maxRunes int) (string, error) {
	v := strings.TrimSpace(raw)
	if utf8.RuneCountInString(v) > maxRunes {
		return "", errors.New("la descripción es demasiado larga")
	}
	for _, r := range v {
		if unicode.IsControl(r) && r != '\n' && r != '\t' {
			return "", errors.New("la descripción contiene caracteres no permitidos")
		}
	}
	return v, nil
}

func (s *Server) handleListCollections(w http.ResponseWriter, r *http.Request) {
	mediaID, _, err := optionalQueryID(r, "media_id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	cols, err := s.store.ListCollections(r.Context(), mediaID)
	if err != nil {
		s.handleStoreError(w, err, "Colecciones no encontradas")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"collections": cols})
}

func (s *Server) handleCreateCollection(w http.ResponseWriter, r *http.Request) {
	var req collectionCreateRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	name, err := cleanDisplayName(req.Name, 80)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	desc, err := cleanDescription(req.Description, 500)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	col, err := s.store.CreateCollection(r.Context(), name, desc)
	if err != nil {
		s.handleStoreError(w, err, "No se pudo crear la colección")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"collection": col})
}

func (s *Server) handleGetCollection(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	col, err := s.store.GetCollection(r.Context(), id)
	if err != nil {
		s.handleStoreError(w, err, "Colección no encontrada")
		return
	}
	items, err := s.store.ListCollectionItems(r.Context(), id)
	if err != nil {
		s.handleStoreError(w, err, "Colección no encontrada")
		return
	}
	col.Items = items
	writeJSON(w, http.StatusOK, map[string]any{"collection": col})
}

func (s *Server) handleUpdateCollection(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	var req collectionPatchRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	current, err := s.store.GetCollection(r.Context(), id)
	if err != nil {
		s.handleStoreError(w, err, "Colección no encontrada")
		return
	}
	name, desc := current.Name, current.Description
	if req.Name != nil {
		name, err = cleanDisplayName(*req.Name, 80)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
	}
	if req.Description != nil {
		desc, err = cleanDescription(*req.Description, 500)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
	}
	col, err := s.store.UpdateCollection(r.Context(), id, name, desc)
	if err != nil {
		s.handleStoreError(w, err, "Colección no encontrada")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"collection": col})
}

func (s *Server) handleDeleteCollection(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.store.DeleteCollection(r.Context(), id); err != nil {
		s.handleStoreError(w, err, "Colección no encontrada")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleAddCollectionItem(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	var req collectionItemRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.MediaID <= 0 {
		writeError(w, http.StatusBadRequest, "media_id inválido")
		return
	}
	if err := s.store.AddCollectionItem(r.Context(), id, req.MediaID); err != nil {
		s.handleStoreError(w, err, "Colección o medio no encontrado")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleRemoveCollectionItem(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	mediaID, err := pathID(r, "mediaId")
	if err != nil {
		writeError(w, http.StatusBadRequest, "media_id inválido")
		return
	}
	if _, err := s.store.GetCollection(r.Context(), id); err != nil {
		s.handleStoreError(w, err, "Colección no encontrada")
		return
	}
	if err := s.store.RemoveCollectionItem(r.Context(), id, mediaID); err != nil {
		s.handleStoreError(w, err, "No se pudo quitar el elemento")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

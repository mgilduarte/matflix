package api

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/mgilduarte/matflix/internal/fsguard"
	"github.com/mgilduarte/matflix/internal/store"
)

type libraryPayload struct {
	Name string `json:"name"`
	Type string `json:"type"`
	Path string `json:"path"`
}

type libraryPatchPayload struct {
	Name *string `json:"name"`
	Type *string `json:"type"`
	Path *string `json:"path"`
}

func validLibraryType(t string) bool {
	return t == "movies" || t == "series" || t == "other"
}

// resolveLibraryPath canonicalizes an untrusted path inside the mounted roots
// and rejects overlapping libraries (which would index the same file twice).
func (s *Server) resolveLibraryPath(ctx context.Context, raw string, excludeID int64) (string, int, string) {
	canonical, err := s.roots.ResolveDir(strings.TrimSpace(raw))
	if err != nil {
		switch {
		case errors.Is(err, fsguard.ErrNotFound):
			return "", http.StatusBadRequest, "La carpeta no existe dentro del contenedor"
		case errors.Is(err, fsguard.ErrNotDir):
			return "", http.StatusBadRequest, "La ruta seleccionada no es una carpeta"
		case errors.Is(err, fsguard.ErrOutsideRoots), errors.Is(err, fsguard.ErrNotAbs):
			return "", http.StatusForbidden, "La carpeta debe estar dentro de las rutas de medios montadas"
		default:
			slog.Error("resolviendo ruta de biblioteca", "path", raw, "error", err)
			return "", http.StatusInternalServerError, "No se pudo validar la carpeta"
		}
	}
	libs, err := s.store.ListLibraries(ctx)
	if err != nil {
		slog.Error("listando bibliotecas para validar solapamientos", "error", err)
		return "", http.StatusInternalServerError, "No se pudieron validar las bibliotecas"
	}
	for _, lib := range libs {
		if lib.ID == excludeID {
			continue
		}
		if pathsOverlap(canonical, lib.Path) {
			return "", http.StatusConflict, "La carpeta se solapa con la biblioteca «" + lib.Name + "»"
		}
	}
	return canonical, 0, ""
}

func (s *Server) handleListLibraries(w http.ResponseWriter, r *http.Request) {
	libs, err := s.store.ListLibraries(r.Context())
	if err != nil {
		s.handleStoreError(w, err, "Biblioteca no encontrada")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"libraries": libs})
}

func (s *Server) handleGetLibrary(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	lib, err := s.store.GetLibrary(r.Context(), id)
	if err != nil {
		s.handleStoreError(w, err, "Biblioteca no encontrada")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"library": lib})
}

func (s *Server) handleCreateLibrary(w http.ResponseWriter, r *http.Request) {
	var req libraryPayload
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	name, err := cleanDisplayName(req.Name, 80)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if !validLibraryType(req.Type) {
		writeError(w, http.StatusBadRequest, "Tipo de biblioteca inválido (usa movies, series u other)")
		return
	}
	canonical, status, msg := s.resolveLibraryPath(r.Context(), req.Path, 0)
	if status != 0 {
		writeError(w, status, msg)
		return
	}
	lib, err := s.store.CreateLibrary(r.Context(), name, req.Type, canonical)
	if err != nil {
		s.handleStoreError(w, err, "Biblioteca no encontrada")
		return
	}
	resp := map[string]any{"library": lib}
	if job, err := s.jobs.Start(lib.ID); err == nil {
		resp["job"] = job
	} else {
		slog.Warn("no se pudo iniciar el escaneo inicial", "library_id", lib.ID, "error", err)
	}
	writeJSON(w, http.StatusCreated, resp)
}

func (s *Server) handleUpdateLibrary(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	var req libraryPatchPayload
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	current, err := s.store.GetLibrary(r.Context(), id)
	if err != nil {
		s.handleStoreError(w, err, "Biblioteca no encontrada")
		return
	}

	name, typ, path := current.Name, current.Type, current.Path
	if req.Name != nil {
		name, err = cleanDisplayName(*req.Name, 80)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
	}
	if req.Type != nil {
		if !validLibraryType(*req.Type) {
			writeError(w, http.StatusBadRequest, "Tipo de biblioteca inválido (usa movies, series u other)")
			return
		}
		typ = *req.Type
	}
	if req.Path != nil {
		canonical, status, msg := s.resolveLibraryPath(r.Context(), *req.Path, id)
		if status != 0 {
			writeError(w, status, msg)
			return
		}
		path = canonical
	}

	needsRescan := path != current.Path || typ != current.Type
	if needsRescan {
		// Stop the old scanner before deleting its rows so stale results can
		// never be written into the new configuration.
		s.jobs.CancelAndWait(id)
	}

	updated, err := s.store.UpdateLibrary(r.Context(), id, name, typ, path)
	if err != nil {
		s.handleStoreError(w, err, "Biblioteca no encontrada")
		return
	}
	if !needsRescan {
		writeJSON(w, http.StatusOK, map[string]any{"library": updated})
		return
	}
	if err := s.store.ResetLibraryMedia(r.Context(), id); err != nil {
		slog.Error("no se pudo limpiar el índice al cambiar la biblioteca", "library_id", id, "error", err)
		writeError(w, http.StatusInternalServerError, "No se pudo reiniciar el índice de la biblioteca")
		return
	}
	updated, err = s.store.GetLibrary(r.Context(), id)
	if err != nil {
		s.handleStoreError(w, err, "Biblioteca no encontrada")
		return
	}
	resp := map[string]any{"library": updated}
	if job, err := s.jobs.Start(id); err == nil {
		resp["job"] = job
	} else {
		slog.Warn("no se pudo iniciar el escaneo tras editar", "library_id", id, "error", err)
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleDeleteLibrary(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	s.jobs.CancelAndWait(id)
	if err := s.store.DeleteLibrary(r.Context(), id); err != nil {
		s.handleStoreError(w, err, "Biblioteca no encontrada")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleScanLibrary(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	job, err := s.jobs.Start(id)
	if err != nil {
		s.handleStoreError(w, err, "Biblioteca no encontrada")
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]any{"job": job})
}

func (s *Server) handleScanAll(w http.ResponseWriter, r *http.Request) {
	libs, err := s.store.ListLibraries(r.Context())
	if err != nil {
		s.handleStoreError(w, err, "No se pudieron listar las bibliotecas")
		return
	}
	started := make([]*store.Job, 0, len(libs))
	for _, lib := range libs {
		job, err := s.jobs.Start(lib.ID)
		if err != nil {
			slog.Warn("no se pudo iniciar escaneo global", "library_id", lib.ID, "error", err)
			continue
		}
		started = append(started, job)
	}
	writeJSON(w, http.StatusAccepted, map[string]any{"jobs": started})
}

func (s *Server) handleListJobs(w http.ResponseWriter, r *http.Request) {
	limit := queryInt(r, "limit", 20, 1, 50)
	writeJSON(w, http.StatusOK, map[string]any{"jobs": s.jobs.List(limit)})
}

func (s *Server) handleGetJob(w http.ResponseWriter, r *http.Request) {
	job, ok := s.jobs.Get(r.PathValue("id"))
	if !ok {
		writeError(w, http.StatusNotFound, "Trabajo de escaneo no encontrado")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"job": job})
}

func (s *Server) handleLibraryItems(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	lib, err := s.store.GetLibrary(r.Context(), id)
	if err != nil {
		s.handleStoreError(w, err, "Biblioteca no encontrada")
		return
	}
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	sort := strings.TrimSpace(r.URL.Query().Get("sort"))
	if sort != "recent" && sort != "title" && sort != "year" {
		sort = "recent"
	}
	limit := queryInt(r, "limit", 60, 1, 200)
	offset := queryInt(r, "offset", 0, 0, 1_000_000)

	resp := map[string]any{"library": lib, "limit": limit, "offset": offset}
	if lib.Type == "series" {
		items, total, err := s.store.ListSeries(r.Context(), lib.ID, q, sort, limit, offset)
		if err != nil {
			s.handleStoreError(w, err, "Biblioteca no encontrada")
			return
		}
		resp["items"] = items
		resp["total"] = total
	} else {
		items, total, err := s.store.ListMediaByLibrary(r.Context(), lib.ID, q, sort, limit, offset)
		if err != nil {
			s.handleStoreError(w, err, "Biblioteca no encontrada")
			return
		}
		resp["items"] = items
		resp["total"] = total
	}
	writeJSON(w, http.StatusOK, resp)
}

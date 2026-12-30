package api

import (
	"errors"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/mgilduarte/matflix/internal/fsguard"
	"github.com/mgilduarte/matflix/internal/scanner"
)

type fsEntry struct {
	Name  string `json:"name"`
	Path  string `json:"path"`
	IsDir bool   `json:"is_dir"`
}

type fsBrowseResponse struct {
	Path       string             `json:"path"`
	Parent     *string            `json:"parent"`
	IsRoot     bool               `json:"is_root"`
	Root       fsguard.Root       `json:"root"`
	VideoFiles int                `json:"video_files"`
	Entries    []fsEntry          `json:"entries"`
	Roots      []fsguard.RootInfo `json:"roots"`
}

var browserIgnoredDirs = map[string]struct{}{
	"@eaDir": {}, "#recycle": {}, "$RECYCLE.BIN": {}, "System Volume Information": {},
	"lost+found": {}, "@Recycle": {}, "@Recently-Snapshot": {}, "#snapshot": {},
	".Trash": {}, ".Trashes": {}, "node_modules": {},
}

func (s *Server) handleFSRoots(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"roots": s.roots.RootInfos()})
}

func (s *Server) handleFSBrowse(w http.ResponseWriter, r *http.Request) {
	infos := s.roots.RootInfos()
	requested := strings.TrimSpace(r.URL.Query().Get("path"))
	if requested == "" {
		for _, info := range infos {
			if info.Exists {
				requested = info.Path
				break
			}
		}
		if requested == "" {
			writeError(w, http.StatusNotFound, "No hay carpetas de medios disponibles dentro del contenedor. Revisa el montaje /media:ro")
			return
		}
	}

	dir, err := s.roots.ResolveDir(requested)
	if err != nil {
		switch {
		case errors.Is(err, fsguard.ErrNotFound):
			writeError(w, http.StatusNotFound, "La carpeta ya no existe")
		case errors.Is(err, fsguard.ErrNotDir):
			writeError(w, http.StatusBadRequest, "La ruta seleccionada no es una carpeta")
		case errors.Is(err, fsguard.ErrOutsideRoots), errors.Is(err, fsguard.ErrNotAbs):
			writeError(w, http.StatusForbidden, "La carpeta está fuera de las rutas de medios permitidas")
		default:
			slog.Error("error resolviendo carpeta", "path", requested, "error", err)
			writeError(w, http.StatusInternalServerError, "No se pudo acceder a la carpeta")
		}
		return
	}

	dirEntries, err := os.ReadDir(dir)
	if err != nil {
		slog.Warn("no se pudo listar carpeta", "path", dir, "error", err)
		writeError(w, http.StatusForbidden, "El sistema no permite leer esta carpeta")
		return
	}

	entries := make([]fsEntry, 0, len(dirEntries))
	directVideos := 0
	for _, de := range dirEntries {
		name := de.Name()
		if strings.HasPrefix(name, ".") {
			continue
		}
		full := filepath.Join(dir, name)
		if de.IsDir() {
			if _, skip := browserIgnoredDirs[name]; skip {
				continue
			}
			entries = append(entries, fsEntry{Name: name, Path: full, IsDir: true})
			continue
		}
		if de.Type()&os.ModeSymlink != 0 {
			resolved, err := filepath.EvalSymlinks(full)
			if err != nil || !s.roots.Contains(resolved) {
				continue
			}
			st, err := os.Stat(resolved)
			if err != nil {
				continue
			}
			if st.IsDir() {
				if _, skip := browserIgnoredDirs[name]; !skip {
					entries = append(entries, fsEntry{Name: name, Path: full, IsDir: true})
				}
			} else if scanner.IsVideoFile(name) && !scanner.IsSampleFile(name) {
				directVideos++
			}
			continue
		}
		if de.Type().IsRegular() && scanner.IsVideoFile(name) && !scanner.IsSampleFile(name) {
			directVideos++
		}
	}
	sort.SliceStable(entries, func(i, j int) bool {
		return strings.ToLower(entries[i].Name) < strings.ToLower(entries[j].Name)
	})

	root, inside, isRoot := s.roots.RootFor(dir)
	if !inside {
		writeError(w, http.StatusForbidden, "La carpeta está fuera de las rutas de medios permitidas")
		return
	}
	var parent *string
	if !isRoot {
		p := filepath.Dir(dir)
		if s.roots.Contains(p) {
			parent = &p
		}
	}

	writeJSON(w, http.StatusOK, fsBrowseResponse{
		Path: dir, Parent: parent, IsRoot: isRoot, Root: root,
		VideoFiles: directVideos, Entries: entries, Roots: infos,
	})
}

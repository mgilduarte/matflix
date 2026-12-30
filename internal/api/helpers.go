package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/mgilduarte/matflix/internal/store"
)

var colorRe = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if v != nil {
		_ = json.NewEncoder(w).Encode(v)
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

// decodeJSON enforces a 1 MiB body limit, rejects unknown fields and requires
// exactly one JSON object. This keeps malformed admin requests predictable.
func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			return errors.New("el cuerpo de la petición es demasiado grande")
		}
		if errors.Is(err, io.EOF) {
			return errors.New("el cuerpo JSON está vacío")
		}
		return fmt.Errorf("JSON inválido: %v", err)
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return errors.New("el cuerpo debe contener un único objeto JSON")
	}
	return nil
}

func pathID(r *http.Request, name string) (int64, error) {
	raw := r.PathValue(name)
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		return 0, fmt.Errorf("identificador inválido")
	}
	return id, nil
}

// optionalQueryID parses a positive integer query parameter. Missing or empty
// returns (0, false, nil).
func optionalQueryID(r *http.Request, key string) (int64, bool, error) {
	raw := strings.TrimSpace(r.URL.Query().Get(key))
	if raw == "" {
		return 0, false, nil
	}
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		return 0, false, fmt.Errorf("parámetro %s inválido", key)
	}
	return id, true, nil
}

func queryInt(r *http.Request, key string, def, min, max int) int {
	raw := strings.TrimSpace(r.URL.Query().Get(key))
	if raw == "" {
		return def
	}
	n, err := strconv.Atoi(raw)
	if err != nil {
		return def
	}
	if n < min {
		n = min
	}
	if n > max {
		n = max
	}
	return n
}

func cleanDisplayName(raw string, maxRunes int) (string, error) {
	name := strings.TrimSpace(raw)
	if name == "" {
		return "", errors.New("el nombre es obligatorio")
	}
	if utf8.RuneCountInString(name) > maxRunes {
		return "", fmt.Errorf("el nombre no puede superar %d caracteres", maxRunes)
	}
	for _, r := range name {
		if unicode.IsControl(r) {
			return "", errors.New("el nombre contiene caracteres no permitidos")
		}
	}
	return name, nil
}

func validatePreferences(raw json.RawMessage) error {
	if len(raw) == 0 {
		return nil
	}
	if len(raw) > 256*1024 {
		return errors.New("las preferencias son demasiado grandes (máximo 256 KB)")
	}
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(raw, &obj); err != nil || obj == nil {
		return errors.New("preferences debe ser un objeto JSON")
	}
	return nil
}

func (s *Server) handleStoreError(w http.ResponseWriter, err error, notFoundMsg string) {
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, notFoundMsg)
		return
	}
	if errors.Is(err, store.ErrLastProfile) {
		writeError(w, http.StatusConflict, "Debe existir al menos un perfil")
		return
	}
	slog.Error("error interno de base de datos", "error", err)
	writeError(w, http.StatusInternalServerError, "Error interno del servidor")
}

func isPathWithin(root, p string) bool {
	rel, err := filepath.Rel(root, p)
	if err != nil || filepath.IsAbs(rel) {
		return false
	}
	return rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)))
}

func pathsOverlap(a, b string) bool {
	return isPathWithin(a, b) || isPathWithin(b, a)
}

func isHexColor(v string) bool { return colorRe.MatchString(v) }

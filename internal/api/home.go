package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"reflect"
	"strings"

	"github.com/mgilduarte/matflix/internal/store"
)

type homeSectionPref struct {
	ID      string `json:"id"`
	Enabled bool   `json:"enabled"`
	Layout  string `json:"layout"`
}

type homePrefsFile struct {
	Home struct {
		Sections []homeSectionPref `json:"sections"`
	} `json:"home"`
}

type homeSectionResponse struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Layout string `json:"layout"`
	Items  any    `json:"items"`
}

var defaultHomeSections = []homeSectionPref{
	{ID: "featured", Enabled: true, Layout: "hero"},
	{ID: "continue-watching", Enabled: true, Layout: "carousel"},
	{ID: "recently-added", Enabled: true, Layout: "carousel"},
	{ID: "libraries", Enabled: true, Layout: "grid"},
	{ID: "collections", Enabled: true, Layout: "carousel"},
	{ID: "movies", Enabled: true, Layout: "carousel"},
	{ID: "series", Enabled: true, Layout: "carousel"},
}

var sectionTitles = map[string]string{
	"featured":          "Destacado",
	"continue-watching": "Continuar viendo",
	"recently-added":    "Añadidos recientemente",
	"libraries":         "Bibliotecas",
	"collections":       "Colecciones",
	"movies":            "Películas",
	"series":            "Series",
}

// normalizeHomeSections keeps the user's order and flags, fixes invalid
// layouts and appends any new sections shipped in future versions.
func normalizeHomeSections(input []homeSectionPref) []homeSectionPref {
	known := make(map[string]homeSectionPref, len(defaultHomeSections))
	for _, d := range defaultHomeSections {
		known[d.ID] = d
	}
	seen := make(map[string]bool)
	out := make([]homeSectionPref, 0, len(defaultHomeSections))
	for _, pref := range input {
		def, ok := known[pref.ID]
		if !ok || seen[pref.ID] {
			continue
		}
		seen[pref.ID] = true
		layout := strings.ToLower(strings.TrimSpace(pref.Layout))
		switch {
		case pref.ID == "featured":
			layout = "hero"
		case pref.ID == "libraries":
			layout = "grid"
		case layout != "carousel" && layout != "grid":
			layout = def.Layout
		}
		out = append(out, homeSectionPref{ID: pref.ID, Enabled: pref.Enabled, Layout: layout})
	}
	for _, def := range defaultHomeSections {
		if !seen[def.ID] {
			out = append(out, def)
		}
	}
	return out
}

func sectionHasItems(items any) bool {
	if items == nil {
		return false
	}
	v := reflect.ValueOf(items)
	switch v.Kind() {
	case reflect.Slice, reflect.Array, reflect.Map:
		return v.Len() > 0
	default:
		return true
	}
}

func (s *Server) handleHome(w http.ResponseWriter, r *http.Request) {
	profileID, present, qerr := optionalQueryID(r, "profile_id")
	if qerr != nil {
		writeError(w, http.StatusBadRequest, qerr.Error())
		return
	}
	var profile *store.Profile
	var err error
	if present {
		profile, err = s.store.GetProfile(r.Context(), profileID)
	} else {
		var profiles []store.Profile
		profiles, err = s.store.ListProfiles(r.Context())
		if err == nil {
			if len(profiles) == 0 {
				err = store.ErrNotFound
			} else {
				profile = &profiles[0]
			}
		}
	}
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "Perfil no encontrado")
		return
	}
	if err != nil {
		s.handleStoreError(w, err, "Perfil no encontrado")
		return
	}

	prefs := homePrefsFile{}
	_ = json.Unmarshal(profile.Preferences, &prefs)
	sectionsPref := normalizeHomeSections(prefs.Home.Sections)

	sections := make([]homeSectionResponse, 0, len(sectionsPref))
	appendSection := func(pref homeSectionPref, items any) {
		if !sectionHasItems(items) {
			return
		}
		title := sectionTitles[pref.ID]
		sections = append(sections, homeSectionResponse{ID: pref.ID, Title: title, Layout: pref.Layout, Items: items})
	}

	for _, pref := range sectionsPref {
		if !pref.Enabled {
			continue
		}
		switch pref.ID {
		case "featured":
			items, err := s.store.ListRecent(r.Context(), 1)
			if err != nil {
				s.handleStoreError(w, err, "No se pudo cargar el inicio")
				return
			}
			appendSection(pref, items)
		case "continue-watching":
			items, err := s.store.ListContinueWatching(r.Context(), profile.ID, 20)
			if err != nil {
				s.handleStoreError(w, err, "No se pudo cargar el inicio")
				return
			}
			appendSection(pref, items)
		case "recently-added":
			items, err := s.store.ListRecent(r.Context(), 24)
			if err != nil {
				s.handleStoreError(w, err, "No se pudo cargar el inicio")
				return
			}
			appendSection(pref, items)
		case "libraries":
			items, err := s.store.ListLibraries(r.Context())
			if err != nil {
				s.handleStoreError(w, err, "No se pudo cargar el inicio")
				return
			}
			appendSection(pref, items)
		case "collections":
			items, err := s.store.ListCollections(r.Context(), 0)
			if err != nil {
				s.handleStoreError(w, err, "No se pudo cargar el inicio")
				return
			}
			appendSection(pref, items)
		case "movies":
			items, err := s.store.ListMovies(r.Context(), 20)
			if err != nil {
				s.handleStoreError(w, err, "No se pudo cargar el inicio")
				return
			}
			appendSection(pref, items)
		case "series":
			items, _, err := s.store.ListSeries(r.Context(), 0, "", "recent", 20, 0)
			if err != nil {
				s.handleStoreError(w, err, "No se pudo cargar el inicio")
				return
			}
			appendSection(pref, items)
		}
	}

	writeJSON(w, http.StatusOK, map[string]any{"profile_id": profile.ID, "sections": sections})
}

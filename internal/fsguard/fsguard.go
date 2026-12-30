// Package fsguard restricts all filesystem browsing and library registration to
// explicitly mounted media roots. It resolves symlinks before checking
// containment, preventing a symlink inside /media from escaping the mount.
package fsguard

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

var (
	// ErrOutsideRoots means the requested path is not inside a configured root.
	ErrOutsideRoots = errors.New("la ruta está fuera de las carpetas de medios permitidas")
	// ErrNotFound means the path does not exist.
	ErrNotFound = errors.New("la ruta no existe")
	// ErrNotDir means the path exists but is not a directory.
	ErrNotDir = errors.New("la ruta no es una carpeta")
	// ErrNotAbs means a relative path was supplied by a client.
	ErrNotAbs = errors.New("la ruta debe ser absoluta")
)

// Root is a canonical allowed root with a display label.
type Root struct {
	Path  string `json:"path"`
	Label string `json:"label"`
}

// RootInfo adds live existence information for the API.
type RootInfo struct {
	Path   string `json:"path"`
	Label  string `json:"label"`
	Exists bool   `json:"exists"`
}

// Guard is an immutable set of canonical roots.
type Guard struct {
	raw    []Root
	canon  []Root
	byPath map[string]Root
}

// New canonicalizes roots. Roots that do not exist yet are kept as cleaned
// absolute paths so the UI can report them, but they can never grant access
// until they exist and resolve inside themselves.
func New(roots []Root) (*Guard, error) {
	g := &Guard{byPath: make(map[string]Root)}
	seen := make(map[string]struct{})
	for _, r := range roots {
		if strings.TrimSpace(r.Path) == "" {
			continue
		}
		abs, err := filepath.Abs(r.Path)
		if err != nil {
			return nil, fmt.Errorf("resolver raíz %q: %w", r.Path, err)
		}
		abs = filepath.Clean(abs)
		raw := Root{Path: abs, Label: strings.TrimSpace(r.Label)}
		if raw.Label == "" {
			raw.Label = filepath.Base(abs)
		}
		canon := raw
		if resolved, err := filepath.EvalSymlinks(abs); err == nil {
			canon.Path = resolved
		}
		key := canon.Path
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		g.raw = append(g.raw, raw)
		g.canon = append(g.canon, canon)
		g.byPath[canon.Path] = canon
	}
	sort.SliceStable(g.canon, func(i, j int) bool { return g.canon[i].Label < g.canon[j].Label })
	return g, nil
}

// Roots returns canonical roots in their configured order.
func (g *Guard) Roots() []Root {
	out := make([]Root, len(g.canon))
	copy(out, g.canon)
	return out
}

// RootInfos returns canonical roots with existence flags.
func (g *Guard) RootInfos() []RootInfo {
	out := make([]RootInfo, 0, len(g.canon))
	for _, r := range g.canon {
		info := RootInfo{Path: r.Path, Label: r.Label}
		if st, err := os.Stat(r.Path); err == nil && st.IsDir() {
			info.Exists = true
		}
		out = append(out, info)
	}
	return out
}

// Contains reports whether the cleaned absolute path p is lexically inside a
// canonical root. It does not resolve symlinks; use ResolveDir for untrusted
// input.
func (g *Guard) Contains(p string) bool {
	return g.rootForPath(p) != nil
}

func (g *Guard) rootForPath(p string) *Root {
	var best *Root
	for i := range g.canon {
		r := &g.canon[i]
		if pathWithin(r.Path, p) && (best == nil || len(r.Path) > len(best.Path)) {
			best = r
		}
	}
	return best
}

// RootFor returns the most specific root containing p and whether p is a root.
func (g *Guard) RootFor(p string) (Root, bool, bool) {
	r := g.rootForPath(p)
	if r == nil {
		return Root{}, false, false
	}
	return *r, true, filepath.Clean(r.Path) == filepath.Clean(p)
}

// ResolveDir validates an untrusted absolute path, follows symlinks and checks
// that the final target is a directory contained in an allowed root.
func (g *Guard) ResolveDir(p string) (string, error) {
	if strings.TrimSpace(p) == "" || !filepath.IsAbs(p) {
		return "", ErrNotAbs
	}
	clean := filepath.Clean(p)
	// Lexical check first: never stat arbitrary host paths from a request.
	if !g.Contains(clean) {
		return "", ErrOutsideRoots
	}
	st, err := os.Stat(clean)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", ErrNotFound
		}
		return "", err
	}
	if !st.IsDir() {
		return "", ErrNotDir
	}
	resolved, err := filepath.EvalSymlinks(clean)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", ErrNotFound
		}
		return "", err
	}
	if !g.Contains(resolved) {
		return "", ErrOutsideRoots
	}
	return resolved, nil
}

func pathWithin(root, p string) bool {
	rel, err := filepath.Rel(root, p)
	if err != nil || filepath.IsAbs(rel) {
		return false
	}
	return rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)))
}

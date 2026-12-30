package fsguard

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestGuardResolveAndContain(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "media")
	sub := filepath.Join(root, "Peliculas")
	outside := filepath.Join(base, "secreto")
	for _, d := range []string{sub, outside} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	file := filepath.Join(sub, "movie.mp4")
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	g, err := New([]Root{{Path: root, Label: "Medios"}})
	if err != nil {
		t.Fatal(err)
	}
	canonicalRoot, _ := filepath.EvalSymlinks(root)

	got, err := g.ResolveDir(root)
	if err != nil || got != canonicalRoot {
		t.Fatalf("ResolveDir(root) = %q, %v; want %q", got, err, canonicalRoot)
	}
	if got, err := g.ResolveDir(sub); err != nil || got != filepath.Join(canonicalRoot, "Peliculas") {
		t.Fatalf("ResolveDir(sub) = %q, %v", got, err)
	}
	if _, err := g.ResolveDir(outside); !errors.Is(err, ErrOutsideRoots) {
		t.Fatalf("outside: got %v, want ErrOutsideRoots", err)
	}
	if _, err := g.ResolveDir(filepath.Join(sub, "..", "..", "secreto")); !errors.Is(err, ErrOutsideRoots) {
		t.Fatalf("traversal: got %v, want ErrOutsideRoots", err)
	}
	if _, err := g.ResolveDir("media/Peliculas"); !errors.Is(err, ErrNotAbs) {
		t.Fatalf("relative: got %v, want ErrNotAbs", err)
	}
	if _, err := g.ResolveDir(file); !errors.Is(err, ErrNotDir) {
		t.Fatalf("file: got %v, want ErrNotDir", err)
	}
	if _, err := g.ResolveDir(filepath.Join(sub, "no-existe")); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing: got %v, want ErrNotFound", err)
	}

	infos := g.RootInfos()
	if len(infos) != 1 || !infos[0].Exists || infos[0].Label != "Medios" {
		t.Fatalf("unexpected root infos: %+v", infos)
	}
}

func TestGuardRejectsSymlinkEscape(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "media")
	outside := filepath.Join(base, "secreto")
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(outside, 0o755); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(root, "escape")
	if err := os.Symlink(outside, link); err != nil {
		t.Skipf("no se pueden crear symlinks en este entorno: %v", err)
	}
	g, err := New([]Root{{Path: root}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := g.ResolveDir(link); !errors.Is(err, ErrOutsideRoots) {
		t.Fatalf("symlink escape: got %v, want ErrOutsideRoots", err)
	}
}

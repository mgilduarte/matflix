// Package web embeds the compiled React frontend into the Matflix binary.
package web

import (
	"embed"
	"io/fs"
)

// The all: prefix includes dotfiles so a fresh checkout with only .gitkeep
// still compiles; Docker and local production builds replace dist/ with the
// Vite output before running go build.
//
//go:embed all:dist
var dist embed.FS

// Dist returns the embedded filesystem rooted at the frontend build output.
func Dist() fs.FS {
	sub, err := fs.Sub(dist, "dist")
	if err != nil {
		return nil
	}
	return sub
}

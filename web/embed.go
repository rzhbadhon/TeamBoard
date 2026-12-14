// Package web embeds the built React frontend into the Go binary.
package web

import (
	"embed"
	"io/fs"
)

// distFS holds the Vite build output. "all:" includes dotfiles, which keeps
// the embed valid on a fresh clone where dist only contains .gitkeep.
//
//go:embed all:dist
var distFS embed.FS

// Dist returns the frontend rooted at dist/.
func Dist() (fs.FS, error) {
	return fs.Sub(distFS, "dist")
}

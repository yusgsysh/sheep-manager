// Package webui embeds the built frontend copied into dist at build time.
//
// The repository only tracks a placeholder so a clean checkout still compiles.
// Builds copy frontend/dist into dist/ before compiling the Go binary or AAR;
// FRONTEND_DIR still overrides the embedded copy at runtime.
package webui

import (
	"embed"
	"io/fs"
)

//go:embed all:dist
var embedded embed.FS

// FS returns the embedded frontend rooted at the dist directory.
func FS() (fs.FS, error) {
	return fs.Sub(embedded, "dist")
}

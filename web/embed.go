// Package web embeds the built frontend (web/dist). A build without
// `pnpm build` (for example go install) carries only a placeholder, and
// fury browser says so.
package web

import (
	"embed"
	"io/fs"
)

//go:embed all:dist
var dist embed.FS

// Dist returns the built SPA rooted at dist/.
func Dist() fs.FS {
	sub, _ := fs.Sub(dist, "dist") // fails only for an invalid path
	return sub
}

// Built reports whether the frontend was built into this binary.
func Built() bool {
	_, err := fs.Stat(Dist(), "index.html")
	return err == nil
}

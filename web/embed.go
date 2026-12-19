package web

import (
	"embed"
	"io/fs"
)

//go:embed all:dist
var dist embed.FS

func Dist() fs.FS {
	sub, _ := fs.Sub(dist, "dist") // fails only for an invalid path
	return sub
}

func Built() bool {
	_, err := fs.Stat(Dist(), "index.html")
	return err == nil
}

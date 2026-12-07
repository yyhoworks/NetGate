package webui

import (
	"embed"
	"io/fs"
)

//go:embed dist
var embeddedFiles embed.FS

func DistFS() (fs.FS, error) {
	return fs.Sub(embeddedFiles, "dist")
}

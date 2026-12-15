// Package web embeds the compiled Vue client shipped with KVR.
package web

import (
	"embed"
	"io/fs"
)

//go:embed dist
var built embed.FS

// Assets exposes only Vite's output at the document root.
func Assets() fs.FS {
	assets, err := fs.Sub(built, "dist")
	if err != nil {
		panic(err)
	}
	return assets
}

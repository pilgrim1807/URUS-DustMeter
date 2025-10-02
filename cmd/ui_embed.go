//go:build !dev
// +build !dev

package main

import (
	"embed"
	"io/fs"
)

//go:embed assets/**
var uiEmbed embed.FS

// uiFS возвращает под-FS, где корнем является каталог assets
func uiFS() fs.FS {
	sub, err := fs.Sub(uiEmbed, "assets")
	if err != nil {
		// fallback — вернём полный FS
		return uiEmbed
	}
	return sub
}

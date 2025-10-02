//go:build dev
// +build dev,

package main
import (
	"io/fs"
)
// В dev-режиме читаем напрямую из каталога assets.func uiFS() fs.FS { return os.DirFS("assets") }

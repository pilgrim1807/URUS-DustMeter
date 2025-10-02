//go:build darwin && !cgo

package main

import (
	"path/filepath"
)

// detectDefaultPort (macOS, cgo=off) — fallback через glob
func detectDefaultPort() string {
	globs := []string{
		"/dev/tty.usbserial*",
		"/dev/tty.usbmodem*",
		"/dev/cu.usbserial*",
		"/dev/cu.usbmodem*",
	}

	for _, g := range globs {
		if matches, _ := filepath.Glob(g); len(matches) > 0 {
			return matches[0]
		}
	}
	return ""
}
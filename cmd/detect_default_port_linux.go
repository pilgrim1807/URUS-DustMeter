//go:build linux
// +build linux

package main

import (
	"path/filepath"
)

// На Linux обычно устройства называются /dev/ttyUSB* или /dev/ttyACM*
func detectDefaultPort() string {
	matches, _ := filepath.Glob("/dev/ttyUSB*")
	if len(matches) > 0 {
		return matches[0]
	}
	matches, _ = filepath.Glob("/dev/ttyACM*")
	if len(matches) > 0 {
		return matches[0]
	}
	return ""
}

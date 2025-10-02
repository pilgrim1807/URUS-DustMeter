//go:build !linux && !darwin && !windows
// +build !linux,!darwin,!windows

package main

// Для остальных ОС
func detectDefaultPort() string {
	return ""
}

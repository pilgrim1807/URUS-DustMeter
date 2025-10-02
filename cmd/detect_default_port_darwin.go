//go:build darwin && cgo
// +build darwin,cgo

package main

import (
	"fmt"
	"os"
)

// detectDefaultPort ищет стандартный порт на macOS при наличии CGO
func detectDefaultPort() string {
	// Обычно на macOS устройства типа USB-UART отображаются как:
	// /dev/tty.usbserial-* или /dev/cu.usbserial-*
	// Можно добавить логику автопоиска

	possible := []string{
		"/dev/tty.usbserial",
		"/dev/cu.usbserial",
		"/dev/tty.usbmodem",
		"/dev/cu.usbmodem",
	}

	for _, path := range possible {
		if _, err := os.Stat(path); err == nil {
			return path
		}
	}

	fmt.Println("⚠️ macOS: не найдено подходящих ttyUSB портов")
	return ""
}

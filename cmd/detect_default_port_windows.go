//go:build windows
// +build windows

package main

// На Windows устройство выбирается вручную.
// Можно доработать с использованием registry, но пока заглушка.

func detectDefaultPort() string {
	return "COM3"
}

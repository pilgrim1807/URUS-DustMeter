//go:build windows
// +build windows

package main

import (
	"os"
	"testing"
)

func TestKillWindows(t *testing.T) {
	// На Windows syscall.Kill нет, используем os.Process.Kill
	proc := os.Process{}
	err := proc.Kill()
	if err != nil {
		t.Log("Kill failed as expected:", err)
	}
}

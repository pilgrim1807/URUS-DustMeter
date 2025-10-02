//go:build darwin && cgo

package main

import (
	"fmt"
	"go.bug.st/serial/enumerator"
)

// detectDefaultPort (macOS, cgo=on) — используем enumerator
func detectDefaultPort() string {
	ports, err := enumerator.GetDetailedPortsList()
	if err != nil {
		fmt.Println("Error listing ports:", err)
		return ""
	}
	if len(ports) == 0 {
		fmt.Println("No serial ports found")
		return ""
	}

	for _, p := range ports {
		if p.IsUSB {
			fmt.Printf("Auto-selected USB port: %s\n", p.Name)
			return p.Name
		}
	}
	return ports[0].Name
}

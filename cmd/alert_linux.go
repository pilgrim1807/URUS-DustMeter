//go:build linux

package main

import (
	"fmt"
	"os/exec"
)

/* -------------------- Alerts (Linux) -------------------- */

// showAlertModal — системное модальное окно (zenity / notify-send)
func showAlertModal(msg string) {
	// zenity (GTK) → модальное окно
	if _, err := exec.LookPath("zenity"); err == nil {
		_ = exec.Command("zenity", "--error", "--text", msg).Start()
		return
	}
	// notify-send (libnotify) → системное уведомление
	if _, err := exec.LookPath("notify-send"); err == nil {
		_ = exec.Command("notify-send", "URUS DustMeter", msg).Start()
		return
	}
	// fallback → консоль
	fmt.Println("⚠️ ALERT:", msg)
}

// showAlert — «кастомный» алерт (лог/консоль)
func showAlert(msg string) {
	fmt.Println("🚨 CUSTOM ALERT:", msg)
}

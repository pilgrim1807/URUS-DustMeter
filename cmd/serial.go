
package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"go.bug.st/serial"
)

/* -------------------- Serial Connection -------------------- */

func startSerial() {
	// открываем лог-файл
	logFile, err := os.OpenFile("serial.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		fmt.Println("❌ Cannot open serial.log:", err)
		return
	}
	defer logFile.Close()

	// отдельный терминал с live-логом
	go func() {
		_ = exec.Command("gnome-terminal", "--", "tail", "-f", "serial.log").Start()
	}()

	go func() {
		for {
			portPath := *deviceFlag
			baud := *baudFlag

			// если порт не указан явно → пробуем autodetect
			if portPath == "" {
				portPath = detectDefaultPort()
				if portPath == "" {
					showAlertModal("Пожалуйста, подключите устройство URUS DustMeter к USB")
					time.Sleep(5 * time.Second)
					continue
				}
			}

			mode := &serial.Mode{
				BaudRate: baud,
				DataBits: 8,
				Parity:   serial.NoParity,
				StopBits: serial.OneStopBit,
			}

			sp, err := serial.Open(portPath, mode)
			if err != nil {
				showAlert(fmt.Sprintf("⚠️ Не удалось открыть %s: %v. Повтор через 5с...", portPath, err))
				time.Sleep(5 * time.Second)
				continue
			}

			fmt.Printf("✅ Connected to %s @ %d baud\n", portPath, baud)
			r := bufio.NewReader(sp)

			for {
				line, err := r.ReadBytes('\n')
				if err != nil {
					showAlert(fmt.Sprintf("⚠️ Ошибка чтения на %s: %v. Переподключение...", portPath, err))
					sp.Close()
					time.Sleep(2 * time.Second)
					break
				}

				raw := strings.TrimSpace(string(line))
				if raw == "" {
					continue
				}

				// пишем в serial.log
				fmt.Fprintln(logFile, raw)

				// если JSON → парсим и отдаём в UI
				if strings.HasPrefix(raw, "{") && strings.HasSuffix(raw, "}") {
					fmt.Printf("RAW DATA: %s\n", raw)
					if v := parseLine(line); v != nil {
						updateData(packForUI(v))
					}
				} else {
					fmt.Printf("⚠️ Ignored non-JSON line: %s\n", raw)
				}
			}
		}
	}()
}
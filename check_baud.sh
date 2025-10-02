#!/bin/bash
DEVICE="/dev/ttyUSB0"
BAUDRATES=(4800 9600 19200 38400 57600 115200)

echo "=== Запуск сканирования порта $DEVICE ==="
LOG="serial_scan.log"
rm -f "$LOG"

for BAUD in "${BAUDRATES[@]}"; do
  echo "=== Проверяю $DEVICE @ $BAUD baud ===" | tee -a "$LOG"
  stty -F "$DEVICE" $BAUD -echo -ixon -ixoff -crtscts
  timeout 3 dd if="$DEVICE" bs=1 count=100 status=none | hexdump -C | tee -a "$LOG"
  echo | tee -a "$LOG"
done

echo "=== Сканирование завершено, смотри $LOG ==="

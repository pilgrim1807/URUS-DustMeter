#!/bin/bash
DEVICE="/dev/ttyUSB0"
BAUDS=(9600 19200 38400 57600 115200)

for BAUD in "${BAUDS[@]}"; do
  echo "=== Пробую $DEVICE @ $BAUD ==="

  # Настроить порт
  stty -F "$DEVICE" $BAUD cs8 -cstopb -parenb -ixon -ixoff -crtscts

  # Сброс DTR/RTS как делает Windows
  stty -F "$DEVICE" -crtscts
  sleep 1
  stty -F "$DEVICE" crtscts
  sleep 1

  # Отправляем '1' + CRLF (0x31 0x0D 0x0A)
  echo -ne "1\r\n" > "$DEVICE"

  # Читаем ответ 3 секунды
  timeout 3 cat "$DEVICE" | hexdump -C

  echo
done

echo "=== Тестирование завершено ==="

#!/bin/bash
DEVICE="/dev/ttyUSB0"
BAUD=115200

# Настроить порт
stty -F "$DEVICE" $BAUD -echo -ixon -ixoff -crtscts

# Modbus RTU-запрос:
# 01 03 00 00 00 02 C4 0B
# (Устройство #1, команда 0x03 = Read Holding Registers,
# начиная с адреса 0x0000, прочитать 2 регистра, CRC = 0x0BC4 little-endian)
REQ="010300000002c40b"

echo "Отправляю Modbus-запрос: $REQ"

# Отправляем бинарный пакет в устройство
echo "$REQ" | xxd -r -p > "$DEVICE"

# Читаем ответ (100 байт макс) и показываем в hex
timeout 2 cat "$DEVICE" | hexdump -C
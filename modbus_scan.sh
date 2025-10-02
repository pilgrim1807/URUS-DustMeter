#!/bin/bash
DEVICE="/dev/ttyUSB0"
BAUD=115200
ID=1

# Настраиваем порт
stty -F "$DEVICE" $BAUD -echo -ixon -ixoff -crtscts

# Функция для подсчёта CRC16 Modbus через python
calc_crc() {
  python3 - <<'EOF' "$1"
import sys

def crc16_modbus(data: bytes) -> int:
    crc = 0xFFFF
    for b in data:
        crc ^= b
        for _ in range(8):
            if crc & 1:
                crc = (crc >> 1) ^ 0xA001
            else:
                crc >>= 1
    return crc

hexstr = sys.argv[1]
raw = bytes.fromhex(hexstr)
crc = crc16_modbus(raw)
# Выводим как little-endian (младший байт первым)
print(f"{crc & 0xFF:02x}{crc >> 8:02x}")
EOF
}

echo "=== Сканирую регистры Modbus ID=$ID на $DEVICE @ $BAUD ==="

for REG in $(seq 0 20); do
    # Формируем запрос: [ID][Function=03][Addr Hi][Addr Lo][Count Hi][Count Lo]
    ADDR=$(printf "%04x" $REG)
    REQ=$(printf "%02x03%s0001" $ID $ADDR)
    
    # Считаем CRC
    CRC=$(calc_crc $REQ)
    FULL="$REQ$CRC"
    
    echo "→ Читаю регистр $REG (hex=$ADDR) | Запрос: $FULL"
    
    # Отправляем в устройство
    echo "$FULL" | xxd -r -p > "$DEVICE"
    
    # Читаем ответ (100 байт максимум, 1 сек таймаут)
    timeout 1 cat "$DEVICE" | hexdump -C
    echo
done

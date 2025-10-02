#!/bin/bash
set -u

DEVICE="/dev/ttyUSB0"
START=0
END=50         # сократил для первых тестов, потом можно вернуть 400
COUNT=1
TIMEOUT=0.2    # короче ожидание
SLEEP=0.05     # пауза между запросами
LOG="autoscan_results.log"

BAUDS=(9600 19200 38400 57600 115200)
PARITIES=(N E O)
SLAVE_IDS=(1 2 3 10 247)
FUNCS=(03 04)

# CRC16 Modbus (little-endian)
crc16() {
  python3 - "$@" <<'PY'
import sys
def crc16(data: bytes):
    crc = 0xFFFF
    for b in data:
        crc ^= b
        for _ in range(8):
            if crc & 1:
                crc = (crc >> 1) ^ 0xA001
            else:
                crc >>= 1
    return crc
payload = bytes.fromhex(sys.argv[1])
crc = crc16(payload)
print(f"{crc&0xFF:02x}{(crc>>8)&0xFF:02x}")
PY
}

set_line() {
  local dev="$1" baud="$2" par="$3"
  case "$par" in
    N) stty -F "$dev" $baud cs8 -cstopb -parenb -ixon -ixoff -crtscts ;;
    E) stty -F "$dev" $baud cs8 -cstopb  parenb -parodd -ixon -ixoff -crtscts ;;
    O) stty -F "$dev" $baud cs8 -cstopb  parenb  parodd -ixon -ixoff -crtscts ;;
  esac
}

send_req() {
  local hex="$1"
  local crc; crc=$(crc16 "$hex")
  printf "%s%s" "$hex" "$crc" | xxd -r -p > "$DEVICE"
}

read_hex() {
  timeout "$TIMEOUT" dd if="$DEVICE" bs=1 count=16 status=none | hexdump -v -e '1/1 "%02x"'
}

echo "=== Автоскан Modbus RTU на $DEVICE (адреса $START..$END) ===" | tee "$LOG"

for baud in "${BAUDS[@]}"; do
  for par in "${PARITIES[@]}"; do
    set_line "$DEVICE" "$baud" "$par" || continue
    for sid in "${SLAVE_IDS[@]}"; do
      for func in "${FUNCS[@]}"; do
        echo "--- Пробую ${baud} ${par}1, SID=$sid, FUNC=0x$func ---" | tee -a "$LOG"
        for ((reg=$START; reg<=$END; reg++)); do
          addr=$(printf "%04x" "$reg")
          cnt=$(printf "%04x" "$COUNT")
          req=$(printf "%02x%s%s%s" "$sid" "$func" "$addr" "$cnt")
          send_req "$req"
          resp=$(read_hex)

          if [ -n "$resp" ]; then
            fun_r=${resp:2:2}
            if [[ "$fun_r" =~ ^(83|84|86)$ ]]; then
              continue
            fi
            echo "✅ OK ${baud} ${par}1 | SID=$sid FUNC=0x$func REG=$reg | RESP=$resp" | tee -a "$LOG"
          fi

          sleep "$SLEEP"
        done
      done
    done
  done
done

echo "=== Сканирование завершено. См. $LOG ==="

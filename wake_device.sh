#!/bin/bash
DEVICE="/dev/ttyUSB0"
BAUD=115200

set_line() {
    stty -F "$DEVICE" $BAUD cs8 -cstopb -parenb -ixon -ixoff -crtscts
}

reset_lines() {
    # опустить DTR/RTS
    stty -F "$DEVICE" -crtscts
    sleep 1
    # поднять обратно
    stty -F "$DEVICE" crtscts
    sleep 1
}

send_and_listen() {
    local label="$1"
    shift
    local data=("$@")
    
    echo "=== Тест: $label ==="
    printf "%s" "${data[@]}" > "$DEVICE"
    timeout 2 cat "$DEVICE" | hexdump -C
    echo
}

echo "Настраиваю порт $DEVICE @ $BAUD..."
set_line
reset_lines

# варианты команд
send_and_listen '"1"'         "1"
send_and_listen '"1\r"'       $'\x31\x0D'
send_and_listen '"1\n"'       $'\x31\x0A'
send_and_listen '"1\r\n"'     $'\x31\x0D\x0A'
send_and_listen '0x01 (raw)'  $'\x01'

echo "=== Тестирование завершено ==="

#!/bin/bash
DEVICE="/dev/ttyUSB0"
BAUDS=(9600 19200 38400 57600 115200)
PARITIES=(N E O)

for baud in "${BAUDS[@]}"; do
    for par in "${PARITIES[@]}"; do
        echo "=== Тест $baud ${par}1 ==="
        case "$par" in
            N) stty -F "$DEVICE" $baud cs8 -cstopb -parenb -ixon -ixoff ;;
            E) stty -F "$DEVICE" $baud cs8 -cstopb  parenb -parodd -ixon -ixoff ;;
            O) stty -F "$DEVICE" $baud cs8 -cstopb  parenb  parodd -ixon -ixoff ;;
        esac
        
        # Отправляем просто "1"
        echo -ne "1" > "$DEVICE"
        
        # Читаем 1 секунду
        timeout 1 cat "$DEVICE" | hexdump -C
        echo
    done
done

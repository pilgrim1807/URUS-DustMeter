#!/bin/bash
DEVICE="/dev/ttyUSB0"
BAUD=115200
PORT=62901

# Настроить порт
stty -F "$DEVICE" $BAUD -echo -ixon -ixoff -crtscts

# Отправить "1" чтобы разбудить устройство
echo -n "1" > "$DEVICE"
sleep 1

# Запустить uruspmui
./uruspmui -device "$DEVICE" -baud $BAUD -port $PORT

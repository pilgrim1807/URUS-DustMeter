#!/bin/bash
DEVICE="/dev/ttyUSB0"
BAUD=115200
ADDR=1
START=1
COUNT=51
PERIOD=1

while true; do
    # Читаем регистры через mbpoll, убираем служебные слова
    RAW=$(mbpoll -1 -q -b $BAUD -P none -m rtu -a $ADDR -r $START -c $COUNT -t 3 "$DEVICE" \
    | grep '^\[' | awk '{print $2}')
    
    # Склеиваем в массив
    VALUES=$(echo "$RAW" | tr '\n' ',' | sed 's/,$//')
    
    # Время (unix timestamp)
    TS=$(date +%s)
    
    # Печатаем JSON
    echo "{ \"timestamp\": $TS, \"registers\": [$VALUES] }"
    
    sleep $PERIOD
done

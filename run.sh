#!/bin/bash
set -euo pipefail
cd /home/anastasiya_9224/My_projects/urus.city/projects/hardware/cmd/tools/uruspmui

# стартуем пайплайн в фоне: poller -> parser -> файл
./poller.sh | ./parser.py | tee -a parsed.jsonl &
PIPE_PID=$!

# стартуем Flask на фиксированном порту
exec python3 server.py

# если сервер упал, закрываем пайплайн (до exec этот код не дойдет под systemd)
kill "$PIPE_PID" 2>/dev/null || true

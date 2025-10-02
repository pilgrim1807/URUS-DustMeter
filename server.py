#!/usr/bin/env python3
from flask import Flask, send_from_directory, jsonify
import json, os

BASE_DIR   = os.path.dirname(os.path.abspath(__file__))
ASSETS_DIR = os.path.join(BASE_DIR, "assets")
DATA_FILE  = os.path.join(BASE_DIR, "parsed.jsonl")

app = Flask(__name__, static_folder=ASSETS_DIR)

@app.route("/")
def index():
    # отдаем твой assets/index.html
    return send_from_directory(ASSETS_DIR, "index.html")

# отдаем любые статики из assets (app.css, app.js, svg и т.д.)
@app.route("/<path:path>")
def static_files(path):
    return send_from_directory(ASSETS_DIR, path)

# API, которое читает последнюю строку parsed.jsonl
@app.route("/api/poll")
def api_poll():
    try:
        with open(DATA_FILE, "r") as f:
            last_line = f.readlines()[-1]
            payload = json.loads(last_line)
            # поддерживаем оба формата: плоский и {data:{...}}
            return jsonify(payload)
    except Exception as e:
        return jsonify({"error": str(e), "data": {}})

if __name__ == "__main__":
    app.run(host="0.0.0.0", port=64623)

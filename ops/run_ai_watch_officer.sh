#!/usr/bin/env bash
set -euo pipefail
cd /home/ubuntu/iron-horizon
export PYTHONPATH=backend
export IRON_HORIZON_PROXY=http://127.0.0.1:7890
export EMERGENZIX_BINANCE_API_KEY_FILE=/home/ubuntu/iron-horizon/secrets/api_key
export EMERGENZIX_BINANCE_API_SECRET_FILE=/home/ubuntu/iron-horizon/secrets/api_secret
.venv/bin/python -m emergenzix_api.ai_watch_officer \
  --report data/ai-monitor/latest/ai-monitor-report.json \
  --notes-dir data/user-notes \
  --output-dir data/ai-monitor/brain \
  --brain-url http://127.0.0.1:18100 --model qwen2.5-7b-instruct \
  --timeout 120 --max-tokens 900 || true
.venv/bin/python -m emergenzix_api.ai_action_bridge --root /home/ubuntu/iron-horizon --notify || true
.venv/bin/python -m emergenzix_api.ai_entry --root /home/ubuntu/iron-horizon || true
.venv/bin/python -m emergenzix_api.telegram_notify --mode brain --root /home/ubuntu/iron-horizon || true

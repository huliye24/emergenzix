#!/usr/bin/env bash
set -euo pipefail
cd /home/ubuntu/iron-horizon
export PYTHONPATH=backend
export IRON_HORIZON_PROXY=http://127.0.0.1:7890
.venv/bin/python -m emergenzix_api.ai_watch_officer \
  --report data/ai-monitor/latest/ai-monitor-report.json \
  --notes-dir data/user-notes \
  --output-dir data/ai-monitor/brain \
  --brain-url http://127.0.0.1:18100 --model qwen2.5-7b-instruct \
  --timeout 120 --max-tokens 900 || true
.venv/bin/python -m emergenzix_api.telegram_notify --mode brain --root /home/ubuntu/iron-horizon || true

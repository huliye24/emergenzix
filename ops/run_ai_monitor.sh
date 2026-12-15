#!/usr/bin/env bash
set -euo pipefail
cd /home/ubuntu/iron-horizon
PYTHONPATH=backend .venv/bin/python scripts/ai_monitor_refresh.py
PYTHONPATH=backend .venv/bin/python -m emergenzix_api.ai_position_monitor \
  --trace-dir data/trace-15m \
  --kline-dir data/klines-live \
  --events-dir data/events \
  --account-json data/ai-monitor/account.json \
  --calendar config/iron_horizon_calendar.json \
  --output-dir data/ai-monitor/latest

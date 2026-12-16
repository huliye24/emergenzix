#!/usr/bin/env bash
set -euo pipefail
cd /home/ubuntu/iron-horizon
export PYTHONPATH=backend
export IRON_HORIZON_PROXY=http://127.0.0.1:7890
export EMERGENZIX_BINANCE_API_KEY_FILE=/home/ubuntu/iron-horizon/secrets/api_key
export EMERGENZIX_BINANCE_API_SECRET_FILE=/home/ubuntu/iron-horizon/secrets/api_secret
MONTH=$(date -u +%Y-%m)

.venv/bin/python scripts/ai_monitor_refresh.py

.venv/bin/python -m emergenzix_api.ai_position_monitor \
  --trace-dir data/trace-15m \
  --kline-dir data/klines-live \
  --events-dir data/events \
  --account-json data/ai-monitor/account.json \
  --calendar config/iron_horizon_calendar.json \
  --symbols BTCUSDT,ETHUSDT,AMDUSDT \
  --output-dir data/ai-monitor/latest

.venv/bin/python -m emergenzix_api.ai_monitor_executor \
  --report data/ai-monitor/latest/ai-monitor-report.json \
  --account-json data/ai-monitor/account.json \
  --state-file data/ai-monitor/latest/trailing-state.json \
  --audit-file "data/ai-monitor/latest/trailing-audit-${MONTH}.jsonl" \
  --execute --min-move-pct 0.25 --cooldown-minutes 20 --min-gap-pct 0.5 --max-moves-per-day 8

.venv/bin/python -m emergenzix_api.ai_profit_take --root /home/ubuntu/iron-horizon || true
.venv/bin/python -m emergenzix_api.manager_levels --root /home/ubuntu/iron-horizon || true
.venv/bin/python -m emergenzix_api.telegram_notify --mode executor --root /home/ubuntu/iron-horizon || true

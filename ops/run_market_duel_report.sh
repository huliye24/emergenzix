#!/usr/bin/env bash
set -euo pipefail

release_root="${EMERGENZIX_MARKET_DUEL_RELEASE_ROOT:-/home/ubuntu/emergenzix-market-duel/current}"
report_dir="${EMERGENZIX_MARKET_DUEL_REPORT_DIR:-/home/ubuntu/emergenzix-market-duel/reports}"
python_bin="${EMERGENZIX_MARKET_DUEL_PYTHON:-/home/ubuntu/emergenzix-compute/.venv/bin/python}"
symbol="${EMERGENZIX_MARKET_DUEL_SYMBOL:-BTCUSDT}"

mkdir -p "${report_dir}"

PYTHONPATH="${release_root}/site" "${python_bin}" \
  -m emergenzix_api.market_duel_report \
  --symbol "${symbol}" \
  --output-dir "${report_dir}"

latest_json="$(find "${report_dir}" -maxdepth 1 -type f -name 'btcusdt-4h-*.json' -printf '%T@ %f\n' | sort -nr | head -n 1 | cut -d' ' -f2-)"
latest_markdown="$(find "${report_dir}" -maxdepth 1 -type f -name 'btcusdt-4h-*.md' -printf '%T@ %f\n' | sort -nr | head -n 1 | cut -d' ' -f2-)"

test -n "${latest_json}"
test -n "${latest_markdown}"

ln -sfn "${latest_json}" "${report_dir}/latest.json"
ln -sfn "${latest_markdown}" "${report_dir}/latest.md"

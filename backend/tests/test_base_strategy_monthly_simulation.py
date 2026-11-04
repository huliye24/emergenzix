from __future__ import annotations

import json
from datetime import datetime, timedelta, timezone
from pathlib import Path

from emergenzix_api.base_strategy_monthly_simulation import run_monthly_catalog_simulation


def test_monthly_matrix_accounts_for_all_30_catalog_members():
    catalog_path = Path(__file__).parents[2] / "research" / "strategy_catalog" / "eami_base_strategies_v1.json"
    catalog = json.loads(catalog_path.read_text(encoding="utf-8"))
    start = datetime(2026, 9, 1, tzinfo=timezone.utc)
    bars = []
    price = 50_000.0
    for index in range(140):
        price *= 1.001 if index % 17 else 0.995
        bars.append({
            "timestamp": (start + timedelta(hours=4 * index)).isoformat(),
            "open": price - 20, "high": price + 100, "low": price - 100,
            "close": price, "volume": 1_000 + index,
        })
    report = run_monthly_catalog_simulation(
        catalog, bars,
        evaluation_start=start + timedelta(hours=4 * 60),
        evaluation_end=start + timedelta(hours=4 * 140),
    )
    assert report["summary"] == {
        "catalog_count": 30, "completed_count": 3, "not_run_count": 27
    }
    assert len(report["strategies"]) == 30
    completed = {row["strategy_id"] for row in report["strategies"] if row["status"] == "COMPLETED"}
    assert completed == {
        "base-turtle-trend", "base-dual-ma-trend", "base-donchian-breakout"
    }
    assert all("reason" in row for row in report["strategies"] if row["status"] == "NOT_RUN")
    assert report["mode"] == "BACKTEST_ONLY"

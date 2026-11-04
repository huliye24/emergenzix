"""One-month PAPER research matrix for the EAMI base-strategy catalog."""

from __future__ import annotations

import argparse
import hashlib
import json
from datetime import datetime, timezone
from pathlib import Path
from types import SimpleNamespace
from typing import Any

from .backtesting import run_donchian_breakout, run_sma_crossover, run_turtle_breakout


PROTOCOL = "eami-base-strategy-monthly-simulation/v1"
SUPPORTED_STRATEGIES = {
    "base-turtle-trend",
    "base-dual-ma-trend",
    "base-donchian-breakout",
}


def _canonical(value: Any) -> bytes:
    return json.dumps(
        value, ensure_ascii=False, sort_keys=True, separators=(",", ":"), allow_nan=False
    ).encode("utf-8")


def _timestamp(value: Any) -> datetime:
    if isinstance(value, (int, float)):
        return datetime.fromtimestamp(float(value) / 1000, tz=timezone.utc)
    parsed = datetime.fromisoformat(str(value).replace("Z", "+00:00"))
    if parsed.tzinfo is None:
        raise ValueError("bar timestamps must include timezone")
    return parsed.astimezone(timezone.utc)


def _bars(raw: list[dict[str, Any]]) -> list[SimpleNamespace]:
    result = [
        SimpleNamespace(
            timestamp=_timestamp(item["timestamp"]),
            open=float(item["open"]), high=float(item["high"]),
            low=float(item["low"]), close=float(item["close"]),
            volume=float(item["volume"]),
        )
        for item in raw
    ]
    if any(result[index].timestamp >= result[index + 1].timestamp for index in range(len(result) - 1)):
        raise ValueError("bars must be strictly chronological")
    return result


def run_monthly_catalog_simulation(
    catalog: dict[str, Any], raw_bars: list[dict[str, Any]], *,
    evaluation_start: datetime, evaluation_end: datetime,
    initial_cash: float = 10_000.0, fee_bps: float = 10.0,
    slippage_bps: float = 5.0, dataset_manifest: dict[str, Any] | None = None,
) -> dict[str, Any]:
    strategies = catalog.get("strategies")
    if not isinstance(strategies, list) or len(strategies) != 30:
        raise ValueError("catalog must contain exactly 30 strategies")
    if initial_cash <= 0:
        raise ValueError("initial_cash must be positive")
    evaluation_start = evaluation_start.astimezone(timezone.utc)
    evaluation_end = evaluation_end.astimezone(timezone.utc)
    bars = _bars(raw_bars)
    selected = [bar for bar in bars if bar.timestamp < evaluation_end]
    evaluation_start_index = next(
        (index for index, bar in enumerate(selected) if bar.timestamp >= evaluation_start),
        -1,
    )
    if evaluation_start_index < 52:
        raise ValueError("at least 52 warm-up bars are required before the evaluation month")
    evaluated = [bar for bar in selected if bar.timestamp >= evaluation_start]
    if not evaluated:
        raise ValueError("evaluation window contains no bars")

    common = {
        "initial_cash": initial_cash,
        "fee_bps": fee_bps,
        "slippage_bps": slippage_bps,
        "evaluation_start_index": evaluation_start_index,
    }
    rows = []
    for strategy in strategies:
        strategy_id = strategy["strategy_id"]
        result = None
        if strategy_id == "base-turtle-trend":
            result = run_turtle_breakout(
                selected, entry_window=20, exit_window=10, atr_window=20,
                risk_fraction=0.01, max_units=4, **common,
            )
        elif strategy_id == "base-dual-ma-trend":
            result = run_sma_crossover(
                selected, fast_window=20, slow_window=50, **common,
            )
        elif strategy_id == "base-donchian-breakout":
            result = run_donchian_breakout(
                selected, entry_window=20, exit_window=10, **common,
            )

        if result is not None:
            rows.append({
                "strategy_id": strategy_id,
                "status": "COMPLETED",
                "parameters": result["assumptions"],
                "metrics": {
                    key: result[key]
                    for key in (
                        "initial_cash", "final_equity", "total_return_pct",
                        "max_drawdown_pct", "number_of_trades", "win_rate_pct",
                        "benchmark_return_pct",
                    )
                },
            })
            continue

        missing_data = sorted(
            requirement
            for requirement in strategy.get("data_requirements", [])
            if requirement != "OHLCV"
        )
        reason = (
            "MISSING_REQUIRED_DATA:" + ",".join(missing_data)
            if missing_data
            else "NO_UNIFIED_4H_BACKTEST_ADAPTER"
        )
        rows.append({"strategy_id": strategy_id, "status": "NOT_RUN", "reason": reason})

    report = {
        "protocol": PROTOCOL,
        "mode": "BACKTEST_ONLY",
        "symbol": "BTCUSDT",
        "timeframe": "4h",
        "evaluation_start": evaluation_start.isoformat(),
        "evaluation_end_exclusive": evaluation_end.isoformat(),
        "evaluated_bars": len(evaluated),
        "warmup_bars": evaluation_start_index,
        "initial_cash": initial_cash,
        "fee_bps_per_side": fee_bps,
        "slippage_bps_per_side": slippage_bps,
        "dataset_sha256": hashlib.sha256(_canonical(raw_bars)).hexdigest(),
        "dataset_manifest": dataset_manifest,
        "dataset_manifest_sha256": (
            hashlib.sha256(_canonical(dataset_manifest)).hexdigest()
            if dataset_manifest is not None else None
        ),
        "catalog_sha256": hashlib.sha256(_canonical(catalog)).hexdigest(),
        "summary": {
            "catalog_count": len(rows),
            "completed_count": sum(row["status"] == "COMPLETED" for row in rows),
            "not_run_count": sum(row["status"] == "NOT_RUN" for row in rows),
        },
        "strategies": rows,
        "limitations": [
            "Only strategies with an existing unified 4h OHLCV adapter were executed.",
            "NOT_RUN is retained as evidence and must not be interpreted as zero return.",
            "Historical performance does not grant PAPER, TESTNET or LIVE order permission.",
        ],
    }
    report["report_sha256"] = hashlib.sha256(_canonical(report)).hexdigest()
    return report


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--catalog", type=Path, required=True)
    parser.add_argument("--bars", type=Path, required=True)
    parser.add_argument("--dataset-manifest", type=Path)
    parser.add_argument("--evaluation-start", required=True)
    parser.add_argument("--evaluation-end", required=True)
    parser.add_argument("--initial-cash", type=float, default=10_000.0)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    catalog = json.loads(args.catalog.read_text(encoding="utf-8"))
    raw_bars = json.loads(args.bars.read_text(encoding="utf-8"))
    manifest = (
        json.loads(args.dataset_manifest.read_text(encoding="utf-8"))
        if args.dataset_manifest is not None else None
    )
    report = run_monthly_catalog_simulation(
        catalog, raw_bars,
        evaluation_start=_timestamp(args.evaluation_start),
        evaluation_end=_timestamp(args.evaluation_end),
        initial_cash=args.initial_cash,
        dataset_manifest=manifest,
    )
    args.output.parent.mkdir(parents=True, exist_ok=True)
    args.output.write_bytes(_canonical(report) + b"\n")
    print(json.dumps({"output": str(args.output), **report["summary"], "report_sha256": report["report_sha256"]}, ensure_ascii=False))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())

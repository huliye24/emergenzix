"""Run one registered experiment for the frozen cross-sectional baseline."""

from __future__ import annotations

import argparse
from datetime import datetime, timedelta, timezone
from decimal import Decimal
import hashlib
import json
import math
from pathlib import Path
import random
from statistics import fmean, median
from types import SimpleNamespace
from typing import Any

import pyarrow.parquet as pq

from emergenzix_api.agent_order_book import PriceTimeOrderBook
from emergenzix_api.cross_sectional_momentum import run_cross_sectional_momentum
from emergenzix_api.overfitting_tribunal import judge_candidate_matrix
from emergenzix_api.stationary_bootstrap import stationary_bootstrap_indices


BASELINE = {"formation_bars": 2160, "skip_bars": 180, "rebalance_bars": 180}
CANDIDATES = ((540, 0), (1080, 180), (1620, 180), (2160, 180))
SIX_PROFILES = ("PERSISTENT", "ROTATION", "RANGE", "CORRELATION_SPIKE", "CRASH_RECOVERY", "REVERSAL")
RANDOM_PROFILES = SIX_PROFILES + ("COMMON_BULL", "COMMON_BEAR", "DISORDER")
REGIMES = {
    "NORMAL": {"spread": 2, "depth": 1.0, "levels": 40},
    "THIN": {"spread": 8, "depth": 0.35, "levels": 30},
    "LIQUIDITY_VOID": {"spread": 24, "depth": 0.10, "levels": 20},
}
MID_TICKS = 1_000_000


def _sha(payload: bytes) -> str:
    return hashlib.sha256(payload).hexdigest()


def _canonical(value: Any) -> str:
    return _sha(json.dumps(value, sort_keys=True, separators=(",", ":")).encode())


def _load_universe(asset: Path, manifest_path: Path):
    manifest = json.loads(manifest_path.read_text(encoding="utf-8"))
    if manifest.get("schema_version") != "emergenzix-cross-sectional-universe/v1":
        raise ValueError("unsupported universe manifest")
    if _sha(asset.read_bytes()) != manifest.get("asset_sha256"):
        raise ValueError("universe checksum mismatch")
    grouped: dict[str, list[Any]] = {}
    for row in pq.read_table(asset).to_pylist():
        grouped.setdefault(row["symbol"], []).append(SimpleNamespace(**{
            key: row[key] for key in ("timestamp", "open", "high", "low", "close", "volume")
        }))
    if tuple(sorted(grouped)) != ("BNBUSDT", "BTCUSDT", "ETHUSDT"):
        raise ValueError("unexpected universe")
    return grouped, manifest


def _synthetic_universe(seed: int, profile: str, count: int = 3000):
    rng = random.Random(seed)
    symbols = ("ASSET_A", "ASSET_B", "ASSET_C")
    prices = {symbol: 100.0 for symbol in symbols}
    result = {symbol: [] for symbol in symbols}
    start = datetime(2040, 1, 1, tzinfo=timezone.utc)
    for index in range(count):
        phase = (index // 360) % 3
        common_drift, common_vol = 0.0001, 0.008
        leadership = [0.0008, 0.0, -0.0008]
        if profile == "ROTATION":
            leadership = leadership[-phase:] + leadership[:-phase] if phase else leadership
        elif profile == "RANGE":
            leadership, common_drift, common_vol = [0.00005, 0.0, -0.00005], 0.0, 0.004
        elif profile == "CORRELATION_SPIKE":
            leadership, common_vol = [0.00015, 0.0, -0.00015], 0.018
        elif profile == "CRASH_RECOVERY":
            common_drift = -0.004 if 1500 <= index < 1600 else (0.0012 if index >= 1600 else 0.0001)
        elif profile == "REVERSAL":
            leadership = [-value for value in leadership] if index >= 2200 else leadership
        elif profile == "COMMON_BULL":
            common_drift = 0.001
        elif profile == "COMMON_BEAR":
            common_drift = -0.001
        elif profile == "DISORDER":
            leadership = [rng.gauss(0, 0.0012) for _ in symbols]
            common_vol = 0.02
        common = common_drift + rng.gauss(0, common_vol)
        for asset_index, symbol in enumerate(symbols):
            opening = prices[symbol]
            value = common + leadership[asset_index] + rng.gauss(0, common_vol * 0.45)
            closing = opening * math.exp(value)
            excursion = abs(rng.gauss(0, common_vol * 0.35))
            result[symbol].append(SimpleNamespace(
                timestamp=start + timedelta(hours=4 * index), open=opening,
                high=max(opening, closing) * math.exp(excursion),
                low=min(opening, closing) * math.exp(-excursion),
                close=closing, volume=1000 + rng.random() * 500,
            ))
            prices[symbol] = closing
    return result


def _run(universe, **overrides):
    settings = {**BASELINE, **overrides}
    return run_cross_sectional_momentum(
        universe, **settings, initial_cash=10_000, fee_bps=10, slippage_bps=5,
        evaluation_start_index=2161, include_equity_curve=overrides.pop("include_equity_curve", False),
    )


def _aggregate(rows: list[dict[str, Any]]) -> dict[str, Any]:
    returns = sorted(row["total_return_pct"] for row in rows)
    drawdowns = sorted(row["max_drawdown_pct"] for row in rows)
    def p(values, probability):
        position = (len(values) - 1) * probability; left = int(position)
        right = min(left + 1, len(values) - 1); weight = position - left
        return values[left] * (1 - weight) + values[right] * weight
    return {
        "runs": len(rows), "profitable_rate_pct": round(100 * sum(x > 0 for x in returns) / len(rows), 6),
        "mean_return_pct": round(fmean(returns), 6), "median_return_pct": round(median(returns), 6),
        "p05_return_pct": round(p(returns, .05), 6), "worst_return_pct": round(min(returns), 6),
        "median_max_drawdown_pct": round(median(drawdowns), 6),
        "p95_max_drawdown_pct": round(p(drawdowns, .95), 6),
    }


def _continuous_path(source, indices):
    output = {symbol: [] for symbol in source}
    start = datetime(2050, 1, 1, tzinfo=timezone.utc)
    previous = {symbol: 100.0 for symbol in source}
    for target_index, source_index in enumerate(indices):
        for symbol in source:
            row = source[symbol][source_index]; opening = previous[symbol]
            closing = opening * float(row.close) / float(row.open)
            output[symbol].append(SimpleNamespace(
                timestamp=start + timedelta(hours=4 * target_index), open=opening,
                high=opening * float(row.high) / float(row.open),
                low=opening * float(row.low) / float(row.open), close=closing,
                volume=float(row.volume),
            )); previous[symbol] = closing
    return output


def _book(seed: int, regime: str):
    settings = REGIMES[regime]; rng = random.Random(seed); book = PriceTimeOrderBook()
    half = settings["spread"] // 2
    for level in range(settings["levels"]):
        for side in ("BUY", "SELL"):
            price = MID_TICKS - half - level if side == "BUY" else MID_TICKS + half + level
            for participant in ("maker", "noise", "fundamental"):
                quantity = Decimal(str(round(max(rng.lognormvariate(-.2, .65) * settings["depth"], .001), 6)))
                book.submit_limit(order_id=f"{side}-{level}-{participant}", participant=participant,
                                  side=side, price_ticks=price, quantity=quantity)
    return book


def _execution_summary(universe):
    baseline = _run(universe)
    events = [item for item in baseline["rank_history"] if item["turnover"] > 0]
    result = {}
    for regime_index, regime in enumerate(REGIMES):
        fills, shortfalls = [], []
        for event_index, event in enumerate(events):
            requested = Decimal(str(event["turnover"] * .1))
            book = _book(20261105020 + regime_index * 100000 + event_index, regime)
            executions = book.execute_market(side="BUY", quantity=requested)
            filled = sum((fill.quantity for fill in executions), Decimal("0"))
            notional = sum((fill.quantity * fill.price_ticks for fill in executions), Decimal("0"))
            fills.append(float(filled / requested))
            shortfalls.append((float(notional / filled) / MID_TICKS - 1) * 10000 if filled else 0)
        result[regime] = {
            "rebalance_events": len(events), "mean_fill_rate_pct": round(100 * fmean(fills), 6),
            "mean_shortfall_bps": round(fmean(shortfalls), 6),
            "max_shortfall_bps": round(max(shortfalls), 6),
        }
    return {"strategy": {key: baseline[key] for key in ("total_return_pct", "max_drawdown_pct", "turnover", "rebalance_count")},
            "synthetic_book": result}


def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument("--stage", choices=("six-state", "random-stress", "path-distribution", "tribunal", "execution"), required=True)
    parser.add_argument("--input", type=Path, required=True)
    parser.add_argument("--manifest", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args(); output = args.output.resolve(); output.mkdir(parents=True, exist_ok=False)
    universe, source_manifest = _load_universe(args.input, args.manifest)
    payload: dict[str, Any]
    if args.stage == "six-state":
        rows = [{"profile": profile, **{key: value for key, value in _run(_synthetic_universe(20261106000 + i, profile)).items()
                if key in {"total_return_pct", "max_drawdown_pct", "turnover", "rebalance_count"}}}
                for i, profile in enumerate(SIX_PROFILES)]
        payload = {"summary": {"overall": _aggregate(rows), "profiles": rows}}
    elif args.stage == "random-stress":
        rows = []
        for profile_index, profile in enumerate(RANDOM_PROFILES):
            for seed_index in range(128):
                result = _run(_synthetic_universe(20261107000 + profile_index * 1000 + seed_index, profile))
                rows.append({"profile": profile, "seed": seed_index,
                             "total_return_pct": result["total_return_pct"],
                             "max_drawdown_pct": result["max_drawdown_pct"]})
        payload = {"summary": {"overall": _aggregate(rows), "profiles": {
            profile: _aggregate([row for row in rows if row["profile"] == profile]) for profile in RANDOM_PROFILES}}}
    elif args.stage == "path-distribution":
        rows = []
        length = len(next(iter(universe.values())))
        for path_id in range(256):
            sample = stationary_bootstrap_indices(source_length=length, output_length=3000,
                mean_block_length=42, seed=20261108000 + path_id, source_cutoff_index=length - 1)
            result = _run(_continuous_path(universe, sample.indices))
            rows.append({"path_id": path_id, "total_return_pct": result["total_return_pct"],
                         "max_drawdown_pct": result["max_drawdown_pct"]})
        payload = {"summary": _aggregate(rows)}
    elif args.stage == "tribunal":
        matrix, ledger = {}, []
        for formation, skip in CANDIDATES:
            name = f"formation-{formation}-skip-{skip}"
            result = run_cross_sectional_momentum(universe, formation_bars=formation,
                skip_bars=skip, rebalance_bars=180, initial_cash=10000, fee_bps=10,
                slippage_bps=5, evaluation_start_index=2161, include_equity_curve=True)
            equity = [item["equity"] for item in result["equity_curve"]]
            matrix[name] = [math.log(right / left) for left, right in zip(equity, equity[1:])]
            ledger.append({"candidate": name, "total_return_pct": result["total_return_pct"],
                           "max_drawdown_pct": result["max_drawdown_pct"]})
        judgement = judge_candidate_matrix(matrix, group_count=12, purge_observations=1, embargo_fraction=.01)
        judgement.pop("splits")
        payload = {"summary": {"candidate_ledger": ledger}, "judgement": judgement}
    else:
        payload = {"summary": _execution_summary(universe)}
    payload["configuration"] = {
        "experiment": f"CROSS_SECTIONAL_MOMENTUM_{args.stage.upper().replace('-', '_')}_V1",
        "stage": args.stage, "baseline": BASELINE, "symbols": sorted(universe),
        "source_asset_sha256": source_manifest["asset_sha256"],
        "point_in_time_membership": False, "execution_mode": "RESEARCH_ONLY",
        "automatic_strategy_promotion": False, "order_permission": False,
    }
    payload["result_sha256"] = _canonical(payload)
    (output / "result.json").write_text(json.dumps(payload, indent=2), encoding="utf-8")
    print(json.dumps({"result_sha256": payload["result_sha256"], "summary": payload.get("summary")}))


if __name__ == "__main__":
    main()

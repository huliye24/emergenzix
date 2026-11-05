"""Replay TSMOM family rebalances through deterministic synthetic order books."""

from __future__ import annotations

import argparse
from decimal import Decimal
import hashlib
import json
from pathlib import Path
import random
from statistics import fmean
from types import SimpleNamespace
from typing import Any

import pyarrow.parquet as pq

from emergenzix_api.agent_order_book import PriceTimeOrderBook
from emergenzix_api.tsmom_family import build_target_exposures


EXPECTED_INPUT_SHA256 = "7e5c8e94547f2b1c4c74473e3c1fca22ad50846b72ac5d09bfcf9ebcad76632f"
VARIANTS = ("tsmom-parent-540-long-cash", "tsmom-range-vol15-540")
REGIMES = {
    "NORMAL": {"spread_ticks": 2, "depth_scale": 1.0, "levels": 40},
    "THIN": {"spread_ticks": 8, "depth_scale": 0.35, "levels": 30},
    "LIQUIDITY_VOID": {"spread_ticks": 24, "depth_scale": 0.10, "levels": 20},
}
MID_TICKS = 1_000_000
EVALUATION_START = 2161


def _canonical_sha(value: Any) -> str:
    return hashlib.sha256(
        json.dumps(value, sort_keys=True, separators=(",", ":")).encode()
    ).hexdigest()


def _load_bars(path: Path):
    payload = path.read_bytes()
    if hashlib.sha256(payload).hexdigest() != EXPECTED_INPUT_SHA256:
        raise ValueError("input is not the frozen BTCUSDT asset")
    return [SimpleNamespace(
        timestamp=row["timestamp"], open=float(row["open"]),
        high=float(row["high"]), low=float(row["low"]),
        close=float(row["close"]), volume=float(row["base_volume"]),
    ) for row in pq.read_table(path).to_pylist()]


def _populate_book(*, seed: int, regime: str) -> PriceTimeOrderBook:
    settings = REGIMES[regime]
    rng = random.Random(seed)
    book = PriceTimeOrderBook()
    half_spread = settings["spread_ticks"] // 2
    for level in range(settings["levels"]):
        for side in ("BUY", "SELL"):
            price = (MID_TICKS - half_spread - level if side == "BUY"
                     else MID_TICKS + half_spread + level)
            for participant in ("maker", "noise", "fundamental"):
                quantity = Decimal(str(round(max(
                    rng.lognormvariate(-0.2, 0.65) * settings["depth_scale"], 0.001,
                ), 6)))
                book.submit_limit(
                    order_id=f"{side}-{level}-{participant}", participant=participant,
                    side=side, price_ticks=price, quantity=quantity,
                )
    return book


def _execute(*, seed: int, regime: str, side: str, quantity: float) -> dict[str, float]:
    book = _populate_book(seed=seed, regime=regime)
    requested = Decimal(str(quantity))
    fills = book.execute_market(side=side, quantity=requested)
    filled = sum((fill.quantity for fill in fills), Decimal("0"))
    notional_ticks = sum((fill.quantity * fill.price_ticks for fill in fills), Decimal("0"))
    if book.conservation_residual() != 0:
        raise AssertionError("order conservation failed")
    if not filled:
        return {"fill_ratio": 0.0, "shortfall_bps": 0.0}
    vwap = float(notional_ticks / filled)
    signed = (vwap / MID_TICKS - 1) if side == "BUY" else (1 - vwap / MID_TICKS)
    return {"fill_ratio": float(filled / requested), "shortfall_bps": signed * 10_000}


def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument("--input", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    output = args.output.resolve()
    output.mkdir(parents=True, exist_ok=False)
    bars = _load_bars(args.input.resolve())
    summaries: dict[str, dict[str, Any]] = {}
    for variant_index, variant in enumerate(VARIANTS):
        targets = build_target_exposures(bars, variant=variant)
        events = []
        previous = 0.0
        for index in range(EVALUATION_START, len(bars)):
            target = targets[index - 1]
            change = target - previous
            if abs(change) > 1e-12:
                events.append({
                    "index": index, "side": "BUY" if change > 0 else "SELL",
                    "quantity_btc": 10_000 * abs(change) / float(bars[index].open),
                    "turnover": abs(change),
                })
                previous = target
        summaries[variant] = {}
        for regime_index, regime in enumerate(REGIMES):
            executions = [
                (event, _execute(
                    seed=202611050040 + variant_index * 10_000_000
                    + regime_index * 1_000_000 + event_id,
                    regime=regime, side=event["side"], quantity=event["quantity_btc"],
                ))
                for event_id, event in enumerate(events)
            ]
            planned = sum(event["quantity_btc"] for event, _ in executions)
            filled = sum(event["quantity_btc"] * result["fill_ratio"]
                         for event, result in executions)
            shortfall_usdt = sum(
                event["quantity_btc"] * result["fill_ratio"]
                * float(bars[event["index"]].open) * result["shortfall_bps"] / 10_000
                for event, result in executions
            )
            shortfalls = [result["shortfall_bps"] for _, result in executions]
            summaries[variant][regime] = {
                "rebalance_events": len(events),
                "planned_turnover": round(sum(event["turnover"] for event in events), 8),
                "planned_quantity_btc": round(planned, 8),
                "quantity_weighted_fill_rate_pct": round(100 * filled / planned, 6),
                "mean_shortfall_bps": round(fmean(shortfalls), 6),
                "max_shortfall_bps": round(max(shortfalls), 6),
                "estimated_book_shortfall_usdt": round(shortfall_usdt, 6),
                "fixed_5bps_slippage_budget_usdt": round(
                    sum(10_000 * event["turnover"] * 5 / 10_000 for event in events), 6
                ),
            }
    configuration = {
        "experiment": "TSMOM_FAMILY_EXECUTION_STRESS_V1",
        "execution_mode": "RESEARCH_ONLY", "order_permission": False,
        "automatic_promotion": False, "calibration": "UNVALIDATED_SYNTHETIC_BOOK",
        "input_sha256": EXPECTED_INPUT_SHA256, "variants": VARIANTS,
        "regimes": REGIMES, "evaluation_start_index": EVALUATION_START,
        "notional_model": "constant 10000 USDT equity times absolute exposure change",
        "limitations": [
            "Synthetic books are not calibrated to historical Binance depth",
            "One deterministic book is drawn per observed rebalance and regime",
            "Latency, queue position, maker orders, and exchange rejection are excluded",
        ],
    }
    configuration["configuration_sha256"] = _canonical_sha(configuration)
    payload = {"configuration": configuration, "summary": summaries}
    payload["result_sha256"] = _canonical_sha(payload)
    (output / "result.json").write_text(json.dumps(payload, indent=2), encoding="utf-8")
    print(json.dumps({"result_sha256": payload["result_sha256"], "summary": summaries}))


if __name__ == "__main__":
    main()

"""Run the first deterministic multi-agent order-book impact sweep."""

from __future__ import annotations

import argparse
import csv
from decimal import Decimal
import hashlib
import json
from pathlib import Path
import random
from typing import Any

from emergenzix_api.agent_order_book import PriceTimeOrderBook


REGIMES = {
    "NORMAL": {"spread_ticks": 2, "depth_scale": 1.0, "levels": 40},
    "THIN": {"spread_ticks": 8, "depth_scale": 0.35, "levels": 30},
    "LIQUIDITY_VOID": {"spread_ticks": 24, "depth_scale": 0.10, "levels": 20},
}
ORDER_SIZES_BTC = (0.10, 1.00, 5.00, 20.00, 50.00)
TICK_SIZE = Decimal("0.10")
MID_TICKS = 1_000_000


def _canonical_sha(value: Any) -> str:
    return hashlib.sha256(
        json.dumps(value, sort_keys=True, separators=(",", ":")).encode()
    ).hexdigest()


def _percentile(values: list[float], probability: float) -> float:
    ordered = sorted(values)
    location = (len(ordered) - 1) * probability
    left = int(location)
    right = min(left + 1, len(ordered) - 1)
    weight = location - left
    return ordered[left] * (1 - weight) + ordered[right] * weight


def _populate_book(*, seed: int, regime: str) -> PriceTimeOrderBook:
    settings = REGIMES[regime]
    rng = random.Random(seed)
    book = PriceTimeOrderBook()
    half_spread = settings["spread_ticks"] // 2
    for level in range(int(settings["levels"])):
        for side in ("BUY", "SELL"):
            price = MID_TICKS - half_spread - level if side == "BUY" else MID_TICKS + half_spread + level
            for participant in ("maker", "noise", "fundamental"):
                base = rng.lognormvariate(-0.2, 0.65) * float(settings["depth_scale"])
                quantity = Decimal(str(round(max(base, 0.001), 6)))
                book.submit_limit(
                    order_id=f"{side}-{level}-{participant}", participant=participant,
                    side=side, price_ticks=price, quantity=quantity,
                )
    return book


def _trial(*, seed: int, regime: str, order_size: float) -> dict[str, Any]:
    book = _populate_book(seed=seed, regime=regime)
    decision_ticks = MID_TICKS
    requested = Decimal(str(order_size))
    fills = book.execute_market(side="BUY", quantity=requested)
    filled = sum((fill.quantity for fill in fills), Decimal("0"))
    notional_ticks = sum((fill.quantity * fill.price_ticks for fill in fills), Decimal("0"))
    vwap_ticks = float(notional_ticks / filled) if filled else None
    best_ask_after = book.best_ask()
    fill_ratio = float(filled / requested)
    shortfall_bps = ((vwap_ticks / decision_ticks) - 1) * 10_000 if vwap_ticks is not None else None
    visible_impact_bps = (
        ((best_ask_after / decision_ticks) - 1) * 10_000 if best_ask_after is not None else None
    )
    if book.conservation_residual() != 0:
        raise AssertionError("order conservation failed")
    return {
        "regime": regime, "seed": seed, "order_size_btc": order_size,
        "filled_btc": float(filled), "fill_ratio_pct": fill_ratio * 100,
        "vwap_usdt": vwap_ticks * float(TICK_SIZE) if vwap_ticks is not None else None,
        "implementation_shortfall_bps": shortfall_bps,
        "visible_ask_impact_bps": visible_impact_bps,
        "fill_count": len(fills),
        "remaining_ask_btc": float(sum((q for _, q in book.levels("SELL")), Decimal("0"))),
        "conservation_residual_btc": float(book.conservation_residual()),
        "order_permission": False,
    }


def _summarize(rows: list[dict[str, Any]]) -> list[dict[str, Any]]:
    result = []
    for regime in REGIMES:
        for size in ORDER_SIZES_BTC:
            group = [row for row in rows if row["regime"] == regime and row["order_size_btc"] == size]
            fill_ratios = [row["fill_ratio_pct"] for row in group]
            shortfalls = [row["implementation_shortfall_bps"] for row in group if row["implementation_shortfall_bps"] is not None]
            impacts = [row["visible_ask_impact_bps"] for row in group if row["visible_ask_impact_bps"] is not None]
            result.append({
                "regime": regime, "order_size_btc": size, "trials": len(group),
                "median_fill_ratio_pct": round(_percentile(fill_ratios, 0.5), 6),
                "p05_fill_ratio_pct": round(_percentile(fill_ratios, 0.05), 6),
                "median_shortfall_bps": round(_percentile(shortfalls, 0.5), 6),
                "p95_shortfall_bps": round(_percentile(shortfalls, 0.95), 6),
                "median_visible_impact_bps": round(_percentile(impacts, 0.5), 6) if impacts else None,
            })
    return result


def _write_svg(path: Path, summary: list[dict[str, Any]]) -> None:
    colors = {"NORMAL": "#0284c7", "THIN": "#f59e0b", "LIQUIDITY_VOID": "#dc2626"}
    parts = [
        '<svg xmlns="http://www.w3.org/2000/svg" width="1080" height="560" viewBox="0 0 1080 560">',
        '<rect width="1080" height="560" fill="#fff"/>',
        '<text x="70" y="60" font-family="Arial" font-size="27" font-weight="700" fill="#111827">订单规模与实现差额</text>',
        '<text x="70" y="92" font-family="Arial" font-size="15" fill="#64748b">中位数 · 未校准的离散事件研究市场</text>',
    ]
    max_value = max(float(row["median_shortfall_bps"]) for row in summary)
    for regime_index, regime in enumerate(REGIMES):
        points = []
        for size_index, size in enumerate(ORDER_SIZES_BTC):
            row = next(item for item in summary if item["regime"] == regime and item["order_size_btc"] == size)
            x = 160 + size_index * 190
            y = 470 - float(row["median_shortfall_bps"]) / max(max_value, 1) * 320
            points.append(f"{x},{y:.1f}")
            parts.append(f'<circle cx="{x}" cy="{y:.1f}" r="7" fill="{colors[regime]}"/>')
            if regime_index == 2:
                parts.append(f'<text x="{x - 18}" y="510" font-family="Arial" font-size="14" fill="#64748b">{size:g} BTC</text>')
        parts.append(f'<polyline points="{" ".join(points)}" fill="none" stroke="{colors[regime]}" stroke-width="4"/>')
        parts.append(f'<text x="800" y="{125 + regime_index * 28}" font-family="Arial" font-size="15" fill="{colors[regime]}">{regime}</text>')
    parts.append('</svg>')
    path.write_text("\n".join(parts), encoding="utf-8")


def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--trials", type=int, default=256)
    parser.add_argument("--seed-base", type=int, default=20261105004)
    args = parser.parse_args()
    if args.trials < 2:
        raise ValueError("at least two trials are required")
    output = args.output.resolve()
    output.mkdir(parents=True, exist_ok=False)
    rows = []
    for regime_index, regime in enumerate(REGIMES):
        for size_index, size in enumerate(ORDER_SIZES_BTC):
            for trial_id in range(args.trials):
                seed = args.seed_base + regime_index * 1_000_000 + size_index * 10_000 + trial_id
                rows.append(_trial(seed=seed, regime=regime, order_size=size))
    summary = _summarize(rows)
    configuration = {
        "execution_mode": "RESEARCH_ONLY", "order_permission": False,
        "experiment": "AGENT_ORDER_BOOK_IMPACT_SWEEP_V1",
        "engine": "price-time-priority-v1", "trials_per_cell": args.trials,
        "regimes": REGIMES, "order_sizes_btc": ORDER_SIZES_BTC,
        "seed_base": args.seed_base, "tick_size_usdt": float(TICK_SIZE),
        "calibration_status": "UNCALIBRATED_ENGINEERING_EXPERIMENT",
    }
    configuration["configuration_sha256"] = _canonical_sha(configuration)
    payload = {"configuration": configuration, "summary": summary}
    payload["result_sha256"] = _canonical_sha(payload)
    (output / "result.json").write_text(json.dumps(payload, indent=2), encoding="utf-8")
    with (output / "trial-results.csv").open("w", newline="", encoding="utf-8") as stream:
        writer = csv.DictWriter(stream, fieldnames=list(rows[0]))
        writer.writeheader()
        writer.writerows(rows)
    _write_svg(output / "impact-sweep.svg", summary)
    print(json.dumps({"output": str(output), "result_sha256": payload["result_sha256"], "summary": summary}, indent=2))


if __name__ == "__main__":
    main()

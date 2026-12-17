"""Sparse long-term opportunity radar (observation only, no orders).

A radar shows a target only when one is present; absence of targets is a normal
state. This scanner emits a candidate on the transition from no-target to target,
does not re-fire while the same target persists, and re-arms after the target
disappears. No risk sizing, no orders, no model.
"""
from __future__ import annotations

from bisect import bisect_right
from dataclasses import dataclass
from typing import Any

from .research import LongTermConfig, H4_MS, D1_MS, _trends, atr


@dataclass(frozen=True)
class RadarResult:
    candidates: tuple[dict[str, Any], ...]
    stats: dict[str, Any]


def scan_radar(h4: list[dict], d1: list[dict], *, config: LongTermConfig | None = None,
               symbol: str = "BTCUSDT") -> RadarResult:
    c = config or LongTermConfig()
    h4 = sorted(h4, key=lambda r: int(r["t"]))
    d1 = sorted(d1, key=lambda r: int(r["t"]))
    if len(h4) < c.donchian + c.atr_period + 2:
        raise ValueError("not enough 4h history")
    h_closes = [float(r["close"]) for r in h4]
    h_tr = _trends(h_closes, c)
    d_tr = _trends([float(r["close"]) for r in d1], c)
    d_close_times = [int(r["t"]) + D1_MS for r in d1]
    h_atr = atr(h4, c.atr_period)

    active_side: str | None = None
    candidates: list[dict[str, Any]] = []
    for i, bar in enumerate(h4):
        t_close = int(bar["t"]) + H4_MS
        j = bisect_right(d_close_times, t_close) - 1
        dtr = d_tr[j] if j >= 0 else "unknown"
        htr = h_tr[i]
        target_side = None
        if i >= c.donchian and dtr == htr and dtr in ("up", "down"):
            prior = h_closes[i - c.donchian:i]
            if dtr == "up" and h_closes[i] > max(prior):
                target_side = "LONG"
            elif dtr == "down" and h_closes[i] < min(prior):
                target_side = "SHORT"
        # The radar tracks a trend target until the 1D/4h alignment that
        # created it is gone. A pullback without a breakout does not re-arm
        # the radar; only loss of alignment re-arms it.
        aligned = dtr == htr and dtr in ("up", "down")
        if not aligned:
            active_side = None
        if target_side is not None and active_side != target_side:
            stop_dist = c.stop_atr * h_atr[i]
            if stop_dist > 0:
                candidates.append({
                    "symbol": symbol, "signal_ts": t_close, "side": target_side,
                    "reference_price": h_closes[i], "stop_distance": stop_dist,
                    "setup": "1D_4H_TREND_DONCHIAN_RADAR",
                    "trend_1d": dtr, "trend_4h": htr,
                    "candidate_id": f"R-{symbol}-{target_side}-{t_close}",
                })
                active_side = target_side
    years = max(1e-9, (int(h4[-1]["t"]) - int(h4[0]["t"])) / (365.0 * D1_MS))
    stats = {
        "symbol": symbol, "bars": len(h4), "years": round(years, 3),
        "candidates": len(candidates),
        "candidates_per_year": round(len(candidates) / years, 3),
        "long": sum(1 for x in candidates if x["side"] == "LONG"),
        "short": sum(1 for x in candidates if x["side"] == "SHORT"),
        "analysis_only": True,
    }
    return RadarResult(tuple(candidates), stats)

"""Emergenzix v4 simple decision path (research/paper decision engine).

Core only: 4h trend permission + Donchian/EMA/ATR setup + confirmation.
Removed from decision path: DF-3 spectral, E-line multi-factor, V2 factor anchors,
whale cost proxy, web nodes, and the 7B model veto. Those may remain research features.

The engine returns canonical states (permission/setup) and stop/risk metadata;
it does not place orders. Model and risk engine remain separate layers.
"""
from __future__ import annotations

from typing import Any

from .decision_grammar import Module, Permission, Setup, permission_for_trend
from .module_gate import module_enabled


def ema(values: list[float], period: int) -> list[float]:
    k = 2.0 / (period + 1.0)
    e = float(values[0])
    out = []
    for v in values:
        e = float(v) * k + e * (1.0 - k)
        out.append(e)
    return out


def atr(rows: list[dict[str, Any]], period: int = 14) -> list[float]:
    out: list[float] = []
    trs: list[float] = []
    prev = None
    for r in rows:
        h, l = float(r["high"]), float(r["low"])
        tr = h - l if prev is None else max(h - l, abs(h - prev), abs(l - prev))
        trs.append(tr)
        out.append(sum(trs[-period:]) / min(len(trs), period))
        prev = float(r["close"])
    return out


def trend_state(rows: list[dict[str, Any]], ema_period: int = 200, slope_bars: int = 20,
                threshold: float = 0.5) -> dict[str, Any]:
    """Closed-bar 4h trend from EMA200 slope over slope_bars, percent."""
    closes = [float(r["close"]) for r in rows]
    if len(closes) < max(ema_period, slope_bars + 1):
        return {"trend": "unknown", "slope_pct": None, "permission": Permission.NO_TRADE.value}
    e = ema(closes, ema_period)
    slope = (e[-1] - e[-1 - slope_bars]) / e[-1 - slope_bars] * 100.0 if e[-1 - slope_bars] else 0.0
    trend = "up" if slope > threshold else ("down" if slope < -threshold else "range")
    return {"trend": trend, "slope_pct": round(slope, 3), "permission": permission_for_trend(trend).value}


def confirmation(closes: list[float], direction: str, lookback: int = 4) -> bool:
    """Last 3 completed bar-to-bar moves must all point in the direction."""
    if len(closes) < lookback:
        return False
    vals = closes[-lookback:]
    diffs = [vals[i] - vals[i - 1] for i in range(1, lookback)]
    return all(d > 0 for d in diffs) if direction == "long" else all(d < 0 for d in diffs)


def donchian_breakout(closes: list[float], direction: str, lookback: int = 20) -> bool:
    """Close beyond the prior N-bar high/low (current bar excluded)."""
    if len(closes) < lookback + 1:
        return False
    prior = closes[-lookback - 1:-1]
    if direction == "long":
        return closes[-1] > max(prior)
    return closes[-1] < min(prior)


def stop_distance(entry: float, atr_value: float, direction: str, *, atr_mult: float,
                  min_pct: float, max_pct: float) -> float:
    """Stop distance, clamped to rule bounds (absolute price)."""
    if entry <= 0 or atr_value <= 0:
        return 0.0
    raw = atr_mult * atr_value
    d = min(max(raw, entry * min_pct), entry * max_pct)
    return round(d, 2)


def simple_4h_setup(rows4: list[dict[str, Any]], closes15m: list[float]) -> dict[str, Any]:
    """4h swing setup = permitted trend + EMA200 filter + Donchian20 + 3x15m confirm."""
    tr = trend_state(rows4)
    perm = Permission(tr["permission"])
    closes = [float(r["close"]) for r in rows4]
    e200 = ema(closes, 200) if len(closes) >= 200 else []
    long_ok = bool(perm == Permission.LONG_ONLY and e200 and closes[-1] > e200[-1]
                   and donchian_breakout(closes, "long") and confirmation(closes15m, "long"))
    short_ok = bool(perm == Permission.SHORT_ONLY and e200 and closes[-1] < e200[-1]
                    and donchian_breakout(closes, "short") and confirmation(closes15m, "short"))
    setup = Setup.LONG_ENTRY_SETUP if long_ok else (Setup.SHORT_ENTRY_SETUP if short_ok else Setup.NONE)
    a = atr(rows4)[-1] if rows4 else 0.0
    d = stop_distance(closes[-1] if closes else 0.0, a, "long" if long_ok else "short",
                      atr_mult=1.5, min_pct=0.035, max_pct=0.12) if setup != Setup.NONE else 0.0
    return {"module": Module.SWING_4H.value, "regime": tr, "permission": perm.value,
            "setup": setup.value, "reference_price": closes[-1] if closes else None,
            "atr": round(a, 2), "stop_distance": d,
            "risk_pct": 8.0, "note": "model advisory only; no model veto; no DVL/spectral/whale/web in decision"}


def simple_15m_setup(rows15: list[dict[str, Any]], closes5m: list[float], trend_4h: str) -> dict[str, Any]:
    """15m setup = allowed 4h direction + EMA200/Donchian20 + 3x5m confirm."""
    perm = permission_for_trend(trend_4h)
    closes = [float(r["close"]) for r in rows15]
    a = atr(rows15)[-1] if rows15 else 0.0
    if not module_enabled("15m_scalp"):
        return {"module": Module.SCALP_15M.value, "regime": {"trend_4h": trend_4h},
                "permission": perm.value, "setup": Setup.NONE.value,
                "reference_price": closes[-1] if closes else None, "atr": round(a, 2),
                "stop_distance": 0.0, "batch_risk_pct": 2.0, "max_batches": 5,
                "total_risk_cap_pct": 10.0,
                "note": "15m disabled by OOS promotion gate; no automatic paper/live entries"}
    e200 = ema(closes, 200) if len(closes) >= 200 else []
    long_ok = bool(perm == Permission.LONG_ONLY and e200 and closes[-1] > e200[-1]
                   and donchian_breakout(closes, "long") and confirmation(closes5m, "long"))
    short_ok = bool(perm == Permission.SHORT_ONLY and e200 and closes[-1] < e200[-1]
                    and donchian_breakout(closes, "short") and confirmation(closes5m, "short"))
    setup = Setup.LONG_ENTRY_SETUP if long_ok else (Setup.SHORT_ENTRY_SETUP if short_ok else Setup.NONE)
    return {"module": Module.SCALP_15M.value, "regime": {"trend_4h": trend_4h},
            "permission": perm.value, "setup": setup.value,
            "reference_price": closes[-1] if closes else None, "atr": round(a, 2),
            "stop_distance": round(1.5 * a, 2) if a > 0 else 0.0,
            "batch_risk_pct": 2.0, "max_batches": 5, "total_risk_cap_pct": 10.0,
            "note": "strict 4h trend; no range; no DVL/spectral/whale/web; model advisory only"}

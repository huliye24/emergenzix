"""DF-4 DVL layer: Duel (E-line) + Value (V-line) + Spider-web.

E-line (fast): order-book imbalance, taker buy/sell imbalance, OI-flow, funding tilt,
top-position tilt, top-account tilt, global-account tilt, web bias.
V-line (slow): causal EMA360 of cleaned log close (a slow value proxy, not true value);
V slope is the long-term trend gate.

All computations use data available at the current time. The web nodes are confirmed
swing pivots (look bars to the right are only used when those bars are already in the past).
This module is a diagnostic/filter, not an order generator.
"""

from __future__ import annotations

import math
from typing import Any, Mapping, Sequence

from .wave_filter import compute_series


def _sorted_hist(hist: Sequence[Mapping[str, Any]] | None) -> list[Mapping[str, Any]]:
    if not hist:
        return []
    return sorted(hist, key=lambda x: int(x.get("timestamp") or 0))


def _long_tilt(row: Mapping[str, Any] | None) -> float | None:
    if not row:
        return None
    try:
        if row.get("longAccount") is not None:
            return max(-1.0, min(1.0, 2.0 * float(row["longAccount"]) - 1.0))
        if row.get("longShortRatio") is not None:
            ratio = float(row["longShortRatio"])
            share = ratio / (1.0 + ratio) if ratio > 0 else 0.0
            return max(-1.0, min(1.0, 2.0 * share - 1.0))
    except (TypeError, ValueError):
        return None
    return None


def _hist_change(hist: list[Mapping[str, Any]], field: str, back: int = 1) -> float | None:
    if len(hist) <= back:
        return None
    try:
        latest = float(hist[-1][field])
        prev = float(hist[-1 - back][field])
        if prev <= 0:
            return None
        return latest / prev - 1.0
    except (KeyError, TypeError, ValueError):
        return None


def _depth_imbalance(depth: Mapping[str, Any] | None, levels: int = 20) -> float | None:
    if not depth:
        return None
    try:
        bids = depth.get("bids") or []
        asks = depth.get("asks") or []
        bid_notional = sum(float(p) * float(q) for p, q in bids[:levels])
        ask_notional = sum(float(p) * float(q) for p, q in asks[:levels])
        total = bid_notional + ask_notional
        return (bid_notional - ask_notional) / total if total > 0 else None
    except (TypeError, ValueError):
        return None


def web_context(rows: Sequence[Mapping[str, Any]], look: int = 3, max_nodes: int = 10) -> dict[str, Any]:
    """Causal confirmed swing-pivot web proxy on 4h bars (swing high/low nodes)."""
    n = len(rows)
    if n < 2 * look + 2:
        return {"nodes": [], "nearest_support": None, "nearest_resistance": None,
                "web_bias": 0.0, "web_state": "warmup"}
    highs = [float(r["high"]) for r in rows]
    lows = [float(r["low"]) for r in rows]
    closes = [float(r["close"]) for r in rows]
    nodes = []
    # a pivot at i is only confirmed once i+look bars are already in the past
    for i in range(look, n - look):
        window_h = highs[i - look:i + look + 1]
        window_l = lows[i - look:i + look + 1]
        if highs[i] >= max(window_h) - 1e-12:
            nodes.append({"kind": "resistance", "price": highs[i], "i": i})
        if lows[i] <= min(window_l) + 1e-12:
            nodes.append({"kind": "support", "price": lows[i], "i": i})
    nodes = nodes[-max_nodes:]
    price = closes[-1]
    supports = [x["price"] for x in nodes if x["kind"] == "support" and x["price"] <= price * 1.001]
    resistances = [x["price"] for x in nodes if x["kind"] == "resistance" and x["price"] >= price * 0.999]
    support = max(supports) if supports else None
    resistance = min(resistances) if resistances else None
    web_bias = 0.0
    if support is not None and resistance is not None and resistance > support:
        pos = (price - support) / (resistance - support)
        web_bias = max(-1.0, min(1.0, 2.0 * pos - 1.0))
    elif support is not None:
        web_bias = 1.0 if price > support else -1.0
    elif resistance is not None:
        web_bias = -1.0 if price < resistance else 1.0
    if support is not None and resistance is not None and abs(price - support) <= (resistance - support) * 0.02:
        state = "at_support"
    elif support is not None and resistance is not None and abs(price - resistance) <= (resistance - support) * 0.02:
        state = "at_resistance"
    elif support is not None and resistance is not None:
        state = "between_nodes"
    elif support is not None:
        state = "above_support"
    elif resistance is not None:
        state = "below_resistance"
    else:
        state = "no_nodes"
    return {"nodes": nodes, "nearest_support": support, "nearest_resistance": resistance,
            "web_bias": web_bias, "web_state": state}


def analyze_dvl(
    rows: Sequence[Mapping[str, Any]], *,
    oi_hist: Sequence[Mapping[str, Any]] | None = None,
    top_pos_hist: Sequence[Mapping[str, Any]] | None = None,
    top_acct_hist: Sequence[Mapping[str, Any]] | None = None,
    global_hist: Sequence[Mapping[str, Any]] | None = None,
    funding_rate: float | None = None,
    depth: Mapping[str, Any] | None = None,
    value_ema_period: int = 360,
    web_look: int = 3,
) -> dict[str, Any]:
    if len(rows) < 2:
        raise ValueError("need at least 2 rows")
    s = compute_series(rows, trend_period=200, bb_window=20, bb_k=2.0)
    closes = s["closes"]
    clean_log = s["clean_log"]
    n = len(closes)
    # taker flow of the latest closed 4h bar
    row = rows[-1]
    taker = None
    try:
        qv = float(row.get("quote_volume") or 0)
        tb = float(row.get("taker_buy_quote") or 0)
        if qv > 0:
            taker = max(-1.0, min(1.0, 2.0 * tb / qv - 1.0))
    except (TypeError, ValueError):
        pass
    # OI flow: direction of price * OI change (new money vs short covering)
    oi = _sorted_hist(oi_hist)
    oi_chg = _hist_change(oi, "sumOpenInterest", back=1)
    ret3 = math.log(closes[-1] / closes[-4]) if n >= 4 else 0.0
    oi_flow = None
    if oi_chg is not None:
        oi_flow = math.copysign(max(0.0, min(1.0, abs(oi_chg) / 0.02)), ret3 if ret3 != 0 else 0.0)
    top_pos = _long_tilt(_sorted_hist(top_pos_hist)[-1]) if top_pos_hist else None
    top_acct = _long_tilt(_sorted_hist(top_acct_hist)[-1]) if top_acct_hist else None
    glob = _long_tilt(_sorted_hist(global_hist)[-1]) if global_hist else None
    funding_tilt = math.tanh(float(funding_rate) / 0.0005) if funding_rate is not None else None
    depth_imb = _depth_imbalance(depth)
    web = web_context(rows, look=web_look)
    features = {
        "taker_imbalance": taker, "oi_flow": oi_flow, "funding_tilt": funding_tilt,
        "top_position_tilt": top_pos, "top_account_tilt": top_acct, "global_tilt": glob,
        "depth_imbalance": depth_imb, "web_bias": web.get("web_bias"),
    }
    weights = {"taker_imbalance": 0.18, "oi_flow": 0.14, "funding_tilt": 0.10,
               "top_position_tilt": 0.14, "top_account_tilt": 0.14, "global_tilt": 0.10,
               "depth_imbalance": 0.12, "web_bias": 0.08}
    available = {k: v for k, v in features.items() if v is not None}
    wsum = sum(weights[k] for k in available)
    e_line = sum(weights[k] * float(v) for k, v in available.items()) / wsum if wsum > 0 else 0.0
    e_line = max(-1.0, min(1.0, e_line))
    confidence = round(wsum, 3)
    if e_line >= 0.65:
        e_state = "extreme_bull"
    elif e_line >= 0.35:
        e_state = "bullish"
    elif e_line <= -0.65:
        e_state = "extreme_bear"
    elif e_line <= -0.35:
        e_state = "bearish"
    else:
        e_state = "neutral"
    # V-line: slow value proxy (EMA360 of clean log close), not a claim of true value
    v_ema = []
    alpha = 2.0 / (value_ema_period + 1.0)
    if clean_log:
        v_ema = [clean_log[0]]
        for x in clean_log[1:]:
            v_ema.append(v_ema[-1] + alpha * (x - v_ema[-1]))
    k = min(20, len(v_ema) - 1)
    v_slope = None
    if k > 0 and len(v_ema) > k:
        v_slope = (math.exp(v_ema[-1] - v_ema[-1 - k]) - 1.0) * 100.0
    v_state = "up" if v_slope is not None and v_slope > 0.5 else (
        "down" if v_slope is not None and v_slope < -0.5 else "flat")
    value_proxy = math.exp(v_ema[-1]) if v_ema else None
    price_vs_value = (closes[-1] / value_proxy - 1.0) * 100.0 if value_proxy else None
    v_warmup = len(rows) < value_ema_period
    # state + prompt matrix
    if e_state == "extreme_bull" and v_state != "up":
        state = "froth_or_rebound"
        prompt = "情绪过热但慢线/价值未确认：不追高、不加仓；浮层可收割，等慢线转向+3×15m+蛛网确认"
    elif e_state in ("extreme_bull", "bullish") and v_state == "up":
        state = "bullish_confirmed"
        prompt = "情绪+慢线共振：可按 V2 回踩加仓，风险上限仅在确认后条件性扩至15%"
    elif e_state in ("extreme_bear", "bearish") and v_state == "up":
        state = "panic_in_uptrend"
        prompt = "慢线仍向上但情绪在杀跌：不恐慌卖底仓，等情绪稳定+3×15m+蛛网支撑确认"
    elif e_state in ("extreme_bear", "bearish") and v_state == "down":
        state = "bearish_breakdown"
        prompt = "情绪与慢线同步向下：减仓/退出，不补仓；硬止损保留"
    elif e_state in ("extreme_bull", "bullish") and v_state == "flat":
        state = "emotion_led"
        prompt = "情绪领先、慢线走平：短线可观察但不加满，等慢线拐头或回踩确认"
    elif e_state in ("extreme_bear", "bearish") and v_state == "flat":
        state = "panic_value_holds"
        prompt = "恐慌情绪、慢线走平：不抄底、不卖种子，等情绪回归中性+3×15m+蛛网接受"
    elif e_state == "neutral" and v_state == "up":
        state = "value_led_up"
        prompt = "慢线向上、情绪中性：趋势健康，等回踩确认加仓"
    elif e_state == "neutral" and v_state == "down":
        state = "value_led_down"
        prompt = "慢线向下、情绪中性：偏弱，不做多/不加仓"
    else:
        state = "neutral"
        prompt = "情绪与慢线都中性：等待；降低交易频率"
    return {
        "e_line": round(e_line, 4), "e_state": e_state,
        "components": {k: (round(float(v), 4) if v is not None else None) for k, v in features.items()},
        "confidence": confidence, "missing": [k for k, v in features.items() if v is None],
        "v": {"value_proxy": round(value_proxy, 4) if value_proxy else None,
              "value_ema_period": value_ema_period, "v_slope_pct_per_20bars": round(v_slope, 3) if v_slope is not None else None,
               "v_state": v_state, "price_vs_value_pct": round(price_vs_value, 3) if price_vs_value is not None else None,
               "warmup": v_warmup, "note": "慢速价值代理（EMA360），不是真实价值；需基本面/链上/长期成本锚进一步确认"},
        "web": {k: (round(v, 4) if isinstance(v, float) else v) for k, v in web.items()},
        "state": state, "prompt": prompt,
        "raw_evidence": {"taker": taker, "oi_change": oi_chg, "funding_rate": funding_rate,
                         "top_pos": top_pos, "top_acct": top_acct, "global": glob, "depth_imbalance": depth_imb},
    }

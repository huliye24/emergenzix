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

import bisect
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


def _price_near(rows: Sequence[Mapping[str, Any]], ts: int) -> float | None:
    if not rows:
        return None
    times = [int(r["t"]) for r in rows]
    idx = bisect.bisect_right(times, ts) - 1
    idx = max(0, min(len(rows) - 1, idx))
    r = rows[idx]
    return (float(r["high"]) + float(r["low"]) + float(r["close"])) / 3.0


def _nearest_value(hist: list[Mapping[str, Any]], ts: int, field: str, max_gap_ms: int = 8 * 3600 * 1000) -> float | None:
    if not hist:
        return None
    best = None
    best_gap = None
    for x in hist:
        try:
            gap = abs(int(x["timestamp"]) - ts)
        except (KeyError, TypeError, ValueError):
            continue
        if gap <= max_gap_ms and (best_gap is None or gap < best_gap):
            best, best_gap = x, gap
    if best is None:
        return None
    try:
        return float(best[field])
    except (KeyError, TypeError, ValueError):
        return None


def whale_accumulation_cost(
    rows: Sequence[Mapping[str, Any]], *,
    oi_hist: Sequence[Mapping[str, Any]] | None,
    top_pos_hist: Sequence[Mapping[str, Any]] | None,
    top_acct_hist: Sequence[Mapping[str, Any]] | None,
    lookback_bars: int = 180,
) -> dict[str, Any] | None:
    """Infer a large-player accumulation cost proxy.

    Events: OI up and at least one of top-position/top-account long share up.
    Event price = typical price of the nearest 4h bar; weight = positive OI change.
    This is an inference proxy, not the real average entry price of whales.
    """
    oi = _sorted_hist(oi_hist)[-lookback_bars:]
    pos = _sorted_hist(top_pos_hist)
    acct = _sorted_hist(top_acct_hist)
    if len(oi) < 2:
        return None
    events: list[tuple[float, float, int]] = []
    for i in range(1, len(oi)):
        try:
            ts = int(oi[i]["timestamp"]); prev_ts = int(oi[i - 1]["timestamp"])
            oi_now = float(oi[i]["sumOpenInterest"]); oi_prev = float(oi[i - 1]["sumOpenInterest"])
        except (KeyError, TypeError, ValueError):
            continue
        if oi_prev <= 0 or oi_now <= oi_prev:
            continue
        pos_now = _nearest_value(pos, ts, "longAccount")
        pos_prev = _nearest_value(pos, prev_ts, "longAccount")
        acct_now = _nearest_value(acct, ts, "longAccount")
        acct_prev = _nearest_value(acct, prev_ts, "longAccount")
        pos_rise = pos_now is not None and pos_prev is not None and pos_now - pos_prev > 0.001
        acct_rise = acct_now is not None and acct_prev is not None and acct_now - acct_prev > 0.001
        if not (pos_rise or acct_rise):
            continue
        price = _price_near(rows, ts)
        if price is None:
            continue
        weight = (oi_now / oi_prev - 1.0) * max(0.5, 1.0 + (pos_now or 0.5) + (acct_now or 0.5))
        if weight > 0:
            events.append((price, weight, ts))
    if not events:
        return None
    events.sort(key=lambda x: x[0])
    total_w = sum(w for _, w, _ in events)
    def quantile(q: float) -> float:
        acc = 0.0
        for price, w, _ in events:
            acc += w
            if acc >= total_w * q:
                return price
        return events[-1][0]
    mid = sum(price * w for price, w, _ in events) / total_w
    return {"whale_cost_low": round(quantile(0.10), 4), "whale_cost_mid": round(mid, 4),
            "whale_cost_high": round(quantile(0.90), 4), "events": len(events),
            "last_event_ms": max(ts for _, _, ts in events),
            "confidence": round(min(0.7, 0.15 + 0.02 * len(events)), 3),
            "lookback_bars": lookback_bars,
            "note": "衍生品OI+大户持仓/账户比推断的累积成本代理，不是真实成交成本；需持续验证"}


def _oi_change_at(oi: list[Mapping[str, Any]], ts: int) -> float | None:
    if len(oi) < 2:
        return None
    times = [int(x.get("timestamp") or 0) for x in oi]
    idx = bisect.bisect_right(times, ts) - 1
    if idx <= 0 or idx >= len(oi):
        return None
    try:
        cur = float(oi[idx]["sumOpenInterest"]); prev = float(oi[idx - 1]["sumOpenInterest"])
        return cur / prev - 1.0 if prev > 0 else None
    except (KeyError, TypeError, ValueError):
        return None


def e_line_history(rows: Sequence[Mapping[str, Any]], *,
                   oi_hist: Sequence[Mapping[str, Any]] | None,
                   top_pos_hist: Sequence[Mapping[str, Any]] | None,
                   top_acct_hist: Sequence[Mapping[str, Any]] | None,
                   global_hist: Sequence[Mapping[str, Any]] | None,
                   lookback: int = 12) -> list[dict[str, Any]]:
    """Approximate causal E-line history for slope (uses taker/OI/top ratios only;
    funding/depth/web are not historically available, so weights renormalize)."""
    oi = _sorted_hist(oi_hist); pos = _sorted_hist(top_pos_hist)
    acct = _sorted_hist(top_acct_hist); glob = _sorted_hist(global_hist)
    weights = {"taker": 0.30, "oi": 0.25, "top_pos": 0.20, "top_acct": 0.15, "global": 0.10}
    out = []
    start = max(3, len(rows) - lookback)
    for i in range(start, len(rows)):
        r = rows[i]; ts = int(r["t"])
        feats = {}
        try:
            qv = float(r.get("quote_volume") or 0); tb = float(r.get("taker_buy_quote") or 0)
            if qv > 0:
                feats["taker"] = max(-1.0, min(1.0, 2.0 * tb / qv - 1.0))
        except (TypeError, ValueError):
            pass
        ret3 = math.log(float(rows[i]["close"]) / float(rows[i - 3]["close"])) if i >= 3 else 0.0
        oc = _oi_change_at(oi, ts)
        if oc is not None:
            feats["oi"] = math.copysign(min(1.0, abs(oc) / 0.02), ret3 if ret3 != 0 else 0.0)
        for key, hist in (("top_pos", pos), ("top_acct", acct), ("global", glob)):
            if hist:
                row = hist[bisect.bisect_right([int(x.get("timestamp") or 0) for x in hist], ts) - 1] if hist else None
                tilt = _long_tilt(row) if row else None
                if tilt is not None:
                    feats[key] = tilt
        denom = sum(weights[k] for k in feats)
        e = sum(weights[k] * feats[k] for k in feats) / denom if denom > 0 else None
        out.append({"ts": ts, "e": e})
    return out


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
    factor_anchor: Mapping[str, Any] | None = None,
    previous_v_mid: float | None = None,
    market_state: Mapping[str, Any] | None = None,
    intraday_confirm: str | None = None,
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
    # EMA360 is now a TREND ANCHOR, not value.
    v_ema = []
    alpha = 2.0 / (value_ema_period + 1.0)
    if clean_log:
        v_ema = [clean_log[0]]
        for x in clean_log[1:]:
            v_ema.append(v_ema[-1] + alpha * (x - v_ema[-1]))
    k = min(20, len(v_ema) - 1)
    trend_slope = None
    if k > 0 and len(v_ema) > k:
        trend_slope = (math.exp(v_ema[-1] - v_ema[-1 - k]) - 1.0) * 100.0
    trend_anchor_state = "up" if trend_slope is not None and trend_slope > 0.5 else (
        "down" if trend_slope is not None and trend_slope < -0.5 else "flat")
    trend_anchor_value = math.exp(v_ema[-1]) if v_ema else None
    # V2: factor anchor + large-player accumulation cost (range, confidence); no EMA360 as value.
    whale = whale_accumulation_cost(rows, oi_hist=oi_hist, top_pos_hist=top_pos_hist,
                                    top_acct_hist=top_acct_hist)
    factor = dict(factor_anchor) if factor_anchor else None
    parts = {}
    if factor and factor.get("mid") is not None:
        parts["factor"] = {"low": float(factor.get("low", factor["mid"])),
                           "mid": float(factor["mid"]), "high": float(factor.get("high", factor["mid"])),
                           "confidence": float(factor.get("confidence", 0.6)),
                           "weight": float(factor.get("weight", 0.6)),
                           "method": factor.get("method", "factor anchor")}
    if whale and whale.get("whale_cost_mid") is not None:
        parts["whale"] = {"low": whale["whale_cost_low"], "mid": whale["whale_cost_mid"],
                          "high": whale["whale_cost_high"], "confidence": whale["confidence"],
                          "weight": 1.0 - (parts["factor"]["weight"] if "factor" in parts else 0.0),
                          "method": whale.get("note")}
    if parts:
        # factor's weight is its intended split; if only whale exists it gets 100%
        if "factor" in parts:
            wf = parts["factor"]["weight"] * parts["factor"]["confidence"]
            ww = (1.0 - parts["factor"]["weight"]) * parts["whale"]["confidence"] if "whale" in parts else 0.0
        else:
            wf, ww = 0.0, parts["whale"]["confidence"]
        denom = wf + ww
        if denom <= 0:
            weight_norm = {k: (1.0 if k == "factor" else 0.0) for k in parts}
        else:
            weight_norm = {"factor": wf / denom, "whale": ww / denom}
        v_low = sum(parts[k]["low"] * weight_norm[k] for k in parts)
        v_mid = sum(parts[k]["mid"] * weight_norm[k] for k in parts)
        v_high = sum(parts[k]["high"] * weight_norm[k] for k in parts)
        v_confidence = round(sum(parts[k]["confidence"] * weight_norm[k] for k in parts), 3)
    else:
        weight_norm = {}; v_low = v_mid = v_high = None; v_confidence = 0.0
    if previous_v_mid is not None and v_mid is not None and previous_v_mid > 0:
        v_change = (v_mid / previous_v_mid - 1.0) * 100.0
        v_state = "up" if v_change > 0.5 else ("down" if v_change < -0.5 else "flat")
    else:
        v_change = None; v_state = "flat"
    if v_mid is None:
        price_position = "value_missing"
        price_vs_v_mid = None
    else:
        price_vs_v_mid = (closes[-1] / v_mid - 1.0) * 100.0
        price_position = ("below_value_range" if closes[-1] < v_low else
                          ("above_value_range" if closes[-1] > v_high else "inside_value_range"))
    # E-line slope proxy + entry grade (V3): A/B/NO_TRADE
    e_hist = e_line_history(rows, oi_hist=oi_hist, top_pos_hist=top_pos_hist,
                            top_acct_hist=top_acct_hist, global_hist=global_hist)
    ev = [x["e"] for x in e_hist if x["e"] is not None]
    e_slope = None; e_direction = "unknown"
    if len(ev) >= 2:
        kk = min(3, len(ev) - 1)
        e_slope = round(ev[-1] - ev[-1 - kk], 4)
        e_direction = "rising" if e_slope > 0.02 else ("falling" if e_slope < -0.02 else "flat")
    trend_state = (market_state or {}).get("trend") or "unknown"
    wave_state = (market_state or {}).get("wave") or "unknown"
    web_state = web.get("web_state")
    confirm_up = intraday_confirm == "up"
    confirm_down = intraday_confirm == "down"
    above = price_position == "above_value_range"
    below = price_position == "below_value_range"
    v_down = v_state == "down"
    v_up = v_state == "up"
    e_bear = e_state in ("bearish", "extreme_bear")
    e_bull = e_state in ("bullish", "extreme_bull")
    if v_mid is None:
        entry_grade, entry_grade_reason = "NO_TRADE", "V2价值锚缺失"
    elif above or v_down or e_bear:
        entry_grade, entry_grade_reason = "NO_TRADE", "价格高于V2区间/或V向下/或E偏空，禁止追多"
    elif (trend_state == "up" and e_bull and e_slope is not None and e_slope > 0
          and wave_state in ("normal", "cold") and confirm_up):
        entry_grade, entry_grade_reason = "A", "趋势up+E偏多且上行+主波未过热+3×15m向上"
    elif (trend_state in ("up", "range") and not above and v_state in ("up", "flat")
          and (e_bull or (e_slope is not None and e_slope > 0.02))
          and wave_state in ("normal", "cold")
          and web_state in ("above_support", "at_support", "between_nodes") and confirm_up):
        entry_grade, entry_grade_reason = "B", "价格在V2区间内+E改善+蛛网支撑上方+3×15m向上（观察/回踩）"
    else:
        entry_grade, entry_grade_reason = "NO_TRADE", "条件未齐（趋势/E/价值位置/3×15m至少一项不满足）"
    # short mirror grade (same V3 logic, mirrored)
    if v_mid is None:
        short_grade, short_reason = "NO_TRADE", "V2价值锚缺失"
    elif below or v_up or e_bull:
        short_grade, short_reason = "NO_TRADE", "价格低于V2区间/或V向上/或E偏多，禁止追空"
    elif (trend_state == "down" and e_bear and e_slope is not None and e_slope < 0
          and wave_state in ("normal", "hot") and confirm_down):
        short_grade, short_reason = "A", "趋势down+E偏空且下行+主波未超卖+3×15m向下"
    elif (trend_state in ("down", "range") and not below and v_state in ("down", "flat")
          and (e_bear or (e_slope is not None and e_slope < -0.02))
          and wave_state in ("normal", "hot")
          and web_state in ("below_resistance", "at_resistance", "between_nodes") and confirm_down):
        short_grade, short_reason = "B", "价格在V2区间内+E恶化+蛛网阻力下方+3×15m向下（观察/小仓）"
    else:
        short_grade, short_reason = "NO_TRADE", "空头条件未齐（趋势/E/价值位置/3×15m至少一项不满足）"
    # state + prompt matrix: V2 value range + E-line + web position
    if v_mid is None:
        state = "value_missing"
        prompt = "V2价值锚缺失（因子/大户累积成本不足）：降低频率，不把EMA当价值；等锚补齐"
    elif price_position == "above_value_range" and e_state in ("extreme_bull", "bullish"):
        state = "above_value_froth"
        prompt = "价格高于V2价值区间且情绪偏热：不追高/不加仓，可收割浮层，等回踩+3×15m"
    elif price_position == "below_value_range" and e_state in ("neutral", "bullish", "extreme_bull"):
        state = "below_value_range"
        prompt = "价格低于V2价值区间但情绪未确认：不接飞刀；等E稳定/3×15m/蛛网支撑或V转向"
    elif e_state in ("extreme_bull", "bullish") and v_state == "up":
        state = "bullish_confirmed"
        prompt = "情绪+V2价值线上行共振：可按V2回踩加仓；风险仅在确认后条件性扩至15%"
    elif e_state in ("extreme_bear", "bearish") and v_state == "down":
        state = "bearish_breakdown"
        prompt = "情绪+V2价值线下行：减仓/退出，不补仓；硬止损保留"
    elif e_state in ("extreme_bear", "bearish") and v_state == "up":
        state = "panic_in_uptrend"
        prompt = "V2价值线仍上行但情绪杀跌：不恐慌卖底仓，等情绪稳定+3×15m+蛛网支撑"
    elif e_state in ("extreme_bull", "bullish") and v_state == "flat":
        state = "emotion_led"
        prompt = "情绪领先、V2价值线走平：短线观察但不加满，等V拐头或回踩确认"
    elif e_state in ("extreme_bear", "bearish") and v_state == "flat":
        state = "panic_value_holds"
        prompt = "恐慌情绪、V2价值线走平：不抄底、不卖种子，等回归+3×15m+蛛网接受"
    elif e_state == "neutral" and v_state == "up":
        state = "value_led_up"
        prompt = "V2价值线上行、情绪中性：趋势健康，等回踩确认加仓"
    elif e_state == "neutral" and v_state == "down":
        state = "value_led_down"
        prompt = "V2价值线下行、情绪中性：偏弱，不做多/不加仓"
    else:
        state = "neutral"
        prompt = "情绪与V2价值线都中性：等待；降低交易频率"
    v2 = {"low": round(v_low, 4) if v_low is not None else None,
          "mid": round(v_mid, 4) if v_mid is not None else None,
          "high": round(v_high, 4) if v_high is not None else None,
          "confidence": v_confidence, "v_state": v_state,
          "v_change_pct": round(v_change, 3) if v_change is not None else None,
          "price_position": price_position,
          "price_vs_v_mid_pct": round(price_vs_v_mid, 3) if price_vs_v_mid is not None else None,
          "components": parts, "weights": {k: round(v, 3) for k, v in weight_norm.items()},
          "whale_proxy": whale,
          "note": "V2=因子锚+大户累积成本代理的加权区间；不是真实价值；EMA360已降级为trend_anchor"}
    return {
        "e_line": round(e_line, 4), "e_state": e_state,
        "e_slope": e_slope, "e_direction": e_direction,
        "entry_grade": entry_grade, "entry_grade_reason": entry_grade_reason,
        "short_entry_grade": short_grade, "short_entry_grade_reason": short_reason,
        "short_entry_market_state": {"trend": trend_state, "wave": wave_state, "web_state": web_state,
                                "intraday_confirm": intraday_confirm},
        "components": {k: (round(float(v), 4) if v is not None else None) for k, v in features.items()},
        "confidence": confidence, "missing": [k for k, v in features.items() if v is None],
        "v2": v2,
        "trend_anchor": {"ema_period": value_ema_period,
                         "value": round(trend_anchor_value, 4) if trend_anchor_value else None,
                         "slope_pct_per_20bars": round(trend_slope, 3) if trend_slope is not None else None,
                         "state": trend_anchor_state, "note": "EMA360慢趋势锚，不是价值"},
        "web": {k: (round(v, 4) if isinstance(v, float) else v) for k, v in web.items()},
        "state": state, "prompt": prompt,
        "raw_evidence": {"taker": taker, "oi_change": oi_chg, "funding_rate": funding_rate,
                         "top_pos": top_pos, "top_acct": top_acct, "global": glob, "depth_imbalance": depth_imb},
    }

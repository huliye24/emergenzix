"""Iron Horizon market command: intel -> trace verification -> levels/momentum -> plan -> risk.

Research only: produces a report and a proposed plan; it never places orders.

Pipeline (the repository's five-step method):

1. **Intelligence** — Iron Horizon events (news / filings) plus a structural
   calendar (e.g. BTC halving) are scored with direction, source weight,
   category weight and an age decay. Long-lived items (lock-up expiry, halving
   cycle) live in the calendar rather than the news stream.
2. **Trace verification** — 15m perpetual/spot taker flow, OI change, top
   long/short position ratio and funding produce a fund-flow score. Intel is
   "verified" when its sign agrees with the flow, "contradicted" otherwise;
   fund flow wins.
3. **Resistance and momentum** — nearest support/resistance from swing levels,
   volume nodes and latest accepted web nodes; momentum from price, taker flow,
   OI and funding; "least-resistance side" from momentum plus room to each side.
4. **Position management** — direction, conviction, risk-based size, stop from
   the web node +/- lambda * V4h (ATR fallback), locked-profit D+ adds only.
5. **Risk control** — fresh data, stop distance, gross leverage, available
   margin, stop coverage, duplicate-order and reconciliation checks; all must
   pass before a plan is allowed to become an order.
"""

from __future__ import annotations

import argparse
import json
import math
import re
import sys
from collections import defaultdict
from datetime import UTC, datetime, timedelta
from pathlib import Path
from typing import Any, Mapping, Sequence

from .four_hour_roll import _atr, load_klines
from .trace_web_4h import load_trace_bars, slice_klines, web_sequences

DEFAULT_EQUITY = 68.45
SOURCE_WEIGHT = {
    "sec_submissions": 0.55, "yahoo_rss": 0.40, "google_news_rss": 0.38,
    "coindesk_rss": 0.40, "prnewswire_rss": 0.45, "seekingalpha_rss": 0.32,
}
CATEGORY_WEIGHT = {"LEADING": 1.0, "COINCIDENT": 0.8, "LAGGING": 0.5, "UNCLASSIFIED": 0.4}
TOPIC_BIAS = {
    "HBM": 0.12, "DRAM": 0.05, "NAND": 0.05, "MEMORY_PRICING": 0.06,
    "CAPEX": 0.04, "CAPACITY": 0.03, "DEMAND": 0.08, "GUIDANCE": 0.03,
    "EARNINGS": 0.0, "POLICY": -0.10, "DEAL": 0.08, "CAPITAL_RETURN": 0.06,
    "OWNERSHIP": 0.0, "SUPPLY": 0.0, "AI_DEMAND": 0.08, "PRODUCT": 0.06,
    "COMPETITION": -0.02, "ANALYST": 0.0, "LEGAL": -0.08,
    "FINANCING": -0.04, "INSIDER": 0.0,
}
FORM_BIAS = {
    "144": -0.06, "S-1": -0.08, "S-3": -0.05, "S-3ASR": -0.05, "424B3": -0.04,
}
KEYWORD_RULES: tuple[tuple[str, int, float], ...] = (
    (
        r"\b(hack\w*|exploit\w*|breach\w*|stolen|drain(?:ed|s)?|vulnerab\w*|"
        r"rug ?pull|depeg\w*|halt\w*|outage|ban\w*|probe|investigation|lawsuit\w*|"
        r"settlement|bankrupt\w*|default\w*|miss(?:es|ed)?|downgrade\w*|"
        r"lock[- ]?up|lockup|unlock\w*|dilut\w*|offering|tariff\w*|sanction\w*|"
        r"rate hike|hike[sd]?\b|hawkish|war\b|fraud|sec probe|insolven\w*|"
        r"security flaw|private key|phishing|drained)\b",
        -1, 0.10,
    ),
    (
        r"\b(approv\w*|etf\b|inflow\w*|adopt\w*|partnership\w*|beat[s]?\b|"
        r"raises? (?:guidance|forecast|outlook)|upgrade\w*|record (?:high|revenue|profit|sales)|"
        r"buyback\w*|dividend\w*|rate cut|cuts? rates|dovish|halving|wins?\b|"
        r"award\w*|deal\b|surge\w*|squeeze)\b",
        1, 0.10,
    ),
)
DEFAULT_STRUCTURAL = (
    {
        "ticker": "BTC", "date": "2024-04-20", "title": "BTC fourth halving (issuance cut)",
        "direction": 1, "weight": 0.25, "half_life_days": 365, "note": "confirmed",
    },
    {
        "ticker": "BTC", "date": "2028-04-15", "title": "BTC fifth halving (estimated)",
        "direction": 1, "weight": 0.10, "half_life_days": 365, "note": "estimated window",
    },
)

SYMBOL_STEP = {"BTCUSDT": 0.001, "ETHUSDT": 0.001}
HALF_LIFE_NEWS_DAYS = 4.0
NOISE_FLOOR = 0.30


def _parse_ts(value: Any) -> datetime | None:
    if not value:
        return None
    text = str(value).strip()
    if text.endswith("Z"):
        text = text[:-1] + "+00:00"
    try:
        parsed = datetime.fromisoformat(text)
    except ValueError:
        return None
    if parsed.tzinfo is None:
        parsed = parsed.replace(tzinfo=UTC)
    return parsed.astimezone(UTC)


def _clip(value: float, low: float = -1.0, high: float = 1.0) -> float:
    return max(low, min(high, value))


def _text_score(event: Mapping[str, Any]) -> float:
    text = f"{event.get('title') or ''} {event.get('summary') or ''}".lower()
    score = 0.0
    for pattern, direction, weight in KEYWORD_RULES:
        if re.search(pattern, text):
            score += direction * weight
    for topic in event.get("topics") or []:
        score += TOPIC_BIAS.get(str(topic).upper(), 0.0)
    form = event.get("form")
    if form:
        score += FORM_BIAS.get(str(form).upper(), 0.0)
    return _clip(score, -0.35, 0.35)


def filter_events(
    rows: Sequence[Mapping[str, Any]], now: datetime, days: int = 14,
) -> list[dict[str, Any]]:
    """Filter by publish window and dedupe on event id (newest copy wins)."""
    if days < 1:
        raise ValueError("intel days must be positive")
    cutoff = now - timedelta(days=days)
    kept: dict[str, dict[str, Any]] = {}
    for row in rows:
        published = _parse_ts(row.get("published_at"))
        if published is None or published < cutoff or published > now + timedelta(hours=6):
            continue
        kept[str(row.get("event_id"))] = dict(row)
    return sorted(kept.values(), key=lambda row: str(row.get("published_at")))


def load_events(events_dir: Path, now: datetime, days: int = 14) -> list[dict[str, Any]]:
    rows: list[dict[str, Any]] = []
    for path in sorted(Path(events_dir).glob("events-*.jsonl")):
        for line in path.read_text(encoding="utf-8").splitlines():
            if not line.strip():
                continue
            try:
                row = json.loads(line)
            except json.JSONDecodeError:
                continue
            if isinstance(row, dict):
                rows.append(row)
    return filter_events(rows, now, days)


def load_calendar(path: Path | None) -> list[dict[str, Any]]:
    if path is None:
        return []
    payload = json.loads(Path(path).read_text(encoding="utf-8"))
    if not isinstance(payload, list):
        raise ValueError("calendar must be a JSON list")
    return payload


def score_intel(
    events: Sequence[Mapping[str, Any]], ticker: str, now: datetime,
    *, half_life_days: float = HALF_LIFE_NEWS_DAYS,
) -> dict[str, Any]:
    items: list[dict[str, Any]] = []
    for event in events:
        if ticker not in (event.get("tickers") or []):
            continue
        relevance = float(event.get("relevance") or 0)
        if relevance < NOISE_FLOOR:
            continue
        score = _text_score(event)
        if score == 0:
            continue
        published = _parse_ts(event.get("published_at"))
        if published is None:
            continue
        age_days = max(0.0, (now - published).total_seconds() / 86400)
        decay = 0.5 ** (age_days / half_life_days)
        weight = (
            relevance
            * SOURCE_WEIGHT.get(str(event.get("source")), 0.35)
            * CATEGORY_WEIGHT.get(str(event.get("category")), 0.5)
            * decay
        )
        contribution = weight * score
        items.append({
            "title": str(event.get("title") or "")[:140],
            "source": event.get("source"),
            "category": event.get("category"),
            "topics": event.get("topics") or [],
            "published_at": event.get("published_at"),
            "age_hours": round(age_days * 24, 1),
            "direction": 1 if score > 0 else -1,
            "contribution": round(contribution, 5),
        })
    items.sort(key=lambda item: -abs(item["contribution"]))
    net = sum(item["contribution"] for item in items)
    return {
        "score": round(math.tanh(net * 6), 4),
        "raw": round(net, 5),
        "direction": 1 if net > 0.002 else (-1 if net < -0.002 else 0),
        "items": items[:8],
        "count": len(items),
    }


def score_structural(
    calendar: Sequence[Mapping[str, Any]], ticker: str, now: datetime,
) -> dict[str, Any]:
    items: list[dict[str, Any]] = []
    for entry in list(DEFAULT_STRUCTURAL) + list(calendar):
        if str(entry.get("ticker", "")).upper() != ticker:
            continue
        date = _parse_ts(entry.get("date"))
        if date is None:
            continue
        age_days = abs((now - date).total_seconds()) / 86400
        half_life = float(entry.get("half_life_days") or 365)
        decay = 0.5 ** (age_days / half_life)
        contribution = float(entry.get("direction") or 0) * float(entry.get("weight") or 0) * decay
        items.append({
            "title": entry.get("title"),
            "date": entry.get("date"),
            "note": entry.get("note"),
            "direction": int(entry.get("direction") or 0),
            "contribution": round(contribution, 5),
        })
    net = sum(item["contribution"] for item in items)
    return {
        "score": round(math.tanh(net * 3), 4),
        "raw": round(net, 5),
        "items": items,
        "pending": [
            entry.get("title") for entry in calendar
            if str(entry.get("ticker", "")).upper() == ticker and not entry.get("date")
        ],
    }


def _window(rows: Sequence[Mapping[str, Any]], count: int) -> list[Mapping[str, Any]]:
    return list(rows[-count:])


def _taker_net(rows: Sequence[Mapping[str, Any]], buy: str, sell: str) -> float:
    buys = sum(float(row.get(buy) or 0) for row in rows)
    sells = sum(float(row.get(sell) or 0) for row in rows)
    return (buys - sells) / (buys + sells) if buys + sells > 0 else 0.0


def _score_window(window: Sequence[Mapping[str, Any]]) -> dict[str, Any]:
    def ret(window_: Sequence[Mapping[str, Any]]) -> float:
        return (float(window_[-1]["close"]) / float(window_[0]["open"]) - 1) * 100

    def oi_change(window_: Sequence[Mapping[str, Any]]) -> float:
        first = float(window_[0]["open_interest"])
        return (float(window_[-1]["open_interest"]) / first - 1) * 100 if first > 0 else 0.0

    perp_net = _taker_net(window, "perp_taker_buy_quote", "perp_taker_sell_quote")
    spot_net = _taker_net(window, "spot_taker_buy_quote", "spot_taker_sell_quote")
    oi = oi_change(window)
    price_return = ret(window)
    top_now = float(window[-1].get("top_position_long_short_ratio") or 0)
    top_prev = float(window[0].get("top_position_long_short_ratio") or top_now)
    top_delta = top_now - top_prev
    funding_pct = sum(float(row.get("funding_rate") or 0) for row in window) / len(window) * 100
    taker_score = math.tanh(15.0 * (0.65 * perp_net + 0.35 * spot_net))
    oi_score = math.copysign(math.tanh(abs(oi) / 3.0), price_return if price_return else 1.0)
    top_score = math.tanh(top_delta / 0.4)
    price_score = math.tanh(price_return / 2.5)
    funding_score = -math.tanh(funding_pct / 0.05)
    flow_score = _clip(0.35 * taker_score + 0.25 * oi_score + 0.20 * top_score + 0.20 * price_score)
    momentum_score = _clip(
        0.45 * taker_score + 0.25 * price_score + 0.15 * oi_score + 0.15 * funding_score
    )
    return {
        "window": {
            "perp_taker_net": round(perp_net, 5), "spot_taker_net": round(spot_net, 5),
            "oi_change_pct": round(oi, 3), "price_return_pct": round(price_return, 3),
            "top_position_ratio": round(top_now, 4),
            "top_position_delta": round(top_delta, 4),
            "funding_pct_per_8h": round(funding_pct, 5),
        },
        "components": {
            "taker": round(taker_score, 4), "oi": round(oi_score, 4),
            "top_position": round(top_score, 4), "price": round(price_score, 4),
            "funding": round(funding_score, 4),
        },
        "flow_score": round(flow_score, 4),
        "momentum_score": round(momentum_score, 4),
    }


def trace_metrics(rows: Sequence[Mapping[str, Any]], now: datetime) -> dict[str, Any]:
    if len(rows) < 300:
        raise ValueError("trace history is too short for the 24h window")
    last = rows[-1]
    w24 = _window(rows, 96)
    w72 = _window(rows, 288)
    s24 = _score_window(w24)
    s72 = _score_window(w72)

    def ret_since(start_value: float) -> float:
        return (float(last["close"]) / start_value - 1) * 100

    ret_7d = (
        (float(last["close"]) / float(rows[-672]["open"]) - 1) * 100
        if len(rows) >= 672 else float(s24["window"]["price_return_pct"])
    )
    ret_29d = ret_since(float(rows[0]["open"]))
    if ret_29d <= -8 or (ret_7d <= -3 and ret_29d < 0):
        regime = "down"
    elif ret_29d >= 8 or (ret_7d >= 3 and ret_29d > 0):
        regime = "up"
    else:
        regime = "range"
    return {
        "price": round(float(last["close"]), 4),
        "age_minutes": round((now - datetime.fromtimestamp(int(last["close_ms"]) / 1000, tz=UTC))
                             .total_seconds() / 60, 1),
        "window_24h": s24["window"],
        "window_72h": s72["window"],
        "window_7d": {"price_return_pct": round(ret_7d, 3)},
        "window_29d": {"price_return_pct": round(ret_29d, 3)},
        "components": s24["components"],
        "flow_score": s24["flow_score"],
        "flow_score_72h": s72["flow_score"],
        "momentum_score": s24["momentum_score"],
        "momentum_score_72h": s72["momentum_score"],
        "regime": regime,
    }


def level_map(
    rows: Sequence[Mapping[str, Any]], klines: Sequence[Sequence[float]], now: datetime,
) -> dict[str, Any]:
    price = float(rows[-1]["close"])
    step = round(price * 0.0025, 2) or 1.0
    profile: dict[float, float] = defaultdict(float)
    for row in rows:
        bucket = round(float(row["close"]) / step) * step
        profile[bucket] += float(row.get("quote_volume") or 0)
    nodes = sorted(profile.items(), key=lambda kv: -kv[1])
    up_accept, up_done = web_sequences(rows, 1)
    down_accept, down_done = web_sequences(rows, -1)
    latest_support = max(
        (dict(record) for record in up_done if record["outcome"] == "ACCEPTED_SUPPORT"),
        key=lambda record: record["available_ms"], default=None,
    )
    latest_resistance = max(
        (dict(record) for record in down_done if record["outcome"] == "ACCEPTED_RESISTANCE"),
        key=lambda record: record["available_ms"], default=None,
    )
    w3 = rows[-288:]
    w7 = rows[-672:]
    resistance_levels = {
        "3d_high": max(float(row["high"]) for row in w3),
        "7d_high": max(float(row["high"]) for row in w7),
        "29d_high": max(float(row["high"]) for row in rows),
        "web_resistance": (
            float(latest_resistance["resistance"]) if latest_resistance else None
        ),
    }
    support_levels = {
        "3d_low": min(float(row["low"]) for row in w3),
        "7d_low": min(float(row["low"]) for row in w7),
        "29d_low": min(float(row["low"]) for row in rows),
        "web_support": float(latest_support["support"]) if latest_support else None,
    }
    resistances = [value for value in resistance_levels.values() if value and value > price * 1.001]
    supports = [value for value in support_levels.values() if value and value < price * 0.999]
    volume_above = [b for b, _ in nodes if b > price * 1.001][:3]
    volume_below = [b for b, _ in nodes if b < price * 0.999][:3]
    nearest_resistance = min(resistances + volume_above) if (resistances or volume_above) else None
    nearest_support = max(supports + volume_below) if (supports or volume_below) else None
    vol = statistics_median_vol(klines)
    return {
        "price": round(price, 4),
        "nearest_resistance": nearest_resistance,
        "nearest_support": nearest_support,
        "resistance_gap_pct": round((nearest_resistance / price - 1) * 100, 2) if nearest_resistance else None,
        "support_gap_pct": round((price - nearest_support) / price * 100, 2) if nearest_support else None,
        "resistance_levels": resistance_levels,
        "support_levels": support_levels,
        "volume_nodes": [{"price": round(b, 2), "quote_volume_usdt": round(v, 0)} for b, v in nodes[:5]],
        "volume_above": volume_above,
        "volume_below": volume_below,
        "web": {
            "latest_support": latest_support["support"] if latest_support else None,
            "latest_support_age_h": (
                round((now - datetime.fromtimestamp(
                    latest_support["available_ms"] / 1000, tz=UTC)).total_seconds() / 3600, 1)
                if latest_support else None
            ),
            "latest_resistance": latest_resistance["resistance"] if latest_resistance else None,
            "latest_resistance_age_h": (
                round((now - datetime.fromtimestamp(
                    latest_resistance["available_ms"] / 1000, tz=UTC)).total_seconds() / 3600, 1)
                if latest_resistance else None
            ),
            "outcomes": _count_outcomes(up_done + down_done),
        },
        "v4h_pct": round(vol * 100, 3),
    }


def statistics_median_vol(klines: Sequence[Sequence[float]]) -> float:
    values: list[float] = []
    for index in range(max(1, len(klines) - 6), len(klines)):
        previous = float(klines[index - 1][4])
        if previous > 0:
            values.append((float(klines[index][2]) - float(klines[index][3])) / previous)
    values.sort()
    if not values:
        return 0.0
    middle = len(values) // 2
    return values[middle] if len(values) % 2 else (values[middle - 1] + values[middle]) / 2


def _count_outcomes(records: Sequence[Mapping[str, Any]]) -> dict[str, int]:
    counts: dict[str, int] = {}
    for record in records:
        counts[record["outcome"]] = counts.get(record["outcome"], 0) + 1
    return counts


def agreement(
    intel: Mapping[str, Any], flow_score: float, momentum: float, flow_score_72: float = 0.0,
) -> dict[str, Any]:
    intel_score = abs(float(intel.get("score") or 0))
    intel_dir = int(intel.get("direction") or 0) if intel_score >= 0.15 else 0
    flow_dir = 1 if flow_score > 0.15 else (-1 if flow_score < -0.15 else 0)
    mom_dir = 1 if momentum > 0.10 else (-1 if momentum < -0.10 else 0)
    flow72_dir = 1 if flow_score_72 > 0.15 else (-1 if flow_score_72 < -0.15 else 0)
    timeframe_conflict = bool(flow_dir and flow72_dir and flow_dir != flow72_dir)
    if intel_dir == 0 or flow_dir == 0:
        status = "unverified"
    elif intel_dir != flow_dir:
        status = "contradicted"
    elif timeframe_conflict:
        status = "conflicted"
    else:
        status = "verified"
    notes = {
        "verified": "fund flow and intel agree on both 24h and 72h",
        "unverified": "intel is weak or the flow is flat; no confirmation",
        "contradicted": "fund flow contradicts intelligence; trust the flow",
        "conflicted": "intel agrees with 24h flow but 72h flow disagrees",
    }
    return {
        "intel_direction": intel_dir, "flow_direction": flow_dir,
        "flow_72h_direction": flow72_dir, "momentum_direction": mom_dir,
        "intel_significant": intel_score >= 0.15,
        "timeframe_conflict": timeframe_conflict,
        "status": status,
        "momentum_aligned": bool(flow_dir and mom_dir and flow_dir == mom_dir),
        "note": notes[status] + (
            "; 24h and 72h flow disagree"
            if timeframe_conflict and status != "conflicted" else ""
        ),
    }


def make_plan(
    symbol: str, *, levels: Mapping[str, Any], metrics: Mapping[str, Any],
    intel: Mapping[str, Any], structural: Mapping[str, Any], klines: Sequence[Sequence[float]],
    equity: float, account: Mapping[str, Any] | None,
) -> dict[str, Any]:
    flow = float(metrics["flow_score"])
    flow_72 = float(metrics.get("flow_score_72h") or 0.0)
    momentum = float(metrics["momentum_score"])
    regime = str(metrics.get("regime") or "range")
    intel_score = float(intel.get("score") or 0.0)
    combined = _clip(0.45 * flow + 0.20 * flow_72 + 0.25 * momentum + 0.10 * intel_score)
    side = 1 if combined >= 0.15 else (-1 if combined <= -0.15 else 0)
    agree = agreement(intel, flow, momentum, flow_72)
    counter_trend = (side > 0 and regime == "down") or (side < 0 and regime == "up")
    web = levels.get("web") or {}
    support = web.get("latest_support")
    resistance = web.get("latest_resistance")
    atr = _atr(klines, 14)
    atr_value = float(atr[-1]) if atr and atr[-1] is not None else 0.0
    vol = float(levels.get("v4h_pct") or 0.0) / 100
    price = float(levels["price"])

    reasons: list[str] = []
    conviction = "none"
    if side == 0:
        reasons.append("combined score is inside the flat zone")
    else:
        has_web = bool(support if side > 0 else resistance)
        momentum_ok = agree["momentum_aligned"]
        if (
            agree["status"] == "verified" and momentum_ok and has_web
            and combined >= 0.35 and not counter_trend
        ):
            conviction = "high"
        elif agree["status"] != "contradicted" and momentum_ok and has_web:
            conviction = "medium"
            if counter_trend:
                reasons.append(f"counter-trend tactical: regime is {regime}")
            if agree["status"] == "conflicted":
                reasons.append("24h and 72h flow disagree")
        else:
            if agree["status"] == "contradicted":
                reasons.append("intel contradicted by flow")
            if not momentum_ok:
                reasons.append("momentum does not confirm the flow")
            if not has_web:
                reasons.append("no fresh web node for this side")
            side = 0
            conviction = "none"
    if side > 0:
        anchor = support if support else price * (1 - 3 * atr_value / price if price else 0.97)
        stop = float(anchor) * (1 - vol) if support else float(anchor) - 3 * atr_value
        target = levels.get("nearest_resistance")
    else:
        anchor = resistance if resistance else price * (1 + 3 * atr_value / price if price else 1.03)
        stop = float(anchor) * (1 + vol) if resistance else float(anchor) + 3 * atr_value
        target = levels.get("nearest_support")
    stop_distance = abs(price - stop) / price if price else 0.0
    risk_fraction = 0.01 if conviction == "high" else (0.005 if conviction == "medium" else 0.0)
    if conviction == "medium" and counter_trend:
        risk_fraction = 0.0025
    risk_amount = equity * risk_fraction
    cost_rate = 0.0007
    notional = risk_amount / (stop_distance + 2 * cost_rate) if risk_amount and stop_distance else 0.0
    gross_now = 0.0
    if account:
        gross_now = sum(
            abs(float(position.get("amt") or 0)) * float(position.get("mark") or 0)
            for position in account.get("positions", [])
        )
    cap_notional = max(0.0, 3.0 * equity - gross_now)
    if account and cap_notional <= 0 and side:
        reasons.append(f"gross leverage cap reached: gross={gross_now:.2f} USDT vs cap 3x equity")
    notional = min(notional, cap_notional)
    step = SYMBOL_STEP.get(symbol, 0.001)
    qty = math.floor(notional / price / step) * step if price and notional else 0.0
    if side and notional > 0 and qty * price < 50.0:
        reasons.append("size below the 50 USDT venue minimum after caps")
        qty = 0.0
    notional = qty * price
    plan: dict[str, Any] = {
        "symbol": symbol,
        "combined_score": round(combined, 4),
        "regime": regime,
        "counter_trend": bool(counter_trend),
        "bias": "long" if side > 0 else ("short" if side < 0 else "flat"),
        "conviction": conviction if side else "none",
        "entry_reference": round(price, 4),
        "stop_price": round(stop, 4) if side else None,
        "stop_distance_pct": round(stop_distance * 100, 3) if side else None,
        "target_reference": target,
        "risk_fraction_pct": round(risk_fraction * 100, 3),
        "risk_amount_usdt": round(risk_amount, 3),
        "notional_cap_usdt": round(cap_notional, 2),
        "suggested_notional_usdt": round(notional, 2) if side else 0.0,
        "suggested_qty": round(qty, 6) if side else 0.0,
        "leverage_implicit": round(notional / equity, 3) if equity and notional else 0.0,
        "adds": "D+ only with a fresh accepted web node, locked profit > open risk, "
                "price >= 1.5xATR beyond last add, max 6 tranches",
        "exit": "stop at web node +/- V4h; campaign drawdown 8%; opposite accepted web node exits",
        "reasons": reasons,
        "agreement": agree,
    }
    return plan


def account_risk(account: Mapping[str, Any] | None, equity: float) -> dict[str, Any]:
    if not account:
        return {"provided": False}
    positions = [
        p for p in account.get("positions", [])
        if abs(float(p.get("amt") or 0)) > 0
    ]
    gross = sum(abs(float(p["amt"])) * float(p["mark"]) for p in positions)
    stops_by_symbol: dict[str, float] = defaultdict(float)
    for order in account.get("algo_orders", []):
        if str(order.get("type", "")).upper().startswith("STOP"):
            stops_by_symbol[str(order.get("symbol"))] += abs(float(order.get("qty") or 0))
    coverage = {}
    for position in positions:
        symbol = str(position["symbol"])
        size = abs(float(position["amt"]))
        coverage[symbol] = round(stops_by_symbol.get(symbol, 0.0) / size, 3) if size else None
    checks = [
        {"check": "gross_leverage_le_3x", "ok": gross <= 3.0 * equity,
         "detail": f"gross={gross:.2f} USDT, equity={equity:.2f} USDT, "
                   f"leverage={gross / equity:.2f}x" if equity else "no equity"},
        {"check": "available_margin_ge_20pct",
         "ok": float(account.get("available") or 0) >= 0.2 * equity,
         "detail": f"available={account.get('available')} USDT"},
        {"check": "every_position_has_stop",
         "ok": all(v is not None and v > 0 for v in coverage.values()),
         "detail": f"stop coverage={coverage}"},
        {"check": "stop_qty_matches_position_10pct",
         "ok": all(v is not None and 0.9 <= v <= 1.1 for v in coverage.values()),
         "detail": f"stop qty / position size={coverage}"},
    ]
    return {
        "provided": True,
        "wallet": account.get("wallet"),
        "available": account.get("available"),
        "unrealized": account.get("unrealized"),
        "gross_notional": round(gross, 2),
        "gross_leverage": round(gross / equity, 3) if equity else None,
        "positions": positions,
        "stop_coverage": coverage,
        "checks": checks,
    }


def build_report(
    *, trace_dir: Path, events_dir: Path, kline_dir: Path,
    symbols: Sequence[str] = ("BTCUSDT", "ETHUSDT"),
    account: Mapping[str, Any] | None = None,
    calendar: Sequence[Mapping[str, Any]] = (),
    equity: float | None = None,
    intel_days: int = 14,
    now: datetime | None = None,
) -> dict[str, Any]:
    now = now or datetime.now(UTC)
    if equity is None:
        equity = float(account.get("wallet") or DEFAULT_EQUITY) if account else DEFAULT_EQUITY
    events = load_events(events_dir, now, days=intel_days)
    tickers = [symbol.replace("USDT", "") for symbol in symbols]
    report: dict[str, Any] = {
        "generated_at": now.isoformat(),
        "research_only": True,
        "order_permission": False,
        "equity": equity,
        "intel_days": intel_days,
        "events_count": len(events),
        "symbols": {},
        "intel_only": {},
        "account": account_risk(account, equity),
        "risk_rules": {
            "default_paper": True,
            "risk_per_trade_pct": "1.0 high / 0.5 medium",
            "max_gross_cap_per_new_plan": "3x equity",
            "campaign_drawdown_pct": 8,
            "max_adds": 6,
            "stale_data_block_minutes": 45,
            "no_adds_when_gross_over_cap": True,
        },
    }
    for ticker in ("MU", "SHAZ", "AMD", "BTC", "ETH"):
        if ticker not in tickers:
            report["intel_only"][ticker] = {
                "news": score_intel(events, ticker, now),
                "structural": score_structural(calendar, ticker, now),
            }
    for symbol, ticker in zip(symbols, tickers):
        rows = load_trace_bars(trace_dir, symbol)
        klines = slice_klines(rows, load_klines(Path(kline_dir) / f"{symbol}-4h.json"))
        metrics = trace_metrics(rows, now)
        levels = level_map(rows, klines, now)
        intel = score_intel(events, ticker, now)
        structural = score_structural(calendar, ticker, now)
        report["symbols"][symbol] = {
            "intel": intel,
            "structural": structural,
            "trace": metrics,
            "levels": levels,
            "plan": make_plan(
                symbol, levels=levels, metrics=metrics, intel=intel,
                structural=structural, klines=klines, equity=equity, account=account,
            ),
        }
    return report


def render_markdown(report: Mapping[str, Any]) -> str:
    lines = [
        "# Iron Horizon Market Command",
        "",
        f"生成时间：{report['generated_at']}　权益：{report['equity']} USDT　"
        "**研究输出，不自动下单**",
        "",
    ]
    for symbol, block in report["symbols"].items():
        trace = block["trace"]
        levels = block["levels"]
        plan = block["plan"]
        intel = block["intel"]
        structural = block["structural"]
        lines += [
            f"## {symbol}",
            "",
            f"- 情报新闻分：**{intel['score']:+.3f}**（方向 {intel['direction']}，{intel['count']} 条）；"
            f"结构分：**{structural['score']:+.3f}**",
            f"- 资金验证：flow {trace['flow_score']:+.3f}（72h {trace.get('flow_score_72h', 0):+.3f}）"
            f" / momentum {trace['momentum_score']:+.3f} → "
            f"**{plan['agreement']['status']}**（{plan['agreement']['note']}）",
            f"- 周期：**{trace.get('regime')}**（7d {trace['window_7d']['price_return_pct']:+.2f}% / "
            f"29d {trace['window_29d']['price_return_pct']:+.2f}%）",
            f"- 最近 24h：永续主动净流 {trace['window_24h']['perp_taker_net']:+.4f}，"
            f"现货净流 {trace['window_24h']['spot_taker_net']:+.4f}，"
            f"OI {trace['window_24h']['oi_change_pct']:+.2f}%，"
            f"价格 {trace['window_24h']['price_return_pct']:+.2f}%，"
            f"大户持仓多空比 {trace['window_24h']['top_position_ratio']:.2f}"
            f"（Δ {trace['window_24h']['top_position_delta']:+.3f}）",
            f"- 价格 {levels['price']}；最近阻力 {levels['nearest_resistance']}"
            f"（+{levels['resistance_gap_pct']}%），最近支撑 {levels['nearest_support']}"
            f"（−{levels['support_gap_pct']}%）；4h 中位振幅 {levels['v4h_pct']}%",
            f"- 蛛网：最近接受支撑 {levels['web']['latest_support']}，"
            f"最近接受阻力 {levels['web']['latest_resistance']}",
            f"- 计划：**{plan['bias']}**，信心 {plan['conviction']}，入场参考 {plan['entry_reference']}，"
            f"止损 {plan['stop_price']}（{plan['stop_distance_pct']}%），"
            f"风险 {plan['risk_amount_usdt']} USDT，建议名义 {plan['suggested_notional_usdt']} USDT"
            f"（{plan['suggested_qty']} 币，≈{plan['leverage_implicit']}×），目标参考 {plan['target_reference']}",
            f"- 加仓：{plan['adds']}",
            f"- 退出：{plan['exit']}",
        ]
        if plan["reasons"]:
            lines.append(f"- 限制：{'；'.join(plan['reasons'])}")
        if intel["items"]:
            lines += ["", "情报明细（按贡献排序）：", "", "| 时间 | 来源 | 方向 | 贡献 | 标题 |", "|---|---|---|---|---|"]
            for item in intel["items"][:5]:
                lines.append(
                    f"| {item['published_at']} | {item['source']} | {item['direction']:+d} | "
                    f"{item['contribution']:+.4f} | {item['title']} |"
                )
        lines.append("")
    if report.get("intel_only"):
        lines += ["## 其他标的（仅情报，无痕迹数据）", ""]
        for ticker, block in report["intel_only"].items():
            news = block["news"]
            structural = block.get("structural") or {}
            lines.append(
                f"- **{ticker}**：新闻分 {news['score']:+.3f}（{news['count']} 条）；"
                f"结构分 {structural.get('score', 0):+.3f}"
            )
            for item in structural.get("items", []):
                lines.append(f"  - 结构：{item.get('date')} {item.get('title')} "
                             f"({item.get('contribution'):+.3f})")
            if structural.get("pending"):
                lines.append(f"  - 待补日期：{', '.join(structural['pending'])}")
            for item in news["items"][:3]:
                lines.append(f"  - {item['published_at']} [{item['source']}] {item['direction']:+d} "
                             f"({item['contribution']:+.4f}) {item['title']}")
        lines.append("")
    account = report.get("account") or {}
    if account.get("provided"):
        lines += [
            "## 账户与风控", "",
            f"- 钱包 {account['wallet']} USDT，可用 {account['available']} USDT，"
            f"毛名义 {account['gross_notional']} USDT（{account['gross_leverage']}×）",
            f"- 止损覆盖：{account['stop_coverage']}",
        ]
        for check in account["checks"]:
            lines.append(f"- [{'通过' if check['ok'] else '未通过'}] {check['check']}：{check['detail']}")
        lines.append("")
    else:
        lines += ["## 账户与风控", "", "- 未提供账户快照（--account-json），账户级检查未执行。", ""]
    lines += ["## 规则", "", "```json", json.dumps(report["risk_rules"], ensure_ascii=False, indent=1), "```"]
    return "\n".join(lines)


def parse_args(argv: Sequence[str] | None = None) -> argparse.Namespace:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--trace-dir", type=Path, required=True)
    parser.add_argument("--events-dir", type=Path, required=True)
    parser.add_argument("--kline-dir", type=Path, required=True)
    parser.add_argument("--output-dir", type=Path, required=True)
    parser.add_argument("--symbols", default="BTCUSDT,ETHUSDT")
    parser.add_argument("--account-json", type=Path, default=None)
    parser.add_argument("--calendar", type=Path, default=None)
    parser.add_argument("--equity", type=float, default=None)
    parser.add_argument("--intel-days", type=int, default=14)
    parser.add_argument("--now", default=None)
    return parser.parse_args(argv)


def main(argv: Sequence[str] | None = None) -> int:
    if hasattr(sys.stdout, "reconfigure"):
        try:
            sys.stdout.reconfigure(encoding="utf-8")
        except (ValueError, OSError):
            pass
    args = parse_args(argv)
    symbols = [item.strip() for item in args.symbols.split(",") if item.strip()]
    account = (
        json.loads(args.account_json.read_text(encoding="utf-8"))
        if args.account_json else None
    )
    calendar = load_calendar(args.calendar)
    now = _parse_ts(args.now) if args.now else None
    report = build_report(
        trace_dir=args.trace_dir, events_dir=args.events_dir, kline_dir=args.kline_dir,
        symbols=symbols, account=account, calendar=calendar, equity=args.equity,
        intel_days=args.intel_days, now=now,
    )
    args.output_dir.mkdir(parents=True, exist_ok=True)
    markdown = render_markdown(report)
    (args.output_dir / "market-command-report.json").write_text(
        json.dumps(report, indent=1, ensure_ascii=False), encoding="utf-8",
    )
    (args.output_dir / "market-command-report.md").write_text(markdown, encoding="utf-8")
    print(markdown)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())

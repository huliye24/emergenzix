"""H1 long-horizon trend research harness (pure, deterministic, no orders).

No 15m/5m, no model, no early fixed TP. All bars are assumed closed and sorted.
"""
from __future__ import annotations

from bisect import bisect_right
from dataclasses import dataclass
from typing import Any

import random

H4_MS = 4 * 3600 * 1000
D1_MS = 24 * 3600 * 1000


@dataclass(frozen=True)
class LongTermConfig:
    ema_period: int = 200
    slope_bars: int = 20
    threshold: float = 0.5
    donchian: int = 20
    atr_period: int = 14
    stop_atr: float = 2.0
    trail_atr: float = 2.5
    risk_pct: float = 2.0
    fee_bps: float = 7.0
    max_leverage: float = 10.0
    tail_max_loss_pct: float = 0.25
    gap_shock: float = 0.30
    initial_equity: float = 1000.0
    dev_fraction: float = 0.70
    exit_on_4h_flip: bool = True
    exit_on_1d_flip: bool = True
    bootstrap_seed: int = 17
    bootstrap_samples: int = 2000
    bootstrap_block: int = 10


def ema(vals: list[float], period: int) -> list[float]:
    if not vals or period <= 0:
        return []
    k = 2.0 / (period + 1.0)
    out = []
    e = vals[0]
    for v in vals:
        e = v * k + e * (1.0 - k)
        out.append(e)
    return out


def atr(rows: list[dict], period: int = 14) -> list[float]:
    out: list[float] = []
    trs: list[float] = []
    prev = None
    for r in rows:
        h, l, c = float(r["high"]), float(r["low"]), float(r["close"])
        tr = h - l if prev is None else max(h - l, abs(h - prev), abs(l - prev))
        trs.append(tr)
        out.append(sum(trs[-period:]) / min(len(trs), period))
        prev = c
    return out


def _trends(closes: list[float], cfg: LongTermConfig) -> list[str]:
    if len(closes) < max(cfg.ema_period, cfg.slope_bars + 1):
        return ["unknown"] * len(closes)
    e = ema(closes, cfg.ema_period)
    out = []
    need = max(cfg.ema_period, cfg.slope_bars + 1)
    for i in range(len(closes)):
        if i + 1 < need or e[i - cfg.slope_bars] == 0:
            out.append("unknown")
            continue
        slope = (e[i] - e[i - cfg.slope_bars]) / e[i - cfg.slope_bars] * 100.0
        out.append("up" if slope > cfg.threshold else ("down" if slope < -cfg.threshold else "range"))
    return out


def _bootstrap_ci(values: list[float], block: int, samples: int, seed: int) -> list[float] | None:
    if len(values) < block or len(values) < 2:
        return None
    rng = random.Random(seed)
    means = []
    n = len(values)
    for _ in range(samples):
        sample = []
        while len(sample) < n:
            start = rng.randrange(0, max(1, n - block + 1))
            sample.extend(values[start:start + block])
        means.append(sum(sample[:n]) / n)
    means.sort()
    return [round(means[int(0.025 * samples)], 6), round(means[int(0.975 * samples) - 1], 6)]


def _metrics(trades: list[dict], curve: list[dict], initial_equity: float,
             start_ts: int | None = None, end_ts: int | None = None) -> dict[str, Any]:
    ts = [t for t in trades if (start_ts is None or t["entry_ts"] >= start_ts) and
          (end_ts is None or t["entry_ts"] < end_ts)]
    rs = [float(t["r"]) for t in ts]
    wins = [x for x in rs if x > 0]
    losses = [x for x in rs if x < 0]
    pf = (sum(wins) / abs(sum(losses))) if losses and sum(losses) != 0 else (None if not losses else 999.0)
    eq = [c for c in curve if (start_ts is None or c["ts"] >= start_ts) and
          (end_ts is None or c["ts"] < end_ts)]
    if not eq:
        eq = curve
    # For a segment (OOS), the segment's first marked equity is its base;
    # otherwise the original initial equity is the base.
    base = eq[0]["equity"] if (start_ts is not None and eq) else initial_equity
    peak = base if start_ts is not None and eq else initial_equity
    max_dd = 0.0
    for c in eq:
        peak = max(peak, c["equity"])
        max_dd = max(max_dd, (peak - c["equity"]) / peak if peak else 0.0)
    final = eq[-1]["equity"] if eq else initial_equity
    days = ((eq[-1]["ts"] - eq[0]["ts"]) / 86400000.0) if len(eq) > 1 else 0.0
    cagr = ((final / base) ** (365.0 / days) - 1.0) if days > 0 and base > 0 and final > 0 else 0.0
    holds = [(t["exit_ts"] - t["entry_ts"]) / 86400000.0 for t in ts]
    return {
        "trades": len(ts), "wins": len(wins), "losses": len(losses),
        "expectancy_r": round(sum(rs) / len(rs), 6) if rs else 0.0,
        "expectancy_ci95": _bootstrap_ci(rs, 10, 2000, 17),
        "win_rate": round(len(wins) / len(ts), 4) if ts else 0.0,
        "profit_factor": round(pf, 4) if pf is not None else None,
        "avg_win_r": round(sum(wins) / len(wins), 6) if wins else 0.0,
        "avg_loss_r": round(sum(losses) / len(losses), 6) if losses else 0.0,
        "total_r": round(sum(rs), 6),
        "avg_hold_days": round(sum(holds) / len(holds), 4) if holds else 0.0,
        "max_hold_days": round(max(holds), 4) if holds else 0.0,
        "final_equity": round(final, 6),
        "cagr": round(cagr, 6),
        "max_drawdown": round(max_dd, 6),
        "fee_total": round(sum(t["fees"] for t in ts), 6),
        "funding_total": round(sum(t["funding"] for t in ts), 6),
        "turnover": round(sum(t["entry_notional"] + t["exit_notional"] for t in ts), 4),
        "max_win_r": round(max(rs), 6) if rs else 0.0,
        "max_loss_r": round(min(rs), 6) if rs else 0.0,
    }


def run_h1(h4: list[dict], d1: list[dict], funding: list[dict] | None = None,
           *, config: LongTermConfig | None = None, symbol: str = "BTCUSDT",
           split_ts: int | None = None) -> dict[str, Any]:
    c = config or LongTermConfig()
    h4 = sorted(h4, key=lambda r: int(r["t"]))
    d1 = sorted(d1, key=lambda r: int(r["t"]))
    if len(h4) < c.donchian + c.atr_period + 2:
        raise ValueError("not enough 4h history")
    h_closes = [float(r["close"]) for r in h4]
    d_closes = [float(r["close"]) for r in d1]
    h_tr = _trends(h_closes, c)
    d_tr = _trends(d_closes, c)
    h_atr = atr(h4, c.atr_period)
    d_close_times = [int(r["t"]) + D1_MS for r in d1]
    funding = sorted(funding or [], key=lambda r: int(r["t"]))
    f_times = [int(r["t"]) for r in funding]

    balance = c.initial_equity
    pending_entry: dict | None = None
    pending_exit: str | None = None
    position: dict | None = None
    trades: list[dict] = []
    curve: list[dict] = []

    def close_position(price: float, reason: str, ts: int) -> None:
        nonlocal balance, position
        p = position
        if p is None:
            return
        side = p["side"]
        gross = p["qty"] * (price - p["entry"]) if side == "LONG" else p["qty"] * (p["entry"] - price)
        exit_fee = price * p["qty"] * c.fee_bps / 10000.0
        net = gross - exit_fee - p["funding"] - p["entry_fee"]
        balance += gross - exit_fee - p["funding"]
        p["exit"] = price
        p["exit_ts"] = ts
        p["exit_reason"] = reason
        p["fees"] = p["entry_fee"] + exit_fee
        p["net"] = net
        p["r"] = net / p["risk_usd"] if p["risk_usd"] > 0 else 0.0
        p["exit_notional"] = price * p["qty"]
        trades.append(p)
        position = None

    def apply_funding(bar: dict, t_open: int, t_close: int) -> None:
        if position is None or not funding:
            return
        lo = bisect_right(f_times, t_open - 1)
        hi = bisect_right(f_times, t_close - 1)
        for x in funding[lo:hi]:
            rate = float(x["rate"])
            price = float(bar["open"])
            cost = position["qty"] * price * rate * (1.0 if position["side"] == "LONG" else -1.0)
            position["funding"] += cost

    for i, bar in enumerate(h4):
        t_open = int(bar["t"])
        t_close = t_open + H4_MS
        # execute a pending exit at this bar's open
        if pending_exit is not None and position is not None:
            close_position(float(bar["open"]), pending_exit, t_open)
            pending_exit = None
        # execute a pending entry at this bar's open
        if pending_entry is not None and position is None:
            fill = float(bar["open"])
            side = pending_entry["side"]
            stop_dist = pending_entry["stop_distance"]
            risk_usd = balance * c.risk_pct / 100.0
            qty = risk_usd / stop_dist if stop_dist > 0 else 0.0
            qty = min(qty, balance * c.max_leverage / fill if fill > 0 else 0.0)
            qty = min(qty, balance * c.tail_max_loss_pct / c.gap_shock / fill if fill > 0 else 0.0)
            if qty > 0:
                entry_fee = fill * qty * c.fee_bps / 10000.0
                balance -= entry_fee
                stop = fill - stop_dist if side == "LONG" else fill + stop_dist
                position = {
                    "symbol": symbol, "side": side, "entry": fill, "qty": qty,
                    "entry_ts": t_open, "signal_ts": pending_entry["signal_ts"],
                    "stop": stop, "initial_stop": stop, "extreme": fill,
                    "entry_fee": entry_fee, "funding": 0.0, "risk_usd": risk_usd,
                    "entry_notional": fill * qty, "setup": pending_entry["setup"],
                    "trend_1d": pending_entry["trend_1d"],
                    "trend_4h": pending_entry["trend_4h"],
                }
            pending_entry = None

        # stop check (gap-aware)
        if position is not None:
            hi, lo, op = float(bar["high"]), float(bar["low"]), float(bar["open"])
            if position["side"] == "LONG" and lo <= position["stop"]:
                close_position(min(op, position["stop"]), "stop", t_open)
            elif position["side"] == "SHORT" and hi >= position["stop"]:
                close_position(max(op, position["stop"]), "stop", t_open)

        if position is not None:
            apply_funding(bar, t_open, t_close)

        # trend flip at close -> exit next open
        j = bisect_right(d_close_times, t_close) - 1
        dtr = d_tr[j] if j >= 0 else "unknown"
        htr = h_tr[i]
        if position is not None:
            required = "up" if position["side"] == "LONG" else "down"
            if (c.exit_on_1d_flip and dtr != required) or (c.exit_on_4h_flip and htr != required):
                pending_exit = "trend_flip"

        # trailing update only tightens; no TP and no time stop
        if position is not None:
            hi, lo = float(bar["high"]), float(bar["low"])
            position["extreme"] = max(position["extreme"], hi) if position["side"] == "LONG" else min(position["extreme"], lo)
            if h_atr[i] > 0:
                if position["side"] == "LONG":
                    cand = position["extreme"] - c.trail_atr * h_atr[i]
                    position["stop"] = max(position["stop"], cand)
                else:
                    cand = position["extreme"] + c.trail_atr * h_atr[i]
                    position["stop"] = min(position["stop"], cand)

        # mark-to-market
        if position is not None:
            mark = balance + (position["qty"] * (float(bar["close"]) - position["entry"])
                              if position["side"] == "LONG"
                              else position["qty"] * (position["entry"] - float(bar["close"])))
        else:
            mark = balance
        curve.append({"ts": t_close, "equity": mark})

        # new 4h signal at close, only when flat and no pending order/exit
        if position is None and pending_entry is None and pending_exit is None:
            required = None
            if dtr == htr and dtr in ("up", "down"):
                required = "up" if dtr == "up" else "down"
            if required is not None and i >= c.donchian:
                prior = h_closes[i - c.donchian:i]
                breakout = h_closes[i] > max(prior) if required == "up" else h_closes[i] < min(prior)
                stop_dist = c.stop_atr * h_atr[i]
                if breakout and stop_dist > 0:
                    pending_entry = {
                        "side": "LONG" if required == "up" else "SHORT",
                        "signal_ts": t_close, "reference_price": h_closes[i],
                        "stop_distance": stop_dist,
                        "setup": "4H_DONCHIAN_BREAKOUT",
                        "trend_1d": dtr, "trend_4h": htr,
                    }

    open_position = None
    if position is not None:
        open_position = dict(position)
        open_position["mark_price"] = float(h4[-1]["close"])
        open_position["unrealized"] = (position["qty"] * (float(h4[-1]["close"]) - position["entry"])
                                       if position["side"] == "LONG"
                                       else position["qty"] * (position["entry"] - float(h4[-1]["close"])))

    if not curve:
        curve = [{"ts": int(h4[-1]["t"]) + H4_MS, "equity": balance}]
    if split_ts is None:
        split_idx = max(1, min(len(h4) - 1, int(len(h4) * c.dev_fraction)))
        split_ts = int(h4[split_idx]["t"])
    return {
        "symbol": symbol, "config": c.__dict__,
        "trades": trades, "open_position": open_position,
        "equity_curve": curve,
        "metrics": _metrics(trades, curve, c.initial_equity),
        "development": _metrics(trades, curve, c.initial_equity, end_ts=split_ts),
        "test": _metrics(trades, curve, c.initial_equity, start_ts=split_ts),
        "split_ts": split_ts,
        "data": {"h4_bars": len(h4), "d1_bars": len(d1),
                 "first_h4": int(h4[0]["t"]), "last_h4": int(h4[-1]["t"]),
                 "first_d1": int(d1[0]["t"]) if d1 else None,
                 "last_d1": int(d1[-1]["t"]) if d1 else None},
    }

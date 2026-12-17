"""Evolutionary simulator v2: the model may choose strategy family, direction, entries/exits,
adds, stops and risk. Hard constraints: stop 3.5%-12%, risk<=8%, gross<=10x, costs, no lookahead.

Families: trend_breakout, ema_cross, momentum, mean_reversion, trend_pullback.
Add modes: none, continuation, bounce, both (adds are NOT limited to bounces).
"""

from __future__ import annotations

import math
import random
from collections import deque
from typing import Any

FEE = 0.0005
SLIP = 0.0002

GENES: dict[str, Any] = {
    "family": ["trend_breakout", "ema_cross", "momentum", "mean_reversion", "trend_pullback"],
    "direction": ["trend", "both", "long_only", "short_only"],
    "ema_fast": (10, 80), "ema_slow": (80, 250), "breakout": (10, 120),
    "roc_period": (5, 60), "roc_threshold": (0.002, 0.05),
    "rsi_period": (5, 30), "rsi_buy": (10, 40), "rsi_sell": (60, 90),
    "er_period": (20, 100), "er_min": (0.0, 0.4),
    "atr_mult": (1.2, 3.5), "risk_pct": (0.02, 0.08),
    "max_adds": (0, 3), "add_mode": ["none", "continuation", "bounce", "both"],
    "add_bounce_atr": (1.0, 3.0), "add_breakout": (3, 20),
    "add_min_bars": (2, 12), "add_spacing_atr": (0.8, 2.5),
    "min_avg_stop_gap": (0.0, 0.01), "cushion_pct": (0.005, 0.03),
    "trail_atr": (1.5, 4.0), "trail_start_r": (0.5, 1.5),
    "be_trigger_r": [0.8, 1.0, 1.2, 99.0],
    "exit_type": ["channel", "ema_cross", "rsi_mid", "trailing_only"],
    "exit_channel": (10, 60),
    "partial_at_r": [0.0, 1.0, 1.5, 2.0, 3.0],
    "partial_frac": [0.0, 0.25, 0.33, 0.5],
    "min_stop": 0.035, "max_stop": 0.12, "max_gross": 10.0,
}

DEFAULT_GENE: dict[str, Any] = {
    "family": "trend_breakout", "direction": "trend",
    "ema_fast": 50, "ema_slow": 200, "breakout": 20,
    "roc_period": 20, "roc_threshold": 0.01,
    "rsi_period": 14, "rsi_buy": 30, "rsi_sell": 70,
    "er_period": 50, "er_min": 0.0,
    "atr_mult": 3.0, "risk_pct": 0.035,
    "max_adds": 1, "add_mode": "both", "add_bounce_atr": 2.0,
    "add_breakout": 5, "add_min_bars": 4, "add_spacing_atr": 1.5,
    "min_avg_stop_gap": 0.002, "cushion_pct": 0.014,
    "trail_atr": 2.45, "trail_start_r": 0.53, "be_trigger_r": 1.2,
    "exit_type": "channel", "exit_channel": 60,
    "partial_at_r": 0.0, "partial_frac": 0.25,
    "min_stop": 0.035, "max_stop": 0.12, "max_gross": 10.0,
}


def normalize_gene(raw: dict[str, Any] | None) -> dict[str, Any]:
    g = dict(DEFAULT_GENE)
    raw = raw or {}
    for key, spec in GENES.items():
        if key not in raw or raw[key] is None:
            continue
        val = raw[key]
        if isinstance(spec, list):
            if val in spec:
                g[key] = val
            elif key in ("be_trigger_r", "partial_at_r", "partial_frac"):
                try:
                    g[key] = min(spec, key=lambda x: abs(x - float(val)))
                except (TypeError, ValueError):
                    pass
            else:
                g[key] = DEFAULT_GENE[key]
        elif isinstance(spec, tuple):
            try:
                g[key] = max(spec[0], min(spec[1], float(val)))
            except (TypeError, ValueError):
                pass
        else:
            try:
                g[key] = float(val)
            except (TypeError, ValueError):
                pass
    g["max_adds"] = int(round(g["max_adds"]))
    g["breakout"] = int(round(g["breakout"]))
    g["roc_period"] = int(round(g["roc_period"]))
    g["rsi_period"] = int(round(g["rsi_period"]))
    g["er_period"] = int(round(g["er_period"]))
    g["add_breakout"] = int(round(g["add_breakout"]))
    g["add_min_bars"] = int(round(g["add_min_bars"]))
    g["exit_channel"] = int(round(g["exit_channel"]))
    if g["ema_fast"] >= g["ema_slow"] - 5:
        g["ema_fast"] = max(10.0, g["ema_slow"] - 10.0)
    if g["max_adds"] <= 0:
        g["add_mode"] = "none"
    if g["add_mode"] == "none":
        g["max_adds"] = 0
    g["min_stop"], g["max_stop"], g["max_gross"] = 0.035, 0.12, 10.0
    return g


def sample_gene(rng: random.Random, family: str | None = None) -> dict[str, Any]:
    g: dict[str, Any] = {}
    for key, spec in GENES.items():
        if key in ("min_stop", "max_stop", "max_gross"):
            g[key] = spec
        elif isinstance(spec, list):
            g[key] = rng.choice(spec)
        elif isinstance(spec, tuple):
            lo, hi = spec
            if isinstance(lo, int) and isinstance(hi, int):
                g[key] = rng.randint(lo, hi)
            else:
                g[key] = round(rng.uniform(lo, hi), 4)
    if family:
        g["family"] = family
    return normalize_gene(g)


def mutate_gene(rng: random.Random, gene: dict[str, Any], strength: int = 3) -> dict[str, Any]:
    g = dict(gene)
    keys = [k for k in GENES if k not in ("min_stop", "max_stop", "max_gross")]
    for key in rng.sample(keys, k=min(strength, len(keys))):
        spec = GENES[key]
        if isinstance(spec, list):
            g[key] = rng.choice(spec)
        elif isinstance(spec, tuple):
            lo, hi = spec
            cur = float(g.get(key, (lo + hi) / 2))
            span = (hi - lo)
            nv = cur + rng.gauss(0, span * 0.18)
            if isinstance(lo, int) and isinstance(hi, int):
                g[key] = max(lo, min(hi, int(round(nv))))
            else:
                g[key] = max(lo, min(hi, round(nv, 4)))
    return normalize_gene(g)


def crossover(rng: random.Random, a: dict[str, Any], b: dict[str, Any]) -> dict[str, Any]:
    out = {}
    for key in GENES:
        out[key] = a.get(key) if rng.random() < 0.5 else b.get(key)
    return normalize_gene(out)


def load_bars(path) -> list[dict[str, float]]:
    import json
    data = json.loads(path.read_text(encoding="utf-8"))
    rows = data.get("bars") if isinstance(data, dict) else data
    return [{"t": int(r[0]), "o": float(r[1]), "h": float(r[2]), "l": float(r[3]),
             "c": float(r[4]), "v": float(r[5])} for r in rows]


def ema(values: list[float], period: int) -> list[float]:
    k = 2.0 / (period + 1)
    out: list[float] = []
    e: float | None = None
    for v in values:
        e = v if e is None else v * k + e * (1 - k)
        out.append(e)
    return out


def atr(bars: list[dict[str, float]], period: int = 14) -> list[float]:
    out: list[float] = []
    trs: list[float] = []
    prev: float | None = None
    for b in bars:
        tr = b["h"] - b["l"] if prev is None else max(b["h"] - b["l"], abs(b["h"] - prev), abs(b["l"] - prev))
        trs.append(tr)
        out.append(sum(trs[-period:]) / min(len(trs), period))
        prev = b["c"]
    return out


def rolling_extreme(values: list[float], period: int, want_max: bool) -> list[float]:
    dq: deque[int] = deque()
    out: list[float] = [float("nan")] * len(values)
    for i, v in enumerate(values):
        while dq and ((values[dq[-1]] <= v) if want_max else (values[dq[-1]] >= v)):
            dq.pop()
        dq.append(i)
        if dq[0] <= i - period:
            dq.popleft()
        if i >= period - 1:
            out[i] = values[dq[0]]
    return out


def rsi_series(closes: list[float], period: int) -> list[float]:
    out = [float("nan")] * len(closes)
    gains: list[float] = []
    losses: list[float] = []
    for i in range(1, len(closes)):
        diff = closes[i] - closes[i - 1]
        gains.append(max(diff, 0.0)); losses.append(max(-diff, 0.0))
        if len(gains) >= period:
            ag = sum(gains[-period:]) / period; al = sum(losses[-period:]) / period
            out[i] = 100.0 if al == 0 else 100.0 - 100.0 / (1.0 + ag / al)
    return out


def er_series(closes: list[float], period: int) -> list[float]:
    out = [float("nan")] * len(closes)
    for i in range(period, len(closes)):
        change = abs(closes[i] - closes[i - period])
        vol = sum(abs(closes[j] - closes[j - 1]) for j in range(i - period + 1, i + 1))
        out[i] = change / vol if vol > 0 else 0.0
    return out


def max_drawdown(eq: list[float]) -> float:
    peak = eq[0] if eq else 0.0
    worst = 0.0
    for e in eq:
        peak = max(peak, e)
        worst = min(worst, e / peak - 1 if peak > 0 else 0.0)
    return -worst


def simulate(bars: list[dict[str, float]], gene: dict[str, Any], init_equity: float = 1000.0,
             split_ts: int | None = None) -> dict[str, Any]:
    g = normalize_gene(gene)
    n = len(bars)
    opens = [b["o"] for b in bars]; highs = [b["h"] for b in bars]
    lows = [b["l"] for b in bars]; closes = [b["c"] for b in bars]
    ema_slow = ema(closes, int(g["ema_slow"]))
    ema_fast = ema(closes, int(g["ema_fast"]))
    atr_arr = atr(bars, 14)
    brk_hi = rolling_extreme(highs, int(g["breakout"]), True)
    brk_lo = rolling_extreme(lows, int(g["breakout"]), False)
    ex_hi = rolling_extreme(highs, int(g["exit_channel"]), True)
    ex_lo = rolling_extreme(lows, int(g["exit_channel"]), False)
    add_hi = rolling_extreme(highs, int(g["add_breakout"]), True)
    add_lo = rolling_extreme(lows, int(g["add_breakout"]), False)
    rsi_arr = rsi_series(closes, int(g["rsi_period"]))
    er_arr = er_series(closes, int(g["er_period"]))
    start = max(int(g["ema_slow"]), int(g["breakout"]), int(g["exit_channel"]),
                int(g["add_breakout"]), int(g["roc_period"]), int(g["rsi_period"]),
                int(g["er_period"]), 20) + 1
    cash = init_equity
    pos: dict[str, Any] | None = None
    pending: dict[str, Any] | None = None
    trades: list[dict[str, Any]] = []
    curve: list[tuple[int, float]] = []
    add_count = 0
    partial_count = 0

    def mark_equity(px: float) -> float:
        if pos is None:
            return cash
        return cash + pos["side"] * (px - pos["avg"]) * pos["qty"]

    def close_position(base: float, reason: str, ts: int, idx: int) -> None:
        nonlocal cash, pos
        if pos is None:
            return
        side = pos["side"]; qty = pos["qty"]
        fill = base * (1 + SLIP) if side < 0 else base * (1 - SLIP)
        pnl = side * (fill - pos["avg"]) * qty - fill * qty * FEE
        cash += pnl
        pos["trade_pnl"] += pnl
        trades.append({"side": side, "entry_i": pos["entry_i"], "exit_i": idx,
                       "entry_ts": pos["entry_ts"], "exit_ts": ts,
                       "pnl": pos["trade_pnl"],
                       "r": pos["trade_pnl"] / pos["init_risk"] if pos["init_risk"] else 0.0,
                       "adds": pos["adds"], "reason": reason})
        pos = None

    def entry_signal(i: int) -> int:
        c = closes[i]; fam = g["family"]; mode = g["direction"]
        if g["er_min"] > 0 and not (not math.isnan(er_arr[i]) and er_arr[i] >= g["er_min"]):
            return 0
        if fam == "trend_breakout":
            long_sig = c > brk_hi[i - 1]; short_sig = c < brk_lo[i - 1]
            if mode == "trend":
                long_sig = long_sig and c > ema_slow[i]
                short_sig = short_sig and c < ema_slow[i]
        elif fam == "ema_cross":
            long_sig = ema_fast[i] > ema_slow[i] and ema_fast[i - 1] <= ema_slow[i - 1]
            short_sig = ema_fast[i] < ema_slow[i] and ema_fast[i - 1] >= ema_slow[i - 1]
            if mode == "trend":
                long_sig = long_sig and c > ema_slow[i]
                short_sig = short_sig and c < ema_slow[i]
        elif fam == "momentum":
            roc = c / closes[i - int(g["roc_period"])] - 1.0
            long_sig = roc > g["roc_threshold"]; short_sig = roc < -g["roc_threshold"]
            if mode == "trend":
                long_sig = long_sig and c > ema_slow[i]
                short_sig = short_sig and c < ema_slow[i]
        elif fam == "mean_reversion":
            rv = rsi_arr[i]
            if math.isnan(rv):
                return 0
            long_sig = rv < g["rsi_buy"]; short_sig = rv > g["rsi_sell"]
            if mode == "trend":
                long_sig = long_sig and c > ema_slow[i]
                short_sig = short_sig and c < ema_slow[i]
        else:  # trend_pullback
            rv = rsi_arr[i]
            if math.isnan(rv):
                return 0
            long_sig = c > ema_slow[i] and rv < g["rsi_buy"]
            short_sig = c < ema_slow[i] and rv > g["rsi_sell"]
        if mode == "long_only":
            short_sig = False
        elif mode == "short_only":
            long_sig = False
        if long_sig and not short_sig:
            return 1
        if short_sig and not long_sig:
            return -1
        return 0

    def exit_signal(i: int, side: int) -> bool:
        c = closes[i]
        et = g["exit_type"]
        if et == "channel":
            return (side < 0 and c > ex_hi[i - 1]) or (side > 0 and c < ex_lo[i - 1])
        if et == "ema_cross":
            return ((side < 0 and ema_fast[i] > ema_slow[i] and ema_fast[i - 1] <= ema_slow[i - 1])
                    or (side > 0 and ema_fast[i] < ema_slow[i] and ema_fast[i - 1] >= ema_slow[i - 1]))
        if et == "rsi_mid":
            rv = rsi_arr[i]
            if math.isnan(rv):
                return False
            return (side < 0 and rv > 50.0) or (side > 0 and rv < 50.0)
        return False

    for i in range(start, n):
        b = bars[i]
        o, h, l, c = b["o"], b["h"], b["l"], b["c"]
        ts = b["t"]

        if pending is not None:
            kind = pending["kind"]
            if kind == "entry" and pos is None:
                side = pending["side"]
                fill = o * (1 - SLIP) if side < 0 else o * (1 + SLIP)
                dist = min(max(g["atr_mult"] * atr_arr[i], fill * g["min_stop"]), fill * g["max_stop"])
                stop = fill + dist if side < 0 else fill - dist
                risk_amount = cash * g["risk_pct"]
                qty = min(risk_amount / dist, cash * g["max_gross"] / fill)
                if qty > 0:
                    efee = fill * qty * FEE
                    cash -= efee
                    pos = {"side": side, "qty": qty, "avg": fill, "stop": stop,
                           "init_dist": dist, "init_risk": qty * dist, "adds": 0,
                           "partial_done": False, "best": fill, "last_add_i": -10**9,
                           "last_add_px": fill, "trade_pnl": -efee,
                           "entry_i": i, "entry_ts": ts}
                pending = None
            elif kind == "exit":
                close_position(o, pending.get("reason", "exit"), ts, i)
                pending = None
            elif kind == "add" and pos is not None:
                side = pos["side"]
                if (side < 0 and o >= pos["stop"]) or (side > 0 and o <= pos["stop"]):
                    close_position(o, "stop_gap", ts, i)
                    pending = None
                elif pos["adds"] < g["max_adds"]:
                    fill = o * (1 - SLIP) if side < 0 else o * (1 + SLIP)
                    stop_ref = pending["stop_ref"]
                    cand = (max(stop_ref * 1.001, fill * (1 + g["min_stop"])) if side < 0
                            else min(stop_ref * 0.999, fill * (1 - g["min_stop"])))
                    if side < 0:
                        cand = min(pos["stop"], cand)
                        stop_ok = (cand >= fill * (1 + g["min_stop"]) and cand <= fill * (1 + g["max_stop"]))
                    else:
                        cand = max(pos["stop"], cand)
                        stop_ok = (cand <= fill * (1 - g["min_stop"]) and cand >= fill * (1 - g["max_stop"]))
                    if stop_ok:
                        target = (cand * (1 + g["min_avg_stop_gap"]) if side < 0
                                  else cand * (1 - g["min_avg_stop_gap"]))
                        q_old = pos["qty"]; avg_old = pos["avg"]
                        if side < 0 and avg_old > target > fill:
                            q_avg = q_old * (avg_old - target) / (target - fill)
                        elif side > 0 and avg_old < target < fill:
                            q_avg = q_old * (target - avg_old) / (fill - target)
                        else:
                            q_avg = 0.0
                        cush = g["cushion_pct"]
                        if side < 0:
                            lvl = fill * (1 + cush)
                            q_cush = q_old * (avg_old - lvl) / (lvl - fill) if avg_old > lvl else 0.0
                        else:
                            lvl = fill * (1 - cush)
                            q_cush = q_old * (lvl - avg_old) / (fill - lvl) if avg_old < lvl else 0.0
                        mult = [0.5, 0.25, 0.125][min(pos["adds"], 2)]
                        q_risk = cash * g["risk_pct"] * mult / abs(cand - fill)
                        q_gross = (cash * g["max_gross"] - q_old * fill) / fill
                        q_add = min(q_avg, q_cush, q_risk, q_gross) * 0.99
                        if q_add > max(1e-12, q_old * 0.01):
                            afee = fill * q_add * FEE
                            cash -= afee
                            nq = q_old + q_add
                            na = (q_old * avg_old + q_add * fill) / nq
                            pos.update({"qty": nq, "avg": na, "stop": cand, "adds": pos["adds"] + 1,
                                        "trade_pnl": pos["trade_pnl"] - afee,
                                        "last_add_i": i, "last_add_px": fill})
                            pos["best"] = min(pos["best"], fill) if side < 0 else max(pos["best"], fill)
                            add_count += 1
                pending = None

        if pos is not None:
            side = pos["side"]; stop = pos["stop"]
            if side < 0 and h >= stop:
                close_position(o if o >= stop else stop, "stop", ts, i)
            elif side > 0 and l <= stop:
                close_position(o if o <= stop else stop, "stop", ts, i)

        if pos is not None and pending is None:
            side = pos["side"]
            if side < 0:
                pos["best"] = min(pos["best"], l)
            else:
                pos["best"] = max(pos["best"], h)
            profit_r = side * (c - pos["avg"]) / pos["init_dist"]
            if profit_r >= g["trail_start_r"]:
                if side < 0:
                    cand = pos["best"] + g["trail_atr"] * atr_arr[i]
                    if profit_r >= g["be_trigger_r"]:
                        cand = min(cand, pos["avg"])
                    if cand > c and cand < pos["stop"]:
                        pos["stop"] = cand
                else:
                    cand = pos["best"] - g["trail_atr"] * atr_arr[i]
                    if profit_r >= g["be_trigger_r"]:
                        cand = max(cand, pos["avg"])
                    if cand < c and cand > pos["stop"]:
                        pos["stop"] = cand
            if (not pos["partial_done"] and g["partial_at_r"] > 0 and g["partial_frac"] > 0
                    and profit_r >= g["partial_at_r"]):
                qp = pos["qty"] * g["partial_frac"]
                if qp > 0:
                    fill = c * (1 + SLIP) if side < 0 else c * (1 - SLIP)
                    pnl = side * (fill - pos["avg"]) * qp - fill * qp * FEE
                    cash += pnl
                    pos["trade_pnl"] += pnl
                    pos["qty"] -= qp
                    pos["partial_done"] = True
                    partial_count += 1
            if exit_signal(i, side):
                pending = {"kind": "exit", "reason": g["exit_type"]}
            if pending is None and pos is not None and pos["adds"] < g["max_adds"]:
                if i - pos["last_add_i"] >= g["add_min_bars"]:
                    mode = g["add_mode"]; fired = False; stop_ref = 0.0
                    if mode in ("continuation", "both"):
                        if side < 0 and c < add_lo[i - 1] and c <= pos["last_add_px"] - g["add_spacing_atr"] * atr_arr[i]:
                            fired = True; stop_ref = max(h, highs[i - 1])
                        elif side > 0 and c > add_hi[i - 1] and c >= pos["last_add_px"] + g["add_spacing_atr"] * atr_arr[i]:
                            fired = True; stop_ref = min(l, lows[i - 1])
                    if not fired and mode in ("bounce", "both"):
                        if side < 0 and h >= pos["best"] + g["add_bounce_atr"] * atr_arr[i]:
                            fired = True; stop_ref = h
                        elif side > 0 and l <= pos["best"] - g["add_bounce_atr"] * atr_arr[i]:
                            fired = True; stop_ref = l
                    if fired:
                        pending = {"kind": "add", "stop_ref": stop_ref}

        if pos is None and pending is None:
            side = entry_signal(i)
            if side != 0:
                pending = {"kind": "entry", "side": side}

        curve.append((i, mark_equity(c)))

    if pos is not None:
        close_position(bars[-1]["c"], "end", bars[-1]["t"], n - 1)
        curve[-1] = (n - 1, cash)

    eq = [e for _, e in curve]
    final_eq = eq[-1] if eq else init_equity
    years = (bars[-1]["t"] - bars[start]["t"]) / (365.25 * 24 * 3600 * 1000)
    cagr = (final_eq / init_equity) ** (1 / years) - 1 if years > 0 and final_eq > 0 else -1.0
    out = {"final_equity": round(final_eq, 2), "total_return": round(final_eq / init_equity - 1, 4),
           "cagr": round(cagr, 4), "max_dd": round(max_drawdown(eq), 4),
           "trades": len(trades), "adds": add_count, "partials": partial_count,
           "win_rate": round(sum(1 for t in trades if t["pnl"] > 0) / len(trades), 4) if trades else 0.0,
           "avg_r": round(sum(t["r"] for t in trades) / len(trades), 3) if trades else 0.0,
           "gene": g}
    if split_ts is not None:
        split_i = next((i for i, b in enumerate(bars) if b["t"] >= split_ts), None)
        if split_i is not None:
            is_curve = [e for i, e in curve if i < split_i]
            oos_curve = [e for i, e in curve if i >= split_i]
            e_split = is_curve[-1] if is_curve else init_equity
            yrs_is = (bars[split_i]["t"] - bars[start]["t"]) / (365.25 * 24 * 3600 * 1000)
            yrs_oos = (bars[-1]["t"] - bars[split_i]["t"]) / (365.25 * 24 * 3600 * 1000)
            out.update({
                "is_return": round(e_split / init_equity - 1, 4),
                "is_cagr": round((e_split / init_equity) ** (1 / yrs_is) - 1, 4) if yrs_is > 0 and e_split > 0 else -1.0,
                "is_dd": round(max_drawdown(is_curve), 4) if is_curve else 0.0,
                "is_trades": sum(1 for t in trades if t["exit_ts"] < bars[split_i]["t"]),
                "oos_return": round(final_eq / e_split - 1, 4) if e_split > 0 else -1.0,
                "oos_cagr": round((final_eq / e_split) ** (1 / yrs_oos) - 1, 4) if yrs_oos > 0 and e_split > 0 else -1.0,
                "oos_dd": round(max_drawdown(oos_curve), 4) if oos_curve else 0.0,
                "oos_trades": sum(1 for t in trades if t["exit_ts"] >= bars[split_i]["t"]),
            })
    return out

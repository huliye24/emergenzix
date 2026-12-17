"""Flow-only (no K-line indicator) simulator on 15m market trace.

Signals/direction/exit use only: perp/spot taker flow, OI change, top-trader
position/account ratios, global long/short, funding, price change alongside OI/flows,
and web (spider-web) accepted nodes. No EMA/Donchian/RSI/ATR/channel indicators.
Price is used only for execution, stops, P&L and fixed-% trailing/web stops.

Data: /home/ubuntu/iron-horizon/data/trace-15m/{BTCUSDT,ETHUSDT}, Nov-Dec 2026.
IS: before 2026-12-01; OOS: 2026-12-01..2026-12-17.
"""

from __future__ import annotations

import json
import math
import random
from datetime import UTC, datetime
from pathlib import Path
from typing import Any

import sys
sys.path.insert(0, "/home/ubuntu/iron-horizon/backend")
from emergenzix_api.trace_web_4h import web_sequences  # noqa: E402

FEE = 0.0005
SLIP = 0.0002
MIN_STOP = 0.035
MAX_STOP = 0.12
TRACE_DIR = Path("/home/ubuntu/iron-horizon/data/trace-15m")
SPLIT = int(datetime(2026, 12, 1, tzinfo=UTC).timestamp() * 1000)

GENE_SPEC: dict[str, Any] = {
    "flow_window": [2, 4, 8, 12, 16, 24],
    "w_perp": (-1.0, 1.0), "w_spot": (-1.0, 1.0), "w_oi": (-1.0, 1.0),
    "w_price": (-1.0, 1.0), "w_toppos": (-1.0, 1.0), "w_topacct": (-1.0, 1.0),
    "w_global": (-1.0, 1.0), "w_funding": (-1.0, 1.0), "w_web": (-1.0, 1.0),
    "threshold": (0.15, 0.8), "direction": ["both", "long_only", "short_only"],
    "web_filter": [False, True], "stop_mode": ["fixed", "web"],
    "stop_pct": (0.035, 0.12), "risk_pct": (0.02, 0.08),
    "max_adds": (0, 3), "add_mode": ["none", "continuation", "bounce", "both"],
    "add_flow_delta": (0.0, 0.4), "add_spacing_pct": (0.005, 0.03),
    "add_bounce_pct": (0.005, 0.03), "add_min_bars": (2, 12),
    "cushion_pct": (0.005, 0.03), "min_avg_stop_gap": (0.0, 0.01),
    "trail_pct": (0.0, 0.06), "trail_start_r": (0.5, 1.5),
    "be_trigger_r": [0.8, 1.0, 1.2, 99.0],
    "exit_mode": ["flow", "web", "both"], "exit_level": (0.1, 0.7),
    "partial_at_r": [0.0, 1.0, 1.5, 2.0], "partial_frac": [0.0, 0.25, 0.33, 0.5],
    "min_stop": 0.035, "max_stop": 0.12, "max_gross": 10.0,
}

DEFAULT_GENE: dict[str, Any] = {
    "flow_window": 8, "w_perp": 0.4, "w_spot": 0.2, "w_oi": 0.3, "w_price": 0.2,
    "w_toppos": 0.2, "w_topacct": 0.1, "w_global": 0.0, "w_funding": 0.0, "w_web": 0.2,
    "threshold": 0.35, "direction": "both", "web_filter": True, "stop_mode": "web",
    "stop_pct": 0.05, "risk_pct": 0.05, "max_adds": 1, "add_mode": "both",
    "add_flow_delta": 0.15, "add_spacing_pct": 0.015, "add_bounce_pct": 0.015,
    "add_min_bars": 4, "cushion_pct": 0.012, "min_avg_stop_gap": 0.002,
    "trail_pct": 0.03, "trail_start_r": 0.8, "be_trigger_r": 1.0,
    "exit_mode": "both", "exit_level": 0.35, "partial_at_r": 1.5, "partial_frac": 0.33,
    "min_stop": 0.035, "max_stop": 0.12, "max_gross": 10.0,
}


def normalize_gene(raw: dict[str, Any] | None) -> dict[str, Any]:
    g = dict(DEFAULT_GENE)
    raw = raw or {}
    for key, spec in GENE_SPEC.items():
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
    g["flow_window"] = int(g["flow_window"])
    g["max_adds"] = int(round(g["max_adds"]))
    g["add_min_bars"] = int(round(g["add_min_bars"]))
    if g["max_adds"] <= 0:
        g["add_mode"] = "none"
    if g["add_mode"] == "none":
        g["max_adds"] = 0
    g["min_stop"], g["max_stop"], g["max_gross"] = 0.035, 0.12, 10.0
    return g


def sample_gene(rng: random.Random) -> dict[str, Any]:
    g: dict[str, Any] = {}
    for key, spec in GENE_SPEC.items():
        if key in ("min_stop", "max_stop", "max_gross"):
            g[key] = spec
        elif isinstance(spec, list):
            g[key] = rng.choice(spec)
        elif isinstance(spec, tuple):
            lo, hi = spec
            if isinstance(lo, int) and isinstance(hi, int):
                g[key] = rng.randint(lo, hi)
            else:
                g[key] = round(rng.uniform(lo, hi), 3)
    return normalize_gene(g)


def mutate_gene(rng: random.Random, gene: dict[str, Any], strength: int = 3) -> dict[str, Any]:
    g = dict(gene)
    keys = [k for k in GENE_SPEC if k not in ("min_stop", "max_stop", "max_gross")]
    for key in rng.sample(keys, k=min(strength, len(keys))):
        spec = GENE_SPEC[key]
        if isinstance(spec, list):
            g[key] = rng.choice(spec)
        elif isinstance(spec, tuple):
            lo, hi = spec
            cur = float(g.get(key, (lo + hi) / 2))
            nv = cur + rng.gauss(0, (hi - lo) * 0.18)
            if isinstance(lo, int) and isinstance(hi, int):
                g[key] = max(lo, min(hi, int(round(nv))))
            else:
                g[key] = max(lo, min(hi, round(nv, 3)))
    return normalize_gene(g)


def crossover(rng: random.Random, a: dict[str, Any], b: dict[str, Any]) -> dict[str, Any]:
    return normalize_gene({k: (a.get(k) if rng.random() < 0.5 else b.get(k)) for k in GENE_SPEC})


def load_rows(symbol: str) -> list[dict[str, Any]]:
    rows: list[dict[str, Any]] = []
    for name in ("bars-2026-11.jsonl", "bars-2026-12.jsonl"):
        path = TRACE_DIR / symbol / name
        if not path.exists():
            continue
        for line in path.read_text(encoding="utf-8").splitlines():
            if line.strip():
                row = json.loads(line)
                if row.get("complete") is not False and row.get("open_ms"):
                    rows.append(row)
    rows.sort(key=lambda r: int(r["open_ms"]))
    return rows


def web_events(rows: list[dict[str, Any]]) -> list[tuple[int, int, float]]:
    events: list[tuple[int, int, float]] = []
    for direction in (1, -1):
        acceptances, _ = web_sequences(rows, direction)
        for rec in acceptances.values():
            at = int(rec.get("available_ms") or int(rec["end_ms"]) + 900_000)
            if direction > 0 and rec.get("support") is not None:
                events.append((at, 1, float(rec["support"])))
            elif direction < 0 and rec.get("resistance") is not None:
                events.append((at, -1, float(rec["resistance"])))
    events.sort()
    return events


def max_drawdown(eq: list[float]) -> float:
    peak = eq[0] if eq else 0.0
    worst = 0.0
    for e in eq:
        peak = max(peak, e)
        worst = min(worst, e / peak - 1 if peak > 0 else 0.0)
    return -worst


def simulate(rows: list[dict[str, Any]], gene: dict[str, Any], events: list[tuple[int, int, float]] | None = None,
             init_equity: float = 1000.0, split_ts: int | None = SPLIT) -> dict[str, Any]:
    g = normalize_gene(gene)
    n = len(rows)
    if n < 40:
        return {"error": "not enough rows"}
    if events is None:
        events = web_events(rows)
    opens = [float(r["open"]) for r in rows]; highs = [float(r["high"]) for r in rows]
    lows = [float(r["low"]) for r in rows]; closes = [float(r["close"]) for r in rows]
    ois = [float(r.get("open_interest") or 0) for r in rows]
    w = int(g["flow_window"])
    # prefix sums
    def pref(key: str) -> list[float]:
        out = [0.0]
        for r in rows:
            out.append(out[-1] + float(r.get(key) or 0))
        return out
    pb = pref("perp_taker_buy_quote"); ps = pref("perp_taker_sell_quote")
    sb = pref("spot_taker_buy_quote"); ss = pref("spot_taker_sell_quote")
    start = max(w + 2, 2)
    cash = init_equity
    pos: dict[str, Any] | None = None
    pending: dict[str, Any] | None = None
    trades: list[dict[str, Any]] = []
    curve: list[tuple[int, float]] = []
    adds = 0; partials = 0
    ev_i = 0; latest_sup: float | None = None; latest_res: float | None = None
    score_hist: list[float] = []

    def latest_nodes(ts: int) -> None:
        nonlocal ev_i, latest_sup, latest_res
        while ev_i < len(events) and events[ev_i][0] <= ts:
            _, direction, level = events[ev_i]
            if direction > 0:
                latest_sup = level
            else:
                latest_res = level
            ev_i += 1

    def mark(px: float) -> float:
        return cash if pos is None else cash + pos["side"] * (px - pos["avg"]) * pos["qty"]

    def close_pos(base: float, reason: str, ts: int, idx: int) -> None:
        nonlocal cash, pos
        if pos is None:
            return
        side = pos["side"]; qty = pos["qty"]
        fill = base * (1 + SLIP) if side < 0 else base * (1 - SLIP)
        pnl = side * (fill - pos["avg"]) * qty - fill * qty * FEE
        cash += pnl; pos["trade_pnl"] += pnl
        trades.append({"side": side, "pnl": pos["trade_pnl"],
                       "r": pos["trade_pnl"] / pos["init_risk"] if pos["init_risk"] else 0.0,
                       "adds": pos["adds"], "reason": reason, "exit_ts": ts})
        pos = None

    def feature_score(i: int) -> tuple[float, float, float]:
        nonlocal latest_sup, latest_res
        j = i - w
        if j < 0:
            return 0.0, 0.0, 0.0
        pbuy = pb[i + 1] - pb[j + 1]; psell = ps[i + 1] - ps[j + 1]
        sbuy = sb[i + 1] - sb[j + 1]; ssell = ss[i + 1] - ss[j + 1]
        perp_imb = (pbuy - psell) / (pbuy + psell) if pbuy + psell > 0 else 0.0
        spot_imb = (sbuy - ssell) / (sbuy + ssell) if sbuy + ssell > 0 else 0.0
        oi_chg = (ois[i] / ois[j] - 1.0) * 100 if ois[j] > 0 else 0.0
        price_chg = (closes[i] / closes[j] - 1.0) * 100
        def ratio(key: str) -> float:
            a = float(rows[j].get(key) or 0); b = float(rows[i].get(key) or 0)
            return (b / a - 1.0) * 100 if a > 0 else 0.0
        tp = ratio("top_position_long_short_ratio")
        ta = ratio("top_account_long_short_ratio")
        gl = ratio("global_long_short_ratio")
        fund = float(rows[i].get("funding_rate") or 0)
        web = 0.0
        c = closes[i]
        if latest_res and c > latest_res:
            web = min(1.0, (c / latest_res - 1.0) / 0.02)
        elif latest_sup and c < latest_sup:
            web = -min(1.0, (1.0 - c / latest_sup) / 0.02)
        score = (g["w_perp"] * perp_imb + g["w_spot"] * spot_imb
                 + g["w_oi"] * math.tanh(oi_chg / 2.0)
                 + g["w_price"] * math.tanh(price_chg / 2.0)
                 + g["w_toppos"] * math.tanh(tp / 2.0)
                 + g["w_topacct"] * math.tanh(ta / 3.0)
                 + g["w_global"] * math.tanh(gl / 2.0)
                 + g["w_funding"] * math.tanh(fund * 10000.0)
                 + g["w_web"] * web)
        return score, perp_imb, spot_imb

    for i in range(start, n):
        b = rows[i]
        o, h, l, c, ts = opens[i], highs[i], lows[i], closes[i], int(b["open_ms"])
        latest_nodes(ts)
        score, _, _ = feature_score(i)
        # execute pending at open
        if pending is not None:
            kind = pending["kind"]
            if kind == "entry" and pos is None:
                side = pending["side"]
                fill = o * (1 - SLIP) if side < 0 else o * (1 + SLIP)
                if g["stop_mode"] == "web":
                    if side < 0 and latest_res:
                        dist = latest_res * 1.001 - fill
                    elif side > 0 and latest_sup:
                        dist = fill - latest_sup * 0.999
                    else:
                        dist = fill * g["stop_pct"]
                else:
                    dist = fill * g["stop_pct"]
                dist = min(max(dist, fill * MIN_STOP), fill * MAX_STOP)
                stop = fill + dist if side < 0 else fill - dist
                qty = min(cash * g["risk_pct"] / dist, cash * g["max_gross"] / fill)
                if qty > 0:
                    fee = fill * qty * FEE; cash -= fee
                    pos = {"side": side, "qty": qty, "avg": fill, "stop": stop, "init_dist": dist,
                           "init_risk": qty * dist, "adds": 0, "partial_done": False, "best": fill,
                           "last_add_i": -10**9, "last_add_px": fill, "trade_pnl": -fee}
                pending = None
            elif kind == "exit":
                close_pos(o, pending.get("reason", "exit"), ts, i)
                pending = None
            elif kind == "add" and pos is not None:
                side = pos["side"]
                if (side < 0 and o >= pos["stop"]) or (side > 0 and o <= pos["stop"]):
                    close_pos(o, "stop_gap", ts, i)
                    pending = None
                elif pos["adds"] < g["max_adds"]:
                    fill = o * (1 - SLIP) if side < 0 else o * (1 + SLIP)
                    if g["stop_mode"] == "web":
                        if side < 0 and latest_res:
                            cand = latest_res * 1.001
                        elif side > 0 and latest_sup:
                            cand = latest_sup * 0.999
                        else:
                            cand = fill * (1 + g["stop_pct"]) if side < 0 else fill * (1 - g["stop_pct"])
                    else:
                        cand = fill * (1 + g["stop_pct"]) if side < 0 else fill * (1 - g["stop_pct"])
                    cand = min(pos["stop"], cand) if side < 0 else max(pos["stop"], cand)
                    if side < 0:
                        stop_ok = fill * (1 + MIN_STOP) <= cand <= fill * (1 + MAX_STOP)
                    else:
                        stop_ok = fill * (1 - MAX_STOP) <= cand <= fill * (1 - MIN_STOP)
                    if stop_ok:
                        target = cand * (1 + g["min_avg_stop_gap"]) if side < 0 else cand * (1 - g["min_avg_stop_gap"])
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
                            fee = fill * q_add * FEE; cash -= fee
                            nq = q_old + q_add; na = (q_old * avg_old + q_add * fill) / nq
                            pos.update({"qty": nq, "avg": na, "stop": cand, "adds": pos["adds"] + 1,
                                        "trade_pnl": pos["trade_pnl"] - fee, "last_add_i": i, "last_add_px": fill})
                            pos["best"] = min(pos["best"], fill) if side < 0 else max(pos["best"], fill)
                            adds += 1
                pending = None
        # intrabar stop
        if pos is not None:
            side = pos["side"]
            if side < 0 and h >= pos["stop"]:
                close_pos(o if o >= pos["stop"] else pos["stop"], "stop", ts, i)
            elif side > 0 and l <= pos["stop"]:
                close_pos(o if o <= pos["stop"] else pos["stop"], "stop", ts, i)
        # manage at close
        if pos is not None and pending is None:
            side = pos["side"]
            if side < 0:
                pos["best"] = min(pos["best"], l)
            else:
                pos["best"] = max(pos["best"], h)
            profit_r = side * (c - pos["avg"]) / pos["init_dist"]
            if profit_r >= g["trail_start_r"] and g["trail_pct"] > 0:
                if side < 0:
                    cand = pos["best"] * (1 + g["trail_pct"])
                    if profit_r >= g["be_trigger_r"]:
                        cand = min(cand, pos["avg"])
                    if c < cand < pos["stop"]:
                        pos["stop"] = cand
                else:
                    cand = pos["best"] * (1 - g["trail_pct"])
                    if profit_r >= g["be_trigger_r"]:
                        cand = max(cand, pos["avg"])
                    if c > cand > pos["stop"]:
                        pos["stop"] = cand
            if (not pos["partial_done"] and g["partial_at_r"] > 0 and g["partial_frac"] > 0
                    and profit_r >= g["partial_at_r"]):
                qp = pos["qty"] * g["partial_frac"]
                if qp > 0:
                    fill = c * (1 + SLIP) if side < 0 else c * (1 - SLIP)
                    pnl = side * (fill - pos["avg"]) * qp - fill * qp * FEE
                    cash += pnl; pos["trade_pnl"] += pnl; pos["qty"] -= qp
                    pos["partial_done"] = True; partials += 1
            # exits from flow / web
            ex = False
            if g["exit_mode"] in ("flow", "both"):
                if side < 0 and score >= g["exit_level"]:
                    ex = True
                elif side > 0 and score <= -g["exit_level"]:
                    ex = True
            if not ex and g["exit_mode"] in ("web", "both"):
                if side < 0 and latest_res and c > latest_res * 1.005:
                    ex = True
                elif side > 0 and latest_sup and c < latest_sup * 0.995:
                    ex = True
            if ex:
                pending = {"kind": "exit", "reason": "flow_web"}
            # adds
            if pending is None and pos is not None and pos["adds"] < g["max_adds"]:
                if i - pos["last_add_i"] >= g["add_min_bars"]:
                    mode = g["add_mode"]
                    fired = False
                    if mode in ("continuation", "both"):
                        if side < 0 and score <= -(g["threshold"] + g["add_flow_delta"]) and c <= pos["last_add_px"] * (1 - g["add_spacing_pct"]):
                            fired = True
                        elif side > 0 and score >= (g["threshold"] + g["add_flow_delta"]) and c >= pos["last_add_px"] * (1 + g["add_spacing_pct"]):
                            fired = True
                    if not fired and mode in ("bounce", "both"):
                        if side < 0 and h >= pos["best"] * (1 + g["add_bounce_pct"]) and score <= -g["threshold"]:
                            fired = True
                        elif side > 0 and l <= pos["best"] * (1 - g["add_bounce_pct"]) and score >= g["threshold"]:
                            fired = True
                    if fired:
                        pending = {"kind": "add"}
        # entry
        if pos is None and pending is None:
            side = 0
            if score >= g["threshold"]:
                side = 1
            elif score <= -g["threshold"]:
                side = -1
            if side != 0:
                if g["direction"] == "long_only" and side < 0:
                    side = 0
                if g["direction"] == "short_only" and side > 0:
                    side = 0
            if side != 0 and g["web_filter"]:
                if side > 0 and (latest_sup is None or c < latest_sup):
                    side = 0
                if side < 0 and (latest_res is None or c > latest_res):
                    side = 0
            if side != 0:
                pending = {"kind": "entry", "side": side}
        curve.append((i, mark(c)))
    if pos is not None:
        close_pos(closes[-1], "end", int(rows[-1]["open_ms"]), n - 1)
        curve[-1] = (n - 1, cash)
    eq = [e for _, e in curve]
    final_eq = eq[-1] if eq else init_equity
    out: dict[str, Any] = {
        "final_equity": round(final_eq, 2), "total_return": round(final_eq / init_equity - 1, 4),
        "max_dd": round(max_drawdown(eq), 4), "trades": len(trades), "adds": adds,
        "partials": partials,
        "win_rate": round(sum(1 for t in trades if t["pnl"] > 0) / len(trades), 4) if trades else 0.0,
        "avg_r": round(sum(t["r"] for t in trades) / len(trades), 3) if trades else 0.0,
        "gene": g,
    }
    if split_ts is not None:
        split_i = next((i for i, r in enumerate(rows) if int(r["open_ms"]) >= split_ts), None)
        if split_i is not None:
            is_curve = [e for i, e in curve if i < split_i]
            oos_curve = [e for i, e in curve if i >= split_i]
            e_split = is_curve[-1] if is_curve else init_equity
            out.update({
                "is_return": round(e_split / init_equity - 1, 4),
                "is_dd": round(max_drawdown(is_curve), 4) if is_curve else 0.0,
                "is_trades": sum(1 for t in trades if t["exit_ts"] < split_ts),
                "oos_return": round(final_eq / e_split - 1, 4) if e_split > 0 else -1.0,
                "oos_dd": round(max_drawdown(oos_curve), 4) if oos_curve else 0.0,
                "oos_trades": sum(1 for t in trades if t["exit_ts"] >= split_ts),
            })
    return out

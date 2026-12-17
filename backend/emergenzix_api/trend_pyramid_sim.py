"""Monte-Carlo trend-following / pyramiding simulator on BTC 4h history.

Encodes the owner's philosophy:
- trade only with the main trend;
- initial and every add are sized from risk budget / stop distance;
- every add has a pre-defined stop; the add price must be on the safe side of
  the stop and the resulting average entry must stay on the profit side of the
  stop (short: avg > stop; long: avg < stop) — "拉开仓位与前线的距离";
- adds are allowed BOTH in trend continuation and on counter-trend bounces
  (owner removed the bounce-only restriction);
- stop distance floor 3.5%, cap 12%, risk per entry <= 8%, gross cap 10x;
- trailing stop only tightens; optional partial take-profit; channel exit;
- 1000 randomized parameter sets; report in-sample/out-of-sample metrics.
"""

from __future__ import annotations

import argparse
import json
import math
import random
import statistics
from collections import deque
from datetime import UTC, datetime
from pathlib import Path
from typing import Any

FEE = 0.0005
SLIP = 0.0002
MIN_STOP = 0.035
MAX_STOP = 0.12


def load_bars(path: Path) -> list[dict[str, float]]:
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


def max_drawdown(equity: list[float]) -> float:
    peak = equity[0] if equity else 0.0
    worst = 0.0
    for e in equity:
        peak = max(peak, e)
        if peak > 0:
            worst = min(worst, e / peak - 1)
    return -worst


def sample_params(rng: random.Random, max_gross: float = 10.0,
                  add_mode: str | None = None) -> dict[str, Any]:
    max_adds = rng.choice([0, 1, 2, 3])
    mode = add_mode or rng.choice(["both", "both", "continuation", "bounce"])
    return {
        "ema": rng.choice([50, 100, 150, 200]),
        "breakout": rng.choice([20, 30, 40, 50, 60, 80, 100]),
        "atr_mult": round(rng.uniform(1.2, 3.5), 2),
        "risk_pct": round(rng.uniform(0.02, 0.08), 3),
        "max_adds": max_adds,
        "add_mode": mode,
        "add_bounce_atr": round(rng.uniform(1.0, 3.0), 2),
        "add_breakout": rng.choice([3, 5, 8, 12, 20]),
        "add_min_bars": rng.choice([2, 4, 6, 8, 12]),
        "add_spacing_atr": round(rng.uniform(0.8, 2.5), 2),
        "add_risk_mults": [0.5, 0.25, 0.125],
        "min_avg_stop_gap": round(rng.uniform(0.0, 0.01), 3),
        "cushion_pct": round(rng.uniform(0.005, 0.03), 3),
        "trail_atr": round(rng.uniform(1.5, 4.0), 2),
        "trail_start_r": round(rng.uniform(0.5, 1.5), 2),
        "be_trigger_r": rng.choice([0.8, 1.0, 1.2, 99.0]),
        "exit_channel": rng.choice([10, 20, 30, 40, 60]),
        "partial_at_r": rng.choice([0.0, 1.0, 1.5, 2.0, 3.0]),
        "partial_frac": rng.choice([0.0, 0.25, 0.33, 0.5]),
        "max_gross": max_gross,
        "min_stop": MIN_STOP,
        "max_stop": MAX_STOP,
    }


def simulate(bars: list[dict[str, float]], params: dict[str, Any],
             init_equity: float = 1000.0, split_ts: int | None = None) -> dict[str, Any]:
    n = len(bars)
    opens = [b["o"] for b in bars]; highs = [b["h"] for b in bars]
    lows = [b["l"] for b in bars]; closes = [b["c"] for b in bars]
    ema_arr = ema(closes, params["ema"])
    atr_arr = atr(bars, 14)
    brk_hi = rolling_extreme(highs, params["breakout"], True)
    brk_lo = rolling_extreme(lows, params["breakout"], False)
    ex_hi = rolling_extreme(highs, params["exit_channel"], True)
    ex_lo = rolling_extreme(lows, params["exit_channel"], False)
    add_hi = rolling_extreme(highs, params["add_breakout"], True)
    add_lo = rolling_extreme(lows, params["add_breakout"], False)
    start = max(params["ema"], params["breakout"], params["exit_channel"],
                params["add_breakout"], 15) + 1
    cash = init_equity
    pos: dict[str, Any] | None = None
    pending: dict[str, Any] | None = None
    trades: list[dict[str, Any]] = []
    curve: list[tuple[int, float]] = []
    add_count = 0
    partial_count = 0
    min_stop = params["min_stop"]
    max_stop = params["max_stop"]
    fee = FEE

    def mark_equity(px: float) -> float:
        if pos is None:
            return cash
        return cash + pos["side"] * (px - pos["avg"]) * pos["qty"]

    def close_position(fill_base: float, reason: str, ts: int, idx: int) -> None:
        nonlocal cash, pos
        if pos is None:
            return
        side = pos["side"]
        qty = pos["qty"]
        fill = fill_base * (1 + SLIP) if side < 0 else fill_base * (1 - SLIP)
        # side<0 short exit = buy -> adverse is higher; side>0 long exit = sell -> lower
        pnl = side * (fill - pos["avg"]) * qty - fill * qty * fee
        cash += pnl
        pos["trade_pnl"] += pnl
        trades.append({
            "side": side, "entry_i": pos["entry_i"], "exit_i": idx,
            "entry_ts": pos["entry_ts"], "exit_ts": ts,
            "pnl": pos["trade_pnl"], "r": pos["trade_pnl"] / pos["init_risk"] if pos["init_risk"] else 0.0,
            "adds": pos["adds"], "reason": reason,
        })
        pos = None

    for i in range(start, n):
        b = bars[i]
        o, h, l, c = b["o"], b["h"], b["l"], b["c"]
        ts = b["t"]

        # 1) execute pending order at this bar's open
        if pending is not None:
            kind = pending["kind"]
            if kind == "entry" and pos is None:
                side = pending["side"]
                fill = o * (1 - SLIP) if side < 0 else o * (1 + SLIP)
                dist = min(max(params["atr_mult"] * atr_arr[i], fill * min_stop), fill * max_stop)
                stop = fill + dist if side < 0 else fill - dist
                risk_amount = cash * params["risk_pct"]
                qty = risk_amount / dist
                qty = min(qty, cash * params["max_gross"] / fill)
                if qty > 0:
                    entry_fee = fill * qty * fee
                    cash -= entry_fee
                    pos = {"side": side, "qty": qty, "avg": fill, "stop": stop, "init_dist": dist,
                           "init_risk": qty * dist, "adds": 0, "partial_done": False,
                           "best": fill, "last_add_i": -10**9, "last_add_px": fill,
                           "trade_pnl": -entry_fee, "entry_i": i, "entry_ts": ts}
                pending = None
            elif kind == "exit":
                close_position(o, pending.get("reason", "exit"), ts, i)
                pending = None
            elif kind == "add" and pos is not None:
                side = pos["side"]
                # gap through the old stop means the position should exit, not add
                if (side < 0 and o >= pos["stop"]) or (side > 0 and o <= pos["stop"]):
                    close_position(o, "stop_gap", ts, i)
                    pending = None
                elif pos["adds"] < params["max_adds"]:
                    fill = o * (1 - SLIP) if side < 0 else o * (1 + SLIP)
                    stop_ref = pending["stop_ref"]
                    cand = (max(stop_ref * 1.001, fill * (1 + min_stop)) if side < 0
                            else min(stop_ref * 0.999, fill * (1 - min_stop)))
                    if side < 0:
                        cand = min(pos["stop"], cand)
                        stop_ok = (cand >= fill * (1 + min_stop) and cand <= fill * (1 + max_stop))
                    else:
                        cand = max(pos["stop"], cand)
                        stop_ok = (cand <= fill * (1 - min_stop) and cand >= fill * (1 - max_stop))
                    if stop_ok:
                        # new average must stay on the profit side of the new stop
                        target = cand * (1 + params["min_avg_stop_gap"]) if side < 0 else cand * (1 - params["min_avg_stop_gap"])
                        q_old = pos["qty"]; avg_old = pos["avg"]
                        if side < 0 and avg_old > target > fill:
                            q_max_avg = q_old * (avg_old - target) / (target - fill)
                        elif side > 0 and avg_old < target < fill:
                            q_max_avg = q_old * (target - avg_old) / (fill - target)
                        else:
                            q_max_avg = 0.0
                        # cushion from the front line (new average must stay away from add price)
                        cushion = params["cushion_pct"]
                        if side < 0:
                            level = fill * (1 + cushion)
                            q_max_cush = q_old * (avg_old - level) / (level - fill) if avg_old > level else 0.0
                        else:
                            level = fill * (1 - cushion)
                            q_max_cush = q_old * (level - avg_old) / (fill - level) if avg_old < level else 0.0
                        mult = params["add_risk_mults"][min(pos["adds"], 2)]
                        risk_budget = cash * params["risk_pct"] * mult
                        q_max_risk = risk_budget / abs(cand - fill)
                        q_max_gross = (cash * params["max_gross"] - q_old * fill) / fill
                        q_add = min(q_max_avg, q_max_cush, q_max_risk, q_max_gross) * 0.99
                        if q_add > max(1e-12, q_old * 0.01):
                            add_fee = fill * q_add * fee
                            cash -= add_fee
                            new_qty = q_old + q_add
                            new_avg = (q_old * avg_old + q_add * fill) / new_qty
                            pos.update({"qty": new_qty, "avg": new_avg, "stop": cand,
                                        "adds": pos["adds"] + 1, "trade_pnl": pos["trade_pnl"] - add_fee,
                                        "last_add_i": i, "last_add_px": fill})
                            pos["best"] = min(pos["best"], fill) if side < 0 else max(pos["best"], fill)
                            add_count += 1
                pending = None

        # 2) intrabar stop check
        if pos is not None:
            side = pos["side"]; stop = pos["stop"]
            if side < 0 and h >= stop:
                base = o if o >= stop else stop
                close_position(base, "stop", ts, i)
            elif side > 0 and l <= stop:
                base = o if o <= stop else stop
                close_position(base, "stop", ts, i)

        # 3) manage open position at close
        if pos is not None and pending is None:
            side = pos["side"]
            if side < 0:
                pos["best"] = min(pos["best"], l)
            else:
                pos["best"] = max(pos["best"], h)
            profit_per_unit = side * (c - pos["avg"])
            profit_r = profit_per_unit / pos["init_dist"]
            # trailing stop (tighten only)
            if profit_r >= params["trail_start_r"]:
                atr_now = atr_arr[i]
                if side < 0:
                    cand = pos["best"] + params["trail_atr"] * atr_now
                    if profit_r >= params["be_trigger_r"]:
                        cand = min(cand, pos["avg"])
                    if cand > c and cand < pos["stop"]:
                        pos["stop"] = cand
                else:
                    cand = pos["best"] - params["trail_atr"] * atr_now
                    if profit_r >= params["be_trigger_r"]:
                        cand = max(cand, pos["avg"])
                    if cand < c and cand > pos["stop"]:
                        pos["stop"] = cand
            # partial take-profit
            if (not pos["partial_done"] and params["partial_at_r"] > 0
                    and params["partial_frac"] > 0 and profit_r >= params["partial_at_r"]):
                frac = params["partial_frac"]
                q_part = pos["qty"] * frac
                if q_part > 0:
                    fill = c * (1 + SLIP) if side < 0 else c * (1 - SLIP)
                    pnl = side * (fill - pos["avg"]) * q_part - fill * q_part * fee
                    cash += pnl
                    pos["trade_pnl"] += pnl
                    pos["qty"] -= q_part
                    pos["partial_done"] = True
                    partial_count += 1
            # channel exit at close -> next open
            if pos is not None:
                if side < 0 and c > ex_hi[i - 1]:
                    pending = {"kind": "exit", "reason": "channel"}
                elif side > 0 and c < ex_lo[i - 1]:
                    pending = {"kind": "exit", "reason": "channel"}
            # add signal at close -> next open
            if pending is None and pos is not None and pos["adds"] < params["max_adds"]:
                if i - pos["last_add_i"] >= params["add_min_bars"]:
                    mode = params["add_mode"]
                    fired = False
                    stop_ref = 0.0
                    # continuation
                    if mode in ("continuation", "both"):
                        if side < 0 and c < add_lo[i - 1] and c <= pos["last_add_px"] - params["add_spacing_atr"] * atr_arr[i]:
                            fired = True; stop_ref = max(h, highs[i - 1]) if i > 0 else h
                        elif side > 0 and c > add_hi[i - 1] and c >= pos["last_add_px"] + params["add_spacing_atr"] * atr_arr[i]:
                            fired = True; stop_ref = min(l, lows[i - 1]) if i > 0 else l
                    # bounce
                    if not fired and mode in ("bounce", "both"):
                        if side < 0 and h >= pos["best"] + params["add_bounce_atr"] * atr_arr[i]:
                            fired = True; stop_ref = h
                        elif side > 0 and l <= pos["best"] - params["add_bounce_atr"] * atr_arr[i]:
                            fired = True; stop_ref = l
                    if fired:
                        pending = {"kind": "add", "stop_ref": stop_ref}

        # 4) entry signal at close (only when flat and no pending)
        if pos is None and pending is None:
            if c < ema_arr[i] and c < brk_lo[i - 1]:
                pending = {"kind": "entry", "side": -1}
            elif c > ema_arr[i] and c > brk_hi[i - 1]:
                pending = {"kind": "entry", "side": 1}

        curve.append((i, mark_equity(c)))

    if pos is not None:
        close_position(bars[-1]["c"], "end", bars[-1]["t"], n - 1)
        curve[-1] = (n - 1, cash)

    eq = [e for _, e in curve]
    final_eq = eq[-1] if eq else init_equity
    years = (bars[-1]["t"] - bars[start]["t"]) / (365.25 * 24 * 3600 * 1000)
    cagr = (final_eq / init_equity) ** (1 / years) - 1 if years > 0 and final_eq > 0 else -1.0
    dd = max_drawdown(eq)
    # split metrics
    is_ret = oos_ret = cagr_is = cagr_oos = None
    dd_is = dd_oos = None
    is_trades = oos_trades = None
    if split_ts is not None:
        split_i = next((i for i, b in enumerate(bars) if b["t"] >= split_ts), None)
        if split_i is not None:
            is_curve = [e for i, e in curve if i < split_i]
            oos_curve = [e for i, e in curve if i >= split_i]
            e_split = is_curve[-1] if is_curve else init_equity
            is_ret = e_split / init_equity - 1
            oos_ret = final_eq / e_split - 1 if e_split > 0 else -1.0
            dd_is = max_drawdown(is_curve) if is_curve else 0.0
            dd_oos = max_drawdown(oos_curve) if oos_curve else 0.0
            yrs_is = (bars[split_i]["t"] - bars[start]["t"]) / (365.25 * 24 * 3600 * 1000)
            yrs_oos = (bars[-1]["t"] - bars[split_i]["t"]) / (365.25 * 24 * 3600 * 1000)
            cagr_is = (e_split / init_equity) ** (1 / yrs_is) - 1 if yrs_is > 0 and e_split > 0 else -1.0
            cagr_oos = (final_eq / e_split) ** (1 / yrs_oos) - 1 if yrs_oos > 0 and e_split > 0 else -1.0
            is_trades = sum(1 for t in trades if t["exit_ts"] < bars[split_i]["t"])
            oos_trades = len(trades) - is_trades
    wins = sum(1 for t in trades if t["pnl"] > 0)
    gross_win = sum(t["pnl"] for t in trades if t["pnl"] > 0)
    gross_loss = -sum(t["pnl"] for t in trades if t["pnl"] < 0)
    return {
        "final_equity": round(final_eq, 2), "total_return": round(final_eq / init_equity - 1, 4),
        "cagr": round(cagr, 4), "max_dd": round(dd, 4),
        "trades": len(trades), "win_rate": round(wins / len(trades), 4) if trades else 0.0,
        "avg_r": round(statistics.mean(t["r"] for t in trades), 3) if trades else 0.0,
        "profit_factor": round(gross_win / gross_loss, 3) if gross_loss > 0 else (999.0 if gross_win > 0 else 0.0),
        "adds": add_count, "partials": partial_count,
        "is_return": round(is_ret, 4) if is_ret is not None else None,
        "is_cagr": round(cagr_is, 4) if cagr_is is not None else None,
        "is_dd": round(dd_is, 4) if dd_is is not None else None,
        "is_trades": is_trades,
        "oos_return": round(oos_ret, 4) if oos_ret is not None else None,
        "oos_cagr": round(cagr_oos, 4) if cagr_oos is not None else None,
        "oos_dd": round(dd_oos, 4) if dd_oos is not None else None,
        "oos_trades": oos_trades,
        "params": params,
    }


def main() -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument("--runs", type=int, default=1000)
    parser.add_argument("--seed", type=int, default=20261217)
    parser.add_argument("--bars", type=Path, default=Path("outputs/four-hour-roll-v1/data/BTCUSDT-4h.json"))
    parser.add_argument("--out", type=Path, default=Path("outputs/trend-pyramid-sim-2026-12/results.json"))
    parser.add_argument("--max-gross", type=float, default=10.0)
    parser.add_argument("--add-mode", default=None)
    args = parser.parse_args()
    bars = load_bars(args.bars)
    split_ts = int(datetime(2025, 1, 1, tzinfo=UTC).timestamp() * 1000)
    rng = random.Random(args.seed)
    results = []
    for k in range(args.runs):
        params = sample_params(rng, max_gross=args.max_gross, add_mode=args.add_mode)
        res = simulate(bars, params, split_ts=split_ts)
        res["run"] = k
        results.append(res)
        if (k + 1) % 100 == 0:
            print(f"{k + 1}/{args.runs} done", flush=True)
    args.out.parent.mkdir(parents=True, exist_ok=True)
    args.out.write_text(json.dumps({"runs": len(results), "seed": args.seed,
                                    "max_gross": args.max_gross, "results": results},
                                   ensure_ascii=False, indent=1), encoding="utf-8")
    print("saved", args.out)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())

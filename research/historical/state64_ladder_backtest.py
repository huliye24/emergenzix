#!/usr/bin/env python3
"""Kairos Historical Lab: causal State64 ladder replay.

Replays Binance USD-M 4h/1d klines. No future data is used. Research only:
this script never submits an order.

Rules: 71 USDT capital, 20 USDT shared risk, 5 USDT tranches, max 4 tranches,
independent 2.5 ATR4h stops, BTC 20x / ETH 15x margin caps.
"""
from __future__ import annotations

import argparse
import bisect
import hashlib
import json
import math
import statistics
import time
import urllib.parse
import urllib.request
from datetime import UTC, datetime
from pathlib import Path
from typing import Any

from consensus_phase import ADD_PHASES, ENTRY_PHASES, EXIT_PHASES, classify_phase

BASE = "https://fapi.binance.com/fapi/v1/klines"
PROXY = "http://127.0.0.1:7890"
SYMBOLS = ("BTCUSDT", "ETHUSDT")
LEVERAGE = {"BTCUSDT": 20, "ETHUSDT": 15}
STEP = {"BTCUSDT": 0.001, "ETHUSDT": 0.001}
FEE = 0.0005
SLIP = 0.0002
CAPITAL = 71.0
RISK_BUDGET = 20.0
GLOBAL_LOSS_CAP = 20.0
TRANCHE_RISK = 5.0
MAX_TRANCHES = 4
ATR_STOP = 2.5
ADD_ATR = 0.5


def _open(url: str):
    opener = urllib.request.build_opener(urllib.request.ProxyHandler({"http": PROXY, "https": PROXY}))
    req = urllib.request.Request(url, headers={"User-Agent": "KairosHistoricalLab/1.0"})
    return opener.open(req, timeout=30)


def fetch_klines(symbol: str, interval: str, start_ms: int, end_ms: int) -> list[dict]:
    ms = 4 * 3600 * 1000 if interval == "4h" else 24 * 3600 * 1000
    rows: list[dict] = []
    start = start_ms
    while start < end_ms:
        params = urllib.parse.urlencode({"symbol": symbol, "interval": interval,
                                         "startTime": start, "endTime": end_ms, "limit": 1500})
        with _open(f"{BASE}?{params}") as r:
            raw = json.loads(r.read().decode())
        if not raw:
            break
        for x in raw:
            rows.append({"open_ms": int(x[0]), "close_ms": int(x[6]), "open": float(x[1]),
                         "high": float(x[2]), "low": float(x[3]), "close": float(x[4]),
                         "volume": float(x[5]), "quote_volume": float(x[7]),
                         "taker_buy_quote": float(x[10]) if len(x) > 10 else 0.0})
        last_open = int(raw[-1][0])
        if last_open < start:
            break
        start = last_open + ms
        if len(raw) < 1500:
            break
        time.sleep(0.12)
    dedup = {r["open_ms"]: r for r in rows if r["close_ms"] <= end_ms}
    return [dedup[k] for k in sorted(dedup)]


def ema(vals: list[float], period: int) -> list[float]:
    k = 2.0 / (period + 1)
    e = vals[0]
    out = []
    for v in vals:
        e = v * k + e * (1 - k)
        out.append(e)
    return out


def trend_series(closes: list[float]) -> list[str]:
    if len(closes) < 220:
        return ["unknown"] * len(closes)
    e = ema(closes, 200)
    out = []
    for i in range(len(closes)):
        if i < 220:
            out.append("unknown")
        else:
            slope = (e[i] - e[i - 20]) / e[i - 20] * 100
            out.append("up" if slope > 0.5 else "down" if slope < -0.5 else "range")
    return out


def atr_series(rows: list[dict]) -> list[float]:
    out, trs, prev = [], [], 0.0
    for i, b in enumerate(rows):
        tr = b["high"] - b["low"]
        if i:
            tr = max(tr, abs(b["high"] - prev), abs(b["low"] - prev))
        trs.append(tr)
        start = max(0, len(trs) - 14)
        out.append(sum(trs[start:]) / (len(trs) - start))
        prev = b["close"]
    return out


def build_features(h4: list[dict], d1: list[dict]) -> list[dict | None]:
    closes4 = [r["close"] for r in h4]
    closes1 = [r["close"] for r in d1]
    tr4, tr1 = trend_series(closes4), trend_series(closes1)
    atr4 = atr_series(h4)
    d_close = [r["close_ms"] for r in d1]
    states: list[dict | None] = []
    prev_phase = "DISAGREEMENT"
    for i, b in enumerate(h4):
        j = bisect.bisect_right(d_close, b["close_ms"]) - 1
        if i < 220 or j < 220 or i == 0:
            states.append(None)
            continue
        vols = [x["volume"] for x in h4[:i]]
        vol_high = i >= 20 and b["volume"] > statistics.median(vols[i - 20:i])
        taker = b["quote_volume"] > 0 and b["taker_buy_quote"] / b["quote_volume"] > 0.5
        atr_high = i >= 20 and atr4[i] > statistics.median(atr4[i - 20:i])
        bits = [1 if tr1[j] == "up" else 0, 1 if tr4[i] == "up" else 0,
                1 if b["close"] > h4[i - 1]["close"] else 0,
                1 if vol_high else 0, 1 if taker else 0, 1 if atr_high else 0]
        label = "".join(str(x) for x in bits)
        side = 1 if tr1[j] == "up" and tr4[i] == "up" else (-1 if tr1[j] == "down" and tr4[i] == "down" else 0)
        phase = classify_phase(side=side, bits=bits, prev_phase=prev_phase)
        prev_phase = phase
        states.append({"label": label, "bits": bits, "side": side, "atr": atr4[i],
                       "tr1": tr1[j], "tr4": tr4[i], "phase": phase})
    return states


def simulate(data: dict[str, tuple[list[dict], list[dict]]], start_ms: int, end_ms: int,
             phase_gate: bool = False) -> dict[str, Any]:
    prepared = {}
    for s, (h4, d1) in data.items():
        prepared[s] = (h4, d1, build_features(h4, d1))
    timeline = sorted({r["close_ms"] for h4, _ in data.values() for r in h4
                       if start_ms <= r["close_ms"] <= end_ms})
    by_ts = {s: {r["close_ms"]: r for r in h4} for s, (h4, _) in data.items()}
    states = {s: {h4[i]["close_ms"]: f for i, f in enumerate(prep[2])} for s, prep in prepared.items()}

    tranches: list[dict] = []
    trades: list[dict] = []
    realized = 0.0
    equity_points: list[dict] = []
    peak = CAPITAL
    max_dd = 0.0
    max_open_risk = 0.0
    bankrupt = False
    bankrupt_at = None
    halted = False
    halted_at = None

    def close_tranche(t: dict, bar: dict, fill: float, why: str) -> None:
        nonlocal realized
        q = float(t["qty"])
        fee = abs(q) * fill * FEE
        realized += q * (fill - float(t["entry"])) - fee
        trades.append({**{k: t[k] for k in ("symbol", "side", "kind", "entry", "stop", "qty", "entry_ms")},
                       "exit": fill, "exit_ms": bar["close_ms"], "reason": why,
                       "pnl": q * (fill - float(t["entry"])) - fee - float(t.get("entry_fee", 0.0))})

    for ts in timeline:
        # 1) independent stops are checked before new entries
        for s in list({t["symbol"] for t in tranches}):
            bar = by_ts[s].get(ts)
            if bar is None:
                continue
            for t in list(tranches):
                if t["symbol"] != s:
                    continue
                side = 1 if t["qty"] > 0 else -1
                if side > 0 and bar["low"] <= t["stop"]:
                    fill = (min(bar["open"], t["stop"]) if bar["open"] <= t["stop"] else t["stop"]) * (1 - SLIP)
                    close_tranche(t, bar, fill, "stop")
                    tranches.remove(t)
                elif side < 0 and bar["high"] >= t["stop"]:
                    fill = (max(bar["open"], t["stop"]) if bar["open"] >= t["stop"] else t["stop"]) * (1 + SLIP)
                    close_tranche(t, bar, fill, "stop")
                    tranches.remove(t)
        open_risk = sum(abs(t["qty"]) * abs(t["entry"] - t["stop"]) for t in tranches)
        max_open_risk = max(max_open_risk, open_risk)
        # 2) equity mark
        unrealized = 0.0
        for t in tranches:
            bar = by_ts[t["symbol"]].get(ts)
            if bar:
                unrealized += t["qty"] * (bar["close"] - t["entry"])
        equity = CAPITAL + realized + unrealized
        if equity <= 0 and tranches:
            # A real leveraged account cannot continue with negative equity.
            # Flatten at the current close and stop the strategy.
            for t in list(tranches):
                bar = by_ts[t["symbol"]].get(ts)
                if bar:
                    close_tranche(t, bar, bar["close"], "bankrupt")
                tranches.remove(t)
            equity = max(0.0, CAPITAL + realized)
            equity_points.append({"t": ts, "equity": round(equity, 4)})
            peak = max(peak, equity)
            max_dd = max(max_dd, (peak - equity) / peak if peak else 0)
            bankrupt = True
            bankrupt_at = ts
            break
        peak = max(peak, equity)
        max_dd = max(max_dd, (peak - equity) / peak if peak else 0)
        equity_points.append({"t": ts, "equity": round(equity, 4)})
        # Global cumulative loss cap: 71 - 20 = 51 USDT. The risk budget is
        # open risk, not a lifetime loss budget; this cap keeps the account alive.
        if equity <= CAPITAL - GLOBAL_LOSS_CAP:
            for t in list(tranches):
                bar = by_ts[t["symbol"]].get(ts)
                if bar:
                    close_tranche(t, bar, bar["close"], "loss_cap")
                tranches.remove(t)
            halted = True
            halted_at = ts
            equity = CAPITAL + realized
            equity_points.append({"t": ts, "equity": round(equity, 4)})
            peak = max(peak, equity)
            max_dd = max(max_dd, (peak - equity) / peak if peak else 0)
            break
        # 3) new probe/add at the close, using only state at this timestamp
        for s in SYMBOLS:
            if ts not in by_ts[s]:
                continue
            state = states[s].get(ts)
            bar = by_ts[s][ts]
            own = [t for t in tranches if t["symbol"] == s]
            # Trend reversal / invalidation exit: close if the State64 direction
            # is no longer the position direction (including range/unknown).
            if own:
                own_side = 1 if own[-1]["qty"] > 0 else -1
                phase_exit = bool(phase_gate and state and state.get("phase") in EXIT_PHASES)
                if not state or state["side"] == 0 or state["side"] != own_side or phase_exit:
                    for t in own:
                        close_tranche(t, bar, bar["close"], "phase_exit" if phase_exit else "state_exit")
                        tranches.remove(t)
                    continue
            if not state or state["side"] == 0:
                continue
            if phase_gate and not own and state.get("phase") not in ENTRY_PHASES:
                continue
            if len(tranches) >= MAX_TRANCHES:
                continue
            if not own:
                side, kind, risk = state["side"], "probe", TRANCHE_RISK
            else:
                last = own[-1]
                side = 1 if last["qty"] > 0 else -1
                if state["side"] != side:
                    continue
                if phase_gate and state.get("phase") not in ADD_PHASES:
                    continue
                if side > 0:
                    favorable = bar["close"] - last["entry"] >= ADD_ATR * state["atr"]
                else:
                    favorable = last["entry"] - bar["close"] >= ADD_ATR * state["atr"]
                if not favorable:
                    continue
                risk = TRANCHE_RISK
            open_risk = sum(abs(t["qty"]) * abs(t["entry"] - t["stop"]) for t in tranches)
            if open_risk + risk > RISK_BUDGET + 1e-9:
                continue
            entry = bar["close"] * (1 + SLIP if side > 0 else 1 - SLIP)
            stop = entry - side * ATR_STOP * state["atr"]
            dist = abs(entry - stop)
            if dist <= 0:
                continue
            qty = math.floor((risk / dist) / STEP[s] + 1e-9) * STEP[s]
            if qty <= 0:
                continue
            notional = qty * entry
            margin = notional / LEVERAGE[s]
            used_margin = sum(abs(t["qty"]) * t["entry"] / LEVERAGE[t["symbol"]] for t in tranches)
            if used_margin + margin > CAPITAL + 1e-9:
                continue
            entry_fee = qty * entry * FEE
            realized -= entry_fee
            tranches.append({"symbol": s, "side": side, "kind": kind, "entry": entry, "stop": stop,
                             "qty": side * qty, "entry_ms": ts, "entry_fee": entry_fee,
                             "entry_state": state["label"], "risk": risk})
        # 4) final mark is written on every event
    # close remaining positions at the final close
    final_ts = timeline[-1] if timeline else end_ms
    for t in list(tranches):
        bar = by_ts[t["symbol"]].get(final_ts)
        if bar is None:
            continue
        close_tranche(t, bar, bar["close"], "end")
        tranches.remove(t)
    final_equity = 0.0 if bankrupt else CAPITAL + realized
    peak = max(peak, final_equity)
    max_dd = max(max_dd, (peak - final_equity) / peak if peak else 0)
    wins = [t for t in trades if t["pnl"] > 0]
    losses = [t for t in trades if t["pnl"] < 0]
    gross_win = sum(t["pnl"] for t in wins)
    gross_loss = -sum(t["pnl"] for t in losses)
    return {
        "symbols": list(data), "events": len(timeline), "start_ms": start_ms, "end_ms": end_ms,
        "capital": CAPITAL, "final_equity": round(final_equity, 4),
        "net_pnl": round(final_equity - CAPITAL, 4),
        "return_pct": round((final_equity / CAPITAL - 1) * 100, 4),
        "max_drawdown_pct": round(max_dd * 100, 4),
        "trades": len(trades), "wins": len(wins), "losses": len(losses),
        "win_rate_pct": round(len(wins) / len(trades) * 100, 2) if trades else 0.0,
        "profit_factor": round(gross_win / gross_loss, 3) if gross_loss else None,
        "avg_win": round(gross_win / len(wins), 4) if wins else 0.0,
        "avg_loss": round(-gross_loss / len(losses), 4) if losses else 0.0,
        "max_open_risk_usdt": round(max_open_risk, 4),
        "bankrupt": bankrupt, "bankrupt_at": bankrupt_at,
        "halted": halted, "halted_at": halted_at, "phase_gate": phase_gate,
        "trades_detail": trades, "equity_points": equity_points,
    }


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--start", default="2022-01-01")
    ap.add_argument("--end", default="2026-12-20")
    ap.add_argument("--out", type=Path, default=Path("/data/kairos-lab/emx-dev/research/historical/runs"))
    ap.add_argument("--phase-gate", action="store_true", help="use consensus phase entry/exit gates")
    args = ap.parse_args()
    start_ms = int(datetime.fromisoformat(args.start).replace(tzinfo=UTC).timestamp() * 1000)
    end_ms = int(datetime.fromisoformat(args.end).replace(tzinfo=UTC).timestamp() * 1000)
    data = {}
    manifest = {"start": args.start, "end": args.end, "symbols": {}, "fetched_at": datetime.now(UTC).isoformat()}
    for s in SYMBOLS:
        h4 = fetch_klines(s, "4h", start_ms, end_ms)
        d1 = fetch_klines(s, "1d", start_ms, end_ms)
        if len(h4) < 300 or len(d1) < 260:
            raise SystemExit(f"insufficient data {s}: h4={len(h4)} d1={len(d1)}")
        data[s] = (h4, d1)
        manifest["symbols"][s] = {"h4": len(h4), "d1": len(d1),
                                  "h4_sha256": hashlib.sha256(json.dumps(h4, sort_keys=True).encode()).hexdigest(),
                                  "d1_sha256": hashlib.sha256(json.dumps(d1, sort_keys=True).encode()).hexdigest()}
    result = simulate(data, start_ms, end_ms, phase_gate=args.phase_gate)
    run_id = datetime.now(UTC).strftime("%Y%m%dT%H%M%SZ")
    out = args.out / run_id
    out.mkdir(parents=True, exist_ok=True)
    (out / "summary.json").write_text(json.dumps(result, ensure_ascii=False, indent=1) + "\n", encoding="utf-8")
    (out / "manifest.json").write_text(json.dumps(manifest, ensure_ascii=False, indent=1) + "\n", encoding="utf-8")
    print(json.dumps({k: v for k, v in result.items() if k not in ("trades_detail", "equity_points")},
                     ensure_ascii=False, indent=1))
    print("RUN", out)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())

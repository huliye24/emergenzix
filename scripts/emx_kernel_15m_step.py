"""Real historical 15m adapter run for the new EMX kernel.

Fetches 4h/15m/5m data, generates causal 15m signals, and runs Scalp15Engine.
If any 4h V4 A/B setup exists in the day, 15m is skipped (4h priority).
No legacy accounts, no model call, no live orders.
"""
from __future__ import annotations

import argparse
import json
import shutil
import sys
import time
from datetime import UTC, datetime, timedelta
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT / "backend"))
sys.path.insert(0, str(ROOT / "scripts"))

import httpx  # noqa: E402
from v3_backtest_30d import fetch_klines  # noqa: E402
from emergenzix_api.v4_signal import ema, atr, confirmation, donchian_breakout, simple_4h_setup, trend_state  # noqa: E402
from emergenzix_api.risk_kernel import TradeSignal, Side  # noqa: E402
from emergenzix_api.decision_grammar import Module, Permission  # noqa: E402
from emx_kernel import EventLedger  # noqa: E402
from emx_kernel.scalp15 import Scalp15Engine  # noqa: E402
from emx_kernel.review_gate import evaluate_review_file  # noqa: E402

BASE = "https://fapi.binance.com"


def _conv(raw):
    return [{"t": int(x[0]), "open": float(x[1]), "high": float(x[2]),
             "low": float(x[3]), "close": float(x[4])} for x in raw]


def fetch5(c, start_ms, end_ms):
    out = {}
    cur = start_ms
    while cur < end_ms:
        d = c.get(BASE + "/fapi/v1/klines", params={"symbol": "BTCUSDT", "interval": "5m",
                                                     "startTime": cur, "endTime": end_ms, "limit": 1500}).json()
        if not d:
            break
        for x in d:
            out[int(x[0])] = x
        cur = int(d[-1][0]) + 300000
        time.sleep(0.02)
    return [{"t": k, "close": float(out[k][4])} for k in sorted(out)]


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--start", required=True)
    ap.add_argument("--ledger-out", required=True)
    ap.add_argument("--bars-out", required=True)
    ap.add_argument("--signals-out", required=True)
    ap.add_argument("--summary-out", required=True)
    ap.add_argument("--initial-equity", type=float, default=1569.77)
    ap.add_argument("--proxy", default="http://127.0.0.1:7890")
    ap.add_argument("--analyst-report", default=None)
    ap.add_argument("--require-review", action="store_true")
    args = ap.parse_args()
    gate = evaluate_review_file(args.analyst_report, required=args.require_review)
    start = datetime.fromisoformat(args.start.replace("Z", "+00:00")).astimezone(UTC)
    end = start + timedelta(hours=24)
    start_ms, end_ms = int(start.timestamp() * 1000), int(end.timestamp() * 1000)
    warm4 = int((start - timedelta(days=90)).timestamp() * 1000)
    with httpx.Client(proxy=args.proxy, timeout=30.0) as c:
        rows4 = _conv(fetch_klines(c, "BTCUSDT", "4h", warm4, end_ms))
        rows15 = _conv(fetch_klines(c, "BTCUSDT", "15m", int((start - timedelta(days=3)).timestamp() * 1000), end_ms))
        rows5 = fetch5(c, int((start - timedelta(days=1)).timestamp() * 1000), end_ms)
    c5 = {r["t"]: r["close"] for r in rows5}
    closes15 = [r["close"] for r in rows15]
    e200 = ema(closes15, 200)
    atr15 = atr(rows15)

    def confirm5(bar_close_ms: int, side: str) -> bool:
        vals = [c5.get(bar_close_ms - k * 300000) for k in (4, 3, 2, 1)]
        if any(v is None for v in vals):
            return False
        diffs = [vals[i] - vals[i - 1] for i in range(1, 4)]
        return all(d > 0 for d in diffs) if side == "LONG" else all(d < 0 for d in diffs)

    for i, r in enumerate(rows15):
        if not (start_ms <= r["t"] < end_ms):
            continue

    # 4h A/B priority: skip the whole day if any v4 4h setup exists
    setups_4h = []
    for i, r in enumerate(rows4):
        if not (start_ms <= r["t"] < end_ms):
            continue
        close_ms = r["t"] + 4 * 3600 * 1000
        c15 = [next((x["close"] for x in rows15 if x["t"] == close_ms - k * 900000), None) for k in (4, 3, 2, 1)]
        c15 = [x for x in c15 if x is not None]
        out = simple_4h_setup(rows4[:i + 1], c15)
        if out["setup"] in ("SHORT_ENTRY_SETUP", "LONG_ENTRY_SETUP"):
            setups_4h.append(r["t"])
    if setups_4h:
        summary = {"window": f"{start.isoformat()} -> {end.isoformat()}", "skipped": "4h_priority",
                   "4h_setups": setups_4h, "signals": 0, "bars": 0, "final": None}
        Path(args.summary_out).write_text(json.dumps(summary, ensure_ascii=False, indent=1), encoding="utf-8")
        print(json.dumps(summary, ensure_ascii=False))
        return 0

    bars, signals = [], []
    for i, r in enumerate(rows15):
        if not (start_ms <= r["t"] < end_ms):
            continue
        close_ms = r["t"] + 900000
        # latest completed 4h bar
        j = -1
        for k, b in enumerate(rows4):
            if b["t"] + 4 * 3600 * 1000 <= close_ms:
                j = k
            else:
                break
        trend = trend_state(rows4[:j + 1])["trend"] if j >= 0 else "unknown"
        bar = {"ts": r["t"], "open": r["open"], "high": r["high"], "low": r["low"],
               "close": r["close"], "atr": round(atr15[i], 8), "trend_4h": trend}
        bars.append(bar)
        sig = None
        if trend in ("up", "down") and i >= 200 and i >= 21:
            direction = "long" if trend == "up" else "short"
            aligned = r["close"] > e200[i] and e200[i] > e200[i - 20] if direction == "long" else \
                r["close"] < e200[i] and e200[i] < e200[i - 20]
            if aligned and donchian_breakout(closes15[:i + 1], direction) and confirm5(close_ms, trend.upper()):
                side = Side.LONG if direction == "long" else Side.SHORT
                perm = Permission.LONG_ONLY if direction == "long" else Permission.SHORT_ONLY
                sd = float(1.5 * atr15[i])
                if sd > 0:
                    sig = TradeSignal(symbol="BTCUSDT", module=Module.SCALP_15M, permission=perm,
                                      side=side, reference_price=r["close"], stop_distance=sd)
                    signals.append({"ts": r["t"], "symbol": "BTCUSDT", "module": "15M_SCALP",
                                    "permission": perm.value, "side": side.value,
                                    "reference_price": r["close"], "stop_distance": sd})
    # Generate signals first, then replay through the event-sourced 15m engine.
    ledger = EventLedger(args.ledger_out)
    engine = Scalp15Engine(ledger, symbol="BTCUSDT", initial_equity=args.initial_equity)
    sig_by_ts = {x["ts"]: x for x in signals}
    for bar in bars:
        s = sig_by_ts.get(bar["ts"])
        sig = None
        if s:
            sig = TradeSignal(symbol="BTCUSDT", module=Module.SCALP_15M,
                              permission=Permission(s["permission"]), side=Side(s["side"]),
                              reference_price=s["reference_price"], stop_distance=s["stop_distance"])
        engine.on_bar(bar, signal=sig, model_action=gate.model_action,
                      model_confidence=gate.model_confidence)
    summary = {"window": f"{start.isoformat()} -> {end.isoformat()}", "skipped": None,
               "4h_setups": [], "bars": len(bars), "signals": signals,
               "final": {"equity": round(engine.state.equity, 2), "realized": round(engine.state.realized, 2),
                         "unrealized": round(engine.state.unrealized, 2), "side": engine.state.side,
                         "qty": engine.state.qty, "batches": engine.state.batches,
                         "bars_in": engine.state.bars_in, "tp4_done": engine.state.tp4_done},
               "review_gate": {"stance": gate.stance, "valid": gate.valid,
                               "allow_new_entries": gate.allow_new_entries,
                               "risk_fraction": gate.risk_fraction, "reason": gate.reason},
               "ledger_hash": ledger.last_hash, "events": len(ledger.events)}
    Path(args.bars_out).write_text("\n".join(json.dumps(b) for b in bars) + ("\n" if bars else ""), encoding="utf-8")
    Path(args.signals_out).write_text("\n".join(json.dumps(s) for s in signals) + ("\n" if signals else ""), encoding="utf-8")
    Path(args.summary_out).write_text(json.dumps(summary, ensure_ascii=False, indent=1), encoding="utf-8")
    print(json.dumps({"window": summary["window"], "bars": len(bars), "signals": len(signals),
                      "final": summary["final"], "hash": ledger.last_hash, "events": len(ledger.events)},
                     ensure_ascii=False))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())

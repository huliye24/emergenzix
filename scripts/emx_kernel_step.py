"""Advance the new EMX kernel by one historical day using real Binance bars + v4 signals.

Inputs: existing event ledger (or none), start timestamp, symbol.
Outputs: extended ledger, bars/signals JSONL, daily summary.
No legacy account JSON, no exchange, no model call, no live orders.
"""
from __future__ import annotations

import argparse
import json
import shutil
import sys
from datetime import UTC, datetime, timedelta
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT / "backend"))
sys.path.insert(0, str(ROOT / "scripts"))

import httpx  # noqa: E402
from v3_backtest_30d import fetch_klines  # noqa: E402
from emergenzix_api.v4_signal import simple_4h_setup, atr  # noqa: E402
from emergenzix_api.risk_kernel import TradeSignal, Side  # noqa: E402
from emergenzix_api.decision_grammar import Module, Permission  # noqa: E402
from emx_kernel import EventLedger, PaperEngine  # noqa: E402
from emx_kernel.review_gate import evaluate_review_file  # noqa: E402


def _conv(raw):
    return [{"t": int(x[0]), "open": float(x[1]), "high": float(x[2]),
             "low": float(x[3]), "close": float(x[4])} for x in raw]


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--start", required=True, help="ISO UTC start, e.g. 2026-12-04T12:00:00+00:00")
    ap.add_argument("--symbol", default="BTCUSDT")
    ap.add_argument("--ledger-in", default=None)
    ap.add_argument("--ledger-out", required=True)
    ap.add_argument("--bars-out", required=True)
    ap.add_argument("--signals-out", required=True)
    ap.add_argument("--summary-out", required=True)
    ap.add_argument("--proxy", default="http://127.0.0.1:7890")
    ap.add_argument("--fee-bps", type=float, default=7.0)
    ap.add_argument("--initial-equity", type=float, default=1000.0)
    ap.add_argument("--analyst-report", default=None)
    ap.add_argument("--require-review", action="store_true")
    args = ap.parse_args()
    gate = evaluate_review_file(args.analyst_report, required=args.require_review)

    start = datetime.fromisoformat(args.start.replace("Z", "+00:00")).astimezone(UTC)
    end = start + timedelta(hours=24)
    start_ms, end_ms = int(start.timestamp() * 1000), int(end.timestamp() * 1000)
    warm_ms = int((start - timedelta(days=90)).timestamp() * 1000)
    ledger_out = Path(args.ledger_out)
    if args.ledger_in and Path(args.ledger_in) != ledger_out:
        ledger_out.parent.mkdir(parents=True, exist_ok=True)
        shutil.copyfile(args.ledger_in, ledger_out)

    with httpx.Client(proxy=args.proxy, timeout=30.0) as c:
        rows4 = _conv(fetch_klines(c, args.symbol, "4h", warm_ms, end_ms))
        rows15 = _conv(fetch_klines(c, args.symbol, "15m",
                                    int((start - timedelta(days=3)).timestamp() * 1000), end_ms))
    c15 = {r["t"]: r["close"] for r in rows15}
    ledger = EventLedger(ledger_out)
    engine = PaperEngine(ledger, symbol=args.symbol, initial_equity=args.initial_equity,
                         fee_bps=args.fee_bps)
    bars, signals = [], []
    for i, r in enumerate(rows4):
        if not (start_ms <= r["t"] < end_ms):
            continue
        atr4 = atr(rows4[:i + 1])[-1]
        bar = {"ts": r["t"], "open": r["open"], "high": r["high"], "low": r["low"],
               "close": r["close"], "atr": round(atr4, 8)}
        bars.append(bar)
        close_ms = r["t"] + 4 * 3600 * 1000
        closes = [c15.get(close_ms - k * 900000) for k in (4, 3, 2, 1)]
        closes = [x for x in closes if x is not None]
        setup = simple_4h_setup(rows4[:i + 1], closes)
        sig = None
        if setup["setup"] in ("SHORT_ENTRY_SETUP", "LONG_ENTRY_SETUP"):
            side = Side.SHORT if setup["setup"] == "SHORT_ENTRY_SETUP" else Side.LONG
            sig = TradeSignal(symbol=args.symbol, module=Module.SWING_4H,
                              permission=Permission(setup["permission"]), side=side,
                              reference_price=r["close"], stop_distance=float(setup["stop_distance"]))
            signals.append({"ts": r["t"], "symbol": args.symbol, "module": "4H_V3",
                            "permission": setup["permission"], "side": side.value,
                            "reference_price": r["close"], "stop_distance": float(setup["stop_distance"])})
        engine.on_bar(bar, signal=sig, model_action=gate.model_action,
                      model_confidence=gate.model_confidence)
    summary = {
        "window": f"{start.isoformat()} -> {end.isoformat()}", "symbol": args.symbol,
        "bars": len(bars), "signals": signals,
        "final_state": {k: getattr(engine.state, k) for k in (
            "equity", "realized", "unrealized", "high_water", "side", "qty", "avg", "stop",
            "tp1_done", "tp2_done", "tp4_done", "trailing_active", "extreme", "batches",
            "consecutive_losses")},
        "ledger_hash": ledger.last_hash, "events": len(ledger.events),
        "ledger_out": str(ledger_out),
        "review_gate": {"stance": gate.stance, "valid": gate.valid,
                        "allow_new_entries": gate.allow_new_entries,
                        "risk_fraction": gate.risk_fraction, "reason": gate.reason},
    }
    Path(args.bars_out).write_text("\n".join(json.dumps(b) for b in bars) + ("\n" if bars else ""), encoding="utf-8")
    Path(args.signals_out).write_text("\n".join(json.dumps(s) for s in signals) + ("\n" if signals else ""), encoding="utf-8")
    Path(args.summary_out).write_text(json.dumps(summary, ensure_ascii=False, indent=1), encoding="utf-8")
    print(json.dumps({"window": summary["window"], "bars": len(bars), "signals": len(signals),
                      "final": summary["final_state"], "hash": summary["ledger_hash"],
                      "events": len(ledger.events)}, ensure_ascii=False))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())

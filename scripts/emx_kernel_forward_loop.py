"""Forward 4h paper loop for the new EMX kernel (paper only, no live orders).

At each closed 4h boundary:
1. fetch closed 4h + 15m data and generate the causal v4 signal;
2. load the latest forward deep-review gate (missing/invalid -> fail closed);
3. process the 4h bar in PaperEngine, then fill pending at the next open (bar close);
4. append events to the forward ledger and a separate loop log.

The model review can only reduce/block new risk. Hard stops/trailing remain in the
engine. This script never touches legacy accounts or exchange order endpoints.
"""
from __future__ import annotations

import argparse
import json
import sys
import time
from datetime import UTC, datetime, timedelta
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT / "backend"))
sys.path.insert(0, str(ROOT / "scripts"))

import httpx  # noqa: E402
from v3_backtest_30d import fetch_klines  # noqa: E402
from emergenzix_api.ai_watch_officer import call_brain  # noqa: E402
from emergenzix_api.v4_signal import atr, simple_4h_setup  # noqa: E402
from emergenzix_api.risk_kernel import RiskContext, TradeSignal, Side  # noqa: E402
from emergenzix_api.decision_grammar import Module, Permission  # noqa: E402
from emx_kernel import EventLedger, PaperEngine  # noqa: E402
from emx_kernel.candidate_review import (  # noqa: E402
    build_candidate_context, evaluate_candidate_gate, make_candidate, run_candidate_review,
)
from emx_kernel.forward import FOUR_H_MS, latest_review_gate, next_4h_boundary  # noqa: E402
from emx_kernel.review_gate import evaluate_review_gate  # noqa: E402
from emx_kernel.watch_state import open_ledger  # noqa: E402


def _conv(raw):
    return [{"t": int(x[0]), "open": float(x[1]), "high": float(x[2]),
             "low": float(x[3]), "close": float(x[4])} for x in raw]


def _log(path: Path, event: dict) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    with path.open("a", encoding="utf-8") as f:
        f.write(json.dumps(event, ensure_ascii=False) + "\n")


def _load_state(path: Path, now_ms: int) -> dict:
    if path.exists():
        try:
            s = json.loads(path.read_text(encoding="utf-8"))
            if isinstance(s, dict) and isinstance(s.get("next_due_ts"), int):
                return s
        except Exception:
            pass
    return {"next_due_ts": next_4h_boundary(now_ms)}


def _save_state(path: Path, state: dict) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    tmp = path.with_suffix(path.suffix + ".tmp")
    tmp.write_text(json.dumps(state, ensure_ascii=False, indent=1), encoding="utf-8")
    tmp.replace(path)


def _process_due(due_ms: int, args, watch_log: Path, loop_log: Path) -> bool:
    open_ms = due_ms - FOUR_H_MS
    now_ms = due_ms
    with httpx.Client(proxy=args.proxy, timeout=30.0) as c:
        rows4 = _conv(fetch_klines(c, args.symbol, "4h",
                                   int((datetime.fromtimestamp(due_ms / 1000, tz=UTC)
                                        - timedelta(days=90)).timestamp() * 1000), now_ms))
        rows15 = _conv(fetch_klines(c, args.symbol, "15m",
                                    int((datetime.fromtimestamp(due_ms / 1000, tz=UTC)
                                         - timedelta(days=3)).timestamp() * 1000), now_ms))
    c15 = {r["t"]: r["close"] for r in rows15}
    i = next((k for k, r in enumerate(rows4) if r["t"] == open_ms), None)
    if i is None:
        _log(loop_log, {"ts": datetime.now(UTC).isoformat(), "event": "MISSING_BAR", "open_ms": open_ms})
        return False
    r = rows4[i]
    closes = [c15.get(due_ms - k * 900000) for k in (4, 3, 2, 1)]
    closes = [x for x in closes if x is not None]
    setup = simple_4h_setup(rows4[:i + 1], closes)
    bar = {"ts": open_ms, "open": r["open"], "high": r["high"], "low": r["low"],
           "close": r["close"], "atr": round(atr(rows4[:i + 1])[-1], 8)}
    sig = None
    sig_data = None
    if setup["setup"] in ("SHORT_ENTRY_SETUP", "LONG_ENTRY_SETUP"):
        side = Side.SHORT if setup["setup"] == "SHORT_ENTRY_SETUP" else Side.LONG
        sig = TradeSignal(symbol=args.symbol, module=Module.SWING_4H,
                          permission=Permission(setup["permission"]), side=side,
                          reference_price=r["close"], stop_distance=float(setup["stop_distance"]))
        sig_data = {"setup": setup["setup"], "permission": setup["permission"],
                    "side": side.value, "reference_price": r["close"],
                    "stop_distance": float(setup["stop_distance"])}
    ledger = EventLedger(args.ledger)
    engine = PaperEngine(ledger, symbol=args.symbol)
    candidate_report = None
    if sig is not None and engine.state.qty == 0:
        pre = engine.risk.evaluate(sig, RiskContext(
            equity=engine.state.equity, high_water_equity=engine.state.high_water,
            consecutive_losses=engine.state.consecutive_losses, has_position=False,
            model_action=None, model_confidence=None))
        if pre.allowed:
            rdist = abs(pre.stop - r["close"])
            tp = {"tp1": r["close"] - rdist if side == Side.SHORT else r["close"] + rdist,
                  "tp2": r["close"] - 2 * rdist if side == Side.SHORT else r["close"] + 2 * rdist,
                  "tp4": r["close"] - 4 * rdist if side == Side.SHORT else r["close"] + 4 * rdist}
            cand = make_candidate(
                symbol=args.symbol, side=side.value, entry_reference=r["close"],
                stop=pre.stop, reference_ts=open_ms, planned_qty=pre.quantity,
                planned_risk_usdt=pre.risk_usdt, planned_risk_pct=pre.risk_pct,
                trend_4h=(setup.get("regime") or {}).get("trend", ""),
                atr=bar["atr"], setup=setup["setup"], tp_levels=tp,
                invalidation="price closes through %s; 4h trend flips against the trade" % pre.stop)
            ctx = build_candidate_context(cand, bars=rows4[-8:],
                                          state={k: getattr(engine.state, k) for k in (
                                              "equity", "high_water", "realized", "unrealized",
                                              "side", "qty", "avg", "stop", "consecutive_losses")})
            candidate_report = run_candidate_review(ctx, call_brain=call_brain,
                                                    url=args.model_url, timeout=90)
            gate = evaluate_candidate_gate(candidate_report, cand["candidate_id"])
            _log(Path(args.candidate_log), {
                "ts": datetime.now(UTC).isoformat(), "event": "CANDIDATE_REVIEW",
                "window": [open_ms, due_ms], "candidate": cand,
                "gate": {"stance": gate.stance, "valid": gate.valid,
                         "allow_new_entries": gate.allow_new_entries,
                         "risk_fraction": gate.risk_fraction, "model_action": gate.model_action,
                         "reason": gate.reason},
                "report": candidate_report, "advisory_only": True,
            })
        else:
            gate = latest_review_gate(watch_log)
    else:
        gate = latest_review_gate(watch_log)
    engine.on_bar(bar, signal=sig, model_action=gate.model_action,
                  model_confidence=gate.model_confidence)
    filled = engine.fill_pending_open(due_ms, r["close"]) if engine.state.pending else False
    _log(loop_log, {
        "ts": datetime.now(UTC).isoformat(), "event": "FORWARD_4H_BAR", "window": [open_ms, due_ms],
        "signal": sig_data, "gate": {"stance": gate.stance, "valid": gate.valid,
                                     "allow_new_entries": gate.allow_new_entries,
                                     "risk_fraction": gate.risk_fraction, "reason": gate.reason},
        "filled_pending_at_open": filled,
        "state": {k: getattr(engine.state, k) for k in (
            "equity", "realized", "unrealized", "side", "qty", "avg", "stop", "batches",
            "tp1_done", "tp2_done", "tp4_done", "trailing_active", "consecutive_losses")},
        "ledger_hash": ledger.last_hash, "events": len(ledger.events),
        "candidate_id": (candidate_report or {}).get("candidate_id"),
    })
    return True


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--ledger", required=True)
    ap.add_argument("--watch-log", default=str(ROOT / "data/research/emx-forward-watch.jsonl"))
    ap.add_argument("--loop-log", default=str(ROOT / "data/research/emx-forward-loop.jsonl"))
    ap.add_argument("--state-file", default=str(ROOT / "data/research/emx-forward-loop-state.json"))
    ap.add_argument("--symbol", default="BTCUSDT")
    ap.add_argument("--interval", type=int, default=60)
    ap.add_argument("--proxy", default="http://127.0.0.1:7890")
    ap.add_argument("--initial-equity", type=float, default=1550.78)
    ap.add_argument("--candidate-log", default=str(ROOT / "data/research/emx-forward-candidate-reviews.jsonl"))
    ap.add_argument("--model-url", default="http://127.0.0.1:18100")
    args = ap.parse_args()
    ledger_path = Path(args.ledger)
    watch_log = Path(args.watch_log)
    loop_log = Path(args.loop_log)
    state_path = Path(args.state_file)
    open_ledger(ledger_path, args.symbol, args.initial_equity)
    state = _load_state(state_path, int(datetime.now(UTC).timestamp() * 1000))
    _save_state(state_path, state)
    while True:
        now_ms = int(datetime.now(UTC).timestamp() * 1000)
        next_due = int(state["next_due_ts"])
        if now_ms >= next_due:
            if now_ms - next_due > FOUR_H_MS:
                _log(loop_log, {"ts": datetime.now(UTC).isoformat(), "event": "FORWARD_GAP",
                                "next_due": next_due, "now_ms": now_ms})
                state["next_due_ts"] = next_4h_boundary(now_ms)
                _save_state(state_path, state)
                time.sleep(max(15, args.interval))
                continue
            try:
                ok = _process_due(next_due, args, watch_log, loop_log)
                if ok:
                    state["next_due_ts"] = next_due + FOUR_H_MS
                    _save_state(state_path, state)
            except Exception as exc:
                _log(loop_log, {"ts": datetime.now(UTC).isoformat(), "event": "FORWARD_LOOP_ERROR",
                                "next_due": next_due, "error": repr(exc)[:500]})
        time.sleep(max(15, args.interval))


if __name__ == "__main__":
    raise SystemExit(main())

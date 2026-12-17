"""New-kernel forward watcher (advisory only; no orders, no account mutation).

Reads a forward EMX event ledger (never a historical replay ledger with future data),
polls mark price, alerts on stop breach, and runs the two-pass model deep review
at bounded intervals. It appends only to its own watch log. It never writes the
kernel ledger, legacy paper accounts, or live accounts.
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
from emx_kernel.analyst import run_deep_review  # noqa: E402
from emx_kernel.watch_state import count_reviews, open_ledger, state_and_risk  # noqa: E402

BASE = "https://fapi.binance.com"
MAX_REVIEWS_PER_DAY = 6


def _conv(raw):
    return [{"t": int(x[0]), "open": float(x[1]), "high": float(x[2]),
             "low": float(x[3]), "close": float(x[4])} for x in raw]


def _write(path: Path, event: dict) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    with path.open("a", encoding="utf-8") as f:
        f.write(json.dumps(event, ensure_ascii=False) + "\n")


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--ledger", required=True)
    ap.add_argument("--out", default=str(ROOT / "data/research/emx-forward-watch.jsonl"))
    ap.add_argument("--interval", type=int, default=60)
    ap.add_argument("--review-interval", type=int, default=14400)
    ap.add_argument("--model-url", default="http://127.0.0.1:18100")
    ap.add_argument("--proxy", default="http://127.0.0.1:7890")
    ap.add_argument("--symbol", default="BTCUSDT")
    ap.add_argument("--initial-equity", type=float, default=1550.78)
    ap.add_argument("--once", action="store_true")
    ap.add_argument("--no-model", action="store_true")
    args = ap.parse_args()
    ledger_path = Path(args.ledger)
    log_path = Path(args.out)
    open_ledger(ledger_path, args.symbol, args.initial_equity)
    last_review = 0.0
    while True:
        now = datetime.now(UTC)
        try:
            state, position, gov = state_and_risk(ledger_path, args.symbol)
            with httpx.Client(proxy=args.proxy, timeout=30.0) as c:
                mark = float(c.get(BASE + "/fapi/v1/premiumIndex",
                                   params={"symbol": args.symbol}, timeout=30.0).json()["markPrice"])
                breach = False
                if position["side"] == "SHORT" and position["qty"] > 0:
                    breach = mark >= float(position["stop"])
                elif position["side"] == "LONG" and position["qty"] > 0:
                    breach = mark <= float(position["stop"])
                if breach:
                    _write(log_path, {"ts": now.isoformat(), "event": "STOP_BREACH_ALERT",
                                      "symbol": args.symbol, "mark": mark,
                                      "position": position, "advisory_only": True})
                due = time.time() - last_review >= args.review_interval or last_review == 0.0
                day = now.strftime("%Y-%m-%d")
                if due and count_reviews(log_path, day) < MAX_REVIEWS_PER_DAY:
                    last_review = time.time()
                    if args.no_model:
                        _write(log_path, {"ts": now.isoformat(), "event": "FORWARD_REVIEW_SKIPPED",
                                          "reason": "no-model", "state": state, "mark": mark})
                    else:
                        warm = int((now - timedelta(days=90)).timestamp() * 1000)
                        rows = _conv(fetch_klines(c, args.symbol, "4h", warm,
                                                  int(now.timestamp() * 1000)))
                        rows = [r for r in rows if r["t"] + 4 * 3600 * 1000 <= now.timestamp() * 1000]
                        bars = rows[-8:]
                        review = run_deep_review({
                            "window": f"forward {now.isoformat()}", "symbol": args.symbol,
                            "strategy": "EMX forward 4h/15m (historical replay paused)",
                            "bars": bars, "signals": [], "state": state,
                            "position": position, "risk_governor": {
                                "state": gov["state"], "high_water": state["high_water"],
                                "equity": state["equity"]},
                            "risk_policy": ("A hard gap cap; total hard-stop risk 15%; 15m cap 10%; "
                                            "4h A/B priority; model advisory only; no live orders."),
                            "questions": ["What is the base case?", "What is the strongest counter-case?"],
                        }, call_brain=call_brain, url=args.model_url, timeout=90)
                        _write(log_path, {"ts": now.isoformat(), "event": "FORWARD_DEEP_REVIEW",
                                          "ledger": str(ledger_path), "state": state,
                                          "position": position, "mark": mark,
                                          "risk_governor": gov, "review": review,
                                          "advisory_only": True})
            if args.once:
                return 0
        except Exception as exc:
            _write(log_path, {"ts": now.isoformat(), "event": "WATCH_ERROR",
                              "error": repr(exc)[:400]})
            if args.once:
                return 1
        time.sleep(max(15, args.interval))


if __name__ == "__main__":
    raise SystemExit(main())

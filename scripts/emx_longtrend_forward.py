"""Run the forward LongTrend candidate/outcome recorder (research only).

No orders, no model, no account access. Each 4h close: scan 1D/4h radar,
record new candidates with OI confirmation, resolve outcomes.
"""
from __future__ import annotations

import argparse
import json
import sys
import time
from datetime import UTC, datetime
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT / "backend"))
sys.path.insert(0, str(ROOT / "scripts"))
from emx_kernel.ledger import EventLedger  # noqa: E402
from emx_kernel.longterm.forward import record_candidates, record_outcomes  # noqa: E402
from emx_kernel.longterm.oi_confirmation import OIConfirmationConfig  # noqa: E402
from emx_kernel.longterm.outcomes import OutcomeConfig  # noqa: E402
from emx_kernel.longterm.scanner import scan_radar  # noqa: E402
from emx_longtrend_h1 import fetch_klines  # noqa: E402
import httpx  # noqa: E402

H4_MS = 4 * 3600 * 1000


def _ms(iso: str) -> int:
    return int(datetime.fromisoformat(iso).replace(tzinfo=UTC).timestamp() * 1000)


def run_once(*, symbols: list[str], data_start_ms: int, since_ts: int,
             ledger: EventLedger, deriv: EventLedger, proxy: str) -> dict:
    now = int(time.time() * 1000)
    snapshots = [e.payload for e in deriv.events if e.kind == "DERIVATIVE_SNAPSHOT"]
    oi_cfg = OIConfirmationConfig(threshold_pct=0.5)
    h4_by_symbol: dict[str, list[dict]] = {}
    new_candidates: list[dict] = []
    with httpx.Client(proxy=proxy, timeout=30.0) as client:
        for symbol in symbols:
            h4 = fetch_klines(client, symbol, "4h", data_start_ms, now)
            d1 = fetch_klines(client, symbol, "1d", data_start_ms, now)
            h4_by_symbol[symbol] = h4
            radar = scan_radar(h4, d1, symbol=symbol)
            new_candidates.extend(record_candidates(
                ledger, list(radar.candidates), snapshots, since_ts=since_ts,
                now_ts=now, oi_cfg=oi_cfg))
    new_outcomes = record_outcomes(ledger, h4_by_symbol, outcome_cfg=OutcomeConfig())
    return {"new_candidates": len(new_candidates), "new_outcomes": len(new_outcomes),
            "ledger_events": len(ledger.events)}


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--symbols", default="BTCUSDT,ETHUSDT,WDCUSDT,STXXUSDT")
    ap.add_argument("--data-start", default="2020-01-01")
    ap.add_argument("--since", default=None, help="ISO UTC forward start; default now")
    ap.add_argument("--ledger", default=str(ROOT / "data/research/emx-longtrend-forward.jsonl"))
    ap.add_argument("--derivatives-ledger",
                    default=str(ROOT / "data/research/emx-derivatives-ledger.jsonl"))
    ap.add_argument("--proxy", default="http://127.0.0.1:7890")
    ap.add_argument("--once", action="store_true")
    args = ap.parse_args()
    symbols = [s.strip() for s in args.symbols.split(",") if s.strip()]
    ledger = EventLedger(args.ledger)
    deriv = EventLedger(args.derivatives_ledger)
    data_start = _ms(args.data_start)
    since = _ms(args.since) if args.since else int(time.time() * 1000)
    while True:
        result = run_once(symbols=symbols, data_start_ms=data_start, since_ts=since,
                          ledger=ledger, deriv=deriv, proxy=args.proxy)
        print(json.dumps(result, ensure_ascii=False), flush=True)
        if args.once:
            return 0
        now = int(time.time() * 1000)
        next_h4 = ((now // H4_MS) + 1) * H4_MS + 120000
        time.sleep(max(30, (next_h4 - now) / 1000.0))


if __name__ == "__main__":
    raise SystemExit(main())

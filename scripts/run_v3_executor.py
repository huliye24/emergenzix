"""V3 shadow executor: reconcile live positions/stops and write an action plan. NEVER orders.

Run once:  python scripts/run_v3_executor.py
24h loop:  python scripts/run_v3_executor.py --loop --interval 900
"""

from __future__ import annotations

import argparse
import json
import os
import sys
import time
from datetime import UTC, datetime
from pathlib import Path

ROOT = Path("/home/ubuntu/iron-horizon")
os.environ.setdefault("EMERGENZIX_BINANCE_API_KEY_FILE", str(ROOT / "secrets" / "api_key"))
os.environ.setdefault("EMERGENZIX_BINANCE_API_SECRET_FILE", str(ROOT / "secrets" / "api_secret"))
os.environ.setdefault("IRON_HORIZON_PROXY", "http://127.0.0.1:7890")
sys.path.insert(0, str(ROOT / "backend"))
from emergenzix_api.binance_algo_orders import BinanceAlgoClient  # noqa: E402
from emergenzix_api.v3_executor import plan_snapshot  # noqa: E402


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--snapshot", default=str(ROOT / "data/research/wave-filter-latest.json"))
    ap.add_argument("--out", default=str(ROOT / "data/research/v3-execution-plan.json"))
    ap.add_argument("--audit", default=str(ROOT / "data/user-notes/v3-shadow-execution-audit.jsonl"))
    ap.add_argument("--loop", action="store_true")
    ap.add_argument("--interval", type=int, default=900)
    ap.add_argument("--risk-frac", type=float, default=0.08)
    args = ap.parse_args()
    c = BinanceAlgoClient()
    while True:
        try:
            snap = json.loads(Path(args.snapshot).read_text(encoding="utf-8"))
            code, acct = c._request("GET", "/fapi/v2/account")
            if code != 200:
                raise RuntimeError(f"account HTTP {code}")
            wallet = float(acct.get("availableBalance") or acct.get("totalWalletBalance") or 0.0)
            positions = {p.get("symbol"): float(p.get("positionAmt") or 0) for p in acct.get("positions", [])}
            orders_by_symbol = {}
            for sym in (snap.get("symbols") or {}):
                code_o, body_o = c._request("GET", "/fapi/v1/openAlgoOrders", {"symbol": sym})
                orders_by_symbol[sym] = body_o if code_o == 200 else []
            plan = plan_snapshot(snap, positions, orders_by_symbol=orders_by_symbol, wallet=wallet,
                                 risk_frac=args.risk_frac)
            plan["generated_at_executor"] = datetime.now(UTC).isoformat()
            out = Path(args.out); out.parent.mkdir(parents=True, exist_ok=True)
            tmp = out.with_suffix(out.suffix + ".tmp")
            tmp.write_text(json.dumps(plan, ensure_ascii=False, indent=1), encoding="utf-8")
            tmp.replace(out)
            with open(args.audit, "a", encoding="utf-8") as f:
                f.write(json.dumps(plan, ensure_ascii=False) + "\n")
            summary = {s: (v.get("suggested_action"), v.get("stop_check", {}).get("ok"))
                       for s, v in plan.get("symbols", {}).items()}
            print(datetime.now(UTC).isoformat(), "mode=SHADOW_ONLY", json.dumps(summary, ensure_ascii=False), flush=True)
        except Exception as exc:
            print(datetime.now(UTC).isoformat(), "ERROR", repr(exc), flush=True)
        if not args.loop:
            return 0
        time.sleep(max(60, int(args.interval)))


if __name__ == "__main__":
    raise SystemExit(main())

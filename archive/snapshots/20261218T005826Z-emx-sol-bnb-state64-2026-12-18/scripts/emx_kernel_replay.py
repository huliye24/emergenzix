"""Run EMX kernel replay in BACKTEST and PAPER modes and compare ledger hashes."""
from __future__ import annotations

import argparse
import json
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT / "backend"))
from emx_kernel.replay import replay_files  # noqa: E402


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--bars", required=True)
    ap.add_argument("--signals", required=True)
    ap.add_argument("--out-dir", default=str(ROOT / "outputs/emx-kernel"))
    ap.add_argument("--equity", type=float, default=1000.0)
    ap.add_argument("--fee-bps", type=float, default=7.0)
    args = ap.parse_args()
    out = Path(args.out_dir)
    out.mkdir(parents=True, exist_ok=True)
    results = {}
    for mode in ("BACKTEST", "PAPER"):
        r = replay_files(args.bars, args.signals, out / f"{mode.lower()}.jsonl",
                         mode=mode, initial_equity=args.equity, fee_bps=args.fee_bps)
        results[mode] = {"mode": r.mode, "events": r.events, "last_hash": r.last_hash,
                         "equity": r.equity, "qty": r.qty, "side": r.side}
    same = results["BACKTEST"]["last_hash"] == results["PAPER"]["last_hash"]
    summary = {"equivalent": same, "results": results}
    (out / "equivalence.json").write_text(json.dumps(summary, ensure_ascii=False, indent=1), encoding="utf-8")
    print(json.dumps(summary, ensure_ascii=False))
    return 0 if same else 2


if __name__ == "__main__":
    raise SystemExit(main())

"""Run one historical PAPER day inside an isolated cloud simulation root.

This wrapper only orchestrates existing scripts; it does not place exchange
orders. The simulation root contains its own config, ledger, account state and
output directory. Tests and simulations are intended to run on the cloud host.
"""
from __future__ import annotations

import argparse
import json
import shutil
import subprocess
import sys
from datetime import datetime
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT / "backend"))
from emx_kernel.sim_runtime import ensure_paper_config  # noqa: E402

DAY_PREFIX = "emx-r1117-day"


def _run(cmd: list[str]) -> None:
    print("+", " ".join(cmd), flush=True)
    subprocess.run(cmd, check=True)


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--sim-root", required=True)
    ap.add_argument("--day", type=int, required=True)
    ap.add_argument("--symbol", default="BTCUSDT")
    ap.add_argument("--proxy", default="http://127.0.0.1:7890")
    ap.add_argument("--model-url", default="http://127.0.0.1:18100")
    args = ap.parse_args()
    sim = Path(args.sim_root)
    config_path = sim / "config" / "sim.json"
    config = json.loads(config_path.read_text(encoding="utf-8"))
    ensure_paper_config(config)
    if config.get("symbol") != args.symbol:
        raise ValueError("symbol mismatch between config and CLI")
    code = sim / "code"
    out = sim / "out"
    state = sim / "state"
    out.mkdir(parents=True, exist_ok=True)
    state.mkdir(parents=True, exist_ok=True)
    if args.day < 2:
        raise ValueError("day must be >= 2 (needs a previous day)")
    prev = args.day - 1
    prev_summary = out / f"{DAY_PREFIX}{prev}-summary.json"
    prev_bars = out / f"{DAY_PREFIX}{prev}-bars.jsonl"
    prev_signals = out / f"{DAY_PREFIX}{prev}-signals.jsonl"
    for p in (prev_summary, prev_bars, prev_signals):
        if not p.exists():
            raise FileNotFoundError(p)
    summary = json.loads(prev_summary.read_text(encoding="utf-8"))
    start = datetime.fromisoformat(summary["window"].split(" -> ")[1].replace("Z", "+00:00"))
    initial_equity = float(summary["final_state"]["equity"])
    ledger_in = state / "ledger.jsonl"
    if not ledger_in.exists():
        raise FileNotFoundError(ledger_in)
    analyst = out / f"emx-r1117-analyst-day{prev}.json"
    _run([sys.executable, str(code / "scripts/emx_kernel_analyst.py"),
          "--bars", str(prev_bars), "--signals", str(prev_signals),
          "--summary", str(prev_summary), "--out", str(analyst),
          "--url", args.model_url])
    ledger_out = out / f"{DAY_PREFIX}{args.day}-ledger.jsonl"
    _run([sys.executable, str(code / "scripts/emx_kernel_step.py"),
          "--start", start.isoformat(), "--symbol", args.symbol,
          "--ledger-in", str(ledger_in), "--ledger-out", str(ledger_out),
          "--bars-out", str(out / f"{DAY_PREFIX}{args.day}-bars.jsonl"),
          "--signals-out", str(out / f"{DAY_PREFIX}{args.day}-signals.jsonl"),
          "--summary-out", str(out / f"{DAY_PREFIX}{args.day}-summary.json"),
          "--analyst-report", str(analyst), "--require-review",
          "--initial-equity", str(initial_equity), "--proxy", args.proxy])
    shutil.copyfile(ledger_out, ledger_in)
    latest = json.loads((out / f"{DAY_PREFIX}{args.day}-summary.json").read_text(encoding="utf-8"))
    (state / "last_run.json").write_text(json.dumps({
        "day": args.day, "ledger": str(ledger_in), "state_ledger_hash": latest["ledger_hash"],
        "events": latest["events"], "equity": latest["final_state"]["equity"],
    }, ensure_ascii=False, indent=1), encoding="utf-8")
    print(json.dumps({"sim_root": str(sim), "day": args.day,
                      "equity": latest["final_state"]["equity"],
                      "hash": latest["ledger_hash"]}, ensure_ascii=False), flush=True)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())

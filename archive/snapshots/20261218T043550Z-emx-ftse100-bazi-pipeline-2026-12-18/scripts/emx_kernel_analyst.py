"""Run the two-pass model analyst on a completed day's bars/signals/state."""
from __future__ import annotations

import argparse
import json
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT / "backend"))
sys.path.insert(0, str(ROOT / "scripts"))
from emergenzix_api.ai_watch_officer import call_brain  # noqa: E402
from emx_kernel.analyst import run_deep_review  # noqa: E402


def read_jsonl(path: str) -> list[dict]:
    return [json.loads(x) for x in Path(path).read_text(encoding="utf-8").splitlines() if x.strip()]


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--bars", required=True)
    ap.add_argument("--signals", required=True)
    ap.add_argument("--summary", required=True)
    ap.add_argument("--out", required=True)
    ap.add_argument("--url", default="http://127.0.0.1:18100")
    args = ap.parse_args()
    summary = json.loads(Path(args.summary).read_text(encoding="utf-8"))
    bars = read_jsonl(args.bars)
    signals = read_jsonl(args.signals)
    state = summary.get("final_state") or {}
    context = {
        "window": summary.get("window"), "symbol": summary.get("symbol", "BTCUSDT"),
        "strategy": "4H_V3 + 15m adapter (4h priority)", "permission": "SHORT_ONLY",
        "bars": bars, "signals": signals, "state": state,
        "position": {"side": state.get("side"), "qty": state.get("qty"), "avg": state.get("avg"),
                     "stop": state.get("stop"), "tp1_done": state.get("tp1_done"),
                     "tp2_done": state.get("tp2_done"), "tp4_done": state.get("tp4_done")},
        "risk_governor": {"high_water": state.get("high_water"), "equity": state.get("equity"),
                          "state": "NORMAL"},
        "risk_policy": ("A hard gap cap: BTC/ETH 30% shock, max 25% equity stress loss; "
                        "4h risk normal 8% (HALF at 10% DD / 2 losses), total cap 15%; "
                        "model advisory only; 4h A/B priority."),
        "questions": ["What is the base case for the next session?",
                      "What is the strongest counter-case against the open/next decision?"],
    }
    result = run_deep_review(context, call_brain=call_brain, url=args.url, timeout=90)
    result["context_window"] = context["window"]
    Path(args.out).write_text(json.dumps(result, ensure_ascii=False, indent=1), encoding="utf-8")
    print(json.dumps({"valid": result.get("valid"), "final_risk_stance": result.get("final_risk_stance"),
                      "analyst": result.get("analyst"), "critic": result.get("critic"),
                      "error": result.get("error")}, ensure_ascii=False)[:3000])
    return 0 if result.get("valid") else 2


if __name__ == "__main__":
    raise SystemExit(main())

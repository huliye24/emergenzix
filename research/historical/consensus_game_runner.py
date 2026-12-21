#!/usr/bin/env python3
"""Deterministic runner and hypothesis export for the consensus game."""
from __future__ import annotations

import argparse
import hashlib
import json
from datetime import UTC, datetime
from pathlib import Path

from consensus_game_v4 import simulate

HYPOTHESES = [
    {
        "id": "late_entrant_fragility",
        "statement": "Late entrants raise peak exposure before fragile phases.",
        "metric": "late_peak_exposure",
        "operator": ">=",
        "threshold": 0.5,
        "causal_replay": "historical State64 replay with late-entry proxy feature",
    },
    {
        "id": "smart_exit_before_unwind",
        "statement": "Smart-money exits precede price unwind in seeded runs.",
        "metric": "smart_exit_steps",
        "operator": ">",
        "threshold": 0,
        "causal_replay": "historical State64 replay with smart-exit proxy feature",
    },
    {
        "id": "shock_regime_amplification",
        "statement": "Liquidity shocks increase late-entry liquidations.",
        "metric": "late_liquidations",
        "operator": ">=",
        "threshold": 1,
        "causal_replay": "historical replay on high-volatility regimes",
    },
]


def canonical_hash(value: object) -> str:
    raw = json.dumps(value, ensure_ascii=False, sort_keys=True, separators=(",", ":"))
    return hashlib.sha256(raw.encode("utf-8")).hexdigest()


def run(seed: int, steps: int, period: int, out_dir: str | Path) -> dict:
    if steps < 1 or period < 1:
        raise ValueError("steps and period must be positive")
    result = simulate(seed, steps, period)
    manifest = {
        "runner": "consensus_game_runner",
        "seed": seed,
        "steps": steps,
        "period": period,
        "result_hash": canonical_hash(result),
        "hypotheses": HYPOTHESES,
        "live_trading": False,
        "created_at": datetime.now(UTC).isoformat(),
    }
    out = Path(out_dir)
    out.mkdir(parents=True, exist_ok=True)
    (out / f"run-{seed}.json").write_text(
        json.dumps({"result": result, "manifest": manifest}, ensure_ascii=False, indent=2),
        encoding="utf-8",
    )
    (out / f"hypotheses-{seed}.json").write_text(
        json.dumps(HYPOTHESES, ensure_ascii=False, indent=2), encoding="utf-8"
    )
    (out / "manifest.json").write_text(
        json.dumps(manifest, ensure_ascii=False, indent=2), encoding="utf-8"
    )
    return manifest


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--seed", type=int, default=1)
    ap.add_argument("--steps", type=int, default=60)
    ap.add_argument("--period", type=int, default=120)
    ap.add_argument("--out", type=Path, required=True)
    args = ap.parse_args()
    manifest = run(args.seed, args.steps, args.period, args.out)
    print(json.dumps(manifest, ensure_ascii=False, indent=2))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())

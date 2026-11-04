#!/usr/bin/env python3
"""Generate synthetic episodes and replay executable EAMI base strategies."""

from __future__ import annotations

import argparse
import gzip
import hashlib
import io
import json
import statistics
import sys
from pathlib import Path
from types import SimpleNamespace

REPOSITORY_ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(REPOSITORY_ROOT / "backend"))

from emergenzix_api.backtesting import run_sma_crossover, run_turtle_breakout  # noqa: E402
from emergenzix_api.synthetic_market import PROFILES, generate_episode  # noqa: E402
from emergenzix_api.eami_market_fluid_g1 import run_eami_market_fluid_g1  # noqa: E402
from emergenzix_api.classic_strategy_baselines import (  # noqa: E402
    run_bollinger_mean_reversion, run_macd_crossover,
)
from emergenzix_api.nemt_synthetic_v4 import run_nemt_v4_variant  # noqa: E402


STRATEGY_IDS = (
    "base-turtle-trend",
    "base-dual-ma-trend",
    "classic-macd-12-26-9",
    "classic-bollinger-mean-reversion",
    "nemt-v4a",
    "nemt-v4b",
    "nemt-v4c",
    "nemt-v41",
    "nemt-v42",
    "nemt-v43",
    "eami-market-fluid-adaptive-g1",
    "eami-g1-range-shield",
    "eami-g1-flow-persistence",
    "eami-g1-regime-router",
    "eami-g1-cost-aware",
    "eami-g2-flow-drawdown-guard",
    "eami-g2-range-reversion-guard",
    "eami-g2-dual-horizon-consensus",
    "nemt-v45",
    "nemt-v46",
    "nemt-v47",
)


def _writer(path: Path):
    path.parent.mkdir(parents=True, exist_ok=True)
    raw = path.open("wb")
    zipped = gzip.GzipFile(filename="", mode="wb", fileobj=raw, mtime=0)
    return raw, zipped, io.TextIOWrapper(zipped, encoding="utf-8", newline="\n")


def _sha256(path: Path) -> str:
    digest = hashlib.sha256()
    with path.open("rb") as handle:
        for chunk in iter(lambda: handle.read(1024 * 1024), b""):
            digest.update(chunk)
    return digest.hexdigest()


def _bars(episode):
    from datetime import datetime
    return [SimpleNamespace(
        timestamp=datetime.fromisoformat(item["timestamp"]),
        open=item["open"], high=item["high"], low=item["low"],
        close=item["close"], volume=item["volume"],
    ) for item in episode["bars"]]


def _run(strategy_id, bars, warmup, initial_cash):
    common = dict(initial_cash=initial_cash, fee_bps=10.0, slippage_bps=5.0, evaluation_start_index=warmup)
    if strategy_id == "base-turtle-trend":
        return run_turtle_breakout(bars, entry_window=20, exit_window=10, atr_window=20, risk_fraction=0.01, max_units=4, **common)
    if strategy_id == "base-dual-ma-trend":
        return run_sma_crossover(bars, fast_window=20, slow_window=50, **common)
    if strategy_id == "classic-macd-12-26-9":
        return run_macd_crossover(bars, **common)
    if strategy_id == "classic-bollinger-mean-reversion":
        return run_bollinger_mean_reversion(bars, **common)
    if strategy_id.startswith("nemt-"):
        return run_nemt_v4_variant(bars, variant=strategy_id.removeprefix("nemt-"), **common)
    variants = {
        "eami-market-fluid-adaptive-g1": "root",
        "eami-g1-range-shield": "range_shield",
        "eami-g1-flow-persistence": "flow_persistence",
        "eami-g1-regime-router": "regime_router",
        "eami-g1-cost-aware": "cost_aware",
        "eami-g2-flow-drawdown-guard": "flow_drawdown_guard",
        "eami-g2-range-reversion-guard": "range_reversion_guard",
        "eami-g2-dual-horizon-consensus": "dual_horizon_consensus",
    }
    if strategy_id in variants:
        return run_eami_market_fluid_g1(bars, variant=variants[strategy_id], **common)
    raise ValueError(f"unknown strategy ID: {strategy_id}")


def _aggregate(values):
    returns = values["returns"]
    drawdowns = values["drawdowns"]
    ordered = sorted(returns)
    return {
        "episodes": len(returns),
        "profitable_episodes": sum(value > 0 for value in returns),
        "profitable_rate_pct": round(100 * sum(value > 0 for value in returns) / len(returns), 6),
        "mean_return_pct": round(statistics.fmean(returns), 6),
        "median_return_pct": round(statistics.median(returns), 6),
        "p05_return_pct": round(ordered[max(0, int(len(ordered) * 0.05) - 1)], 6),
        "worst_return_pct": round(min(returns), 6),
        "best_return_pct": round(max(returns), 6),
        "mean_max_drawdown_pct": round(statistics.fmean(drawdowns), 6),
        "worst_max_drawdown_pct": round(max(drawdowns), 6),
    }


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--episodes", type=int, default=1000)
    parser.add_argument("--seed-base", type=int, default=20261104)
    parser.add_argument("--initial-cash", type=float, default=10_000.0)
    parser.add_argument("--warmup-bars", type=int, default=60)
    parser.add_argument("--episodes-input", type=Path)
    parser.add_argument("--input-offset", type=int, default=0)
    parser.add_argument("--input-limit", type=int)
    parser.add_argument("--dataset-output", type=Path, required=True)
    parser.add_argument("--results-output", type=Path, required=True)
    parser.add_argument("--summary-output", type=Path, required=True)
    parser.add_argument(
        "--strategy-id", action="append", choices=STRATEGY_IDS,
        help="Run only this strategy; repeat to define a focused arena roster.",
    )
    args = parser.parse_args()
    if args.episodes_input is None and args.episodes < len(PROFILES):
        raise ValueError(f"episodes must be at least {len(PROFILES)}")
    if args.warmup_bars < 52:
        raise ValueError("warmup-bars must be at least 52")
    strategy_ids = tuple(dict.fromkeys(args.strategy_id or STRATEGY_IDS))
    aggregates = {
        strategy_id: {"returns": [], "drawdowns": []}
        for strategy_id in strategy_ids
    }
    profile_counts: dict[str, int] = {}
    source_protocols: set[str] = set()
    observed_seeds: list[int] = []
    observed_warmup: set[int] = set()
    observed_evaluation: set[int] = set()
    dataset_handles = _writer(args.dataset_output)
    result_handles = _writer(args.results_output)
    try:
        dataset_stream, result_stream = dataset_handles[2], result_handles[2]
        if args.episodes_input is None:
            source_episodes = (
                generate_episode(
                    episode_index=episode_index,
                    seed=args.seed_base + episode_index,
                    warmup_bars=args.warmup_bars,
                )
                for episode_index in range(args.episodes)
            )
        else:
            def _input_episodes():
                with gzip.open(args.episodes_input, "rt", encoding="utf-8") as stream:
                    emitted = 0
                    for source_index, line in enumerate(stream):
                        if source_index < args.input_offset:
                            continue
                        if args.input_limit is not None and emitted >= args.input_limit:
                            break
                        emitted += 1
                        yield json.loads(line)
            source_episodes = _input_episodes()
        actual_episodes = 0
        for episode in source_episodes:
            episode_index = int(episode["episode_index"])
            seed = int(episode["seed"])
            actual_episodes += 1
            observed_seeds.append(seed)
            observed_warmup.add(int(episode["warmup_bars"]))
            observed_evaluation.add(int(episode["evaluation_bars"]))
            source_protocols.add(str(episode["protocol"]))
            profile_counts[episode["profile"]] = profile_counts.get(episode["profile"], 0) + 1
            dataset_stream.write(json.dumps(episode, separators=(",", ":")) + "\n")
            bars = _bars(episode)
            for strategy_id in strategy_ids:
                metrics = _run(strategy_id, bars, episode["warmup_bars"], args.initial_cash)
                outcome = "SUCCESS" if metrics["total_return_pct"] > 0 else ("FAILURE" if metrics["total_return_pct"] < 0 else "INCONCLUSIVE")
                row = {
                    "episode_index": episode_index, "seed": seed,
                    "profile": episode["profile"], "episode_sha256": episode["episode_sha256"],
                    "strategy_id": strategy_id, "outcome": outcome, "metrics": metrics,
                }
                aggregates[strategy_id]["returns"].append(metrics["total_return_pct"])
                aggregates[strategy_id]["drawdowns"].append(metrics["max_drawdown_pct"])
                result_stream.write(json.dumps(row, separators=(",", ":")) + "\n")
    finally:
        for handles in (dataset_handles, result_handles):
            handles[2].close()
            handles[1].close()
            handles[0].close()

    summary = {
        "protocol": "eami-synthetic-strategy-population/v1",
        "mode": "BACKTEST_ONLY", "episodes": actual_episodes,
        "seed_base": min(observed_seeds), "seed_end": max(observed_seeds),
        "initial_cash": args.initial_cash, "timeframe": "4h",
        "warmup_bars_per_episode": next(iter(observed_warmup)) if len(observed_warmup) == 1 else sorted(observed_warmup),
        "evaluation_bars_per_episode": next(iter(observed_evaluation)) if len(observed_evaluation) == 1 else sorted(observed_evaluation),
        "profile_counts": profile_counts, "strategy_runs": actual_episodes * len(strategy_ids),
        "source_protocols": sorted(source_protocols),
        "strategy_roster": list(strategy_ids),
        "strategies": {strategy_id: _aggregate(aggregates[strategy_id]) for strategy_id in strategy_ids},
        "dataset_file": args.dataset_output.name, "dataset_sha256": _sha256(args.dataset_output),
        "results_file": args.results_output.name, "results_sha256": _sha256(args.results_output),
        "order_permission": False, "automatic_promotion": False,
    }
    if args.episodes_input is not None:
        summary["source_input_file"] = args.episodes_input.name
        summary["source_input_sha256"] = _sha256(args.episodes_input)
    summary["summary_sha256"] = hashlib.sha256(json.dumps(summary, sort_keys=True, separators=(",", ":")).encode()).hexdigest()
    args.summary_output.parent.mkdir(parents=True, exist_ok=True)
    args.summary_output.write_text(json.dumps(summary, ensure_ascii=False, indent=2), encoding="utf-8")
    print(json.dumps(summary, ensure_ascii=False))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())

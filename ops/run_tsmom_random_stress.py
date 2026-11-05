"""Run the predeclared nine-profile TSMOM random stress experiment."""

from __future__ import annotations

import argparse
import csv
from datetime import datetime
import gzip
import hashlib
import io
import json
import math
from pathlib import Path
import statistics
from types import SimpleNamespace
from typing import Any

from emergenzix_api.classic_strategy_baselines import run_time_series_momentum
from emergenzix_api.synthetic_market import PROFILES, generate_episode


LOOKBACKS = (180, 540, 1080, 2160)
DANGER_PROFILES = ("RANGE", "FALSE_BREAKOUT", "DISORDER")


def _sha256(path: Path) -> str:
    digest = hashlib.sha256()
    with path.open("rb") as stream:
        for chunk in iter(lambda: stream.read(1024 * 1024), b""):
            digest.update(chunk)
    return digest.hexdigest()


def _canonical_sha(value: Any) -> str:
    return hashlib.sha256(
        json.dumps(value, sort_keys=True, separators=(",", ":")).encode()
    ).hexdigest()


def _gzip_writer(path: Path):
    raw = path.open("wb")
    zipped = gzip.GzipFile(filename="", mode="wb", fileobj=raw, mtime=0)
    text = io.TextIOWrapper(zipped, encoding="utf-8", newline="\n")
    return raw, zipped, text


def _percentile(values: list[float], probability: float) -> float:
    ordered = sorted(values)
    location = (len(ordered) - 1) * probability
    left = int(location)
    right = min(left + 1, len(ordered) - 1)
    weight = location - left
    return ordered[left] * (1 - weight) + ordered[right] * weight


def _aggregate(rows: list[dict[str, Any]]) -> dict[str, Any]:
    returns = [float(row["total_return_pct"]) for row in rows]
    drawdowns = [float(row["max_drawdown_pct"]) for row in rows]
    fees = [float(row["fees_paid"]) for row in rows]
    trades = [int(row["number_of_trades"]) for row in rows]
    return {
        "episodes": len(rows),
        "profitable_rate_pct": round(100 * sum(value > 0 for value in returns) / len(returns), 6),
        "mean_return_pct": round(statistics.fmean(returns), 6),
        "median_return_pct": round(statistics.median(returns), 6),
        "p05_return_pct": round(_percentile(returns, 0.05), 6),
        "worst_return_pct": round(min(returns), 6),
        "median_max_drawdown_pct": round(statistics.median(drawdowns), 6),
        "worst_max_drawdown_pct": round(max(drawdowns), 6),
        "mean_fees_usdt": round(statistics.fmean(fees), 6),
        "mean_fees_pct_initial_cash": round(statistics.fmean(fees) / 10_000 * 100, 6),
        "median_completed_trades": round(statistics.median(trades), 6),
    }


def _without_top_one_percent(rows: list[dict[str, Any]]) -> dict[str, Any]:
    removal_count = max(1, math.ceil(len(rows) * 0.01))
    kept = sorted(rows, key=lambda row: float(row["total_return_pct"]))[:-removal_count]
    result = _aggregate(kept)
    result["removed_winner_count"] = removal_count
    result["removed_fraction_pct"] = round(100 * removal_count / len(rows), 6)
    return result


def _bars(episode: dict[str, Any]):
    return [SimpleNamespace(
        timestamp=datetime.fromisoformat(item["timestamp"]),
        open=item["open"], high=item["high"], low=item["low"],
        close=item["close"], volume=item["volume"],
    ) for item in episode["bars"]]


def _write_heatmap(path: Path, scenario_summary: dict[str, dict[str, Any]]) -> None:
    values = [
        float(scenario_summary[str(lookback)][profile]["median_return_pct"])
        for lookback in LOOKBACKS for profile in PROFILES
    ]
    scale = max(abs(min(values)), abs(max(values)), 1)
    cell_w, cell_h = 92, 62
    parts = [
        '<svg xmlns="http://www.w3.org/2000/svg" width="1160" height="500" viewBox="0 0 1160 500">',
        '<rect width="1160" height="500" fill="#fff"/>',
        '<text x="55" y="48" font-family="Arial" font-size="26" font-weight="700" fill="#111827">随机压力回放 · 场景中位收益</text>',
    ]
    for column, profile in enumerate(PROFILES):
        x = 210 + column * cell_w
        parts.append(f'<text transform="translate({x + 15},115) rotate(-38)" font-family="Arial" font-size="12" fill="#475569">{profile}</text>')
    for row, lookback in enumerate(LOOKBACKS):
        y = 145 + row * cell_h
        parts.append(f'<text x="55" y="{y + 35}" font-family="Arial" font-size="16" fill="#111827">{lookback} bars</text>')
        for column, profile in enumerate(PROFILES):
            value = float(scenario_summary[str(lookback)][profile]["median_return_pct"])
            intensity = min(abs(value) / scale, 1)
            color = f"rgba(2,132,199,{0.15 + 0.75 * intensity:.3f})" if value >= 0 else f"rgba(220,38,38,{0.15 + 0.75 * intensity:.3f})"
            x = 190 + column * cell_w
            parts.extend([
                f'<rect x="{x}" y="{y}" width="86" height="54" rx="8" fill="{color}"/>',
                f'<text x="{x + 43}" y="{y + 33}" text-anchor="middle" font-family="Arial" font-size="13" fill="#0f172a">{value:+.1f}%</text>',
            ])
    parts.append('</svg>')
    path.write_text("\n".join(parts), encoding="utf-8")


def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--seeds-per-profile", type=int, default=256)
    parser.add_argument("--seed-base", type=int, default=20261105002)
    parser.add_argument("--warmup-bars", type=int, default=2160)
    parser.add_argument("--evaluation-bars", type=int, default=1000)
    args = parser.parse_args()
    if args.seeds_per_profile < 2 or args.warmup_bars < max(LOOKBACKS):
        raise ValueError("insufficient seeds or warmup for the fixed experiment")
    output = args.output.resolve()
    output.mkdir(parents=True, exist_ok=False)
    episode_path = output / "episodes.jsonl.gz"
    rows: list[dict[str, Any]] = []
    manifests = []
    handles = _gzip_writer(episode_path)
    try:
        stream = handles[2]
        for profile_index, profile in enumerate(PROFILES):
            for trial_id in range(args.seeds_per_profile):
                episode_index = profile_index * args.seeds_per_profile + trial_id
                seed = args.seed_base + profile_index * 1_000_000 + trial_id
                episode = generate_episode(
                    episode_index=episode_index, seed=seed,
                    warmup_bars=args.warmup_bars,
                    evaluation_bars=args.evaluation_bars,
                    profile=profile, evaluation_profile_only=True,
                )
                stream.write(json.dumps(episode, separators=(",", ":")) + "\n")
                manifests.append({
                    "episode_index": episode_index, "profile": profile,
                    "seed": seed, "episode_sha256": episode["episode_sha256"],
                })
                bars = _bars(episode)
                for lookback in LOOKBACKS:
                    result = run_time_series_momentum(
                        bars, lookback_bars=lookback, initial_cash=10_000,
                        fee_bps=10, slippage_bps=5,
                        evaluation_start_index=args.warmup_bars,
                    )
                    rows.append({
                        "episode_index": episode_index, "profile": profile,
                        "seed": seed, "episode_sha256": episode["episode_sha256"],
                        "lookback_bars": lookback,
                        **{key: result[key] for key in (
                            "total_return_pct", "max_drawdown_pct", "number_of_trades",
                            "win_rate_pct", "fees_paid", "benchmark_return_pct",
                        )},
                    })
    finally:
        handles[2].close(); handles[1].close(); handles[0].close()

    overall: dict[str, Any] = {}
    scenario_summary: dict[str, dict[str, Any]] = {}
    for lookback in LOOKBACKS:
        candidate_rows = [row for row in rows if row["lookback_bars"] == lookback]
        overall[str(lookback)] = {
            "all_paths": _aggregate(candidate_rows),
            "without_top_one_percent": _without_top_one_percent(candidate_rows),
        }
        scenario_summary[str(lookback)] = {
            profile: _aggregate([row for row in candidate_rows if row["profile"] == profile])
            for profile in PROFILES
        }
    danger = {
        str(lookback): {profile: scenario_summary[str(lookback)][profile] for profile in DANGER_PROFILES}
        for lookback in LOOKBACKS
    }
    with (output / "run-results.csv").open("w", newline="", encoding="utf-8") as stream:
        writer = csv.DictWriter(stream, fieldnames=list(rows[0]))
        writer.writeheader(); writer.writerows(rows)
    (output / "episode-manifest.json").write_text(json.dumps(manifests, indent=2), encoding="utf-8")
    configuration = {
        "execution_mode": "RESEARCH_ONLY", "order_permission": False,
        "automatic_promotion": False,
        "experiment": "TSMOM_RANDOM_MARKET_STRESS_V1",
        "source_protocol": "eami-synthetic-market/v1",
        "profiles": PROFILES, "seeds_per_profile": args.seeds_per_profile,
        "episode_count": len(manifests), "strategy_runs": len(rows),
        "seed_base": args.seed_base, "warmup_bars": args.warmup_bars,
        "evaluation_bars": args.evaluation_bars,
        "lookback_bars": LOOKBACKS,
        "same_episode_for_all_lookbacks": True,
        "profile_starts_after_warmup": True,
        "fee_bps_per_side": 10, "slippage_bps_per_side": 5,
        "initial_cash": 10_000,
    }
    configuration["configuration_sha256"] = _canonical_sha(configuration)
    payload = {
        "configuration": configuration, "overall": overall,
        "scenario_summary": scenario_summary, "danger_profiles": danger,
        "episode_file": episode_path.name,
        "episode_file_sha256": _sha256(episode_path),
        "episode_manifest_sha256": _canonical_sha(manifests),
    }
    payload["result_sha256"] = _canonical_sha(payload)
    (output / "result.json").write_text(json.dumps(payload, indent=2), encoding="utf-8")
    _write_heatmap(output / "scenario-median-heatmap.svg", scenario_summary)
    print(json.dumps({
        "output": str(output), "result_sha256": payload["result_sha256"],
        "episode_file_sha256": payload["episode_file_sha256"],
        "overall": overall, "danger_profiles": danger,
    }))


if __name__ == "__main__":
    main()

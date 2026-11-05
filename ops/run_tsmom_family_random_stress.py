"""Replay the frozen random-stress market archive across the TSMOM family."""

from __future__ import annotations

import argparse
import csv
from datetime import datetime
import gzip
import hashlib
import json
import math
from pathlib import Path
import statistics
from types import SimpleNamespace
from typing import Any

from emergenzix_api.synthetic_market import PROFILES
from emergenzix_api.tsmom_family import VARIANT_MANIFESTS, run_tsmom_family


EXPECTED_EPISODE_SHA256 = "d0d4264af7870e11a8cdd12f7c8bb728d68fe0ea664a413d37f69fbe2b1487b8"
DANGER_PROFILES = ("RANGE", "FALSE_BREAKOUT", "DISORDER")


def _file_sha256(path: Path) -> str:
    digest = hashlib.sha256()
    with path.open("rb") as stream:
        for chunk in iter(lambda: stream.read(1024 * 1024), b""):
            digest.update(chunk)
    return digest.hexdigest()


def _canonical_sha(value: Any) -> str:
    return hashlib.sha256(
        json.dumps(value, sort_keys=True, separators=(",", ":")).encode()
    ).hexdigest()


def _percentile(values: list[float], probability: float) -> float:
    ordered = sorted(values)
    position = (len(ordered) - 1) * probability
    left = int(position)
    right = min(left + 1, len(ordered) - 1)
    weight = position - left
    return ordered[left] * (1 - weight) + ordered[right] * weight


def _aggregate(rows: list[dict[str, Any]]) -> dict[str, Any]:
    returns = [float(row["total_return_pct"]) for row in rows]
    drawdowns = [float(row["max_drawdown_pct"]) for row in rows]
    fees = [float(row["fees_paid"]) + float(row["slippage_paid"]) for row in rows]
    exposures = [float(row["mean_absolute_exposure"]) for row in rows]
    return {
        "episodes": len(rows),
        "profitable_rate_pct": round(100 * sum(value > 0 for value in returns) / len(returns), 6),
        "mean_return_pct": round(statistics.fmean(returns), 6),
        "median_return_pct": round(statistics.median(returns), 6),
        "p05_return_pct": round(_percentile(returns, 0.05), 6),
        "worst_return_pct": round(min(returns), 6),
        "median_max_drawdown_pct": round(statistics.median(drawdowns), 6),
        "worst_max_drawdown_pct": round(max(drawdowns), 6),
        "mean_execution_cost_usdt": round(statistics.fmean(fees), 6),
        "mean_absolute_exposure": round(statistics.fmean(exposures), 6),
    }


def _without_top_one_percent(rows: list[dict[str, Any]]) -> dict[str, Any]:
    remove = max(1, math.ceil(len(rows) * 0.01))
    result = _aggregate(sorted(rows, key=lambda row: float(row["total_return_pct"]))[:-remove])
    result["removed_winner_count"] = remove
    return result


def _validate_episode(episode: dict[str, Any]) -> None:
    supplied = episode.get("episode_sha256")
    unsigned = {key: value for key, value in episode.items() if key != "episode_sha256"}
    if supplied != _canonical_sha(unsigned):
        raise ValueError(f"episode checksum mismatch: {episode.get('episode_index')}")
    if (
        episode.get("profile") not in PROFILES
        or episode.get("warmup_bars") != 2160
        or episode.get("evaluation_bars") != 1000
        or episode.get("evaluation_profile_only") is not True
    ):
        raise ValueError("episode does not match the frozen random-stress protocol")


def _bars(episode: dict[str, Any]):
    return [SimpleNamespace(
        timestamp=datetime.fromisoformat(item["timestamp"]),
        open=item["open"], high=item["high"], low=item["low"],
        close=item["close"], volume=item["volume"],
    ) for item in episode["bars"]]


def _write_danger_svg(path: Path, danger: dict[str, dict[str, Any]]) -> None:
    variants = list(VARIANT_MANIFESTS)
    values = [
        float(danger[variant][profile]["median_return_pct"])
        for variant in variants for profile in DANGER_PROFILES
    ]
    scale = max(abs(min(values)), abs(max(values)), 1)
    labels = {
        "tsmom-parent-540-long-cash": "Parent",
        "tsmom-range-gate-540": "Range gate",
        "tsmom-dual-consensus-180-540": "Dual consensus",
        "tsmom-vol15-540": "Vol 15%",
        "tsmom-range-vol15-540": "Gate + Vol",
        "tsmom-dual-long-short-vol15": "Dual L/S + Vol",
    }
    parts = [
        '<svg xmlns="http://www.w3.org/2000/svg" width="980" height="590" viewBox="0 0 980 590">',
        '<rect width="980" height="590" fill="#fff"/>',
        '<text x="55" y="52" font-family="Arial" font-size="26" font-weight="700" fill="#111827">策略家族 · 三个危险区中位收益</text>',
    ]
    for column, profile in enumerate(DANGER_PROFILES):
        parts.append(f'<text x="{410 + column * 165}" y="105" text-anchor="middle" font-family="Arial" font-size="14" fill="#475569">{profile}</text>')
    for row, variant in enumerate(variants):
        y = 130 + row * 70
        parts.append(f'<text x="55" y="{y + 33}" font-family="Arial" font-size="15" fill="#111827">{labels[variant]}</text>')
        for column, profile in enumerate(DANGER_PROFILES):
            value = float(danger[variant][profile]["median_return_pct"])
            intensity = min(abs(value) / scale, 1)
            color = f"rgba(2,132,199,{0.15 + 0.75 * intensity:.3f})" if value >= 0 else f"rgba(220,38,38,{0.15 + 0.75 * intensity:.3f})"
            x = 330 + column * 165
            parts.extend([
                f'<rect x="{x}" y="{y}" width="150" height="52" rx="9" fill="{color}"/>',
                f'<text x="{x + 75}" y="{y + 32}" text-anchor="middle" font-family="Arial" font-size="14" fill="#0f172a">{value:+.2f}%</text>',
            ])
    parts.append('</svg>')
    path.write_text("\n".join(parts), encoding="utf-8")


def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument("--episodes", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    episode_path = args.episodes.resolve()
    input_sha = _file_sha256(episode_path)
    if input_sha != EXPECTED_EPISODE_SHA256:
        raise ValueError("input is not the frozen random-stress archive")
    output = args.output.resolve()
    output.mkdir(parents=True, exist_ok=False)
    rows: list[dict[str, Any]] = []
    profile_counts = {profile: 0 for profile in PROFILES}
    with gzip.open(episode_path, "rt", encoding="utf-8") as stream:
        for line in stream:
            episode = json.loads(line)
            _validate_episode(episode)
            profile_counts[episode["profile"]] += 1
            bars = _bars(episode)
            for variant in VARIANT_MANIFESTS:
                result = run_tsmom_family(
                    bars, variant=variant, initial_cash=10_000,
                    fee_bps=10, slippage_bps=5,
                    evaluation_start_index=2160,
                )
                rows.append({
                    "episode_index": episode["episode_index"],
                    "episode_sha256": episode["episode_sha256"],
                    "profile": episode["profile"], "seed": episode["seed"],
                    **{key: result[key] for key in (
                        "variant", "parent", "generation", "total_return_pct",
                        "max_drawdown_pct", "fees_paid", "slippage_paid",
                        "turnover", "rebalance_count", "mean_absolute_exposure",
                        "short_bar_rate_pct",
                    )},
                })
    if profile_counts != {profile: 256 for profile in PROFILES}:
        raise ValueError("frozen archive does not contain 256 episodes per profile")
    if len(rows) != 2304 * len(VARIANT_MANIFESTS):
        raise ValueError("strategy run count is incomplete")

    overall, scenarios = {}, {}
    for variant in VARIANT_MANIFESTS:
        family_rows = [row for row in rows if row["variant"] == variant]
        overall[variant] = {
            "all_paths": _aggregate(family_rows),
            "without_top_one_percent": _without_top_one_percent(family_rows),
        }
        scenarios[variant] = {
            profile: _aggregate([row for row in family_rows if row["profile"] == profile])
            for profile in PROFILES
        }
    danger = {
        variant: {profile: scenarios[variant][profile] for profile in DANGER_PROFILES}
        for variant in VARIANT_MANIFESTS
    }
    with (output / "family-run-results.csv").open("w", newline="", encoding="utf-8") as stream:
        writer = csv.DictWriter(stream, fieldnames=list(rows[0]))
        writer.writeheader(); writer.writerows(rows)
    configuration = {
        "execution_mode": "RESEARCH_ONLY", "order_permission": False,
        "automatic_promotion": False,
        "experiment": "TSMOM_FAMILY_RANDOM_STRESS_V1",
        "source_episode_sha256": input_sha,
        "episode_count": 2304, "strategy_runs": len(rows),
        "family": VARIANT_MANIFESTS,
        "profile_counts": profile_counts,
        "same_episode_for_all_variants": True,
        "evaluation_start_index": 2160,
        "fee_bps": 10, "slippage_bps": 5,
    }
    configuration["configuration_sha256"] = _canonical_sha(configuration)
    payload = {
        "configuration": configuration, "overall": overall,
        "scenario_summary": scenarios, "danger_profiles": danger,
    }
    payload["result_sha256"] = _canonical_sha(payload)
    (output / "result.json").write_text(json.dumps(payload, indent=2), encoding="utf-8")
    _write_danger_svg(output / "danger-profile-heatmap.svg", danger)
    print(json.dumps({
        "output": str(output), "result_sha256": payload["result_sha256"],
        "overall": overall, "danger_profiles": danger,
    }))


if __name__ == "__main__":
    main()

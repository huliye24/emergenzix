"""Judge four TSMOM lookbacks on a frozen BTCUSDT 4h asset."""

from __future__ import annotations

import argparse
import csv
from datetime import timezone
import hashlib
import json
import math
from pathlib import Path
from types import SimpleNamespace
from typing import Any

import pyarrow.parquet as pq

from emergenzix_api.classic_strategy_baselines import run_time_series_momentum
from emergenzix_api.overfitting_tribunal import judge_candidate_matrix


LOOKBACKS = (180, 540, 1080, 2160)
EXPECTED_INPUT_SHA256 = "7e5c8e94547f2b1c4c74473e3c1fca22ad50846b72ac5d09bfcf9ebcad76632f"


def _sha256(payload: bytes) -> str:
    return hashlib.sha256(payload).hexdigest()


def _canonical_sha(value: Any) -> str:
    return _sha256(json.dumps(value, sort_keys=True, separators=(",", ":")).encode())


def _load_bars(path: Path):
    payload = path.read_bytes()
    digest = _sha256(payload)
    if digest != EXPECTED_INPUT_SHA256:
        raise ValueError("input is not the frozen BTCUSDT asset from experiment 003")
    rows = pq.read_table(path).to_pylist()
    bars = [SimpleNamespace(
        timestamp=row["timestamp"].astimezone(timezone.utc),
        open=float(row["open"]), high=float(row["high"]),
        low=float(row["low"]), close=float(row["close"]),
        volume=float(row["base_volume"]),
    ) for row in rows]
    return bars, digest


def _strategy_returns(bars) -> tuple[dict[str, list[float]], list[dict[str, Any]]]:
    common_start = max(LOOKBACKS) + 1
    matrix: dict[str, list[float]] = {}
    ledger = []
    for lookback in LOOKBACKS:
        candidate = f"TSMOM_{lookback}"
        result = run_time_series_momentum(
            bars, lookback_bars=lookback, initial_cash=10_000,
            fee_bps=10, slippage_bps=5, evaluation_start_index=common_start,
        )
        equity = [float(item["equity"]) for item in result["equity_curve"]]
        returns = [math.log(right / left) for left, right in zip(equity, equity[1:])]
        matrix[candidate] = returns
        ledger.append({
            "candidate": candidate, "lookback_bars": lookback,
            "observations": len(returns), "total_return_pct": result["total_return_pct"],
            "max_drawdown_pct": result["max_drawdown_pct"],
            "number_of_trades": result["number_of_trades"],
            "fee_bps_per_side": 10, "slippage_bps_per_side": 5,
            "execution": result["assumptions"]["execution"],
        })
    return matrix, ledger


def _write_svg(path: Path, counts: dict[str, int]) -> None:
    maximum = max(counts.values()) or 1
    parts = [
        '<svg xmlns="http://www.w3.org/2000/svg" width="1080" height="520" viewBox="0 0 1080 520">',
        '<rect width="1080" height="520" fill="#fff"/>',
        '<text x="70" y="62" font-family="Arial" font-size="27" font-weight="700" fill="#111827">66 次切分中的参数选择频率</text>',
        '<text x="70" y="94" font-family="Arial" font-size="15" fill="#64748b">训练期赢家出现次数；不是收益排名</text>',
    ]
    for index, (name, count) in enumerate(sorted(counts.items())):
        y = 145 + index * 82
        width = 720 * count / maximum
        parts.extend([
            f'<text x="70" y="{y + 23}" font-family="Arial" font-size="17" fill="#111827">{name}</text>',
            f'<rect x="250" y="{y}" width="{width:.1f}" height="34" rx="10" fill="#0284c7"/>',
            f'<text x="{260 + width:.1f}" y="{y + 23}" font-family="Arial" font-size="15" fill="#334155">{count} / 66</text>',
        ])
    parts.append('</svg>')
    path.write_text("\n".join(parts), encoding="utf-8")


def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument("--input", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    output = args.output.resolve()
    output.mkdir(parents=True, exist_ok=False)
    bars, input_sha = _load_bars(args.input.resolve())
    matrix, ledger = _strategy_returns(bars)
    judgement = judge_candidate_matrix(
        matrix, group_count=12, purge_observations=1, embargo_fraction=0.01,
    )
    config = {
        "execution_mode": "RESEARCH_ONLY", "order_permission": False,
        "experiment": "TSMOM_OVERFITTING_TRIBUNAL_V1",
        "input_sha256": input_sha, "input_rows": len(bars),
        "input_first_at": bars[0].timestamp.isoformat(),
        "input_last_at": bars[-1].timestamp.isoformat(),
        "candidate_ledger": ledger,
        "groups": 12, "test_groups_per_split": 2,
        "purge_observations": 1, "embargo_fraction": 0.01,
        "thresholds_predeclared": judgement["thresholds"],
        "limitations": [
            "SPA and Reality Check are not implemented in this minimum version",
            "effective independent trial count is provisionally the four submitted candidates",
            "this tribunal tests selection stability, not profitability",
        ],
    }
    config["configuration_sha256"] = _canonical_sha(config)
    split_rows = judgement.pop("splits")
    payload = {"configuration": config, "judgement": judgement}
    payload["result_sha256"] = _canonical_sha(payload)
    (output / "result.json").write_text(json.dumps(payload, indent=2), encoding="utf-8")
    (output / "candidate-ledger.json").write_text(json.dumps(ledger, indent=2), encoding="utf-8")
    with (output / "cpcv-splits.csv").open("w", newline="", encoding="utf-8") as stream:
        fieldnames = list(split_rows[0])
        writer = csv.DictWriter(stream, fieldnames=fieldnames)
        writer.writeheader()
        writer.writerows(split_rows)
    _write_svg(output / "selection-frequency.svg", judgement["selection_counts"])
    print(json.dumps({
        "output": str(output), "result_sha256": payload["result_sha256"],
        "judgement": judgement,
    }, indent=2))


if __name__ == "__main__":
    main()

"""Learn a frozen EAMI protection action without reading the test segment."""

from __future__ import annotations

import argparse
import hashlib
import itertools
import json
import math
from pathlib import Path
from typing import Any

import pandas as pd

from .eami_protective_exit import (
    ProtectionAction,
    plan_from_action,
    protection_candidates,
    protective_trigger,
    tighten_trailing_stop,
    validate_and_size_plan,
)


POLICY_VERSION = "eami-protection-policy-v1"
FOUR_HOURS_NS = 4 * 60 * 60 * 1_000_000_000


def candidate_actions() -> tuple[ProtectionAction, ...]:
    return tuple(
        ProtectionAction(*values)
        for values in itertools.product(
            ("ATR", "STRUCTURE"),
            (1.0, 1.5, 2.0, 2.5),
            ("RR", "STRUCTURE"),
            (1.0, 1.5, 2.0),
            (1.0, 1.5, 2.0),
        )
    )


def evaluate_action(
    *, action: ProtectionAction, records: list[dict[str, Any]],
    candles: pd.DataFrame, initial_equity: float = 10_000.0,
    fee_bps: float = 5.0, slippage_bps: float = 5.0,
    funding_bps_per_8h: float = 1.0,
) -> dict[str, float | int]:
    equity = initial_equity
    peak = equity
    maximum_drawdown = 0.0
    trades = 0
    rejected = 0
    carried_stop = None
    carried_direction = 0
    for record in records:
        predicted = float(record["predicted_return"])
        if not math.isfinite(predicted) or abs(predicted) < 0.0005:
            continue
        direction = 1 if predicted > 0 else -1
        decision_at = pd.Timestamp(record["decision_at"]).as_unit("ns")
        execution_at = pd.Timestamp(decision_at.value + FOUR_HOURS_NS, tz="UTC")
        if execution_at not in candles.index:
            raise ValueError("policy record has no following execution candle")
        candle = candles.loc[execution_at]
        entry = float(candle["open"])
        try:
            candidates = protection_candidates(candles, decision_at=decision_at)
            plan = plan_from_action(
                action=action, direction=direction, entry_price=entry,
                candidates=candidates,
            )
            _, fraction = validate_and_size_plan(
                plan=plan, direction=direction, entry_price=entry, equity=equity,
                maximum_target_fraction=0.5, atr=candidates.atr,
            )
        except ValueError:
            rejected += 1
            carried_stop = None
            carried_direction = 0
            continue
        effective_stop = plan.stop_price
        if carried_stop is not None and carried_direction == direction:
            effective_stop = (
                max(effective_stop, carried_stop)
                if direction > 0
                else min(effective_stop, carried_stop)
            )
        trigger = protective_trigger(
            direction=direction, open_price=entry,
            high=float(candle["high"]), low=float(candle["low"]),
            stop_price=effective_stop, take_profit_price=plan.take_profit_price,
        )
        exit_price = float(candle["close"]) if trigger is None else trigger[1]
        gross = direction * (exit_price / entry - 1.0)
        cost = 2.0 * (fee_bps + slippage_bps) / 10_000.0
        if predicted < 0 or predicted > 0.002:
            cost += funding_bps_per_8h / 10_000.0 / 2.0
        equity *= 1.0 + fraction * (gross - cost)
        peak = max(peak, equity)
        maximum_drawdown = max(maximum_drawdown, (peak - equity) / peak)
        trades += 1
        if trigger is None:
            carried_stop = tighten_trailing_stop(
                direction=direction,
                current_stop=effective_stop,
                close_price=float(candle["close"]),
                atr=candidates.atr,
                multiplier=action.trailing_atr_multiplier,
            )
            carried_direction = direction
        else:
            carried_stop = None
            carried_direction = 0
    total_return = equity / initial_equity - 1.0
    return {
        "final_equity": equity,
        "total_return": total_return,
        "maximum_drawdown": maximum_drawdown,
        "score": total_return - 2.0 * maximum_drawdown,
        "trades": trades,
        "rejected": rejected,
    }


def learn_policy(
    *, feature_asset: Path, training_report: Path, output: Path,
    model_key: str = "qlib/transformer",
) -> dict[str, Any]:
    import pyarrow.parquet as pq

    report = json.loads(training_report.read_text(encoding="utf-8"))
    segments = report.get("policy_learning_predictions", {}).get(model_key)
    if not isinstance(segments, dict) or not segments.get("train") or not segments.get("valid"):
        raise ValueError("training report lacks isolated train and validation predictions")
    if model_key not in report.get("predictions", {}):
        raise ValueError("training report lacks a separately held test segment")
    candles = pq.read_table(
        feature_asset, columns=["timestamp", "open", "high", "low", "close"]
    ).to_pandas()
    candles["timestamp"] = pd.to_datetime(candles["timestamp"], utc=True)
    candles = candles.set_index("timestamp").sort_index()

    training_scores = []
    for action in candidate_actions():
        metrics = evaluate_action(
            action=action, records=segments["train"], candles=candles
        )
        training_scores.append((float(metrics["score"]), action, metrics))
    finalists = sorted(training_scores, key=lambda item: item[0], reverse=True)[:12]
    validation_scores = []
    for _, action, train_metrics in finalists:
        valid_metrics = evaluate_action(
            action=action, records=segments["valid"], candles=candles
        )
        validation_scores.append(
            (float(valid_metrics["score"]), action, train_metrics, valid_metrics)
        )
    _, selected, train_metrics, valid_metrics = max(
        validation_scores, key=lambda item: item[0]
    )
    validation_reasons = []
    if float(valid_metrics["score"]) <= 0:
        validation_reasons.append("NON_POSITIVE_RISK_ADJUSTED_SCORE")
    if int(valid_metrics["trades"]) < 30:
        validation_reasons.append("FEWER_THAN_30_VALIDATION_TRADES")
    if int(valid_metrics["rejected"]) > len(segments["valid"]) / 2:
        validation_reasons.append("MORE_THAN_HALF_VALIDATION_DECISIONS_REJECTED")
    result = {
        "policy_version": POLICY_VERSION,
        "model_key": model_key,
        "selected_action": selected.to_dict(),
        "train_metrics": train_metrics,
        "validation_metrics": valid_metrics,
        "validation_gate_passed": not validation_reasons,
        "validation_gate_reasons": validation_reasons,
        "candidate_count": len(training_scores),
        "validation_finalist_count": len(finalists),
        "test_predictions_read": False,
        "input_feature_sha256": hashlib.sha256(feature_asset.read_bytes()).hexdigest(),
        "input_training_report_sha256": hashlib.sha256(training_report.read_bytes()).hexdigest(),
        "automatic_promotion": False,
        "order_permission": False,
    }
    output.parent.mkdir(parents=True, exist_ok=True)
    temporary = output.with_suffix(output.suffix + ".tmp")
    temporary.write_text(
        json.dumps(result, indent=2, sort_keys=True, allow_nan=False) + "\n",
        encoding="utf-8",
    )
    temporary.replace(output)
    return result


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--feature-asset", type=Path, required=True)
    parser.add_argument("--training-report", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--model-key", default="qlib/transformer")
    args = parser.parse_args()
    result = learn_policy(
        feature_asset=args.feature_asset, training_report=args.training_report,
        output=args.output, model_key=args.model_key,
    )
    print(json.dumps({
        "output": str(args.output.resolve()),
        "selected_action": result["selected_action"],
        "validation_metrics": result["validation_metrics"],
        "order_permission": False,
    }, sort_keys=True))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())

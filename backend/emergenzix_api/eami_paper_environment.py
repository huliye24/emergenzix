"""Replay EAMI model predictions through a fail-closed PAPER trading account."""

from __future__ import annotations

import argparse
import hashlib
import json
import math
from dataclasses import dataclass
from pathlib import Path
from typing import Any

import pandas as pd

from .eami_protective_exit import (
    ProtectionAction,
    plan_from_action,
    propose_protection,
    protection_candidates,
    protective_trigger,
    tighten_trailing_stop,
    validate_and_size_plan,
)


FOUR_HOURS_NS = 4 * 60 * 60 * 1_000_000_000


@dataclass(frozen=True)
class PaperConfig:
    initial_cash: float = 10_000.0
    fee_bps: float = 5.0
    slippage_bps: float = 5.0
    funding_bps_per_8h: float = 1.0
    maximum_target_fraction: float = 0.5
    maximum_drawdown_fraction: float = 0.10
    maintenance_margin_fraction: float = 0.05


def model_policy(predicted_return: float, maximum_fraction: float) -> tuple[str, float]:
    """Map the first return model to an explicit target exposure contract."""
    if not math.isfinite(predicted_return):
        return "FLAT", 0.0
    magnitude = abs(predicted_return)
    if magnitude < 0.0005:
        return "FLAT", 0.0
    fraction = min(maximum_fraction, max(0.10, magnitude * 50.0))
    if predicted_return > 0.002:
        return "PERP", fraction
    if predicted_return > 0:
        return "SPOT", fraction
    return "PERP", -fraction


def _validate_config(config: PaperConfig) -> None:
    values = tuple(config.__dict__.values())
    if not all(math.isfinite(value) for value in values):
        raise ValueError("paper configuration must be finite")
    if config.initial_cash <= 0:
        raise ValueError("initial cash must be positive")
    if min(config.fee_bps, config.slippage_bps, config.funding_bps_per_8h) < 0:
        raise ValueError("paper costs must be non-negative")
    if not 0 < config.maximum_target_fraction <= 1:
        raise ValueError("maximum target fraction must be in (0, 1]")
    if not 0 < config.maximum_drawdown_fraction < 1:
        raise ValueError("maximum drawdown fraction must be in (0, 1)")


def _fill_price(price: float, quantity_delta: float, slippage_rate: float) -> float:
    return price * (1.0 + slippage_rate if quantity_delta > 0 else 1.0 - slippage_rate)


def run_paper_replay(
    *, feature_asset: Path, training_report: Path, output: Path,
    model_key: str = "qlib/transformer", config: PaperConfig = PaperConfig(),
    protection_policy: Path | None = None,
) -> dict[str, Any]:
    import pyarrow.parquet as pq

    _validate_config(config)
    report = json.loads(training_report.read_text(encoding="utf-8"))
    predictions = report.get("predictions", {}).get(model_key)
    if not isinstance(predictions, list) or not predictions:
        raise ValueError(f"training report contains no predictions for {model_key}")
    if report.get("safety", {}).get("live_order_permission") is not False:
        raise ValueError("training report does not explicitly deny live orders")
    learned_action = None
    policy_evidence = None
    if protection_policy is not None:
        policy_evidence = json.loads(protection_policy.read_text(encoding="utf-8"))
        if policy_evidence.get("input_feature_sha256") != hashlib.sha256(
            feature_asset.read_bytes()
        ).hexdigest():
            raise ValueError("protection policy feature hash does not match")
        if policy_evidence.get("input_training_report_sha256") != hashlib.sha256(
            training_report.read_bytes()
        ).hexdigest():
            raise ValueError("protection policy training report hash does not match")
        if policy_evidence.get("test_predictions_read") is not False:
            raise ValueError("protection policy must not read test predictions")
        learned_action = ProtectionAction(**policy_evidence["selected_action"])
    candles = pq.read_table(
        feature_asset, columns=["timestamp", "open", "high", "low", "close"]
    ).to_pandas()
    candles["timestamp"] = pd.to_datetime(candles["timestamp"], utc=True)
    candles = candles.set_index("timestamp").sort_index()
    if candles.index.duplicated().any():
        raise ValueError("feature asset timestamps must be unique")

    fee_rate = config.fee_bps / 10_000.0
    slippage_rate = config.slippage_bps / 10_000.0
    funding_rate_4h = config.funding_bps_per_8h / 10_000.0 / 2.0
    cash = config.initial_cash
    spot_qty = 0.0
    perp_qty = 0.0
    perp_entry = 0.0
    total_fees = 0.0
    total_funding = 0.0
    peak = config.initial_cash
    maximum_drawdown = 0.0
    fills: list[dict[str, Any]] = []
    curve: list[dict[str, Any]] = []
    decisions: list[dict[str, Any]] = []
    liquidations = 0
    protective_exits = 0
    risk_blocked = False
    active_plan: dict[str, Any] | None = None

    def equity(price: float) -> float:
        return cash + spot_qty * price + perp_qty * (price - perp_entry)

    def trade_spot(target_qty: float, price: float, timestamp: pd.Timestamp, reason: str) -> None:
        nonlocal cash, spot_qty, total_fees
        delta = target_qty - spot_qty
        if abs(delta) < 1e-12:
            return
        fill = _fill_price(price, delta, slippage_rate)
        fee = abs(delta) * fill * fee_rate
        cash -= delta * fill + fee
        spot_qty = target_qty
        total_fees += fee
        fills.append({"timestamp": timestamp.isoformat(), "venue": "SPOT", "quantity_delta": delta, "fill_price": fill, "fee": fee, "reason": reason})

    def trade_perp(target_qty: float, price: float, timestamp: pd.Timestamp, reason: str) -> None:
        nonlocal cash, perp_qty, perp_entry, total_fees
        delta = target_qty - perp_qty
        if abs(delta) < 1e-12:
            return
        fill = _fill_price(price, delta, slippage_rate)
        old_qty = perp_qty
        closed = min(abs(delta), abs(old_qty)) if old_qty * delta < 0 else 0.0
        if closed:
            cash += closed * (fill - perp_entry) * (1.0 if old_qty > 0 else -1.0)
        if target_qty == 0:
            new_entry = 0.0
        elif old_qty == 0 or old_qty * target_qty < 0:
            new_entry = fill
        elif abs(target_qty) > abs(old_qty):
            added = abs(target_qty) - abs(old_qty)
            new_entry = (abs(old_qty) * perp_entry + added * fill) / abs(target_qty)
        else:
            new_entry = perp_entry
        fee = abs(delta) * fill * fee_rate
        cash -= fee
        total_fees += fee
        perp_qty = target_qty
        perp_entry = new_entry
        fills.append({"timestamp": timestamp.isoformat(), "venue": "PERP", "quantity_delta": delta, "fill_price": fill, "fee": fee, "reason": reason})

    for item in predictions:
        decision_at = pd.Timestamp(item["decision_at"]).as_unit("ns")
        if decision_at.tzinfo is None:
            raise ValueError("prediction timestamp must be timezone-aware")
        utc_decision = decision_at.tz_convert("UTC")
        execution_at = pd.Timestamp(utc_decision.value + FOUR_HOURS_NS, tz="UTC")
        if execution_at not in candles.index:
            raise ValueError(f"missing execution candle at {execution_at.isoformat()}")
        candle = candles.loc[execution_at]
        open_price = float(candle["open"])
        high_price = float(candle["high"])
        low_price = float(candle["low"])
        close_price = float(candle["close"])
        if min(open_price, high_price, low_price, close_price) <= 0:
            raise ValueError("execution prices must be positive")

        if perp_qty:
            funding = abs(perp_qty) * open_price * funding_rate_4h
            cash -= funding
            total_funding += funding

        # A position carried from the previous bar can gap through its existing
        # protection before the new decision is allowed to rebalance it.
        if active_plan is not None:
            gap = protective_trigger(
                direction=active_plan["direction"],
                open_price=open_price,
                high=open_price,
                low=open_price,
                stop_price=active_plan["stop_price"],
                take_profit_price=active_plan["take_profit_price"],
            )
            if gap is not None:
                reason, trigger_price = gap
                if spot_qty:
                    trade_spot(0.0, trigger_price, execution_at, reason)
                if perp_qty:
                    trade_perp(0.0, trigger_price, execution_at, reason)
                protective_exits += 1
                active_plan = None
        marked = equity(open_price)
        current_drawdown = max(0.0, (peak - marked) / peak)
        requested_venue, requested_fraction = model_policy(
            float(item["predicted_return"]), config.maximum_target_fraction
        )
        approved_venue, approved_fraction = requested_venue, requested_fraction
        risk_reason = "PASS"
        if risk_blocked or current_drawdown >= config.maximum_drawdown_fraction:
            risk_blocked = True
            approved_venue, approved_fraction = "FLAT", 0.0
            risk_reason = "MAX_DRAWDOWN"

        proposed_plan = None
        candidates = None
        protection_record = None
        if approved_venue != "FLAT":
            direction = 1 if approved_fraction > 0 else -1
            try:
                candidates = protection_candidates(candles, decision_at=decision_at)
                proposed_plan = (
                    plan_from_action(
                        action=learned_action,
                        direction=direction,
                        entry_price=open_price,
                        candidates=candidates,
                    )
                    if learned_action is not None
                    else propose_protection(
                        predicted_return=float(item["predicted_return"]),
                        direction=direction,
                        entry_price=open_price,
                        candidates=candidates,
                    )
                )
                proposed_plan, risk_sized_fraction = validate_and_size_plan(
                    plan=proposed_plan,
                    direction=direction,
                    entry_price=open_price,
                    equity=marked,
                    maximum_target_fraction=config.maximum_target_fraction,
                    atr=candidates.atr,
                )
                approved_fraction = direction * min(
                    abs(approved_fraction), risk_sized_fraction
                )
            except ValueError:
                approved_venue, approved_fraction = "FLAT", 0.0
                risk_reason = "PROTECTION_REJECTED"

        if approved_venue != "SPOT" and spot_qty:
            trade_spot(0.0, open_price, execution_at, "VENUE_SWITCH_OR_FLAT")
        if approved_venue != "PERP" and perp_qty:
            trade_perp(0.0, open_price, execution_at, "VENUE_SWITCH_OR_FLAT")
        if approved_venue == "FLAT":
            active_plan = None
        marked = equity(open_price)
        if approved_venue == "SPOT":
            target_qty = marked * approved_fraction / _fill_price(open_price, 1.0, slippage_rate)
            trade_spot(target_qty, open_price, execution_at, "MODEL_TARGET")
        elif approved_venue == "PERP":
            direction = 1.0 if approved_fraction > 0 else -1.0
            target_qty = direction * marked * abs(approved_fraction) / open_price
            trade_perp(target_qty, open_price, execution_at, "MODEL_TARGET")

        if approved_venue != "FLAT" and proposed_plan is not None and candidates is not None:
            direction = 1 if approved_fraction > 0 else -1
            stop_price = proposed_plan.stop_price
            if active_plan is not None and active_plan["direction"] == direction:
                stop_price = (
                    max(stop_price, active_plan["stop_price"])
                    if direction > 0
                    else min(stop_price, active_plan["stop_price"])
                )
            active_plan = {
                **proposed_plan.to_dict(),
                "stop_price": stop_price,
                "direction": direction,
                "atr": candidates.atr,
            }
            protection_record = {
                **proposed_plan.to_dict(),
                "effective_stop_price": stop_price,
                "candidates": candidates.__dict__,
            }
            trigger = protective_trigger(
                direction=direction,
                open_price=open_price,
                high=high_price,
                low=low_price,
                stop_price=active_plan["stop_price"],
                take_profit_price=active_plan["take_profit_price"],
            )
            if trigger is not None:
                reason, trigger_price = trigger
                protection_record["exit_trigger"] = reason
                protection_record["exit_reference_price"] = trigger_price
                if spot_qty:
                    trade_spot(0.0, trigger_price, execution_at, reason)
                if perp_qty:
                    trade_perp(0.0, trigger_price, execution_at, reason)
                protective_exits += 1
                active_plan = None
            else:
                active_plan["stop_price"] = tighten_trailing_stop(
                    direction=direction,
                    current_stop=active_plan["stop_price"],
                    close_price=close_price,
                    atr=candidates.atr,
                    multiplier=active_plan["trailing_atr_multiplier"],
                )
                protection_record["trailing_stop_after_close"] = active_plan[
                    "stop_price"
                ]

        close_equity = equity(close_price)
        maintenance = abs(perp_qty) * close_price * config.maintenance_margin_fraction
        if perp_qty and close_equity <= maintenance:
            trade_perp(0.0, close_price, execution_at, "PAPER_LIQUIDATION")
            close_equity = equity(close_price)
            liquidations += 1
            risk_blocked = True
        if not math.isfinite(close_equity) or close_equity <= 0:
            raise ValueError("paper equity became invalid")
        peak = max(peak, close_equity)
        drawdown = (peak - close_equity) / peak
        maximum_drawdown = max(maximum_drawdown, drawdown)
        decisions.append({
            "decision_at": decision_at.isoformat(), "execution_at": execution_at.isoformat(),
            "predicted_return": float(item["predicted_return"]),
            "requested_venue": requested_venue, "requested_fraction": requested_fraction,
            "approved_venue": approved_venue, "approved_fraction": approved_fraction,
            "risk": risk_reason, "order_permission": "PAPER_ONLY",
            "protection": protection_record,
        })
        curve.append({
            "timestamp": execution_at.isoformat(), "equity": close_equity,
            "cash": cash, "spot_quantity": spot_qty, "perp_quantity": perp_qty,
            "drawdown_pct": drawdown * 100.0,
        })

    final_price = float(candles.loc[pd.Timestamp(curve[-1]["timestamp"]), "close"])
    final_at = pd.Timestamp(curve[-1]["timestamp"])
    if spot_qty:
        trade_spot(0.0, final_price, final_at, "FINAL_CLOSE")
    if perp_qty:
        trade_perp(0.0, final_price, final_at, "FINAL_CLOSE")
    final_equity = equity(final_price)
    if not math.isfinite(final_equity) or final_equity <= 0:
        raise ValueError("final paper equity is invalid")
    final_drawdown = (peak - final_equity) / peak
    maximum_drawdown = max(maximum_drawdown, final_drawdown)
    curve[-1]["equity"] = final_equity
    curve[-1]["cash"] = cash
    curve[-1]["spot_quantity"] = 0.0
    curve[-1]["perp_quantity"] = 0.0
    curve[-1]["drawdown_pct"] = final_drawdown * 100.0

    result = {
        "protocol": "eami-paper-trading-environment-v1",
        "mode": "PAPER",
        "model_key": model_key,
        "protection_policy": (
            None
            if policy_evidence is None
            else {
                "policy_version": policy_evidence["policy_version"],
                "selected_action": policy_evidence["selected_action"],
                "test_predictions_read": policy_evidence["test_predictions_read"],
            }
        ),
        "configuration": config.__dict__,
        "metrics": {
            "initial_equity": config.initial_cash,
            "final_equity": final_equity,
            "net_pnl": final_equity - config.initial_cash,
            "total_return_pct": (final_equity / config.initial_cash - 1.0) * 100.0,
            "maximum_drawdown_pct": maximum_drawdown * 100.0,
            "fees": total_fees,
            "funding_cost": total_funding,
            "fills": len(fills),
            "liquidations": liquidations,
            "protective_exits": protective_exits,
            "decisions": len(decisions),
        },
        "decisions": decisions,
        "fills": fills,
        "equity_curve": curve,
        "safety": {
            "exchange_credentials_used": False,
            "orders_created": False,
            "paper_only": True,
            "live_order_permission": False,
        },
        "limitations": [
            "The venue and direction adapter is not yet a learned policy model.",
            "Funding is a fixed conservative assumption, not historical exchange funding data.",
            "Depth, partial fills, latency, and exchange liquidation tiers are not modeled.",
        ],
    }
    output.parent.mkdir(parents=True, exist_ok=True)
    temporary = output.with_suffix(output.suffix + ".tmp")
    temporary.write_text(json.dumps(result, indent=2, sort_keys=True, allow_nan=False) + "\n", encoding="utf-8")
    temporary.replace(output)
    return result


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--feature-asset", type=Path, required=True)
    parser.add_argument("--training-report", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--model-key", default="qlib/transformer")
    parser.add_argument("--protection-policy", type=Path)
    args = parser.parse_args()
    result = run_paper_replay(
        feature_asset=args.feature_asset, training_report=args.training_report,
        output=args.output, model_key=args.model_key,
        protection_policy=args.protection_policy,
    )
    print(json.dumps({"output": str(args.output.resolve()), "metrics": result["metrics"], "safety": result["safety"]}, sort_keys=True))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())

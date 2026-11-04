"""Causal protective-exit candidates and fail-closed PAPER risk validation."""

from __future__ import annotations

import math
from dataclasses import asdict, dataclass

import pandas as pd


@dataclass(frozen=True)
class ProtectionCandidates:
    atr: float
    bollinger_upper: float
    bollinger_lower: float
    swing_high: float
    swing_low: float
    resistance: float
    support: float


@dataclass(frozen=True)
class ProtectionPlan:
    method: str
    stop_price: float
    take_profit_price: float
    atr_multiplier: float
    trailing_atr_multiplier: float
    risk_fraction: float

    def to_dict(self) -> dict:
        return asdict(self)


@dataclass(frozen=True)
class ProtectionAction:
    stop_method: str
    atr_multiplier: float
    take_profit_method: str
    reward_risk_multiple: float
    trailing_atr_multiplier: float

    def to_dict(self) -> dict:
        return asdict(self)


def protection_candidates(
    candles: pd.DataFrame,
    *,
    decision_at: pd.Timestamp,
    atr_period: int = 14,
    bollinger_period: int = 20,
    swing_period: int = 10,
) -> ProtectionCandidates:
    """Use only candles completed at or before the decision timestamp."""
    history = candles.loc[candles.index <= decision_at].copy()
    required = max(atr_period + 1, bollinger_period, swing_period)
    if len(history) < required:
        raise ValueError("insufficient completed history for protective candidates")
    previous_close = history["close"].shift(1)
    true_range = pd.concat(
        [
            history["high"] - history["low"],
            (history["high"] - previous_close).abs(),
            (history["low"] - previous_close).abs(),
        ],
        axis=1,
    ).max(axis=1)
    atr = float(true_range.tail(atr_period).mean())
    closes = history["close"].tail(bollinger_period)
    mean = float(closes.mean())
    deviation = float(closes.std(ddof=0))
    recent = history.tail(swing_period)
    values = (
        atr,
        mean + 2.0 * deviation,
        mean - 2.0 * deviation,
        float(recent["high"].max()),
        float(recent["low"].min()),
    )
    if not all(math.isfinite(value) and value > 0 for value in values):
        raise ValueError("protective candidates must be finite and positive")
    return ProtectionCandidates(
        atr=atr,
        bollinger_upper=values[1],
        bollinger_lower=values[2],
        swing_high=values[3],
        swing_low=values[4],
        resistance=max(values[1], values[3]),
        support=min(values[2], values[4]),
    )


def propose_protection(
    *, predicted_return: float, direction: int, entry_price: float,
    candidates: ProtectionCandidates,
) -> ProtectionPlan:
    """Original model adapter; later versions replace this with a learned head."""
    if direction not in (-1, 1) or entry_price <= 0:
        raise ValueError("direction and entry price are invalid")
    magnitude = abs(float(predicted_return))
    atr_multiplier = 2.0 if magnitude >= 0.005 else 1.5
    trailing = 1.5 if magnitude >= 0.002 else 1.0
    if direction > 0:
        atr_stop = entry_price - atr_multiplier * candidates.atr
        structure_stop = candidates.support - 0.25 * candidates.atr
        valid_stops = [value for value in (atr_stop, structure_stop) if 0 < value < entry_price]
        stop = max(valid_stops, default=atr_stop)
        risk = entry_price - stop
        structure_target = candidates.resistance
        take_profit = structure_target if structure_target >= entry_price + risk else entry_price + 2.0 * risk
    else:
        atr_stop = entry_price + atr_multiplier * candidates.atr
        structure_stop = candidates.resistance + 0.25 * candidates.atr
        valid_stops = [value for value in (atr_stop, structure_stop) if value > entry_price]
        stop = min(valid_stops, default=atr_stop)
        risk = stop - entry_price
        structure_target = candidates.support
        take_profit = structure_target if 0 < structure_target <= entry_price - risk else entry_price - 2.0 * risk
    return ProtectionPlan(
        method="STRUCTURE_ATR_BOLLINGER_V1",
        stop_price=stop,
        take_profit_price=take_profit,
        atr_multiplier=atr_multiplier,
        trailing_atr_multiplier=trailing,
        risk_fraction=0.01,
    )


def plan_from_action(
    *, action: ProtectionAction, direction: int, entry_price: float,
    candidates: ProtectionCandidates,
) -> ProtectionPlan:
    if direction not in (-1, 1) or entry_price <= 0:
        raise ValueError("direction and entry price are invalid")
    if action.stop_method == "ATR":
        stop = entry_price - direction * action.atr_multiplier * candidates.atr
    elif action.stop_method == "STRUCTURE":
        stop = (
            candidates.support - 0.25 * candidates.atr
            if direction > 0
            else candidates.resistance + 0.25 * candidates.atr
        )
    else:
        raise ValueError("unknown stop method")
    risk = (entry_price - stop) * direction
    if risk <= 0:
        raise ValueError("learned stop is on the wrong side of entry")
    if action.take_profit_method == "RR":
        take_profit = entry_price + direction * action.reward_risk_multiple * risk
    elif action.take_profit_method == "STRUCTURE":
        take_profit = candidates.resistance if direction > 0 else candidates.support
    else:
        raise ValueError("unknown take profit method")
    return ProtectionPlan(
        method=f"LEARNED_{action.stop_method}_{action.take_profit_method}",
        stop_price=stop,
        take_profit_price=take_profit,
        atr_multiplier=action.atr_multiplier,
        trailing_atr_multiplier=action.trailing_atr_multiplier,
        risk_fraction=0.01,
    )


def validate_and_size_plan(
    *, plan: ProtectionPlan, direction: int, entry_price: float, equity: float,
    maximum_target_fraction: float, atr: float,
) -> tuple[ProtectionPlan, float]:
    if min(entry_price, equity, atr) <= 0 or direction not in (-1, 1):
        raise ValueError("protection sizing inputs are invalid")
    stop_distance = (entry_price - plan.stop_price) * direction
    reward_distance = (plan.take_profit_price - entry_price) * direction
    if not 0.25 * atr <= stop_distance <= 4.0 * atr:
        raise ValueError("stop distance is outside the risk boundary")
    if reward_distance < stop_distance:
        raise ValueError("take profit must provide at least one unit of reward per risk")
    if not 0.5 <= plan.trailing_atr_multiplier <= 3.0:
        raise ValueError("trailing ATR multiplier is outside the risk boundary")
    risk_budget = equity * min(max(plan.risk_fraction, 0.0), 0.01)
    quantity = risk_budget / stop_distance
    target_fraction = min(maximum_target_fraction, quantity * entry_price / equity)
    if not math.isfinite(target_fraction) or target_fraction <= 0:
        raise ValueError("protection plan produced an invalid target fraction")
    return plan, target_fraction


def protective_trigger(
    *, direction: int, open_price: float, high: float, low: float,
    stop_price: float, take_profit_price: float,
) -> tuple[str, float] | None:
    """Return the adverse fill reference when stop and target collide."""
    if direction > 0:
        if open_price <= stop_price:
            return "GAP_STOP", open_price
        if open_price >= take_profit_price:
            return "GAP_TAKE_PROFIT", open_price
        stop_hit, target_hit = low <= stop_price, high >= take_profit_price
    else:
        if open_price >= stop_price:
            return "GAP_STOP", open_price
        if open_price <= take_profit_price:
            return "GAP_TAKE_PROFIT", open_price
        stop_hit, target_hit = high >= stop_price, low <= take_profit_price
    if stop_hit:
        return "STOP" if not target_hit else "STOP_AND_TARGET_SAME_BAR", stop_price
    if target_hit:
        return "TAKE_PROFIT", take_profit_price
    return None


def tighten_trailing_stop(
    *, direction: int, current_stop: float, close_price: float,
    atr: float, multiplier: float,
) -> float:
    candidate = close_price - direction * atr * multiplier
    return max(current_stop, candidate) if direction > 0 else min(current_stop, candidate)

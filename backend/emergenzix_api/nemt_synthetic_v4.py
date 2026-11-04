"""Causal synthetic-market adapter for the six NEMT v4 execution variants.

This module reuses the existing NEMT direction, position, pyramiding,
expectancy, and rollability controllers.  It is research-only and exposes no
exchange or order-placement interface.
"""

from __future__ import annotations

import math
from typing import Any, Protocol

from .nemt_strategy.nemt_momentum_v2 import MomentumV2Config, compute_momentum_state
from .nemt_strategy.nemt_pyramiding_v4 import (
    AdaptivePyramidInputs,
    PyramidDecision,
    PyramidPosition,
    PyramidingControllerV4,
    PyramidingV4Config,
    adaptive_pyramid_decision,
    adaptive_pyramid_decision_v42,
)
from .nemt_strategy.nemt_strategy_v3 import PositionControllerV3, risk_sized_notional
from .nemt_strategy.trend_rollability_v43 import (
    RollabilityObservation,
    assess_rollability,
)


VARIANTS = ("v4a", "v4b", "v4c", "v41", "v42", "v43", "v45", "v46", "v47")
EPSILON = 1e-12


class Bar(Protocol):
    timestamp: Any
    open: float
    high: float
    low: float
    close: float
    volume: float


def _v47_parent_consensus_add(
    position: PyramidPosition, decision: PyramidDecision,
) -> tuple[float, str]:
    """Require both v4b add eligibility and v4c break-even protection."""
    locks_break_even = (
        position.protective_stop >= position.average_entry
        if position.side > 0
        else position.protective_stop <= position.average_entry
    )
    if decision.add_index is None:
        return 0.0, "v4b_add_threshold_not_met"
    if not locks_break_even:
        return 0.0, "v4c_protection_not_at_break_even"
    return decision.add_notional, "v47_parent_consensus_add"


def _atr(bars: list[Bar], index: int, period: int = 14) -> float:
    start = max(1, index - period + 1)
    ranges = [
        max(
            float(bars[item].high) - float(bars[item].low),
            abs(float(bars[item].high) - float(bars[item - 1].close)),
            abs(float(bars[item].low) - float(bars[item - 1].close)),
        )
        for item in range(start, index + 1)
    ]
    return sum(ranges) / len(ranges) if ranges else 0.0


def _quality(state: Any) -> float:
    return max(0.0, min(1.0, state.score / 100.0))


def _features(state: Any) -> tuple[float, ...]:
    return (
        max(-1.0, min(1.0, state.psi / 2.0)),
        max(0.0, min(1.0, state.entropy)),
        _quality(state),
    )


def run_nemt_v4_variant(
    bars: list[Bar], *, variant: str, initial_cash: float, fee_bps: float,
    slippage_bps: float, evaluation_start_index: int = 0,
) -> dict[str, Any]:
    """Replay one frozen NEMT v4 execution member without future leakage."""
    if variant not in VARIANTS:
        raise ValueError(f"unknown NEMT v4 variant: {variant}")
    if len(bars) < 10:
        raise ValueError("at least ten bars are required")
    start = max(5, evaluation_start_index)
    if start >= len(bars):
        raise ValueError("evaluation_start_index must leave an evaluation bar")

    mode = {
        "v4a": "v4_a_breakeven",
        "v4b": "v4_b_atr_trailing",
        "v4c": "v4_c_trailing_only",
    }.get(variant, "v4_b_atr_trailing")
    pyramiding = PyramidingControllerV4(PyramidingV4Config(mode=mode))
    position_controller = PositionControllerV3()
    momentum_config = MomentumV2Config()
    cash, quantity = float(initial_cash), 0.0
    fee_rate, slip = fee_bps / 10_000.0, slippage_bps / 10_000.0
    peak, max_drawdown, fees = float(initial_cash), 0.0, 0.0
    pyramid_position: PyramidPosition | None = None
    completed_r: list[float] = []
    rollability_history: list[RollabilityObservation] = []
    entry_equity = entry_risk = previous_quality = None
    fills: list[dict[str, Any]] = []
    decisions: list[dict[str, Any]] = []
    wins = closed_positions = 0
    equity_curve = [{"timestamp": bars[start - 1].timestamp.isoformat(), "equity": initial_cash}]

    def close_position(price: float, timestamp: str, reason: str) -> None:
        nonlocal cash, quantity, fees, pyramid_position, entry_equity, entry_risk
        nonlocal wins, closed_positions, previous_quality
        if abs(quantity) <= EPSILON:
            return
        side = 1 if quantity > 0 else -1
        fill = price * (1.0 - slip if side > 0 else 1.0 + slip)
        fee = abs(quantity * fill) * fee_rate
        cash += quantity * fill - fee
        fees += fee
        closed_positions += 1
        pnl = cash - float(entry_equity)
        if pnl > 0:
            wins += 1
        outcome_r = pnl / max(float(entry_risk), EPSILON)
        completed_r.append(outcome_r)
        if decisions:
            state_features = tuple(decisions[-1]["features"])
            rollability_history.append(RollabilityObservation(state_features, outcome_r > 0, outcome_r))
        fills.append({
            "timestamp": timestamp, "quantity_delta": -quantity,
            "fill_price": fill, "fee": fee, "reason": reason,
        })
        cash, quantity = cash, 0.0
        pyramid_position = None
        entry_equity = entry_risk = previous_quality = None

    for execution_index in range(start, len(bars)):
        signal_index = execution_index - 1
        signal_bar, execution_bar = bars[signal_index], bars[execution_index]
        state = compute_momentum_state(
            [float(item.close) for item in bars[: signal_index + 1]], momentum_config,
        )
        current_side = 1 if quantity > 0 else -1 if quantity < 0 else 0
        decision = position_controller.decide(state, current_side)
        atr = max(_atr(bars, signal_index), float(signal_bar.close) * 0.001)
        open_price = float(execution_bar.open)
        equity_at_open = cash + quantity * open_price

        if current_side and decision.target != current_side:
            close_position(open_price, execution_bar.timestamp.isoformat(), decision.action)
            current_side = 0
            equity_at_open = cash

        if decision.target and current_side == 0:
            stop_distance = 1.5 * atr
            stop_pct = stop_distance / max(open_price, EPSILON)
            notional = risk_sized_notional(equity_at_open, stop_pct, decision.leverage)
            drawdown_at_open = max(0.0, (peak - equity_at_open) / max(peak, EPSILON))
            if variant == "v45":
                notional *= 0.0 if drawdown_at_open >= 0.10 else 0.5 if drawdown_at_open >= 0.05 else 1.0
            elif variant == "v46":
                notional *= 1.0 if _quality(state) >= 0.85 else 0.75
            if notional <= EPSILON:
                decision = position_controller.decide(state, 0)
                decisions.append({
                    "decision_at": signal_bar.timestamp.isoformat(),
                    "execution_at": execution_bar.timestamp.isoformat(),
                    "target": 0, "action": "RISK_BLOCKED",
                    "features": list(_features(state)),
                })
                equity_curve.append({
                    "timestamp": execution_bar.timestamp.isoformat(),
                    "equity": round(cash, 8),
                })
                continue
            side = decision.target
            fill = open_price * (1.0 + slip if side > 0 else 1.0 - slip)
            opened_quantity = notional / fill
            fee = notional * fee_rate
            cash -= side * opened_quantity * fill + fee
            fees += fee
            quantity = side * opened_quantity
            protective_stop = fill - side * stop_distance
            pyramid_position = PyramidPosition(
                side=side, initial_entry=fill, initial_stop=protective_stop,
                initial_notional=notional, total_quantity=opened_quantity,
                total_cost=notional, protective_stop=protective_stop,
                best_price=fill,
            )
            entry_equity, entry_risk = equity_at_open, notional * stop_pct
            previous_quality = _quality(state)
            fills.append({
                "timestamp": execution_bar.timestamp.isoformat(),
                "quantity_delta": quantity, "fill_price": fill, "fee": fee,
                "reason": "OPEN",
            })
            current_side = side

        if pyramid_position is not None and current_side == decision.target:
            drawdown = max(0.0, (peak - equity_at_open) / max(peak, EPSILON))
            add_notional = 0.0
            reason = "hold"
            base_decision = pyramiding.evaluate(
                pyramid_position, price=float(signal_bar.close), atr=atr,
                equity=max(equity_at_open, EPSILON), same_direction_confirmed=True,
            )
            pyramid_position.protective_stop = base_decision.new_stop
            if variant in ("v4a", "v4b", "v4c"):
                add_notional, reason = base_decision.add_notional, base_decision.reason
            elif variant == "v47":
                add_notional, reason = _v47_parent_consensus_add(
                    pyramid_position, base_decision,
                )
            elif variant == "v45":
                add_notional, reason = (
                    (base_decision.add_notional, base_decision.reason)
                    if drawdown < 0.05 else (0.0, "drawdown_add_blocked")
                )
            elif variant == "v46":
                add_notional, reason = (
                    (base_decision.add_notional, base_decision.reason)
                    if _quality(state) >= 0.75 and state.phase in ("critical_up", "critical_down")
                    else (0.0, "quality_add_blocked")
                )
            elif base_decision.add_index is None:
                add_notional, reason = 0.0, "base_add_threshold_not_met"
            else:
                win_probability = (1.0 + sum(value > 0 for value in completed_r)) / (2.0 + len(completed_r))
                wins_r = [value for value in completed_r if value > 0]
                losses_r = [-value for value in completed_r if value <= 0]
                payoff = (
                    (sum(wins_r) / len(wins_r)) / max(sum(losses_r) / len(losses_r), EPSILON)
                    if wins_r and losses_r else 1.5
                )
                adaptive_inputs = AdaptivePyramidInputs(
                    equity=max(equity_at_open, EPSILON), price=float(signal_bar.close),
                    protective_stop=pyramid_position.protective_stop,
                    current_quantity=pyramid_position.total_quantity,
                    average_entry=pyramid_position.average_entry, side=current_side,
                    win_probability=win_probability, payoff_ratio=max(payoff, 0.1),
                    nemt_quality=_quality(state),
                    previous_nemt_quality=float(previous_quality),
                    regime_confidence=max(0.25, _quality(state)),
                    drawdown_fraction=min(drawdown, 1.0),
                    same_direction_confirmed=True,
                )
                if variant == "v42":
                    adaptive = adaptive_pyramid_decision_v42(adaptive_inputs, completed_r).pyramid
                else:
                    adaptive = adaptive_pyramid_decision(adaptive_inputs)
                add_notional, reason = adaptive.add_notional, adaptive.reason
                if variant == "v43":
                    rollability = assess_rollability(_features(state), rollability_history)
                    if not rollability.permitted:
                        add_notional, reason = 0.0, f"rollability_{rollability.reason}"
                previous_quality = _quality(state)

            if add_notional > 0:
                side = pyramid_position.side
                fill = open_price * (1.0 + slip if side > 0 else 1.0 - slip)
                add_quantity = add_notional / fill
                fee = add_notional * fee_rate
                cash -= side * add_quantity * fill + fee
                quantity += side * add_quantity
                fees += fee
                pyramid_position.total_quantity += add_quantity
                pyramid_position.total_cost += add_notional
                pyramid_position.add_count += 1
                fills.append({
                    "timestamp": execution_bar.timestamp.isoformat(),
                    "quantity_delta": side * add_quantity, "fill_price": fill,
                    "fee": fee, "reason": reason,
                })

        decisions.append({
            "decision_at": signal_bar.timestamp.isoformat(),
            "execution_at": execution_bar.timestamp.isoformat(),
            "target": decision.target, "action": decision.action,
            "features": list(_features(state)),
        })

        if pyramid_position is not None:
            stop = pyramid_position.protective_stop
            if quantity > 0 and float(execution_bar.low) <= stop:
                close_position(min(open_price, stop), execution_bar.timestamp.isoformat(), "PROTECTIVE_STOP")
                position_controller.on_stop()
            elif quantity < 0 and float(execution_bar.high) >= stop:
                close_position(max(open_price, stop), execution_bar.timestamp.isoformat(), "PROTECTIVE_STOP")
                position_controller.on_stop()

        equity = cash + quantity * float(execution_bar.close)
        peak = max(peak, equity)
        max_drawdown = max(max_drawdown, (peak - equity) / max(peak, EPSILON))
        equity_curve.append({"timestamp": execution_bar.timestamp.isoformat(), "equity": round(equity, 8)})

    if quantity:
        close_position(float(bars[-1].close), bars[-1].timestamp.isoformat(), "FINAL_CLOSE")
        equity_curve[-1]["equity"] = round(cash, 8)
    benchmark = (float(bars[-1].close) / float(bars[start - 1].close) - 1.0) * 100.0
    return {
        "bars_count": len(bars) - start, "initial_cash": initial_cash,
        "final_equity": round(cash, 8),
        "total_return_pct": round((cash / initial_cash - 1.0) * 100.0, 6),
        "max_drawdown_pct": round(max_drawdown * 100.0, 6),
        "number_of_trades": closed_positions, "fill_count": len(fills),
        "win_rate_pct": round(100.0 * wins / closed_positions, 6) if closed_positions else 0.0,
        "benchmark_return_pct": round(benchmark, 6), "fees_paid": round(fees, 8),
        "equity_curve": equity_curve, "trades": fills, "decisions": decisions,
        "assumptions": {
            "strategy": f"NEMT_{variant.upper()}",
            "execution": "completed-bar decision; next-bar-open fill",
            "positioning": "long/short; stop-risk sizing; NEMT v4 execution controller",
            "fee_bps_per_side": fee_bps, "slippage_bps_per_side": slippage_bps,
            "automatic_promotion": False, "order_permission": False,
        },
    }

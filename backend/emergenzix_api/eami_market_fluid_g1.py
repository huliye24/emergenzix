"""Deterministic OHLCV-only EAMI market-fluid adaptive strategy G1."""

from __future__ import annotations

import math
from typing import Any, Protocol


STRATEGY_ID = "eami-market-fluid-adaptive-g1"
STRATEGY_VERSION = "1.0.0"
EPSILON = 1e-12


class Bar(Protocol):
    timestamp: Any
    open: float
    high: float
    low: float
    close: float
    volume: float


def _mean(values: list[float]) -> float:
    return sum(values) / len(values) if values else 0.0


def _stdev(values: list[float]) -> float:
    if len(values) < 2:
        return 0.0
    average = _mean(values)
    return math.sqrt(sum((value - average) ** 2 for value in values) / len(values))


def _features(bars: list[Bar]) -> list[dict[str, float]]:
    returns = [0.0]
    true_ranges = [float(bars[0].high) - float(bars[0].low)]
    velocity = 0.0
    previous_velocity = 0.0
    rows = []
    for index, bar in enumerate(bars):
        if index:
            returns.append(math.log(float(bar.close) / float(bars[index - 1].close)))
            true_ranges.append(max(
                float(bar.high) - float(bar.low),
                abs(float(bar.high) - float(bars[index - 1].close)),
                abs(float(bar.low) - float(bars[index - 1].close)),
            ))
        previous_velocity, velocity = velocity, 0.25 * returns[index] + 0.75 * velocity
        acceleration = velocity - previous_velocity
        recent_returns = returns[max(0, index - 19): index + 1]
        volatility = _stdev(recent_returns)
        recent_volume = [float(item.volume) for item in bars[max(0, index - 19): index + 1]]
        recent_closes = [float(item.close) for item in bars[max(0, index - 19): index + 1]]
        close_mean = _mean(recent_closes)
        close_stdev = _stdev(recent_closes)
        price_z = (float(bar.close) - close_mean) / max(close_stdev, EPSILON)
        relative_volume = float(bar.volume) / max(_mean(recent_volume), EPSILON)
        body_return = math.log(float(bar.close) / float(bar.open))
        directional = returns[max(0, index - 11): index + 1]
        displacement = sum(directional)
        path = sum(abs(value) for value in directional)
        irreversibility = math.copysign(abs(displacement) / max(path, EPSILON), displacement) if path else 0.0
        signs = returns[max(0, index - 7): index + 1]
        inertia = _mean([1.0 if value > 0 else -1.0 if value < 0 else 0.0 for value in signs])
        scale = max(volatility, 0.001)
        components = {
            "velocity": math.tanh(velocity / scale),
            "acceleration": math.tanh(acceleration / scale),
            "volume_force": math.tanh((body_return / scale) * min(relative_volume, 3.0) / 2.0),
            "inertia": inertia,
            "irreversibility": irreversibility,
        }
        score = (
            0.28 * components["velocity"]
            + 0.20 * components["acceleration"]
            + 0.20 * components["volume_force"]
            + 0.18 * components["inertia"]
            + 0.14 * components["irreversibility"]
        )
        atr = _mean(true_ranges[max(0, index - 19): index + 1])
        persistence_score = (
            0.25 * components["velocity"] + 0.10 * components["acceleration"]
            + 0.15 * components["volume_force"] + 0.25 * components["inertia"]
            + 0.25 * components["irreversibility"]
        )
        rows.append({
            **components, "score": score, "persistence_score": persistence_score,
            "price_z": price_z, "volatility": volatility, "atr": atr,
        })
    return rows


def _target(score: float, confirmation: int, volatility: float) -> float:
    magnitude = abs(score)
    if magnitude < 0.25:
        return 0.0
    fraction = 0.10 if magnitude < 0.50 else 0.25 if magnitude < 0.75 else 0.50
    if confirmation < 2:
        fraction = min(fraction, 0.10)
    if volatility > 0.03:
        fraction = min(fraction, 0.10)
    return math.copysign(fraction, score)


def _variant_target(
    variant: str, feature: dict[str, float], confirmation: int,
    current_fraction: float, drawdown: float, round_trip_cost: float,
) -> float:
    score = feature["score"]
    if variant == "root":
        return _target(score, confirmation, feature["volatility"])
    if variant == "range_shield":
        if abs(feature["irreversibility"]) < 0.25 and abs(feature["inertia"]) < 0.35:
            return 0.0
        magnitude = abs(score)
        if magnitude < 0.40:
            return 0.0
        fraction = 0.10 if magnitude < 0.65 else 0.25 if magnitude < 0.82 else 0.50
        return math.copysign(min(fraction, 0.10) if confirmation < 3 else fraction, score)
    if variant == "flow_persistence":
        score = feature["persistence_score"]
        magnitude = abs(score)
        if magnitude < 0.30:
            return 0.0
        fraction = 0.10 if magnitude < 0.55 else 0.25 if magnitude < 0.75 else 0.50
        return math.copysign(min(fraction, 0.10) if confirmation < 3 else fraction, score)
    if variant == "regime_router":
        ranging = abs(feature["irreversibility"]) < 0.28 and abs(feature["inertia"]) < 0.40
        if ranging:
            if feature["price_z"] <= -1.20:
                return 0.20
            if feature["price_z"] >= 1.20:
                return -0.20
            return 0.0 if abs(feature["price_z"]) < 0.30 else current_fraction
        return _target(score, confirmation, feature["volatility"])
    if variant == "cost_aware":
        same_direction = current_fraction and math.copysign(1.0, current_fraction) == math.copysign(1.0, score)
        threshold = 0.20 if same_direction else 0.45
        if abs(score) < threshold:
            return current_fraction if same_direction else 0.0
        expected_move = abs(score) * max(feature["volatility"], 0.001)
        if not same_direction and expected_move < 3.0 * round_trip_cost:
            return 0.0
        magnitude = abs(score)
        fraction = 0.05 if magnitude < 0.55 else 0.15 if magnitude < 0.70 else 0.30 if magnitude < 0.85 else 0.50
        if confirmation < 2:
            fraction = min(fraction, 0.05)
        if drawdown >= 0.05:
            fraction = min(fraction, 0.05)
        return math.copysign(fraction, score)
    if variant == "flow_drawdown_guard":
        score = feature["persistence_score"]
        if abs(score) < 0.32 or drawdown >= 0.08:
            return 0.0
        fraction = 0.10 if abs(score) < 0.58 else 0.25 if abs(score) < 0.78 else 0.45
        if confirmation < 3:
            fraction = min(fraction, 0.10)
        if drawdown >= 0.04 or feature["volatility"] > 0.025:
            fraction = min(fraction, 0.10)
        return math.copysign(fraction, score)
    if variant == "range_reversion_guard":
        ranging = abs(feature["irreversibility"]) < 0.22 and abs(feature["inertia"]) < 0.30
        if ranging:
            if feature["price_z"] <= -1.75:
                return 0.10
            if feature["price_z"] >= 1.75:
                return -0.10
            return 0.0 if abs(feature["price_z"]) < 0.45 else current_fraction
        if abs(score) < 0.55 or confirmation < 3:
            return 0.0
        return math.copysign(0.10 if abs(score) < 0.75 else 0.25, score)
    if variant == "dual_horizon_consensus":
        persistence = feature["persistence_score"]
        if score * persistence <= 0 or min(abs(score), abs(persistence)) < 0.35:
            return 0.0
        consensus = 0.5 * (score + persistence)
        expected_move = abs(consensus) * max(feature["volatility"], 0.001)
        if expected_move < 3.0 * round_trip_cost or drawdown >= 0.08:
            return 0.0
        fraction = 0.05 if abs(consensus) < 0.55 else 0.15 if abs(consensus) < 0.75 else 0.30
        if confirmation < 3 or drawdown >= 0.04:
            fraction = min(fraction, 0.05)
        return math.copysign(fraction, consensus)
    raise ValueError(f"unknown EAMI G1 variant: {variant}")


def _stop_multiple(variant: str) -> float:
    if variant == "flow_persistence":
        return 2.5
    if variant == "flow_drawdown_guard":
        return 2.2
    if variant == "range_reversion_guard":
        return 1.5
    return 2.0


def run_eami_market_fluid_g1(
    bars: list[Bar], *, initial_cash: float, fee_bps: float,
    slippage_bps: float, evaluation_start_index: int = 0, variant: str = "root",
) -> dict[str, Any]:
    """Replay frozen G1 decisions using completed bars and next-open fills."""
    if len(bars) < 54:
        raise ValueError("at least 54 bars are required")
    if not 0 <= evaluation_start_index < len(bars):
        raise ValueError("evaluation_start_index must point to an existing bar")
    features = _features(bars)
    start = max(52, evaluation_start_index)
    cash, quantity, stop = float(initial_cash), 0.0, None
    fee_rate, slip = fee_bps / 10_000.0, slippage_bps / 10_000.0
    peak, max_drawdown, fees = float(initial_cash), 0.0, 0.0
    fills, closed_positions, wins = [], 0, 0
    position_start_equity = None
    confirmation, previous_direction = 0, 0
    decisions, equity_curve = [], [{
        "timestamp": bars[start - 1].timestamp.isoformat(), "equity": initial_cash,
    }]
    for execution_index in range(start, len(bars)):
        signal_index = execution_index - 1
        feature = features[signal_index]
        directional_score = (
            feature["persistence_score"] if variant in ("flow_persistence", "flow_drawdown_guard")
            else feature["score"]
        )
        direction = 1 if directional_score > 0 else -1 if directional_score < 0 else 0
        confirmation = confirmation + 1 if direction and direction == previous_direction else (1 if direction else 0)
        previous_direction = direction
        execution = bars[execution_index]
        current_fraction = quantity * float(execution.open) / max(cash + quantity * float(execution.open), EPSILON)
        current_drawdown = (peak - (cash + quantity * float(execution.open))) / peak
        target = _variant_target(
            variant, feature, confirmation, current_fraction, current_drawdown,
            2.0 * (fee_rate + slip),
        )
        open_price = float(execution.open)
        equity_at_open = cash + quantity * open_price
        old_sign = 1 if quantity > 0 else -1 if quantity < 0 else 0
        desired_quantity = target * equity_at_open / open_price
        delta = desired_quantity - quantity
        if abs(delta) > 1e-12:
            fill_price = open_price * (1.0 + slip if delta > 0 else 1.0 - slip)
            fee = abs(delta * fill_price) * fee_rate
            cash -= delta * fill_price + fee
            quantity += delta
            fees += fee
            new_sign = 1 if quantity > 0 else -1 if quantity < 0 else 0
            fills.append({
                "timestamp": execution.timestamp.isoformat(), "quantity_delta": delta,
                "fill_price": fill_price, "fee": fee, "target_fraction": target,
            })
            if old_sign and new_sign != old_sign and position_start_equity is not None:
                closed_positions += 1
                if equity_at_open - fee > position_start_equity:
                    wins += 1
                position_start_equity = None
            if new_sign and new_sign != old_sign:
                position_start_equity = cash + quantity * fill_price
                stop_multiple = _stop_multiple(variant)
                stop = fill_price - new_sign * stop_multiple * feature["atr"]
            elif not new_sign:
                stop = None

        sign = 1 if quantity > 0 else -1 if quantity < 0 else 0
        stopped = False
        if sign > 0 and stop is not None and float(execution.low) <= stop:
            exit_price = min(open_price, stop) * (1.0 - slip)
            stopped = True
        elif sign < 0 and stop is not None and float(execution.high) >= stop:
            exit_price = max(open_price, stop) * (1.0 + slip)
            stopped = True
        if stopped:
            fee = abs(quantity * exit_price) * fee_rate
            cash += quantity * exit_price - fee
            fees += fee
            fills.append({
                "timestamp": execution.timestamp.isoformat(), "quantity_delta": -quantity,
                "fill_price": exit_price, "fee": fee, "reason": "ATR_STOP",
            })
            closed_positions += 1
            if position_start_equity is not None and cash > position_start_equity:
                wins += 1
            quantity, stop, position_start_equity = 0.0, None, None
        elif sign > 0:
            multiple = _stop_multiple(variant)
            stop = max(float(stop), float(execution.close) - multiple * feature["atr"])
        elif sign < 0:
            multiple = _stop_multiple(variant)
            stop = min(float(stop), float(execution.close) + multiple * feature["atr"])

        equity = cash + quantity * float(execution.close)
        peak = max(peak, equity)
        max_drawdown = max(max_drawdown, (peak - equity) / peak)
        equity_curve.append({"timestamp": execution.timestamp.isoformat(), "equity": round(equity, 8)})
        decisions.append({
            "decision_at": bars[signal_index].timestamp.isoformat(),
            "execution_at": execution.timestamp.isoformat(), "score": round(feature["score"], 8),
            "target_fraction": target, "components": {
                key: round(feature[key], 8)
                for key in ("velocity", "acceleration", "volume_force", "inertia", "irreversibility")
            },
        })

    if quantity:
        final_price = float(bars[-1].close) * (1.0 - slip if quantity > 0 else 1.0 + slip)
        fee = abs(quantity * final_price) * fee_rate
        cash += quantity * final_price - fee
        fees += fee
        closed_positions += 1
        if position_start_equity is not None and cash > position_start_equity:
            wins += 1
        fills.append({"timestamp": bars[-1].timestamp.isoformat(), "quantity_delta": -quantity, "fill_price": final_price, "fee": fee, "reason": "FINAL_CLOSE"})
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
            "execution": "completed-bar signal; next-bar-open target rebalance",
            "positioning": "perpetual-like long/short target exposure capped at 50% equity",
            "variant": variant,
            "protection": f"{_stop_multiple(variant)} ATR non-widening trailing stop",
            "fee_bps_per_side": fee_bps, "slippage_bps_per_side": slippage_bps,
            "missing_inputs": ["ORDER_BOOK", "OPEN_INTEREST", "FUNDING", "LIQUIDATIONS"],
            "automatic_promotion": False, "order_permission": False,
        },
    }

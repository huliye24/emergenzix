"""Causal time-series-momentum research family and shared execution model."""

from __future__ import annotations

import math
from typing import Any, Protocol


class Bar(Protocol):
    timestamp: Any
    open: float
    high: float
    low: float
    close: float
    volume: float


PARENT_ID = "tsmom-parent-540-long-cash"
VARIANT_MANIFESTS: dict[str, dict[str, Any]] = {
    PARENT_ID: {
        "parent": None, "generation": 0,
        "change": "Frozen 540-bar long/cash parent baseline",
    },
    "tsmom-range-gate-540": {
        "parent": PARENT_ID, "generation": 1,
        "change": "Require 120-bar Kaufman efficiency ratio >= 0.20",
    },
    "tsmom-dual-consensus-180-540": {
        "parent": PARENT_ID, "generation": 1,
        "change": "Require both 180-bar and 540-bar momentum to be positive",
    },
    "tsmom-vol15-540": {
        "parent": PARENT_ID, "generation": 1,
        "change": "Scale long exposure to 15% annualized realized volatility",
    },
    "tsmom-range-vol15-540": {
        "parent": "tsmom-range-gate-540", "generation": 2,
        "change": "Combine the range gate with 15% volatility targeting",
    },
    "tsmom-dual-long-short-vol15": {
        "parent": "tsmom-dual-consensus-180-540", "generation": 2,
        "change": "Long on positive consensus, short on negative consensus, cash on disagreement; 15% volatility target",
    },
}


def _prefix(values: list[float]) -> list[float]:
    result = [0.0]
    for value in values:
        result.append(result[-1] + value)
    return result


def build_target_exposures(bars: list[Bar], *, variant: str) -> list[float]:
    """Build close-t targets that may only execute at open t+1."""
    if variant not in VARIANT_MANIFESTS:
        raise ValueError("unknown TSMOM family variant")
    if len(bars) <= 540:
        raise ValueError("at least 541 bars are required")
    closes = [float(bar.close) for bar in bars]
    if any(value <= 0 or not math.isfinite(value) for value in closes):
        raise ValueError("closes must be finite and positive")
    log_returns = [0.0]
    log_returns.extend(math.log(right / left) for left, right in zip(closes, closes[1:]))
    absolute_prefix = _prefix([abs(value) for value in log_returns])
    return_prefix = _prefix(log_returns)
    squared_prefix = _prefix([value * value for value in log_returns])
    annualizer = math.sqrt(6 * 365)
    targets = [0.0] * len(bars)

    for index in range(540, len(bars)):
        positive_180 = closes[index] > closes[index - 180]
        positive_540 = closes[index] > closes[index - 540]
        efficiency_denominator = absolute_prefix[index + 1] - absolute_prefix[index - 119]
        efficiency = (
            abs(math.log(closes[index] / closes[index - 120])) / efficiency_denominator
            if efficiency_denominator > 0 else 0.0
        )
        count = 180
        total = return_prefix[index + 1] - return_prefix[index - count + 1]
        squared = squared_prefix[index + 1] - squared_prefix[index - count + 1]
        variance = max(0.0, squared / count - (total / count) ** 2)
        realized_volatility = math.sqrt(variance) * annualizer
        volatility_scale = min(1.0, 0.15 / realized_volatility) if realized_volatility > 0 else 0.0

        if variant == PARENT_ID:
            target = float(positive_540)
        elif variant == "tsmom-range-gate-540":
            target = float(positive_540 and efficiency >= 0.20)
        elif variant == "tsmom-dual-consensus-180-540":
            target = float(positive_180 and positive_540)
        elif variant == "tsmom-vol15-540":
            target = float(positive_540) * volatility_scale
        elif variant == "tsmom-range-vol15-540":
            target = float(positive_540 and efficiency >= 0.20) * volatility_scale
        else:
            direction = 1.0 if positive_180 and positive_540 else (
                -1.0 if not positive_180 and not positive_540 else 0.0
            )
            target = direction * volatility_scale
        targets[index] = max(-1.0, min(1.0, target))
    return targets


def run_tsmom_family(
    bars: list[Bar], *, variant: str, initial_cash: float = 10_000,
    fee_bps: float = 10, slippage_bps: float = 5,
    evaluation_start_index: int = 2160, include_equity_curve: bool = False,
) -> dict[str, Any]:
    if initial_cash <= 0 or fee_bps < 0 or slippage_bps < 0:
        raise ValueError("cash and costs must be valid")
    targets = build_target_exposures(bars, variant=variant)
    start = max(541, evaluation_start_index)
    if start >= len(bars):
        raise ValueError("evaluation window is empty")
    equity = float(initial_cash)
    position = 0.0
    peak = equity
    max_drawdown = 0.0
    fees_paid = 0.0
    slippage_paid = 0.0
    turnover = 0.0
    rebalance_count = 0
    exposure_sum = 0.0
    short_bars = 0
    equity_curve = [{"timestamp": bars[start - 1].timestamp.isoformat(), "equity": equity}]

    for index in range(start, len(bars)):
        previous_close = float(bars[index - 1].close)
        open_price = float(bars[index].open)
        close_price = float(bars[index].close)
        equity *= 1.0 + position * (open_price / previous_close - 1.0)
        if equity <= 0:
            equity = 0.0
            max_drawdown = 1.0
            break
        target = targets[index - 1]
        change = abs(target - position)
        if change > 1e-12:
            fee = equity * change * fee_bps / 10_000.0
            slippage = equity * change * slippage_bps / 10_000.0
            equity -= fee + slippage
            fees_paid += fee
            slippage_paid += slippage
            turnover += change
            rebalance_count += 1
            position = target
        equity *= 1.0 + position * (close_price / open_price - 1.0)
        equity = max(0.0, equity)
        peak = max(peak, equity)
        max_drawdown = max(max_drawdown, (peak - equity) / peak if peak else 1.0)
        exposure_sum += abs(position)
        short_bars += int(position < 0)
        if include_equity_curve:
            equity_curve.append({"timestamp": bars[index].timestamp.isoformat(), "equity": round(equity, 8)})
    observations = max(1, len(bars) - start)
    result = {
        "variant": variant,
        "parent": VARIANT_MANIFESTS[variant]["parent"],
        "generation": VARIANT_MANIFESTS[variant]["generation"],
        "initial_cash": initial_cash,
        "final_equity": round(equity, 8),
        "total_return_pct": round((equity / initial_cash - 1.0) * 100.0, 6),
        "max_drawdown_pct": round(max_drawdown * 100.0, 6),
        "fees_paid": round(fees_paid, 8),
        "slippage_paid": round(slippage_paid, 8),
        "turnover": round(turnover, 8),
        "rebalance_count": rebalance_count,
        "mean_absolute_exposure": round(exposure_sum / observations, 8),
        "short_bar_rate_pct": round(100 * short_bars / observations, 6),
        "assumptions": {
            "execution": "completed-bar target; next-bar-open rebalance",
            "max_absolute_exposure": 1.0,
            "fee_bps_per_unit_turnover": fee_bps,
            "slippage_bps_per_unit_turnover": slippage_bps,
            "order_permission": False,
            "automatic_promotion": False,
        },
    }
    if include_equity_curve:
        result["equity_curve"] = equity_curve
    return result

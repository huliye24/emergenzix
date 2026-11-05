"""Rolling residual-z-score pairs strategy for research simulations."""

from __future__ import annotations

import math
from typing import Any, Protocol


class Bar(Protocol):
    timestamp: Any
    open: float
    close: float


def run_cointegration_pair(
    left: list[Bar], right: list[Bar], *, left_symbol: str,
    right_symbol: str, regression_bars: int = 2160,
    entry_z: float = 2.0, exit_z: float = 0.5,
    initial_cash: float = 10_000, fee_bps: float = 10,
    slippage_bps: float = 5, evaluation_start_index: int | None = None,
    include_equity_curve: bool = False,
) -> dict[str, Any]:
    if len(left) != len(right) or len(left) <= regression_bars + 1:
        raise ValueError("pair histories must be aligned and sufficiently long")
    if [bar.timestamp for bar in left] != [bar.timestamp for bar in right]:
        raise ValueError("pair timestamps must be identical")
    if regression_bars < 30 or not 0 <= exit_z < entry_z:
        raise ValueError("invalid pair parameters")
    left_closes = [float(bar.close) for bar in left]
    right_closes = [float(bar.close) for bar in right]
    if any(value <= 0 or not math.isfinite(value) for value in (*left_closes, *right_closes)):
        raise ValueError("pair closes must be finite and positive")
    x = [math.log(value) for value in left_closes]
    y = [math.log(value) for value in right_closes]
    prefixes = [_prefix(values) for values in (x, y, [v * v for v in x],
                                                [a * b for a, b in zip(x, y)],
                                                [v * v for v in y])]
    targets = [(0.0, 0.0)] * len(left)
    diagnostics = []
    direction = 0
    for index in range(regression_bars - 1, len(left)):
        start = index - regression_bars + 1
        sx, sy, sxx, sxy, syy = (
            prefix[index + 1] - prefix[start] for prefix in prefixes
        )
        count = regression_bars
        denominator = sxx - sx * sx / count
        beta = (sxy - sx * sy / count) / denominator if denominator > 1e-15 else 0.0
        alpha = (sy - beta * sx) / count
        sse = max(0.0, syy + count * alpha * alpha + beta * beta * sxx
                  + 2 * alpha * beta * sx - 2 * alpha * sy - 2 * beta * sxy)
        sigma = math.sqrt(sse / max(1, count - 2))
        zscore = (y[index] - alpha - beta * x[index]) / sigma if sigma > 1e-12 else 0.0
        if direction == 0:
            direction = -1 if zscore >= entry_z else (1 if zscore <= -entry_z else 0)
        elif abs(zscore) <= exit_z:
            direction = 0
        targets[index] = (-0.5 * direction, 0.5 * direction)
        diagnostics.append({"timestamp": left[index].timestamp.isoformat(),
                            "zscore": round(zscore, 6), "beta": round(beta, 6),
                            "direction": direction})

    start_index = max(regression_bars + 1, evaluation_start_index or regression_bars + 1)
    equity = float(initial_cash); weights = (0.0, 0.0); peak = equity
    max_drawdown = fees_paid = slippage_paid = turnover = 0.0
    rebalance_count = 0; events = []
    curve = [{"timestamp": left[start_index - 1].timestamp.isoformat(), "equity": equity}]
    for index in range(start_index, len(left)):
        equity *= 1 + weights[0] * (float(left[index].open) / float(left[index - 1].close) - 1) \
                    + weights[1] * (float(right[index].open) / float(right[index - 1].close) - 1)
        target = targets[index - 1]
        change = abs(target[0] - weights[0]) + abs(target[1] - weights[1])
        if change > 1e-12:
            fee = equity * change * fee_bps / 10_000
            slippage = equity * change * slippage_bps / 10_000
            equity -= fee + slippage; fees_paid += fee; slippage_paid += slippage
            turnover += change; rebalance_count += 1; weights = target
            events.append({"timestamp": left[index].timestamp.isoformat(),
                           "turnover": round(change, 8), "weights": weights})
        equity *= 1 + weights[0] * (float(left[index].close) / float(left[index].open) - 1) \
                    + weights[1] * (float(right[index].close) / float(right[index].open) - 1)
        equity = max(0.0, equity); peak = max(peak, equity)
        max_drawdown = max(max_drawdown, (peak - equity) / peak if peak else 1.0)
        if include_equity_curve:
            curve.append({"timestamp": left[index].timestamp.isoformat(), "equity": round(equity, 8)})
    result = {
        "strategy": "cointegration-pair-residual-zscore-v1",
        "pair": [left_symbol, right_symbol], "regression_bars": regression_bars,
        "entry_z": entry_z, "exit_z": exit_z, "final_equity": round(equity, 8),
        "total_return_pct": round((equity / initial_cash - 1) * 100, 6),
        "max_drawdown_pct": round(max_drawdown * 100, 6),
        "fees_paid": round(fees_paid, 8), "slippage_paid": round(slippage_paid, 8),
        "turnover": round(turnover, 8), "rebalance_count": rebalance_count,
        "events": events, "latest_diagnostic": diagnostics[-1],
        "assumptions": {"execution": "completed-close z-score; next-bar-open rebalance",
                        "gross_exposure": 1.0, "automatic_strategy_promotion": False,
                        "order_permission": False},
    }
    if include_equity_curve:
        result["equity_curve"] = curve
    return result


def _prefix(values: list[float]) -> list[float]:
    result = [0.0]
    for value in values:
        result.append(result[-1] + value)
    return result

"""Deterministic classic MACD and Bollinger PAPER research baselines."""

from __future__ import annotations

import statistics
from typing import Any, Protocol


class Bar(Protocol):
    timestamp: Any
    open: float
    high: float
    low: float
    close: float
    volume: float


def _ema(values: list[float], period: int) -> list[float]:
    alpha = 2.0 / (period + 1.0)
    result = [values[0]]
    for value in values[1:]:
        result.append(alpha * value + (1.0 - alpha) * result[-1])
    return result


def _run_long_only(
    bars: list[Bar], signals: list[int], *, initial_cash: float,
    fee_bps: float, slippage_bps: float, evaluation_start_index: int,
    name: str,
) -> dict[str, Any]:
    cash, quantity = float(initial_cash), 0.0
    fee_rate, slip = fee_bps / 10_000.0, slippage_bps / 10_000.0
    trades, equity_curve, entry_equity, wins, fees = [], [], None, 0, 0.0
    peak, max_drawdown = initial_cash, 0.0
    start = max(27, evaluation_start_index)
    equity_curve.append({"timestamp": bars[start - 1].timestamp.isoformat(), "equity": cash})
    for execution_index in range(start, len(bars)):
        signal = signals[execution_index - 1]
        bar = bars[execution_index]
        if signal == 1 and quantity == 0:
            fill = float(bar.open) * (1.0 + slip)
            quantity = cash / (fill * (1.0 + fee_rate))
            fee = quantity * fill * fee_rate
            entry_equity = cash
            cash = 0.0
            fees += fee
            trades.append({"timestamp": bar.timestamp.isoformat(), "action": "BUY", "price": fill, "fee": fee})
        elif signal == 0 and quantity > 0:
            fill = float(bar.open) * (1.0 - slip)
            fee = quantity * fill * fee_rate
            cash = quantity * fill - fee
            fees += fee
            if entry_equity is not None and cash > entry_equity:
                wins += 1
            quantity = 0.0
            trades.append({"timestamp": bar.timestamp.isoformat(), "action": "SELL", "price": fill, "fee": fee})
        equity = cash + quantity * float(bar.close)
        peak = max(peak, equity)
        max_drawdown = max(max_drawdown, (peak - equity) / peak)
        equity_curve.append({"timestamp": bar.timestamp.isoformat(), "equity": round(equity, 8)})
    closed = sum(item["action"] == "SELL" for item in trades)
    if quantity:
        fill = float(bars[-1].close) * (1.0 - slip)
        fee = quantity * fill * fee_rate
        cash = quantity * fill - fee
        fees += fee
        closed += 1
        if entry_equity is not None and cash > entry_equity:
            wins += 1
        trades.append({"timestamp": bars[-1].timestamp.isoformat(), "action": "SELL", "price": fill, "fee": fee, "reason": "FINAL_CLOSE"})
        equity_curve[-1]["equity"] = round(cash, 8)
    benchmark = (float(bars[-1].close) / float(bars[start - 1].close) - 1.0) * 100.0
    return {
        "bars_count": len(bars) - start, "initial_cash": initial_cash,
        "final_equity": round(cash, 8),
        "total_return_pct": round((cash / initial_cash - 1.0) * 100.0, 6),
        "max_drawdown_pct": round(max_drawdown * 100.0, 6),
        "number_of_trades": closed, "fill_count": len(trades),
        "win_rate_pct": round(100.0 * wins / closed, 6) if closed else 0.0,
        "benchmark_return_pct": round(benchmark, 6), "fees_paid": round(fees, 8),
        "equity_curve": equity_curve, "trades": trades,
        "assumptions": {
            "strategy": name, "execution": "completed-bar signal; next-bar-open fill",
            "positioning": "long-only all-cash", "fee_bps_per_side": fee_bps,
            "slippage_bps_per_side": slippage_bps, "order_permission": False,
        },
    }


def run_macd_crossover(
    bars: list[Bar], *, initial_cash: float, fee_bps: float,
    slippage_bps: float, evaluation_start_index: int = 0,
) -> dict[str, Any]:
    closes = [float(bar.close) for bar in bars]
    fast, slow = _ema(closes, 12), _ema(closes, 26)
    macd = [left - right for left, right in zip(fast, slow)]
    signal_line = _ema(macd, 9)
    signals = [int(left > right) for left, right in zip(macd, signal_line)]
    return _run_long_only(
        bars, signals, initial_cash=initial_cash, fee_bps=fee_bps,
        slippage_bps=slippage_bps, evaluation_start_index=evaluation_start_index,
        name="MACD_12_26_9",
    )


def run_bollinger_mean_reversion(
    bars: list[Bar], *, initial_cash: float, fee_bps: float,
    slippage_bps: float, evaluation_start_index: int = 0,
) -> dict[str, Any]:
    closes = [float(bar.close) for bar in bars]
    signals, active = [], 0
    for index, close in enumerate(closes):
        if index < 19:
            signals.append(0)
            continue
        window = closes[index - 19:index + 1]
        middle = statistics.fmean(window)
        deviation = statistics.pstdev(window)
        lower = middle - 2.0 * deviation
        if not active and close < lower:
            active = 1
        elif active and close >= middle:
            active = 0
        signals.append(active)
    return _run_long_only(
        bars, signals, initial_cash=initial_cash, fee_bps=fee_bps,
        slippage_bps=slippage_bps, evaluation_start_index=evaluation_start_index,
        name="BOLLINGER_MEAN_REVERSION_20_2",
    )


def run_time_series_momentum(
    bars: list[Bar], *, lookback_bars: int, initial_cash: float,
    fee_bps: float, slippage_bps: float, evaluation_start_index: int = 0,
) -> dict[str, Any]:
    """Run a causal long/cash time-series momentum research baseline.

    The signal observed at bar ``t`` is positive only when its close is above
    the close ``lookback_bars`` earlier.  ``_run_long_only`` executes that
    completed-bar signal at the next bar's open, so the baseline cannot use
    the execution bar's close or any later value.
    """
    if lookback_bars < 1:
        raise ValueError("lookback_bars must be positive")
    if len(bars) <= lookback_bars:
        raise ValueError("bars must contain more observations than lookback_bars")
    closes = [float(bar.close) for bar in bars]
    signals = [0] * lookback_bars
    signals.extend(
        int(closes[index] > closes[index - lookback_bars])
        for index in range(lookback_bars, len(closes))
    )
    return _run_long_only(
        bars, signals, initial_cash=initial_cash, fee_bps=fee_bps,
        slippage_bps=slippage_bps,
        evaluation_start_index=max(evaluation_start_index, lookback_bars + 1),
        name=f"TIME_SERIES_MOMENTUM_LONG_CASH_{lookback_bars}",
    )

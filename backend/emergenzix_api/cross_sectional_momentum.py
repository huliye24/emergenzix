"""Causal cross-sectional momentum research baseline."""

from __future__ import annotations

import math
from typing import Any, Mapping, Protocol


class Bar(Protocol):
    timestamp: Any
    open: float
    high: float
    low: float
    close: float
    volume: float


def run_cross_sectional_momentum(
    universe: Mapping[str, list[Bar]], *, formation_bars: int = 2160,
    skip_bars: int = 180, rebalance_bars: int = 180,
    initial_cash: float = 10_000, fee_bps: float = 10,
    slippage_bps: float = 5, evaluation_start_index: int | None = None,
    include_equity_curve: bool = False,
) -> dict[str, Any]:
    """Rank assets on completed closes and rebalance long/short next open."""
    symbols = tuple(sorted(universe))
    if len(symbols) < 3:
        raise ValueError("cross-sectional momentum requires at least three assets")
    lengths = {len(universe[symbol]) for symbol in symbols}
    if len(lengths) != 1:
        raise ValueError("asset histories must be aligned")
    length = lengths.pop()
    if formation_bars <= skip_bars or skip_bars < 0 or rebalance_bars < 1:
        raise ValueError("invalid formation, skip, or rebalance window")
    if length <= formation_bars + 1:
        raise ValueError("history is too short")
    timestamps = [bar.timestamp for bar in universe[symbols[0]]]
    for symbol in symbols:
        bars = universe[symbol]
        if [bar.timestamp for bar in bars] != timestamps:
            raise ValueError("asset timestamps must be identical")
        values = [float(bar.close) for bar in bars]
        if any(value <= 0 or not math.isfinite(value) for value in values):
            raise ValueError("closes must be finite and positive")
    start = max(formation_bars + 1, evaluation_start_index or formation_bars + 1)
    if start >= length:
        raise ValueError("evaluation window is empty")

    equity = float(initial_cash)
    weights = {symbol: 0.0 for symbol in symbols}
    peak = equity
    max_drawdown = fees_paid = slippage_paid = turnover = 0.0
    rebalance_count = 0
    held_bars = 0
    equity_curve = [{"timestamp": timestamps[start - 1].isoformat(), "equity": equity}]
    rank_history = []

    for index in range(start, length):
        gap_return = sum(
            weights[symbol] * (
                float(universe[symbol][index].open)
                / float(universe[symbol][index - 1].close) - 1
            )
            for symbol in symbols
        )
        equity *= 1 + gap_return
        if (index - start) % rebalance_bars == 0:
            signal_index = index - 1
            scores = {
                symbol: (
                    float(universe[symbol][signal_index - skip_bars].close)
                    / float(universe[symbol][signal_index - formation_bars].close) - 1
                )
                for symbol in symbols
            }
            ordered = sorted(symbols, key=lambda symbol: (scores[symbol], symbol))
            target = {symbol: 0.0 for symbol in symbols}
            target[ordered[-1]] = 0.5
            target[ordered[0]] = -0.5
            change = sum(abs(target[symbol] - weights[symbol]) for symbol in symbols)
            fee = equity * change * fee_bps / 10_000
            slippage = equity * change * slippage_bps / 10_000
            equity -= fee + slippage
            fees_paid += fee
            slippage_paid += slippage
            turnover += change
            rebalance_count += 1
            weights = target
            rank_history.append({
                "timestamp": timestamps[signal_index].isoformat(),
                "winner": ordered[-1], "loser": ordered[0],
                "winner_score": round(scores[ordered[-1]], 8),
                "loser_score": round(scores[ordered[0]], 8),
                "turnover": round(change, 8),
            })
        intrabar_return = sum(
            weights[symbol] * (
                float(universe[symbol][index].close)
                / float(universe[symbol][index].open) - 1
            )
            for symbol in symbols
        )
        equity *= 1 + intrabar_return
        equity = max(0.0, equity)
        peak = max(peak, equity)
        max_drawdown = max(max_drawdown, (peak - equity) / peak if peak else 1.0)
        held_bars += int(any(weights.values()))
        if include_equity_curve:
            equity_curve.append({"timestamp": timestamps[index].isoformat(), "equity": round(equity, 8)})

    result = {
        "strategy": "cross-sectional-momentum-12-1-ls",
        "symbols": symbols, "formation_bars": formation_bars,
        "skip_bars": skip_bars, "rebalance_bars": rebalance_bars,
        "initial_cash": initial_cash, "final_equity": round(equity, 8),
        "total_return_pct": round((equity / initial_cash - 1) * 100, 6),
        "max_drawdown_pct": round(max_drawdown * 100, 6),
        "fees_paid": round(fees_paid, 8), "slippage_paid": round(slippage_paid, 8),
        "turnover": round(turnover, 8), "rebalance_count": rebalance_count,
        "invested_bar_rate_pct": round(100 * held_bars / (length - start), 6),
        "rank_history": rank_history,
        "assumptions": {
            "execution": "completed historical ranking; next-bar-open rebalance",
            "gross_exposure": 1.0, "net_exposure": 0.0,
            "automatic_strategy_promotion": False, "order_permission": False,
        },
    }
    if include_equity_curve:
        result["equity_curve"] = equity_curve
    return result

"""Causal relative-strength long/short hedge model for research simulations.

This module formalizes one trading thesis, not a proven edge:

* rank an industry cohort on completed closes and go long the strongest name
  ``A`` and short the weakest name ``B``, so the position earns the ``A - B``
  spread rather than a single-name directional bet;
* hold the short leg at a *dynamic* beta-implied notional instead of a fixed
  1:1 notional, so common market exposure is measured and reduced rather than
  assumed away;
* add exposure only while the spread is in profit, and tighten the spread stop
  on every add so the worst-case equity loss of the position strictly falls
  ("risk must fall before add");
* flatten when the spread stop, the relative-strength regime, or the hedge
  estimate itself invalidates, which is the explicit guard against the
  double-kill case where the short leg outruns the long leg.

Nothing here can place an exchange order, promote a strategy, or grant order
permission. Execution is simulated: signals read completed closes at ``i - 1``
and are filled at the open of ``i`` with explicit fees and slippage.
"""

from __future__ import annotations

import math
from typing import Any, Mapping, Protocol, Sequence


class Bar(Protocol):
    timestamp: Any
    open: float
    close: float


HEDGE_MODES = ("beta", "equal", "long_only")
ANNUALIZATION_BARS = 252
EXIT_REASONS = ("SPREAD_STOP", "TRAIL_EXIT", "REGIME_FLIP", "HEDGE_INVALID")


def select_relative_strength_pair(
    universe: Mapping[str, Sequence[Bar]],
    *,
    formation_bars: int = 126,
    skip_bars: int = 5,
    minimum_names: int = 3,
) -> dict[str, Any]:
    """Rank an aligned industry cohort and return the strongest/weakest pair.

    The score is the formation-window return from completed closes, with the
    most recent ``skip_bars`` excluded so the ranking does not chase the very
    move it is trying to measure. Members must share identical timestamps:
    imputing or splicing a short-history name is refused rather than guessed.
    """
    symbols = tuple(sorted(universe))
    if len(symbols) < max(minimum_names, 2):
        raise ValueError("relative-strength selection requires at least three names")
    if formation_bars < 20 or skip_bars < 0:
        raise ValueError("invalid formation or skip window")
    timestamps = [bar.timestamp for bar in universe[symbols[0]]]
    required = formation_bars + skip_bars + 1
    if len(timestamps) < required:
        raise ValueError("cohort history is shorter than the formation window")
    scores: dict[str, float] = {}
    for symbol in symbols:
        bars = universe[symbol]
        if [bar.timestamp for bar in bars] != timestamps:
            raise ValueError("cohort members must share identical timestamps")
        closes = [float(bar.close) for bar in bars]
        if any(value <= 0 or not math.isfinite(value) for value in closes):
            raise ValueError("cohort closes must be finite and positive")
        base = closes[-1 - skip_bars - formation_bars]
        scores[symbol] = closes[-1 - skip_bars] / base - 1
    ordered = sorted(symbols, key=lambda symbol: (scores[symbol], symbol))
    return {
        "as_of": timestamps[-1 - skip_bars].isoformat(),
        "strong": ordered[-1],
        "weak": ordered[0],
        "spread_score": round(scores[ordered[-1]] - scores[ordered[0]], 8),
        "scores": {symbol: round(scores[symbol], 8) for symbol in ordered},
        "ordered": list(ordered),
        "formation_bars": formation_bars,
        "skip_bars": skip_bars,
        "selection_only": True,
    }


def run_relative_strength_hedge(
    strong: Sequence[Bar],
    weak: Sequence[Bar],
    *,
    strong_symbol: str = "A",
    weak_symbol: str = "B",
    market: Sequence[Bar] | None = None,
    market_symbol: str | None = None,
    hedge_mode: str = "beta",
    rs_window: int = 63,
    hedge_bars: int = 63,
    momentum_lookback: int = 21,
    trend_window: int = 50,
    entry_band: float = 0.5,
    exit_band: float = 0.0,
    require_leg_trends: bool = True,
    exit_on_regime: bool = True,
    max_gross: float = 1.0,
    base_gross: float = 0.5,
    add_step: float = 0.25,
    add_trigger_r: float = 1.0,
    max_adds: int = 2,
    max_loss_fraction: float = 0.02,
    risk_decay: float = 0.9,
    trail_giveback: float = 0.5,
    beta_min: float = 0.2,
    beta_max: float = 3.0,
    rebalance_band: float = 0.10,
    tilt_strength: float = 0.0,
    tilt_full_scale_r: float = 1.5,
    max_net_exposure: float = 0.35,
    beta_override: float | None = None,
    initial_cash: float = 100_000.0,
    fee_bps: float = 10.0,
    slippage_bps: float = 5.0,
    evaluation_start_index: int | None = None,
    include_equity_curve: bool = False,
) -> dict[str, Any]:
    """Simulate one long-spread hedge position over aligned daily bars.

    ``hedge_mode`` selects the weight rule while keeping the identical timing
    engine, so a hedge run and an unhedged run are directly comparable:

    * ``beta`` — short notional scaled by the rolling OLS beta of the long
      leg's log return on the short leg's log return;
    * ``equal`` — plain 1:1 notional long/short;
    * ``long_only`` — the same entry/exit signal with no short leg at all.

    ``tilt_strength`` above zero adds the profit tilt described in the research
    note: the still-winning leg keeps its notional and the lagging leg gives
    notional up, up to a net-exposure cap. It is off by default, so every
    earlier run keeps its exact behaviour.
    """
    if hedge_mode not in HEDGE_MODES:
        raise ValueError("unsupported hedge mode")
    length = len(strong)
    if length != len(weak):
        raise ValueError("pair histories must be aligned")
    if market is not None and len(market) != length:
        raise ValueError("market proxy must be aligned with the pair")
    _validate_parameters(
        rs_window=rs_window, hedge_bars=hedge_bars,
        momentum_lookback=momentum_lookback, trend_window=trend_window,
        entry_band=entry_band, exit_band=exit_band, max_gross=max_gross,
        base_gross=base_gross, add_step=add_step, add_trigger_r=add_trigger_r,
        max_adds=max_adds, max_loss_fraction=max_loss_fraction,
        risk_decay=risk_decay, trail_giveback=trail_giveback,
        beta_min=beta_min, beta_max=beta_max, rebalance_band=rebalance_band,
        tilt_strength=tilt_strength, tilt_full_scale_r=tilt_full_scale_r,
        max_net_exposure=max_net_exposure,
        require_leg_trends=require_leg_trends, exit_on_regime=exit_on_regime,
        beta_override=beta_override,
        fee_bps=fee_bps, slippage_bps=slippage_bps, initial_cash=initial_cash,
    )
    stamps = [bar.timestamp for bar in strong]
    if [bar.timestamp for bar in weak] != stamps:
        raise ValueError("pair timestamps must be identical")
    if market is not None and [bar.timestamp for bar in market] != stamps:
        raise ValueError("market proxy timestamps must be identical")
    close_long = [_positive(bar.close, "strong close") for bar in strong]
    close_short = [_positive(bar.close, "weak close") for bar in weak]
    open_long = [_positive(bar.open, "strong open") for bar in strong]
    open_short = [_positive(bar.open, "weak open") for bar in weak]
    warmup = max(rs_window, hedge_bars, trend_window, momentum_lookback + 1) + 1
    if length <= warmup + 1:
        raise ValueError("history is shorter than the required warm-up")
    start = max(warmup, evaluation_start_index or warmup)
    if start >= length:
        raise ValueError("evaluation window is empty")

    log_long = [math.log(value) for value in close_long]
    log_short = [math.log(value) for value in close_short]
    ret_long = _log_returns(log_long)
    ret_short = _log_returns(log_short)

    equity = float(initial_cash)
    peak = equity
    max_drawdown = 0.0
    fees_paid = slippage_paid = turnover = 0.0
    weights = (0.0, 0.0)
    events: list[dict[str, Any]] = []
    exit_counts = {reason: 0 for reason in EXIT_REASONS}
    equity_series: list[dict[str, Any]] = [
        {"timestamp": stamps[start - 1].isoformat(), "equity": equity}
    ]
    in_position = False
    adds = 0
    gross = 0.0
    stop_decline = 0.0
    cum_edge = 0.0
    edge_peak = 0.0
    entry_rs = 0.0
    entry_price_ratio = 0.0
    held_bars = 0
    double_kill_bars = 0
    spread_above_entry_bars = 0
    maximum_gross = 0.0
    leg_long_pnl = 0.0
    leg_short_pnl = 0.0
    maximum_tilt = 0.0
    net_extreme = 0.0

    def position_weights(
        beta: float | None, tilt_divergence: float, scale: float,
    ) -> tuple[tuple[float, float], float]:
        weight_long, weight_short, tilt = _tilted_weights(
            hedge_mode, gross, beta,
            tilt_strength=tilt_strength, divergence=tilt_divergence,
            scale=scale, max_gross=max_gross,
            max_net_exposure=max_net_exposure,
        )
        return (weight_long, weight_short), tilt

    for index in range(start, length):
        # 1. overnight gap on the weights carried into this bar
        equity *= (
            1
            + weights[0] * (open_long[index] / close_long[index - 1] - 1)
            + weights[1] * (open_short[index] / close_short[index - 1] - 1)
        )
        signal = index - 1
        state = _signal_state(
            signal, log_long, log_short, close_long, close_short,
            ret_long, ret_short, rs_window=rs_window, hedge_bars=hedge_bars,
            momentum_lookback=momentum_lookback, trend_window=trend_window,
        )
        target = weights
        action = None
        reason = None
        effective_beta = beta_override if beta_override is not None else state["beta"]
        state = {**state, "beta": effective_beta}
        if not in_position:
            if _entry_ready(state, entry_band, require_leg_trends, beta_min, beta_max):
                gross = min(base_gross, max_gross)
                adds = 0
                stop_decline = max_loss_fraction
                cum_edge = 0.0
                edge_peak = 0.0
                entry_rs = state["rs"]
                entry_price_ratio = close_long[signal] / close_short[signal]
                leg_long_pnl = 0.0
                leg_short_pnl = 0.0
                target, _ = position_weights(
                    state["beta"], 0.0, max_loss_fraction,
                )
                in_position = True
                action, reason = "ENTER", "RS_ENTRY"
        else:
            reason = _exit_reason(
                state, cum_edge, edge_peak, stop_decline,
                exit_band=exit_band, trail_giveback=trail_giveback,
                beta_min=beta_min, beta_max=beta_max,
                exit_on_regime=exit_on_regime,
            )
            if reason is not None:
                target = (0.0, 0.0)
                in_position = False
                exit_counts[reason] += 1
                action = "EXIT"
            else:
                add_ready = (
                    adds < max_adds
                    and gross + add_step <= max_gross + 1e-12
                    and cum_edge >= (adds + 1) * add_trigger_r * stop_decline
                    and state["rs"] > entry_rs
                    and state["beta"] is not None
                )
                if add_ready:
                    gross = min(max_gross, gross + add_step)
                    adds += 1
                    stop_decline = max_loss_fraction * risk_decay ** adds
                    target, _ = position_weights(
                        state["beta"], leg_long_pnl - leg_short_pnl,
                        tilt_full_scale_r * stop_decline,
                    )
                    action, reason = "ADD", "PROFIT_PYRAMID"
                else:
                    drifted, tilt_value = position_weights(
                        state["beta"], leg_long_pnl - leg_short_pnl,
                        tilt_full_scale_r * stop_decline,
                    )
                    if max(abs(drifted[0] - weights[0]), abs(drifted[1] - weights[1])) > rebalance_band:
                        target = drifted
                        action, reason = "REBALANCE", "PROFIT_TILT" if tilt_value else "HEDGE_DRIFT"
                    else:
                        target = weights
        change = abs(target[0] - weights[0]) + abs(target[1] - weights[1])
        if change > 1e-12:
            fee = equity * change * fee_bps / 10_000
            slippage = equity * change * slippage_bps / 10_000
            equity -= fee + slippage
            fees_paid += fee
            slippage_paid += slippage
            turnover += change
            weights = target
            events.append({
                "timestamp": stamps[index].isoformat(),
                "action": action or "REBALANCE",
                "reason": reason,
                "weights": [round(weights[0], 8), round(weights[1], 8)],
                "gross": round(abs(weights[0]) + abs(weights[1]), 8),
                "adds": adds,
                "cum_edge": round(cum_edge, 8),
                "stop_decline": round(stop_decline, 8),
                "beta": None if state["beta"] is None else round(state["beta"], 6),
                "turnover": round(change, 8),
            })
        elif action == "EXIT":
            weights = target
            events.append({
                "timestamp": stamps[index].isoformat(), "action": "EXIT",
                "reason": reason, "weights": [0.0, 0.0], "gross": 0.0,
                "adds": adds, "cum_edge": round(cum_edge, 8),
                "stop_decline": round(stop_decline, 8),
                "beta": None if state["beta"] is None else round(state["beta"], 6),
                "turnover": 0.0,
            })
        weights = target
        # 2. intrabar move, then completed-close bookkeeping
        equity *= (
            1
            + weights[0] * (close_long[index] / open_long[index] - 1)
            + weights[1] * (close_short[index] / open_short[index] - 1)
        )
        equity = max(0.0, equity)
        if in_position:
            held_bars += 1
            bar_edge_long = weights[0] * ret_long[index]
            bar_edge_short = weights[1] * ret_short[index]
            cum_edge += bar_edge_long + bar_edge_short
            leg_long_pnl += bar_edge_long
            leg_short_pnl += bar_edge_short
            edge_peak = max(edge_peak, cum_edge)
            if ret_short[index] > ret_long[index]:
                double_kill_bars += 1
            if close_long[index] / close_short[index] > entry_price_ratio:
                spread_above_entry_bars += 1
            bar_gross = abs(weights[0]) + abs(weights[1])
            bar_net = weights[0] + weights[1]
            maximum_gross = max(maximum_gross, bar_gross)
            net_extreme = max(net_extreme, abs(bar_net))
            if bar_gross > 1e-12:
                maximum_tilt = max(
                    maximum_tilt,
                    abs(abs(weights[0]) - abs(weights[1])) / bar_gross,
                )
        peak = max(peak, equity)
        max_drawdown = max(max_drawdown, (peak - equity) / peak if peak else 1.0)
        equity_series.append({"timestamp": stamps[index].isoformat(), "equity": equity})

    if in_position and abs(weights[0]) + abs(weights[1]) > 0:
        liquidate = abs(weights[0]) + abs(weights[1])
        fee = equity * liquidate * fee_bps / 10_000
        slippage = equity * liquidate * slippage_bps / 10_000
        equity -= fee + slippage
        fees_paid += fee
        slippage_paid += slippage
        turnover += liquidate
        events.append({
            "timestamp": stamps[-1].isoformat(), "action": "EXIT",
            "reason": "TERMINAL_FLATTEN", "weights": [0.0, 0.0], "gross": 0.0,
            "adds": adds, "cum_edge": round(cum_edge, 8),
            "stop_decline": round(stop_decline, 8), "beta": None,
            "turnover": round(liquidate, 8),
        })
        if equity_series:
            equity_series[-1]["equity"] = equity

    result: dict[str, Any] = {
        "strategy": (
            f"relative-strength-hedge-pair-v1/{hedge_mode}"
            + (f"+tilt{tilt_strength:.2f}" if tilt_strength > 0 else "")
        ),
        "pair": [strong_symbol, weak_symbol],
        "hedge_mode": hedge_mode,
        "tilt_strength": tilt_strength,
        "bars_evaluated": length - start,
        "final_equity": round(equity, 8),
        "total_return_pct": round((equity / initial_cash - 1) * 100, 6),
        "max_drawdown_pct": round(max_drawdown * 100, 6),
        "annualized_return_pct": round(
            _annualized(equity, initial_cash, length - start) * 100, 6
        ),
        "annualized_volatility_pct": None,
        "sharpe": None,
        "fees_paid": round(fees_paid, 8),
        "slippage_paid": round(slippage_paid, 8),
        "turnover": round(turnover, 8),
        "trade_count": len(events),
        "time_in_market_pct": round(100 * held_bars / max(1, length - start), 6),
        "adds_executed": sum(1 for event in events if event["action"] == "ADD"),
        "max_gross_reached": round(maximum_gross, 8),
        "max_net_exposure_reached": round(net_extreme, 8),
        "max_leg_imbalance": round(maximum_tilt, 8),
        "tilt_rebalances": sum(1 for event in events if event["reason"] == "PROFIT_TILT"),
        "double_kill_bars": double_kill_bars,
        "spread_above_entry_bars": spread_above_entry_bars,
        "exit_counts": exit_counts,
        "events": events,
        "parameters": {
            "rs_window": rs_window, "hedge_bars": hedge_bars,
            "momentum_lookback": momentum_lookback, "trend_window": trend_window,
            "entry_band": entry_band, "exit_band": exit_band,
            "require_leg_trends": require_leg_trends, "max_gross": max_gross,
            "base_gross": base_gross, "add_step": add_step,
            "add_trigger_r": add_trigger_r, "max_adds": max_adds,
            "max_loss_fraction": max_loss_fraction, "risk_decay": risk_decay,
            "trail_giveback": trail_giveback, "beta_min": beta_min,
            "beta_max": beta_max, "rebalance_band": rebalance_band,
            "tilt_strength": tilt_strength,
            "tilt_full_scale_r": tilt_full_scale_r,
            "max_net_exposure": max_net_exposure,
            "beta_override": beta_override,
            "exit_on_regime": exit_on_regime,
            "fee_bps": fee_bps, "slippage_bps": slippage_bps,
        },
        "assumptions": {
            "execution": "completed-close signal; next-bar-open fill",
            "positioning": "long strong leg / short weak leg, simulated spot pair",
            "hedge": (
                "rolling OLS beta of long-leg log return on short-leg log return"
                if beta_override is None
                else f"explicit beta override {beta_override}"
            ),
            "gross_exposure_cap": max_gross,
            "pyramiding": "profit-only, worst-case equity loss strictly falls per add",
            "profit_tilt": (
                "off" if tilt_strength <= 0 else
                "winner-leg weighting up to the net-exposure cap; gross is unchanged"
            ),
            "leverage": "none modelled; no futures, funding, borrow cost or liquidation",
            "terminal_handling": "terminal position flattened at the final close with costs",
            "automatic_strategy_promotion": False,
            "order_permission": False,
            "research_only": True,
        },
        "market_proxy": market_symbol,
        "hedge_diagnostics": None,
    }
    if include_equity_curve:
        result["equity_curve"] = [
            {"timestamp": item["timestamp"], "equity": round(item["equity"], 8)}
            for item in equity_series
        ]
    if market is not None:
        result["hedge_diagnostics"] = _hedge_diagnostics(
            market, equity_series, start, hedge_mode, strong_symbol, weak_symbol,
        )
    stats = _curve_stats(equity_series)
    result.update(stats)
    return result


def _signal_state(
    signal: int, log_long: list[float], log_short: list[float],
    close_long: list[float], close_short: list[float],
    ret_long: list[float], ret_short: list[float], *,
    rs_window: int, hedge_bars: int, momentum_lookback: int, trend_window: int,
) -> dict[str, Any]:
    rs = log_long[signal] - log_short[signal]
    window = [
        log_long[index] - log_short[index]
        for index in range(signal - rs_window + 1, signal + 1)
    ]
    rs_mean = sum(window) / rs_window
    rs_sd = math.sqrt(sum((value - rs_mean) ** 2 for value in window) / max(1, rs_window - 1))
    prior = signal - momentum_lookback
    rs_momentum = rs - (log_long[prior] - log_short[prior])
    sma_long = sum(close_long[signal - trend_window + 1:signal + 1]) / trend_window
    sma_short = sum(close_short[signal - trend_window + 1:signal + 1]) / trend_window
    return {
        "rs": rs,
        "rs_mean": rs_mean,
        "rs_sd": rs_sd,
        "rs_momentum": rs_momentum,
        "long_above_sma": close_long[signal] > sma_long,
        "short_below_sma": close_short[signal] < sma_short,
        "beta": _rolling_beta(ret_long, ret_short, signal, hedge_bars),
    }


def _entry_ready(
    state: Mapping[str, Any], entry_band: float, require_leg_trends: bool,
    beta_min: float, beta_max: float,
) -> bool:
    beta = state["beta"]
    if beta is None or not beta_min <= beta <= beta_max:
        return False
    if state["rs"] <= state["rs_mean"] + entry_band * state["rs_sd"]:
        return False
    if state["rs_momentum"] <= 0:
        return False
    if require_leg_trends and not (state["long_above_sma"] and state["short_below_sma"]):
        return False
    return True


def _exit_reason(
    state: Mapping[str, Any], cum_edge: float, edge_peak: float,
    stop_decline: float, *, exit_band: float, trail_giveback: float,
    beta_min: float, beta_max: float, exit_on_regime: bool,
) -> str | None:
    beta = state["beta"]
    if beta is None or not beta_min <= beta <= beta_max:
        return "HEDGE_INVALID"
    if cum_edge <= -stop_decline:
        return "SPREAD_STOP"
    if edge_peak >= stop_decline and cum_edge <= edge_peak - trail_giveback * stop_decline:
        return "TRAIL_EXIT"
    if exit_on_regime and state["rs"] <= state["rs_mean"] + exit_band * state["rs_sd"] and state["rs_momentum"] < 0:
        return "REGIME_FLIP"
    return None


def _hedge_weights(hedge_mode: str, gross: float, beta: float | None) -> tuple[float, float]:
    if hedge_mode == "long_only":
        return (gross, 0.0)
    if hedge_mode == "equal":
        return (gross / 2, -gross / 2)
    if beta is None:
        return (0.0, 0.0)
    scale = 1.0 + abs(beta)
    return (gross / scale, -gross * beta / scale)


def _tilted_weights(
    hedge_mode: str, gross: float, beta: float | None, *,
    tilt_strength: float, divergence: float, scale: float,
    max_gross: float, max_net_exposure: float,
) -> tuple[float, float, float]:
    """Push notional from the lagging leg to the winning leg, inside hard caps.

    ``divergence`` is the long-leg P&L minus the short-leg P&L since entry, in
    equity-return units; both are positive when the respective leg is winning.
    The tilt is scaled by ``tilt_strength`` and clipped so the gross exposure
    never exceeds ``max_gross`` and the net exposure never exceeds
    ``max_net_exposure``. The clipping is a bisection on the tilt fraction
    because both constraints are linear or convex in it.
    """
    weight_long, weight_short = _hedge_weights(hedge_mode, gross, beta)
    if hedge_mode != "long_only":
        baseline_net = weight_long + weight_short
        if max_net_exposure > 0 and abs(baseline_net) > max_net_exposure:
            # A beta-neutral pair is net short in dollars whenever beta > 1.
            # The net cap therefore binds on the base sizing too: shrink both
            # legs together so the hedge ratio survives but directional risk
            # stays inside the cap.
            shrink = max_net_exposure / abs(baseline_net)
            weight_long *= shrink
            weight_short *= shrink
    if tilt_strength <= 0 or hedge_mode == "long_only" or scale <= 0:
        return weight_long, weight_short, 0.0
    raw = max(-1.0, min(1.0, divergence / scale))
    tilt = tilt_strength * raw

    def within_caps(candidate: float) -> bool:
        long_leg = weight_long * (1 + candidate)
        short_leg = weight_short * (1 - candidate)
        return (
            abs(long_leg) + abs(short_leg) <= max_gross + 1e-12
            and abs(long_leg + short_leg) <= max_net_exposure + 1e-12
        )

    if not within_caps(tilt):
        low, high = 0.0, tilt
        for _ in range(40):
            middle = (low + high) / 2
            if within_caps(middle):
                low = middle
            else:
                high = middle
        tilt = low
    return (
        weight_long * (1 + tilt),
        weight_short * (1 - tilt),
        tilt,
    )


def _rolling_beta(
    ret_long: list[float], ret_short: list[float], end: int, window: int,
) -> float | None:
    start = end - window + 1
    if start < 1:
        return None
    count = float(window)
    sx = sum(ret_short[start:end + 1])
    sy = sum(ret_long[start:end + 1])
    sxx = sum(value * value for value in ret_short[start:end + 1])
    sxy = sum(a * b for a, b in zip(ret_long[start:end + 1], ret_short[start:end + 1]))
    variance = sxx - sx * sx / count
    if variance <= 1e-16:
        return None
    return (sxy - sx * sy / count) / variance


def _hedge_diagnostics(
    market: Sequence[Bar], equity_series: Sequence[Mapping[str, Any]],
    start: int, hedge_mode: str, strong_symbol: str, weak_symbol: str,
) -> dict[str, Any]:
    market_close = [_positive(bar.close, "market close") for bar in market]
    offsets = {item["timestamp"]: item["equity"] for item in equity_series}
    stamps = [bar.timestamp for bar in market]
    strategy_returns: list[float] = []
    market_returns: list[float] = []
    for index in range(start, len(stamps)):
        previous = offsets.get(stamps[index - 1].isoformat())
        current = offsets.get(stamps[index].isoformat())
        if previous is None or current is None or previous <= 0:
            continue
        strategy_returns.append(current / previous - 1)
        market_returns.append(market_close[index] / market_close[index - 1] - 1)
    if len(strategy_returns) < 20:
        return {"insufficient_common_returns": len(strategy_returns)}
    beta, r2 = _regress(strategy_returns, market_returns)
    residual = [
        value - beta * exposure
        for value, exposure in zip(strategy_returns, market_returns)
    ]
    residual_vol = _stdev(residual) * math.sqrt(ANNUALIZATION_BARS)
    down = [index for index, value in enumerate(market_returns) if value < 0]
    down_ratio = None
    if down and sum(market_returns[index] for index in down) != 0:
        down_ratio = (
            sum(strategy_returns[index] for index in down)
            / sum(market_returns[index] for index in down)
        )
    return {
        "market_symbol": None,
        "pair_beta_to_market": round(beta, 6),
        "pair_r2_to_market": round(r2, 6),
        "residual_volatility_pct": round(residual_vol * 100, 6),
        "down_market_capture": None if down_ratio is None else round(down_ratio, 6),
        "common_returns": len(strategy_returns),
        "hedge_mode": hedge_mode,
        "legs": [strong_symbol, weak_symbol],
    }


def _curve_stats(equity_series: Sequence[Mapping[str, Any]]) -> dict[str, Any]:
    equities = [float(item["equity"]) for item in equity_series]
    if len(equities) < 3:
        return {}
    returns = [
        equities[index] / equities[index - 1] - 1
        for index in range(1, len(equities))
        if equities[index - 1] > 0
    ]
    if not returns:
        return {}
    vol = _stdev(returns) * math.sqrt(ANNUALIZATION_BARS)
    mean = sum(returns) / len(returns)
    sharpe = None
    if vol > 0:
        sharpe = mean / _stdev(returns) * math.sqrt(ANNUALIZATION_BARS)
    return {
        "annualized_volatility_pct": round(vol * 100, 6),
        "sharpe": None if sharpe is None else round(sharpe, 6),
    }


def _regress(values: Sequence[float], exposure: Sequence[float]) -> tuple[float, float]:
    count = float(len(values))
    sx = sum(exposure)
    sy = sum(values)
    sxx = sum(value * value for value in exposure)
    sxy = sum(a * b for a, b in zip(values, exposure))
    syy = sum(value * value for value in values)
    variance = sxx - sx * sx / count
    if variance <= 1e-16:
        return 0.0, 0.0
    beta = (sxy - sx * sy / count) / variance
    total = syy - sy * sy / count
    residual = total - beta * beta * variance
    r2 = 0.0 if total <= 0 else max(0.0, min(1.0, 1 - residual / total))
    return beta, r2


def _annualized(final_equity: float, initial_cash: float, bars: int) -> float:
    if initial_cash <= 0 or final_equity <= 0:
        return -1.0
    years = max(1, bars) / ANNUALIZATION_BARS
    if years <= 0:
        return 0.0
    return (final_equity / initial_cash) ** (1 / years) - 1


def _stdev(values: Sequence[float]) -> float:
    if len(values) < 2:
        return 0.0
    mean = sum(values) / len(values)
    return math.sqrt(sum((value - mean) ** 2 for value in values) / (len(values) - 1))


def _log_returns(values: Sequence[float]) -> list[float]:
    result = [0.0]
    for index in range(1, len(values)):
        result.append(math.log(values[index] / values[index - 1]))
    return result


def _positive(value: Any, label: str) -> float:
    number = float(value)
    if number <= 0 or not math.isfinite(number):
        raise ValueError(f"{label} must be finite and positive")
    return number


def _validate_parameters(**parameters: Any) -> None:
    for field in ("require_leg_trends", "exit_on_regime"):
        if not isinstance(parameters[field], bool):
            raise ValueError(f"{field} must be a boolean")
    override = parameters["beta_override"]
    if override is not None:
        if isinstance(override, bool) or not isinstance(override, (int, float)):
            raise ValueError("beta_override must be a number or None")
        if not math.isfinite(float(override)) or float(override) <= 0:
            raise ValueError("beta_override must be finite and positive")
    integer_fields = ("rs_window", "hedge_bars", "momentum_lookback", "trend_window", "max_adds")
    for field in integer_fields:
        value = parameters[field]
        if isinstance(value, bool) or not isinstance(value, int) or value < 1:
            raise ValueError(f"{field} must be a positive integer")
    if parameters["max_adds"] > 10:
        raise ValueError("max_adds is bounded to 10")
    for field in ("entry_band", "exit_band", "max_gross", "base_gross", "add_step",
                  "add_trigger_r", "max_loss_fraction", "risk_decay", "trail_giveback",
                  "beta_min", "beta_max", "rebalance_band", "tilt_strength",
                  "tilt_full_scale_r", "max_net_exposure",
                  "fee_bps", "slippage_bps", "initial_cash"):
        value = parameters[field]
        if not isinstance(value, (int, float)) or isinstance(value, bool) or not math.isfinite(float(value)):
            raise ValueError(f"{field} must be a finite number")
    if parameters["entry_band"] < 0 or parameters["exit_band"] < 0:
        raise ValueError("entry and exit bands must be non-negative")
    if not 0 < parameters["base_gross"] <= parameters["max_gross"] <= 1.0:
        raise ValueError("base_gross must be positive and at most max_gross, capped at 1.0")
    if parameters["add_step"] <= 0:
        raise ValueError("add_step must be positive")
    if not 0 < parameters["add_trigger_r"] <= 10:
        raise ValueError("add_trigger_r must sit in (0, 10]")
    if not 0 < parameters["max_loss_fraction"] <= 0.5:
        raise ValueError("max_loss_fraction must sit in (0, 0.5]")
    if not 0 < parameters["risk_decay"] <= 1.0:
        raise ValueError("risk_decay must sit in (0, 1]")
    if not 0 <= parameters["trail_giveback"] < 1:
        raise ValueError("trail_giveback must sit in [0, 1)")
    if not 0 < parameters["beta_min"] < parameters["beta_max"]:
        raise ValueError("beta bounds must satisfy 0 < beta_min < beta_max")
    if parameters["rebalance_band"] < 0:
        raise ValueError("rebalance_band must be non-negative")
    if not 0 <= parameters["tilt_strength"] <= 1:
        raise ValueError("tilt_strength must sit in [0, 1]")
    if parameters["tilt_full_scale_r"] <= 0:
        raise ValueError("tilt_full_scale_r must be positive")
    if not 0 <= parameters["max_net_exposure"] <= parameters["max_gross"]:
        raise ValueError("max_net_exposure must sit in [0, max_gross]")
    if parameters["fee_bps"] < 0 or parameters["slippage_bps"] < 0:
        raise ValueError("costs must be non-negative")
    if parameters["initial_cash"] <= 0:
        raise ValueError("initial_cash must be positive")

"""Profit-funded rolling adds ("滚仓") for a hedged long/short pair.

The rule set is taken from the repository's own market-trace records
(``docs/MARKET_TRACE_4H_ROLLING_METHOD_V1.md``) and the profit-roll
implementation (``ops/backtest_market_trace_profit_roll.py``):

* the first tranche may spend *principal* risk; every later tranche may only
  spend **net locked profit** ``max(0, L - O)``, where ``L`` is the sum of
  tranche values at their own stops above entry and ``O`` the sum below it;
* each tranche is an independent book with its own entry, its own stop and its
  own review clock, so exits are partial, not all-or-nothing;
* a stop may advance only to reduce risk at the first review, and may cross the
  entry line (lock profit) only after a second independent advance — never
  loosen;
* a campaign ends on an 8% equity drawdown from its own peak, or when every
  tranche has been stopped out.

The pair's spread is measured in beta-hedged units with the beta fixed at
campaign start, so the tranche book is not churned by a moving hedge ratio.
Everything is research-only: no order, no promotion, no exchange path.
"""

from __future__ import annotations

import math
from typing import Any, Mapping, Protocol, Sequence

from .relative_strength_hedge import (
    _annualized,
    _entry_ready,
    _curve_stats,
    _hedge_diagnostics,
    _positive,
    _signal_state,
)

EXIT_REASONS = (
    "TRANCHE_STOP", "CAMPAIGN_DRAWDOWN", "REGIME_FLIP", "HEDGE_INVALID",
    "TERMINAL_FLATTEN",
)


class Bar(Protocol):
    timestamp: Any
    open: float
    close: float


def run_profit_roll_hedge(
    strong: Sequence[Bar],
    weak: Sequence[Bar],
    *,
    strong_symbol: str = "A",
    weak_symbol: str = "B",
    market: Sequence[Bar] | None = None,
    market_symbol: str | None = None,
    rs_window: int = 63,
    hedge_bars: int = 63,
    momentum_lookback: int = 21,
    trend_window: int = 50,
    entry_band: float = 0.5,
    exit_band: float = 0.0,
    require_leg_trends: bool = True,
    exit_on_regime: bool = False,
    initial_weight: float = 0.5,
    stop_unit: float = 0.02,
    trail_ratio: float = 0.5,
    review_bars: int = 5,
    max_tranches: int = 6,
    gross_cap: float = 1.0,
    add_spacing: float = 1.0,
    profit_budget_fraction: float = 1.0,
    min_add_weight: float = 0.02,
    campaign_drawdown: float = 0.08,
    cooldown_bars: int = 0,
    financing_bps_per_bar: float = 0.0,
    beta_min: float = 0.2,
    beta_max: float = 3.0,
    initial_cash: float = 100_000.0,
    fee_bps: float = 10.0,
    slippage_bps: float = 5.0,
    evaluation_start_index: int | None = None,
    include_equity_curve: bool = False,
) -> dict[str, Any]:
    """Simulate profit-funded rolling tranches on one hedged pair."""
    length = len(strong)
    if length != len(weak):
        raise ValueError("pair histories must be aligned")
    if market is not None and len(market) != length:
        raise ValueError("market proxy must be aligned with the pair")
    _validate(
        initial_weight=initial_weight, stop_unit=stop_unit, trail_ratio=trail_ratio,
        review_bars=review_bars, max_tranches=max_tranches, gross_cap=gross_cap,
        add_spacing=add_spacing, profit_budget_fraction=profit_budget_fraction,
        min_add_weight=min_add_weight, campaign_drawdown=campaign_drawdown,
        cooldown_bars=cooldown_bars,
        financing_bps_per_bar=financing_bps_per_bar, beta_min=beta_min,
        beta_max=beta_max, fee_bps=fee_bps, slippage_bps=slippage_bps,
        initial_cash=initial_cash, rs_window=rs_window, hedge_bars=hedge_bars,
        momentum_lookback=momentum_lookback, trend_window=trend_window,
        entry_band=entry_band, exit_band=exit_band,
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
    cost_rate = (fee_bps + slippage_bps) / 10_000

    equity = float(initial_cash)
    peak_equity = equity
    max_drawdown = 0.0
    fees_paid = slippage_paid = turnover = 0.0
    equity_series: list[dict[str, Any]] = [
        {"timestamp": stamps[start - 1].isoformat(), "equity": equity}
    ]
    events: list[dict[str, Any]] = []
    exit_counts = {reason: 0 for reason in EXIT_REASONS}
    campaign: dict[str, Any] | None = None
    campaigns = 0
    tranches_opened = 0
    max_tranches_held = 0
    max_gross = 0.0
    bars_in_market = 0
    max_locked = 0.0
    max_open = 0.0
    first_add_locked: float | None = None
    partial_exits = 0
    cooldown_until = -1

    def ledger() -> tuple[float, float]:
        locked = open_risk = 0.0
        for tranche in campaign["tranches"]:
            value = tranche["weight"] * (tranche["stop"] - tranche["entry"]) - tranche["weight"] * 2 * cost_rate
            locked += max(0.0, value)
            open_risk += max(0.0, -value)
        return locked, open_risk

    def gross() -> float:
        return sum(tranche["weight"] for tranche in campaign["tranches"])

    def charge(delta: float) -> None:
        nonlocal equity, fees_paid, slippage_paid, turnover
        if delta <= 0:
            return
        fee = equity * delta * fee_bps / 10_000
        slip = equity * delta * slippage_bps / 10_000
        equity -= fee + slip
        fees_paid += fee
        slippage_paid += slip
        turnover += delta

    def close_tranche(tranche: Mapping[str, Any], reason: str, index: int) -> None:
        nonlocal equity, partial_exits
        charge(tranche["weight"])
        if gross() - tranche["weight"] > 1e-12:
            partial_exits += 1
        campaign["tranches"].remove(tranche)
        events.append({
            "timestamp": stamps[index].isoformat(), "action": "CLOSE_TRANCHE",
            "reason": reason, "tranche": tranche["label"],
            "entry": round(tranche["entry"], 8), "stop": round(tranche["stop"], 8),
            "weight": round(tranche["weight"], 8),
            "bar_pnl_pct": round(100 * tranche["weight"] * (campaign["cum"] - tranche["entry"]), 6),
            "tranche_gross_pct": round(100 * gross(), 6),
        })

    def close_all(reason: str, index: int) -> None:
        for tranche in list(campaign["tranches"]):
            close_tranche(tranche, reason, index)
            exit_counts[reason] += 1

    for index in range(start, length):
        # 1. overnight gap on the tranches carried into the bar
        if campaign is not None:
            beta = campaign["beta"]
            gap = (
                (open_long[index] / close_long[index - 1] - 1)
                - beta * (open_short[index] / close_short[index - 1] - 1)
            ) / (1 + beta)
            equity *= 1 + gross() * gap

        signal = index - 1
        state = _signal_state(
            signal, log_long, log_short, close_long, close_short,
            ret_long, ret_short, rs_window=rs_window, hedge_bars=hedge_bars,
            momentum_lookback=momentum_lookback, trend_window=trend_window,
        )

        if campaign is None:
            if index >= cooldown_until and _entry_ready(
                state, entry_band, require_leg_trends, beta_min, beta_max
            ):
                campaigns += 1
                tranches_opened += 1
                campaign = {
                    "id": campaigns, "beta": state["beta"], "cum": 0.0,
                    "peak": equity, "last_pivot": 0.0, "tranches": [], "start": index,
                }
                weight = min(initial_weight, gross_cap)
                campaign["tranches"].append({
                    "label": "A", "entry": 0.0, "stop": -stop_unit,
                    "weight": weight, "bars": 0, "advances": 0,
                })
                charge(weight)
                events.append({
                    "timestamp": stamps[index].isoformat(), "action": "OPEN",
                    "reason": "RS_ENTRY", "tranche": "A", "entry": 0.0,
                    "stop": round(-stop_unit, 8), "weight": round(weight, 8),
                    "locked": 0.0, "open_risk": round(weight * (stop_unit + 2 * cost_rate), 8),
                })
        else:
            campaign["peak"] = max(campaign["peak"], equity)
            # 2. per-tranche stops, then campaign-level exits
            for tranche in list(campaign["tranches"]):
                if campaign["cum"] <= tranche["stop"]:
                    close_tranche(tranche, "TRANCHE_STOP", index)
                    exit_counts["TRANCHE_STOP"] += 1
            drawdown = (campaign["peak"] - equity) / campaign["peak"] if campaign["peak"] else 0.0
            campaign_exit = None
            if campaign["tranches"] and drawdown >= campaign_drawdown:
                campaign_exit = "CAMPAIGN_DRAWDOWN"
            elif campaign["tranches"] and exit_on_regime and (
                state["rs"] <= state["rs_mean"] + exit_band * state["rs_sd"]
                and state["rs_momentum"] < 0
            ):
                campaign_exit = "REGIME_FLIP"
            elif campaign["tranches"] and (
                state["beta"] is None or not beta_min <= state["beta"] <= beta_max
            ):
                campaign_exit = "HEDGE_INVALID"
            if campaign_exit is not None:
                weight_before = gross()
                close_all(campaign_exit, index)
                events.append({
                    "timestamp": stamps[index].isoformat(), "action": "CLOSE_ALL",
                    "reason": campaign_exit,
                    "weight": round(weight_before, 8),
                    "cum": round(campaign["cum"], 8),
                    "drawdown_pct": round(100 * drawdown, 6),
                })

            # 3. profit-funded add
            if campaign["tranches"] and len(campaign["tranches"]) < max_tranches:
                locked, open_risk = ledger()
                max_locked = max(max_locked, locked)
                max_open = max(max_open, open_risk)
                pivot_ready = campaign["cum"] >= campaign["last_pivot"] + add_spacing * stop_unit
                room = gross_cap - gross()
                if locked - open_risk > 0 and pivot_ready and room >= min_add_weight:
                    budget = (locked - open_risk) * profit_budget_fraction
                    weight = min(budget / (stop_unit + 2 * cost_rate), room)
                    if weight >= min_add_weight:
                        label = _tranche_label(len(campaign["tranches"]))
                        campaign["tranches"].append({
                            "label": label, "entry": campaign["cum"],
                            "stop": campaign["cum"] - stop_unit,
                            "weight": weight, "bars": 0, "advances": 0,
                        })
                        campaign["last_pivot"] = campaign["cum"]
                        tranches_opened += 1
                        if first_add_locked is None:
                            first_add_locked = locked - open_risk
                        charge(weight)
                        events.append({
                            "timestamp": stamps[index].isoformat(), "action": "ADD",
                            "reason": "LOCKED_PROFIT", "tranche": label,
                            "entry": round(campaign["cum"], 8),
                            "stop": round(campaign["cum"] - stop_unit, 8),
                            "weight": round(weight, 8),
                            "locked": round(locked, 8), "open_risk": round(open_risk, 8),
                            "budget": round(locked - open_risk, 8),
                        })
                        max_gross = max(max_gross, gross())

        if campaign is not None and not campaign["tranches"]:
            campaign = None
            cooldown_until = index + cooldown_bars + 1

        # 4. intrabar mark, then completed-close bookkeeping
        if campaign is not None and campaign["tranches"]:
            beta = campaign["beta"]
            intrabar = (
                (close_long[index] / open_long[index] - 1)
                - beta * (close_short[index] / open_short[index] - 1)
            ) / (1 + beta)
            equity *= 1 + gross() * intrabar
            equity = max(0.0, equity)
            if financing_bps_per_bar > 0 and gross() > 1.0:
                equity -= equity * (gross() - 1.0) * financing_bps_per_bar / 10_000
            total = (
                (close_long[index] / close_long[index - 1] - 1)
                - beta * (close_short[index] / close_short[index - 1] - 1)
            ) / (1 + beta)
            campaign["cum"] += total
            bars_in_market += 1
            max_gross = max(max_gross, gross())
            max_tranches_held = max(max_tranches_held, len(campaign["tranches"]))
            for tranche in campaign["tranches"]:
                tranche["bars"] += 1
                if tranche["bars"] % review_bars == 0:
                    candidate = campaign["cum"] - trail_ratio * stop_unit
                    if tranche["advances"] < 1:
                        candidate = min(candidate, tranche["entry"])
                    if candidate > tranche["stop"] + 1e-12:
                        tranche["stop"] = candidate
                        tranche["advances"] += 1
                        events.append({
                            "timestamp": stamps[index].isoformat(),
                            "action": "ADVANCE_STOP", "reason": "REVIEW",
                            "tranche": tranche["label"],
                            "stop": round(candidate, 8),
                            "advances": tranche["advances"],
                            "locks_profit": candidate > tranche["entry"],
                        })
            peak_equity = max(peak_equity, equity)
            max_drawdown = max(
                max_drawdown, (peak_equity - equity) / peak_equity if peak_equity else 1.0
            )
            if not campaign["tranches"]:
                campaign = None
        else:
            peak_equity = max(peak_equity, equity)
            max_drawdown = max(
                max_drawdown, (peak_equity - equity) / peak_equity if peak_equity else 1.0
            )
        equity_series.append({"timestamp": stamps[index].isoformat(), "equity": equity})

    if campaign is not None and campaign["tranches"]:
        for tranche in list(campaign["tranches"]):
            charge(tranche["weight"])
        exit_counts["TERMINAL_FLATTEN"] = 1
        events.append({
            "timestamp": stamps[-1].isoformat(), "action": "CLOSE_ALL",
            "reason": "TERMINAL_FLATTEN",
            "weight": round(gross(), 8) if campaign and campaign["tranches"] else 0.0,
        })
        if equity_series:
            equity_series[-1]["equity"] = equity
        campaign = None

    result: dict[str, Any] = {
        "strategy": "profit-roll-hedge-v1",
        "pair": [strong_symbol, weak_symbol],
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
        "time_in_market_pct": round(100 * bars_in_market / max(1, length - start), 6),
        "campaigns": campaigns,
        "tranches_opened": tranches_opened,
        "profit_funded_adds": max(0, tranches_opened - campaigns),
        "max_tranches_held": max_tranches_held,
        "max_gross_reached": round(max_gross, 8),
        "partial_exits": partial_exits,
        "max_locked_profit_pct": round(100 * max_locked, 6),
        "max_open_risk_pct": round(100 * max_open, 6),
        "first_add_locked_pct": None if first_add_locked is None else round(100 * first_add_locked, 6),
        "exit_counts": exit_counts,
        "events": events,
        "parameters": {
            "rs_window": rs_window, "hedge_bars": hedge_bars,
            "momentum_lookback": momentum_lookback, "trend_window": trend_window,
            "entry_band": entry_band, "exit_band": exit_band,
            "require_leg_trends": require_leg_trends, "exit_on_regime": exit_on_regime,
            "initial_weight": initial_weight, "stop_unit": stop_unit,
            "trail_ratio": trail_ratio, "review_bars": review_bars,
            "max_tranches": max_tranches, "gross_cap": gross_cap,
            "add_spacing": add_spacing,
            "profit_budget_fraction": profit_budget_fraction,
            "min_add_weight": min_add_weight,
            "campaign_drawdown": campaign_drawdown,
            "cooldown_bars": cooldown_bars,
            "financing_bps_per_bar": financing_bps_per_bar,
            "beta_min": beta_min, "beta_max": beta_max,
            "fee_bps": fee_bps, "slippage_bps": slippage_bps,
        },
        "assumptions": {
            "execution": "completed-close signal; next-bar-open fill",
            "positioning": "long strong leg / short weak leg, beta-hedged spread units",
            "hedge": "pairwise OLS beta fixed at campaign start",
            "funding": "tranche D+ budget = max(0, locked profit - open risk)",
            "stops": "per-tranche, first advance reduces risk only, second may lock",
            "campaign": f"ends on {round(100 * campaign_drawdown, 2)}% equity drawdown",
            "leverage": (
                "gross exposure capped at "
                f"{gross_cap}x; above 1x is simulated leverage with an optional "
                "per-bar financing charge, no margin call"
            ),
            "automatic_strategy_promotion": False,
            "order_permission": False,
            "research_only": True,
        },
        "market_proxy": market_symbol,
        "hedge_diagnostics": None,
    }
    stats = _curve_stats(equity_series)
    result.update(stats)
    if include_equity_curve:
        result["equity_curve"] = [
            {"timestamp": item["timestamp"], "equity": round(item["equity"], 8)}
            for item in equity_series
        ]
    if market is not None:
        result["hedge_diagnostics"] = _hedge_diagnostics(
            market, equity_series, start, "beta_roll", strong_symbol, weak_symbol,
        )
    return result


def _tranche_label(index: int) -> str:
    if index < 26:
        return chr(ord("A") + index)
    return f"T{index + 1}"


def _log_returns(values: Sequence[float]) -> list[float]:
    result = [0.0]
    for index in range(1, len(values)):
        result.append(math.log(values[index] / values[index - 1]))
    return result


def _validate(**parameters: Any) -> None:
    integer_fields = ("review_bars", "max_tranches", "rs_window", "hedge_bars",
                      "momentum_lookback", "trend_window")
    for field in integer_fields:
        value = parameters[field]
        if isinstance(value, bool) or not isinstance(value, int) or value < 1:
            raise ValueError(f"{field} must be a positive integer")
    if parameters["max_tranches"] > 20:
        raise ValueError("max_tranches is bounded to 20")
    for field in ("initial_weight", "stop_unit", "trail_ratio", "gross_cap",
                  "add_spacing", "profit_budget_fraction", "min_add_weight",
                  "campaign_drawdown", "financing_bps_per_bar", "beta_min",
                  "beta_max", "fee_bps", "slippage_bps", "initial_cash",
                  "entry_band", "exit_band"):
        value = parameters[field]
        if isinstance(value, bool) or not isinstance(value, (int, float)) \
                or not math.isfinite(float(value)):
            raise ValueError(f"{field} must be a finite number")
    if not 0 < parameters["initial_weight"] <= parameters["gross_cap"]:
        raise ValueError("initial_weight must be positive and at most gross_cap")
    if not 0 < parameters["stop_unit"] <= 0.5:
        raise ValueError("stop_unit must sit in (0, 0.5]")
    if not 0 <= parameters["trail_ratio"] < 1:
        raise ValueError("trail_ratio must sit in [0, 1)")
    if not 1 <= parameters["gross_cap"] <= 5:
        raise ValueError("gross_cap must sit in [1, 5]")
    if not 0 < parameters["add_spacing"] <= 10:
        raise ValueError("add_spacing must sit in (0, 10]")
    if not 0 <= parameters["profit_budget_fraction"] <= 1:
        raise ValueError("profit_budget_fraction must sit in [0, 1]")
    if not 0 <= parameters["min_add_weight"] <= 1:
        raise ValueError("min_add_weight must sit in [0, 1]")
    if not 0 < parameters["campaign_drawdown"] <= 0.5:
        raise ValueError("campaign_drawdown must sit in (0, 0.5]")
    cooldown = parameters["cooldown_bars"]
    if isinstance(cooldown, bool) or not isinstance(cooldown, int) or cooldown < 0:
        raise ValueError("cooldown_bars must be a non-negative integer")
    if parameters["financing_bps_per_bar"] < 0:
        raise ValueError("financing must be non-negative")
    if not 0 < parameters["beta_min"] < parameters["beta_max"]:
        raise ValueError("beta bounds must satisfy 0 < beta_min < beta_max")
    if parameters["fee_bps"] < 0 or parameters["slippage_bps"] < 0:
        raise ValueError("costs must be non-negative")
    if parameters["initial_cash"] <= 0:
        raise ValueError("initial_cash must be positive")

"""Deterministic, research-only Avellaneda--Stoikov path simulator.

The simulator deliberately produces no order intents.  It is a small evidence
engine for comparing frozen parameter sets under an explicit synthetic fill
model; it is not an exchange or queue-position backtest.
"""

from __future__ import annotations

from dataclasses import dataclass
import math
import random
from typing import Sequence


@dataclass(frozen=True)
class MarketMakingParameters:
    risk_aversion_gamma: float
    fill_decay_kappa: float
    base_intensity: float
    max_inventory: int
    quote_size: int = 1
    fee_rate: float = 0.0002
    risk_horizon_steps: int | None = None
    minimum_spread_bps: float = 0.0

    def validate(self) -> None:
        if not 0 < self.risk_aversion_gamma <= 5:
            raise ValueError("risk_aversion_gamma must be in (0, 5]")
        if not 1 <= self.fill_decay_kappa <= 10_000:
            raise ValueError("fill_decay_kappa must be in [1, 10000]")
        if not 0 < self.base_intensity <= 1:
            raise ValueError("base_intensity must be in (0, 1]")
        if self.max_inventory < 1 or self.quote_size < 1:
            raise ValueError("inventory and quote size must be positive")
        if self.quote_size > self.max_inventory:
            raise ValueError("quote_size cannot exceed max_inventory")
        if not 0 <= self.fee_rate < .1:
            raise ValueError("fee_rate must be in [0, .1)")
        if self.risk_horizon_steps is not None and self.risk_horizon_steps < 1:
            raise ValueError("risk_horizon_steps must be positive when set")
        if not 0 <= self.minimum_spread_bps <= 1_000:
            raise ValueError("minimum_spread_bps must be in [0, 1000]")


def _rolling_log_volatility(prices: Sequence[float], index: int, window: int = 48) -> float:
    start = max(1, index - window + 1)
    returns = [math.log(prices[position] / prices[position - 1])
               for position in range(start, index + 1)]
    if len(returns) < 2:
        return .001
    mean = sum(returns) / len(returns)
    variance = sum((value - mean) ** 2 for value in returns) / (len(returns) - 1)
    return max(math.sqrt(variance), 1e-6)


def run_avellaneda_stoikov_path(
    mid_prices: Sequence[float], *, parameters: MarketMakingParameters, seed: int,
    flow_imbalance: Sequence[float] | None = None,
) -> dict[str, object]:
    """Run one deterministic price path with synthetic Bernoulli fills.

    ``flow_imbalance`` is bounded to [-1, 1]. Positive values increase market
    buy pressure (our ask-fill chance) and reduce bid-fill chance. Quotes are
    recomputed from information available at the current step only.
    """
    parameters.validate()
    if len(mid_prices) < 3 or any(price <= 0 for price in mid_prices):
        raise ValueError("mid_prices must contain at least three positive values")
    if flow_imbalance is None:
        flow_imbalance = [0.0] * len(mid_prices)
    if len(flow_imbalance) != len(mid_prices):
        raise ValueError("flow_imbalance must align with mid_prices")
    if any(not -1 <= value <= 1 for value in flow_imbalance):
        raise ValueError("flow_imbalance values must be in [-1, 1]")

    rng = random.Random(seed)
    inventory = 0
    cash = 0.0
    fills = 0
    turnover = 0.0
    inventory_limit_hits = 0
    adverse_selection = 0.0
    equity_curve: list[float] = []
    inventory_path: list[int] = []
    quotes: list[dict[str, float]] = []
    horizon = len(mid_prices) - 1

    for index, mid in enumerate(mid_prices[:-1]):
        sigma = _rolling_log_volatility(mid_prices, index)
        remaining = float(horizon - index)
        if parameters.risk_horizon_steps is not None:
            remaining = min(remaining, float(parameters.risk_horizon_steps))
        gamma = parameters.risk_aversion_gamma
        kappa = parameters.fill_decay_kappa
        reservation_log = math.log(mid) - inventory * gamma * sigma * sigma * remaining
        full_spread = gamma * sigma * sigma * remaining + 2 / gamma * math.log1p(gamma / kappa)
        full_spread = max(full_spread, parameters.minimum_spread_bps * 1e-4)
        bid = math.exp(reservation_log - full_spread / 2)
        ask = math.exp(reservation_log + full_spread / 2)
        quotes.append({"bid": bid, "ask": ask, "mid": mid})

        bid_distance = max(0.0, math.log(mid / bid))
        ask_distance = max(0.0, math.log(ask / mid))
        imbalance = flow_imbalance[index]
        bid_intensity = parameters.base_intensity * math.exp(-kappa * bid_distance) * (1 - .75 * imbalance)
        ask_intensity = parameters.base_intensity * math.exp(-kappa * ask_distance) * (1 + .75 * imbalance)
        bid_probability = 1 - math.exp(-max(0.0, bid_intensity))
        ask_probability = 1 - math.exp(-max(0.0, ask_intensity))

        buy_fill = rng.random() < bid_probability
        sell_fill = rng.random() < ask_probability
        size = parameters.quote_size
        if buy_fill and inventory + size <= parameters.max_inventory:
            inventory += size
            cash -= bid * size * (1 + parameters.fee_rate)
            turnover += bid * size
            fills += 1
            adverse_selection += max(0.0, bid - mid_prices[index + 1]) * size
        elif buy_fill:
            inventory_limit_hits += 1
        if sell_fill and inventory - size >= -parameters.max_inventory:
            inventory -= size
            cash += ask * size * (1 - parameters.fee_rate)
            turnover += ask * size
            fills += 1
            adverse_selection += max(0.0, mid_prices[index + 1] - ask) * size
        elif sell_fill:
            inventory_limit_hits += 1

        inventory_path.append(inventory)
        equity_curve.append(cash + inventory * mid_prices[index + 1])

    peak = 0.0
    max_drawdown = 0.0
    for equity in equity_curve:
        peak = max(peak, equity)
        max_drawdown = max(max_drawdown, peak - equity)
    capital_base = mid_prices[0] * parameters.max_inventory
    final_pnl = equity_curve[-1]
    return {
        "schema_version": "emergenzix-as-path-simulation-v1",
        "mode": "RESEARCH_ONLY",
        "seed": int(seed),
        "fills": fills,
        "turnover": turnover / capital_base,
        "return": final_pnl / capital_base,
        "max_drawdown": max_drawdown / capital_base,
        "terminal_inventory": inventory,
        "max_absolute_inventory": max(abs(value) for value in inventory_path),
        "inventory_limit_hits": inventory_limit_hits,
        "adverse_selection_loss": adverse_selection / capital_base,
        "inventory_path": inventory_path,
        "equity_curve": equity_curve,
        "quotes": quotes,
        "fill_model": "synthetic-bernoulli-exponential-distance-v1",
        "automatic_promotion": False,
        "order_permission": False,
        "live_order_permission": False,
    }

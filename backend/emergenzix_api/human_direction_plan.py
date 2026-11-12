"""Deterministic, human-directed PAPER plan; no signal or execution authority."""

from __future__ import annotations

import math
from dataclasses import dataclass
from typing import Literal


Side = Literal["LONG", "SHORT"]
MarginMode = Literal["CROSS", "ISOLATED"]
SYMBOLS = frozenset({"BTCUSDT", "ETHUSDT", "BNBUSDT", "SOLUSDT"})


@dataclass(frozen=True, slots=True)
class HumanDirectionRequest:
    symbol: str
    side: Side
    account_equity: float
    margin_allocation: float
    leverage: float
    entry_price: float
    protective_stop: float | None
    liquidation_price: float
    margin_mode: MarginMode
    fee_bps: float
    slippage_bps: float
    maximum_trade_risk_fraction: float = 0.02


@dataclass(frozen=True, slots=True)
class HumanDirectionPlan:
    status: Literal["PAPER_REVIEW_ONLY", "BLOCKED"]
    reason: str
    symbol: str
    side: str
    protective_stop: float | None = None
    requested_notional: float = 0.0
    planned_notional: float = 0.0
    estimated_margin: float = 0.0
    quantity: float = 0.0
    modeled_loss_at_stop: float = 0.0
    risk_budget: float = 0.0
    liquidation_gap: float | None = None
    first_reduction_2r: float | None = None
    second_reduction_3r: float | None = None
    warnings: tuple[str, ...] = ()
    mode: str = "PAPER"
    signal_verified: bool = False
    order_permission: bool = False
    creates_order: bool = False


def _blocked(request: HumanDirectionRequest, reason: str) -> HumanDirectionPlan:
    return HumanDirectionPlan("BLOCKED", reason, request.symbol, request.side)


def plan_human_direction(request: HumanDirectionRequest) -> HumanDirectionPlan:
    """Size a review plan from an explicit stop; never invent a market signal."""
    values = (
        request.account_equity, request.margin_allocation, request.leverage,
        request.entry_price, request.protective_stop, request.liquidation_price,
        request.fee_bps, request.slippage_bps,
        request.maximum_trade_risk_fraction,
    )
    if request.symbol not in SYMBOLS or request.side not in ("LONG", "SHORT"):
        return _blocked(request, "UNSUPPORTED_SYMBOL_OR_SIDE")
    if request.margin_mode not in ("CROSS", "ISOLATED"):
        return _blocked(request, "UNKNOWN_MARGIN_MODE")
    if any(isinstance(value, bool) or not isinstance(value, (int, float))
           or not math.isfinite(value) for value in values):
        return _blocked(request, "MISSING_OR_NONFINITE_INPUT")
    if min(values[:6]) <= 0 or request.margin_allocation > request.account_equity \
            or not 0 < request.maximum_trade_risk_fraction <= 0.10 \
            or not 0 <= request.fee_bps <= 100 \
            or not 0 <= request.slippage_bps <= 1000:
        return _blocked(request, "INVALID_CAPITAL_PRICE_OR_COST")

    adverse = request.protective_stop - request.entry_price
    liquidation_gap = request.liquidation_price - request.protective_stop
    if request.side == "LONG":
        adverse = -adverse
        liquidation_gap = -liquidation_gap
    if adverse <= 0:
        return _blocked(request, "STOP_ON_WRONG_SIDE")
    if liquidation_gap <= 0 or (request.side == "SHORT" and request.liquidation_price <= request.entry_price) \
            or (request.side == "LONG" and request.liquidation_price >= request.entry_price):
        return _blocked(request, "STOP_NOT_BEFORE_LIQUIDATION")

    sign = 1 if request.side == "LONG" else -1
    slip = request.slippage_bps / 10_000
    fee = request.fee_bps / 10_000
    entry_fill = request.entry_price * (1 + sign * slip)
    stop_fill = request.protective_stop * (1 - sign * slip)
    unit_loss = sign * (entry_fill - stop_fill) + fee * (entry_fill + stop_fill)
    if unit_loss <= 0 or not math.isfinite(unit_loss):
        return _blocked(request, "NON_POSITIVE_MODELED_STOP_LOSS")

    requested_notional = request.margin_allocation * request.leverage
    risk_budget = request.account_equity * request.maximum_trade_risk_fraction
    risk_limited_notional = risk_budget * entry_fill / unit_loss
    planned_notional = min(requested_notional, risk_limited_notional)
    quantity = planned_notional / entry_fill
    if quantity <= 0 or not math.isfinite(quantity):
        return _blocked(request, "NO_RISK_HEADROOM")
    distance = abs(request.protective_stop - request.entry_price)
    first = request.entry_price + sign * 2 * distance
    second = request.entry_price + sign * 3 * distance
    if min(first, second) <= 0:
        return _blocked(request, "INVALID_R_TARGET")
    warnings = (
        "USER_DIRECTION_NOT_MODEL_VALIDATED",
        "LIQUIDATION_PRICE_IS_A_MUTABLE_SNAPSHOT",
        "STOP_FILL_AND_FUNDING_NOT_GUARANTEED",
        "EXCHANGE_NOTIONAL_AND_QUANTITY_RULES_UNCHECKED",
    )
    if request.margin_mode == "CROSS":
        warnings += ("CROSS_MARGIN_CAN_EXPOSE_OTHER_ACCOUNT_COLLATERAL",)
    if planned_notional < requested_notional:
        warnings += ("REQUESTED_SIZE_REDUCED_BY_STOP_RISK_BUDGET",)
    return HumanDirectionPlan(
        status="PAPER_REVIEW_ONLY", reason="EXPLICIT_STOP_WITHIN_SNAPSHOT_RISK_LIMITS",
        symbol=request.symbol, side=request.side, protective_stop=request.protective_stop,
        requested_notional=requested_notional, planned_notional=planned_notional,
        estimated_margin=planned_notional / request.leverage, quantity=quantity,
        modeled_loss_at_stop=quantity * unit_loss, risk_budget=risk_budget,
        liquidation_gap=liquidation_gap, first_reduction_2r=first,
        second_reduction_3r=second, warnings=warnings,
    )

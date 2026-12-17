"""Strong-typed strategy/risk boundary for Emergenzix.

Architecture:
    Strategy -> TradeSignal (immutable technical intent; no size/risk/leverage)
             -> RiskKernel (single deterministic gate)
             -> RiskDecision (allow/deny + computed quantity/stop/risk)

The kernel composes the existing governor, tail-risk and model-entry brakes.
It never calls a model, exchange, or order endpoint. No live ordering here.
"""
from __future__ import annotations

from dataclasses import dataclass, field
from enum import Enum
from math import floor
from typing import Any

from .decision_grammar import Module, Permission
from .model_brake import evaluate_entry_model_brake
from .risk_governor import evaluate_risk_governor
from .tail_risk import DEFAULT_GAP_SHOCKS, evaluate_tail_risk


class Side(str, Enum):
    LONG = "LONG"
    SHORT = "SHORT"


@dataclass(frozen=True)
class TradeSignal:
    """What a strategy is allowed to submit. It cannot choose quantity or risk %."""
    symbol: str
    module: Module
    permission: Permission
    side: Side
    reference_price: float
    stop_distance: float

    def __post_init__(self) -> None:
        if not self.symbol or self.reference_price <= 0 or self.stop_distance <= 0:
            raise ValueError("TradeSignal requires symbol, positive price and stop distance")
        if self.module not in (Module.SWING_4H, Module.SCALP_15M):
            raise ValueError("TradeSignal requires a tradable module")
        if self.permission == Permission.NO_TRADE:
            raise ValueError("TradeSignal cannot be constructed with NO_TRADE permission")
        if self.permission == Permission.LONG_ONLY and self.side != Side.LONG:
            raise ValueError("LONG_ONLY permission requires Side.LONG")
        if self.permission == Permission.SHORT_ONLY and self.side != Side.SHORT:
            raise ValueError("SHORT_ONLY permission requires Side.SHORT")


@dataclass(frozen=True)
class RiskConfig:
    normal_risk_pct: float = 8.0
    max_risk_pct: float = 15.0
    max_leverage: float = 10.0
    min_stop_pct: float = 3.5
    max_stop_pct: float = 12.0
    tail_max_loss_pct: float = 0.25
    step_size: float = 0.001
    gap_shocks: dict[str, float] = field(default_factory=lambda: dict(DEFAULT_GAP_SHOCKS))

    def __post_init__(self) -> None:
        if not (0 < self.normal_risk_pct <= self.max_risk_pct <= 15):
            raise ValueError("risk percentages must satisfy 0 < normal <= max <= 15")
        if not (1 <= self.max_leverage <= 10):
            raise ValueError("max_leverage must be in [1, 10]")
        if not (0 < self.min_stop_pct < self.max_stop_pct <= 100):
            raise ValueError("invalid stop bounds")
        if not (0 < self.tail_max_loss_pct <= 1.0):
            raise ValueError("tail_max_loss_pct must be a fraction in (0, 1]")
        if self.step_size <= 0:
            raise ValueError("step_size must be positive")


@dataclass(frozen=True)
class RiskContext:
    equity: float
    high_water_equity: float
    consecutive_losses: int = 0
    has_position: bool = False
    model_action: str | None = None
    model_confidence: float | None = None

    def __post_init__(self) -> None:
        if self.equity < 0 or self.high_water_equity < 0 or self.consecutive_losses < 0:
            raise ValueError("negative account/context values")
        # HWM can be computed by caller; tolerate equity above HWM by normalizing later.
        # Keep strict here only for obviously invalid values.
        if self.high_water_equity <= 0:
            raise ValueError("high_water_equity must be positive")


@dataclass(frozen=True)
class RiskDecision:
    allowed: bool
    reason: str
    quantity: float
    entry: float
    stop: float
    notional: float
    risk_usdt: float
    risk_pct: float
    leverage: float
    stress_loss_pct: float
    governor_state: str
    model_brake: str
    tail_capped: bool = False


class RiskKernel:
    """Single deterministic gate. No strategy code may bypass it."""

    def __init__(self, config: RiskConfig | None = None) -> None:
        self.config = config or RiskConfig()

    def evaluate(self, signal: TradeSignal, ctx: RiskContext) -> RiskDecision:
        c = self.config
        # 1. position discipline: a new entry is not an add; no averaging down
        if ctx.has_position:
            return self._deny(signal, ctx, "existing position: new entry blocked; use pyramid path", "BLOCKED_EXISTING_POSITION")
        # 2. stop distance contract (strategy technical stop must be in allowed band)
        stop_pct = signal.stop_distance / signal.reference_price * 100.0
        # floating-point boundary tolerance only (0.0001 percentage point);
        # a signal at 3.4999976% must not be rejected as "outside 3.5%".
        eps = 1e-4
        if not (c.min_stop_pct - eps <= stop_pct <= c.max_stop_pct + eps):
            return self._deny(signal, ctx, f"stop {stop_pct:.2f}% outside [{c.min_stop_pct}, {c.max_stop_pct}]", "BLOCKED_STOP_BOUNDS")
        # 3. model entry brake (risk-reducing only; never authorizes)
        brake = evaluate_entry_model_brake(ctx.model_action, ctx.model_confidence)
        if not brake["allow_entry"]:
            return self._deny(signal, ctx, brake["reason"], "BLOCKED_MODEL_ENTRY")
        # 4. equity-curve governor
        gov = evaluate_risk_governor(equity=ctx.equity, high_water_equity=ctx.high_water_equity,
                                     consecutive_losses=ctx.consecutive_losses,
                                     base_risk_pct=min(c.normal_risk_pct, c.max_risk_pct))
        if gov["state"] == "PAUSE_NEW_ENTRIES":
            return self._deny(signal, ctx, gov["reason"], gov["state"])
        risk_pct = min(c.max_risk_pct, gov["effective_risk_pct"] * brake["risk_fraction"])
        if risk_pct <= 0:
            return self._deny(signal, ctx, "effective risk is zero", "BLOCKED_ZERO_RISK")
        # 5. calculate raw size from risk budget
        entry = signal.reference_price
        stop = entry - signal.stop_distance if signal.side == Side.SHORT else entry + signal.stop_distance
        if stop <= 0:
            return self._deny(signal, ctx, "invalid computed stop", "BLOCKED_STOP")
        risk_usdt_budget = ctx.equity * risk_pct / 100.0
        qty_raw = risk_usdt_budget / signal.stop_distance
        step = c.step_size
        qty = floor(qty_raw / step + 1e-12) * step
        qty = round(qty, 10)
        if qty <= 0:
            return self._deny(signal, ctx, "quantity rounds to zero", "BLOCKED_QTY")
        # 6. leverage cap
        notional = qty * entry
        lev_cap_notional = ctx.equity * c.max_leverage
        if notional > lev_cap_notional:
            qty = round(floor((lev_cap_notional / entry) / step + 1e-12) * step, 10)
            notional = qty * entry
        if qty <= 0:
            return self._deny(signal, ctx, "leverage cap rounds to zero", "BLOCKED_LEVERAGE")
        # 7. tail-risk gap cap: hard notional cap, not a prediction
        gap = c.gap_shocks.get(signal.symbol.upper())
        if gap is None:
            return self._deny(signal, ctx, "no gap assumption for symbol; fail closed", "BLOCKED_NO_GAP_ASSUMPTION")
        tail = evaluate_tail_risk(notional=notional, equity=ctx.equity, gap_pct=gap,
                                  max_loss_pct=c.tail_max_loss_pct)
        tail_capped = False
        if not tail["allowed"]:
            cap_qty = floor((tail["max_notional"] / entry) / step + 1e-12) * step
            qty = round(cap_qty, 10)
            notional = qty * entry
            tail_capped = True
            if qty <= 0:
                return self._deny(signal, ctx, tail["reason"], "BLOCKED_TAIL")
            tail = evaluate_tail_risk(notional=notional, equity=ctx.equity, gap_pct=gap,
                                      max_loss_pct=c.tail_max_loss_pct)
        risk_usdt = qty * signal.stop_distance
        actual_leverage = notional / ctx.equity if ctx.equity > 0 else 0.0
        actual_risk_pct = risk_usdt / ctx.equity * 100.0 if ctx.equity > 0 else 0.0
        if actual_leverage > c.max_leverage + 1e-9:
            return self._deny(signal, ctx, "leverage exceeds hard cap", "BLOCKED_LEVERAGE")
        reason = "risk kernel allow"
        if tail_capped:
            reason += f"; tail-gap cap applied ({gap*100:.0f}% shock)"
        return RiskDecision(True, reason, round(qty, 10), entry, round(stop, 2), round(notional, 2),
                            round(risk_usdt, 2), round(actual_risk_pct, 2), round(actual_leverage, 3),
                            tail["stress_loss_pct"], gov["state"], brake["reason"], tail_capped)

    def _deny(self, signal: TradeSignal, ctx: RiskContext, reason: str, state: str) -> RiskDecision:
        return RiskDecision(False, reason, 0.0, signal.reference_price, 0.0, 0.0, 0.0, 0.0, 0.0, 0.0, state, state)

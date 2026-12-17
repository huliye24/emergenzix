"""Portfolio-level risk kernel for the EMX kernel.

Enforces across modules:
- one active module at a time (4h priority when flat signals conflict is caller's job);
- no second module entry while a position is open;
- 4h position -> only 4h additions; 15m position -> only 15m additions;
- combined tail gap loss <= 25% equity;
- combined hard-stop risk <= 15% equity; 15m hard-stop risk <= 10%;
- combined leverage <= 10x;
- unknown symbol / invalid inputs fail closed.

Pure function; no legacy accounts, no orders, no model calls.
"""
from __future__ import annotations

from dataclasses import dataclass, field
from typing import Any

from emergenzix_api.risk_governor import evaluate_risk_governor
from emergenzix_api.tail_risk import DEFAULT_GAP_SHOCKS

MODULES = ("4H_V3", "15M_SCALP", "5M_SCALP")


@dataclass(frozen=True)
class PositionSnapshot:
    module: str
    side: str
    qty: float
    avg: float
    stop: float
    notional: float
    risk_pct: float
    entry_price: float = 0.0

    def __post_init__(self) -> None:
        if self.module not in MODULES:
            raise ValueError("unknown module")
        if self.side not in ("LONG", "SHORT"):
            raise ValueError("invalid side")
        if self.qty < 0 or self.notional < 0 or self.risk_pct < 0:
            raise ValueError("negative position values")


@dataclass(frozen=True)
class PortfolioRiskConfig:
    max_total_risk_pct: float = 15.0
    max_4h_risk_pct: float = 8.0
    max_scalp_risk_pct: float = 10.0
    max_5m_risk_pct: float = 5.0
    max_leverage: float = 10.0
    tail_max_loss_pct: float = 0.25
    gap_shocks: dict[str, float] = field(default_factory=lambda: dict(DEFAULT_GAP_SHOCKS))

    def __post_init__(self) -> None:
        if not (0 < self.max_4h_risk_pct <= self.max_total_risk_pct <= 15):
            raise ValueError("4h cap must satisfy 0 < 4h <= total <= 15%")
        if not (0 < self.max_scalp_risk_pct <= self.max_total_risk_pct <= 15):
            raise ValueError("risk caps must satisfy 0 < 15m <= total <= 15%")
        if not (0 < self.max_5m_risk_pct <= self.max_total_risk_pct <= 15):
            raise ValueError("5m cap must satisfy 0 < 5m <= total <= 15%")
        if not (1 <= self.max_leverage <= 10):
            raise ValueError("max leverage must be in [1, 10]")
        if not (0 < self.tail_max_loss_pct <= 1):
            raise ValueError("tail loss must be fraction in (0, 1]")


@dataclass(frozen=True)
class PortfolioPermit:
    allowed: bool
    reason: str
    active_modules: tuple[str, ...]
    allowed_modules: tuple[str, ...]
    pending_module: str | None
    pending_allowed: bool
    total_risk_pct: float
    total_notional: float
    tail_stress_pct: float
    max_new_notional: float
    governor_state: str
    governor_risk_multiplier: float


def evaluate_portfolio_risk(
    *,
    symbol: str,
    equity: float,
    high_water_equity: float,
    consecutive_losses: int = 0,
    positions: tuple[PositionSnapshot, ...] = (),
    pending_module: str | None = None,
    config: PortfolioRiskConfig | None = None,
) -> PortfolioPermit:
    c = config or PortfolioRiskConfig()
    base = dict(active_modules=(), allowed_modules=(), pending_module=pending_module,
                pending_allowed=False, total_risk_pct=0.0, total_notional=0.0,
                tail_stress_pct=0.0, max_new_notional=0.0, governor_state="UNKNOWN",
                governor_risk_multiplier=0.0)
    if equity <= 0 or high_water_equity <= 0 or symbol.upper() not in c.gap_shocks:
        return PortfolioPermit(False, "invalid account/symbol gap assumption; fail closed", **base)
    if pending_module is not None and pending_module not in MODULES:
        return PortfolioPermit(False, "unknown pending module", **base)
    active = tuple(sorted({p.module for p in positions}))
    total_risk = sum(p.risk_pct for p in positions)
    total_notional = sum(p.notional for p in positions)
    gap = c.gap_shocks[symbol.upper()]
    tail_stress = total_notional * gap / equity * 100.0
    gov = evaluate_risk_governor(equity=equity, high_water_equity=high_water_equity,
                                 consecutive_losses=consecutive_losses, base_risk_pct=8.0)
    if len(active) > 1:
        return PortfolioPermit(False, "multiple modules open; flatten before new entries", active, (), pending_module, False,
                               round(total_risk, 2), round(total_notional, 2), round(tail_stress, 2), 0.0,
                               gov["state"], gov["risk_multiplier"])
    allowed = active if active else MODULES
    if pending_module is not None:
        if active and pending_module not in active:
            return PortfolioPermit(False, f"active module {active[0]} blocks {pending_module}", active, allowed,
                                   pending_module, False, round(total_risk, 2), round(total_notional, 2),
                                   round(tail_stress, 2), 0.0, gov["state"], gov["risk_multiplier"])
        if pending_module not in allowed:
            return PortfolioPermit(False, "module not allowed", active, allowed, pending_module, False,
                                   round(total_risk, 2), round(total_notional, 2), round(tail_stress, 2),
                                   0.0, gov["state"], gov["risk_multiplier"])
    if total_risk > c.max_total_risk_pct + 1e-9:
        return PortfolioPermit(False, "total hard-stop risk exceeds 15%", active, allowed, pending_module, False,
                               round(total_risk, 2), round(total_notional, 2), round(tail_stress, 2), 0.0,
                               gov["state"], gov["risk_multiplier"])
    risk_4h = sum(p.risk_pct for p in positions if p.module == "4H_V3")
    if risk_4h > c.max_4h_risk_pct + 1e-9:
        return PortfolioPermit(False, "4h hard-stop risk exceeds 8%", active, allowed, pending_module, False,
                               round(risk_4h, 2), round(total_notional, 2), round(tail_stress, 2), 0.0,
                               gov["state"], gov["risk_multiplier"])
    scalp_risk = sum(p.risk_pct for p in positions if p.module == "15M_SCALP")
    if scalp_risk > c.max_scalp_risk_pct + 1e-9:
        return PortfolioPermit(False, "15m hard-stop risk exceeds 10%", active, allowed, pending_module, False,
                               round(scalp_risk, 2), round(total_notional, 2), round(tail_stress, 2), 0.0,
                               gov["state"], gov["risk_multiplier"])
    risk_5m = sum(p.risk_pct for p in positions if p.module == "5M_SCALP")
    if risk_5m > c.max_5m_risk_pct + 1e-9:
        return PortfolioPermit(False, "5m hard-stop risk exceeds 5%", active, allowed, pending_module, False,
                               round(risk_5m, 2), round(total_notional, 2), round(tail_stress, 2), 0.0,
                               gov["state"], gov["risk_multiplier"])
    tail_cap = equity * c.tail_max_loss_pct / gap
    lev_cap = equity * c.max_leverage
    max_new = max(0.0, min(tail_cap, lev_cap) - total_notional)
    if tail_stress > c.tail_max_loss_pct * 100.0 + 1e-9:
        return PortfolioPermit(False, "combined tail-gap loss exceeds 25%", active, allowed, pending_module, False,
                               round(total_risk, 2), round(total_notional, 2), round(tail_stress, 2), 0.0,
                               gov["state"], gov["risk_multiplier"])
    pending_allowed = False if pending_module is None else (pending_module in allowed)
    if pending_module is not None and gov["state"] == "PAUSE_NEW_ENTRIES":
        return PortfolioPermit(False, "equity governor pauses new entries", active, allowed, pending_module, False,
                               round(total_risk, 2), round(total_notional, 2), round(tail_stress, 2),
                               round(max_new, 2), gov["state"], gov["risk_multiplier"])
    reason = "portfolio allow"
    if active:
        reason += f"; active module {active[0]}"
    elif pending_module is not None:
        reason += f"; pending module {pending_module}"
    return PortfolioPermit(True, reason, active, allowed, pending_module, pending_allowed,
                           round(total_risk, 2), round(total_notional, 2), round(tail_stress, 2),
                           round(max_new, 2), gov["state"], gov["risk_multiplier"])

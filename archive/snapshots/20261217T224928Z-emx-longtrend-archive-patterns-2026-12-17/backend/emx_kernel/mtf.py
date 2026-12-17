"""Shared multi-timeframe portfolio account and priority router.

v1 contract:
- one event-sourced portfolio account with one equity/one open risk position;
- analysis may exist for 4h/15m/5m in both directions;
- execution priority: 4H_V3 > 15M_SCALP > 5M_SCALP;
- when a position is open, only the same module may add; a lower module is
  blocked; a higher-priority signal waits for flat (no conflicting risk);
- combined risk/tail/leverage/governor checks reuse the portfolio risk kernel.

This module is the accounting/router core only. Existing engines must emit into
it in the next integration step; no live order code here.
"""
from __future__ import annotations

from dataclasses import dataclass
from typing import Any, Mapping

from emergenzix_api.risk_kernel import Side  # noqa: F401
from .ledger import EventLedger, LedgerError
from .portfolio import PortfolioRiskConfig, PositionSnapshot, evaluate_portfolio_risk

PRIORITY = ("4H_V3", "15M_SCALP", "5M_SCALP")


@dataclass
class PortfolioState:
    initial_equity: float = 0.0
    realized: float = 0.0
    unrealized: float = 0.0
    equity: float = 0.0
    high_water: float = 0.0
    symbol: str = "BTCUSDT"
    active_module: str | None = None
    side: str | None = None
    qty: float = 0.0
    avg: float = 0.0
    stop: float = 0.0
    entry_price: float = 0.0
    initial_qty: float = 0.0
    initial_stop_distance: float = 0.0
    batches: int = 0
    last_price: float = 0.0
    halted: bool = False
    consecutive_losses: int = 0
    last_ts: int = 0


def _unrealized(s: PortfolioState, price: float) -> float:
    if not s.side or s.qty <= 0:
        return 0.0
    return s.qty * (s.avg - price) if s.side == "SHORT" else s.qty * (price - s.avg)


def _flat(s: PortfolioState) -> PortfolioState:
    s.active_module = None
    s.side = None
    s.qty = 0.0
    s.avg = 0.0
    s.stop = 0.0
    s.entry_price = 0.0
    s.initial_qty = 0.0
    s.initial_stop_distance = 0.0
    s.batches = 0
    s.unrealized = 0.0
    s.equity = s.initial_equity + s.realized
    return s


def apply_event(s: PortfolioState, event: dict[str, Any]) -> PortfolioState:
    k = event["kind"]
    p = event["payload"]
    ts = int(event["ts"])
    if k == "PF_OPENED":
        eq = float(p["equity"])
        return PortfolioState(initial_equity=eq, equity=eq, high_water=eq,
                              symbol=p.get("symbol", "BTCUSDT"), last_ts=ts)
    if k == "PF_OPEN":
        if s.qty > 0:
            raise LedgerError("cannot open a second portfolio position")
        price = float(p["price"])
        s.active_module = p["module"]
        s.side = p["side"]
        s.qty = float(p["qty"])
        s.avg = price
        s.entry_price = price
        s.initial_qty = s.qty
        s.stop = float(p["stop"])
        s.initial_stop_distance = abs(s.stop - price)
        s.batches = 1
        s.last_price = price
        s.realized += -float(p.get("fee", 0.0))
        s.equity = s.initial_equity + s.realized
        s.high_water = max(s.high_water, s.equity)
        s.last_ts = ts
        return s
    if k == "PF_ADD":
        if s.qty <= 0 or p.get("module") != s.active_module:
            raise LedgerError("add module does not match active position")
        qty = float(p["qty"])
        price = float(p["price"])
        new_qty = round(s.qty + qty, 10)
        s.avg = (s.qty * s.avg + qty * price) / new_qty
        s.qty = new_qty
        s.batches += 1
        s.stop = float(p["stop"])
        s.last_price = price
        s.realized += -float(p.get("fee", 0.0))
        s.unrealized = _unrealized(s, price)
        s.equity = s.initial_equity + s.realized + s.unrealized
        s.high_water = max(s.high_water, s.equity)
        s.last_ts = ts
        return s
    if k == "PF_REDUCE":
        if s.qty <= 0:
            raise LedgerError("no position to reduce")
        qty = float(p["qty"])
        price = float(p["price"])
        pnl = qty * (s.avg - price) if s.side == "SHORT" else qty * (price - s.avg)
        s.realized += pnl - float(p.get("fee", 0.0))
        s.qty = round(s.qty - qty, 10)
        s.stop = float(p.get("new_stop", s.stop))
        s.last_price = price
        if s.qty <= 1e-12:
            _flat(s)
        else:
            s.unrealized = _unrealized(s, price)
            s.equity = s.initial_equity + s.realized + s.unrealized
            s.high_water = max(s.high_water, s.equity)
        s.last_ts = ts
        return s
    if k == "PF_CLOSE":
        if s.qty <= 0:
            raise LedgerError("no position to close")
        price = float(p["price"])
        pnl = s.qty * (s.avg - price) if s.side == "SHORT" else s.qty * (price - s.avg)
        net = pnl - float(p.get("fee", 0.0))
        s.realized += net
        s.consecutive_losses = 0 if net >= 0 else s.consecutive_losses + 1
        _flat(s)
        s.last_price = price
        s.last_ts = ts
        return s
    if k == "PF_MARK":
        s.last_price = float(p["price"])
        s.unrealized = _unrealized(s, s.last_price)
        s.equity = s.initial_equity + s.realized + s.unrealized
        s.high_water = max(s.high_water, s.equity)
        s.last_ts = ts
        return s
    if k == "PF_STOP":
        s.stop = float(p["new_stop"])
        s.last_ts = ts
        return s
    if k == "PF_HALT":
        s.halted = True
        s.last_ts = ts
        return s
    raise LedgerError(f"unknown portfolio event kind: {k}")


class PortfolioLedger:
    def __init__(self, ledger: EventLedger, *, symbol: str = "BTCUSDT",
                 initial_equity: float = 1000.0, start_ts: int = 0) -> None:
        self.ledger = ledger
        self.symbol = symbol
        self.state = PortfolioState()
        if not ledger.events:
            self._emit(start_ts, "PF_OPENED", {"equity": initial_equity, "symbol": symbol})
        self.state = self._replay()

    def _replay(self) -> PortfolioState:
        self.ledger.verify()
        s = PortfolioState()
        for e in self.ledger.events:
            s = apply_event(s, e.as_dict())
        return s

    def _emit(self, ts: int, kind: str, payload: dict[str, Any]) -> None:
        e = self.ledger.append(ts=ts, kind=kind, payload=payload)
        self.state = apply_event(self.state, e.as_dict())

    def open_position(self, ts: int, *, module: str, side: str, qty: float, price: float,
                      stop: float, fee: float = 0.0) -> None:
        if module not in PRIORITY or side not in ("LONG", "SHORT") or qty <= 0 or price <= 0:
            raise LedgerError("invalid portfolio open")
        self._emit(ts, "PF_OPEN", {"module": module, "side": side, "qty": qty,
                                   "price": price, "stop": stop, "fee": fee})

    def add_position(self, ts: int, *, module: str, qty: float, price: float,
                     stop: float, fee: float = 0.0) -> None:
        self._emit(ts, "PF_ADD", {"module": module, "qty": qty, "price": price,
                                  "stop": stop, "fee": fee})

    def reduce_position(self, ts: int, *, qty: float, price: float, fee: float = 0.0,
                        new_stop: float | None = None, reason: str = "") -> None:
        self._emit(ts, "PF_REDUCE", {"qty": qty, "price": price, "fee": fee,
                                     "new_stop": new_stop if new_stop is not None else self.state.stop,
                                     "reason": reason})

    def close_position(self, ts: int, *, price: float, fee: float = 0.0, reason: str = "") -> None:
        self._emit(ts, "PF_CLOSE", {"price": price, "fee": fee, "reason": reason})

    def mark(self, ts: int, price: float) -> None:
        self._emit(ts, "PF_MARK", {"price": price})

    def move_stop(self, ts: int, new_stop: float) -> None:
        if self.state.qty <= 0:
            raise LedgerError("no position")
        if self.state.side == "SHORT" and new_stop > self.state.stop:
            raise LedgerError("short stop may only tighten")
        if self.state.side == "LONG" and new_stop < self.state.stop:
            raise LedgerError("long stop may only tighten")
        self._emit(ts, "PF_STOP", {"new_stop": new_stop})

    def halt(self, ts: int, reason: str = "") -> None:
        self._emit(ts, "PF_HALT", {"reason": reason})


@dataclass(frozen=True)
class SignalIntent:
    module: str
    side: str
    reference_price: float
    stop_distance: float
    planned_risk_pct: float = 0.0
    setup: str = ""

    def __post_init__(self) -> None:
        if self.module not in PRIORITY:
            raise ValueError("unknown module")
        if self.side not in ("LONG", "SHORT"):
            raise ValueError("invalid side")
        if self.reference_price <= 0 or self.stop_distance <= 0 or self.planned_risk_pct < 0:
            raise ValueError("invalid candidate numbers")


@dataclass(frozen=True)
class RouteDecision:
    allowed: bool
    module: str | None
    action: str
    reason: str
    active_module: str | None
    priority: tuple[str, ...]
    current_risk_pct: float
    planned_risk_pct: float


def _snapshot(state: PortfolioState) -> PositionSnapshot | None:
    if state.qty <= 0 or state.active_module is None:
        return None
    risk_pct = state.qty * abs(state.stop - state.avg) / state.equity * 100.0 if state.equity > 0 else 100.0
    notional = state.qty * (state.last_price or state.avg)
    return PositionSnapshot(module=state.active_module, side=state.side or "LONG",
                            qty=state.qty, avg=state.avg, stop=state.stop,
                            notional=notional, risk_pct=risk_pct)


def route_entry(state: PortfolioState, intents: Mapping[str, SignalIntent], *,
                symbol: str, config: PortfolioRiskConfig | None = None) -> RouteDecision:
    c = config or PortfolioRiskConfig()
    active = state.active_module if state.qty > 0 else None
    current_risk = 0.0
    if active:
        current_risk = state.qty * abs(state.stop - state.avg) / state.equity * 100.0
    higher = []
    if active:
        ai = PRIORITY.index(active)
        higher = [m for m in PRIORITY[:ai] if m in intents]

    def deny(reason: str, mod: str | None = None) -> RouteDecision:
        return RouteDecision(False, mod, "NONE", reason, active, PRIORITY,
                             round(current_risk, 2), round(intents.get(mod or "", SignalIntent(
                                 module=PRIORITY[0], side="LONG", reference_price=1, stop_distance=1)).planned_risk_pct, 2)
                             if mod and mod in intents else 0.0)

    if active:
        if higher:
            return deny("higher-priority signal waits for flat; no new conflicting risk", higher[0])
        if active not in intents:
            return deny("active module blocks lower modules", active)
        cand = intents[active]
        action = "ADD"
        positions = (_snapshot(state),) if _snapshot(state) else ()
    else:
        if not intents:
            return RouteDecision(False, None, "NONE", "no signal", None, PRIORITY, 0.0, 0.0)
        cand = next((intents[m] for m in PRIORITY if m in intents), None)
        if cand is None:
            return RouteDecision(False, None, "NONE", "no priority module signal", None, PRIORITY, 0.0, 0.0)
        action = "OPEN"
        positions = ()

    # module and total risk caps (current + planned; the router does not size)
    module_cap = {"4H_V3": c.max_4h_risk_pct, "15M_SCALP": c.max_scalp_risk_pct,
                  "5M_SCALP": c.max_5m_risk_pct}[cand.module]
    module_current = sum(p.risk_pct for p in positions if p.module == cand.module)
    total_planned = current_risk + cand.planned_risk_pct
    if module_current + cand.planned_risk_pct > module_cap + 1e-9:
        return RouteDecision(False, cand.module, action, "module risk cap exceeded", active, PRIORITY,
                             round(current_risk, 2), round(cand.planned_risk_pct, 2))
    if total_planned > c.max_total_risk_pct + 1e-9:
        return RouteDecision(False, cand.module, action, "total risk cap exceeded", active, PRIORITY,
                             round(current_risk, 2), round(cand.planned_risk_pct, 2))
    permit = evaluate_portfolio_risk(symbol=symbol, equity=state.equity,
                                     high_water_equity=state.high_water,
                                     consecutive_losses=state.consecutive_losses,
                                     positions=positions, pending_module=cand.module, config=c)
    if not permit.allowed:
        return RouteDecision(False, cand.module, action, permit.reason, active, PRIORITY,
                             round(current_risk, 2), round(cand.planned_risk_pct, 2))
    return RouteDecision(True, cand.module, action, permit.reason, active, PRIORITY,
                         round(current_risk, 2), round(cand.planned_risk_pct, 2))

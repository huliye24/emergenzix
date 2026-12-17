"""Deterministic, event-sourced paper engine (kernel slice 2: TP + trailing)."""
from __future__ import annotations

from dataclasses import dataclass
from typing import Any

from emergenzix_api.risk_kernel import RiskConfig, RiskContext, RiskDecision, RiskKernel, TradeSignal
from emergenzix_api.fourh_exit import tp_targets, trailing_stop_4h

from .ledger import EventLedger, LedgerError


@dataclass
class PaperState:
    initial_equity: float = 0.0
    realized: float = 0.0
    unrealized: float = 0.0
    equity: float = 0.0
    high_water: float = 0.0
    side: str | None = None
    qty: float = 0.0
    avg: float = 0.0
    stop: float = 0.0
    last_price: float = 0.0
    pending: dict[str, Any] | None = None
    halted: bool = False
    consecutive_losses: int = 0
    last_ts: int = 0
    entry_price: float = 0.0
    initial_qty: float = 0.0
    initial_stop_distance: float = 0.0
    extreme: float = 0.0
    tp1_done: bool = False
    tp2_done: bool = False
    tp4_done: bool = False
    trailing_active: bool = False


def _unrealized(s: PaperState, price: float) -> float:
    if not s.side or s.qty <= 0:
        return 0.0
    return s.qty * (s.avg - price) if s.side == "SHORT" else s.qty * (price - s.avg)


def _flat(s: PaperState) -> PaperState:
    s.side = None
    s.qty = 0.0
    s.avg = 0.0
    s.stop = 0.0
    s.unrealized = 0.0
    s.pending = None
    s.initial_qty = 0.0
    s.initial_stop_distance = 0.0
    s.extreme = 0.0
    s.tp1_done = False
    s.tp2_done = False
    s.tp4_done = False
    s.trailing_active = False
    s.equity = s.initial_equity + s.realized
    return s


def apply_event(s: PaperState, event: dict[str, Any]) -> PaperState:
    kind = event["kind"]
    p = event["payload"]
    ts = int(event["ts"])
    if kind == "ACCOUNT_OPENED":
        eq = float(p["equity"])
        return PaperState(initial_equity=eq, equity=eq, high_water=eq, last_ts=ts)
    if kind == "SIGNAL":
        s.last_ts = ts
        return s
    if kind == "RISK_DECISION":
        s.last_ts = ts
        s.pending = ({"side": p["side"], "qty": float(p["qty"]),
                      "stop_distance": float(p["stop_distance"])}
                     if p.get("allowed") else None)
        return s
    if kind == "ENTRY_FILLED":
        price = float(p["price"])
        s.side = p["side"]
        s.qty = float(p["qty"])
        s.avg = price
        s.entry_price = price
        s.stop = float(p["stop"])
        s.initial_qty = s.qty
        s.initial_stop_distance = abs(s.stop - price)
        s.extreme = price
        s.tp1_done = s.tp2_done = s.tp4_done = False
        s.trailing_active = False
        s.pending = None
        s.realized += -float(p.get("fee", 0.0))
        s.unrealized = 0.0
        s.equity = s.initial_equity + s.realized
        s.last_price = price
        s.last_ts = ts
        return s
    if kind == "MARK":
        s.last_price = float(p["price"])
        if s.side and s.qty > 0:
            hi = float(p.get("high", s.last_price))
            lo = float(p.get("low", s.last_price))
            s.extreme = min(s.extreme, lo) if s.side == "SHORT" else max(s.extreme, hi)
        s.unrealized = _unrealized(s, s.last_price)
        s.equity = s.initial_equity + s.realized + s.unrealized
        s.high_water = max(s.high_water, s.equity)
        s.last_ts = ts
        return s
    if kind == "PARTIAL_EXIT":
        qty = float(p["qty"])
        price = float(p["price"])
        s.realized += float(p["pnl"]) - float(p.get("fee", 0.0))
        s.qty = round(s.qty - qty, 10)
        s.stop = float(p["new_stop"])
        reason = p.get("reason", "")
        if reason == "TP1":
            s.tp1_done = True
        elif reason == "TP2":
            s.tp2_done = True
            s.trailing_active = True
        elif reason == "TP4":
            s.tp4_done = True
        s.last_price = price
        if s.qty <= 1e-12:
            _flat(s)
        else:
            s.unrealized = _unrealized(s, price)
            s.equity = s.initial_equity + s.realized + s.unrealized
            s.high_water = max(s.high_water, s.equity)
        s.last_ts = ts
        return s
    if kind == "TRAIL_STOP":
        s.stop = float(p["new_stop"])
        s.last_ts = ts
        return s
    if kind == "STOP_FILLED":
        pnl = float(p["pnl"]) - float(p.get("fee", 0.0))
        s.realized += pnl
        s.last_price = float(p["price"])
        s.consecutive_losses = 0 if pnl >= 0 else s.consecutive_losses + 1
        _flat(s)
        s.last_ts = ts
        s.last_price = float(p["price"])
        return s
    if kind == "KILL_SWITCH":
        s.halted = True
        s.pending = None
        s.last_ts = ts
        return s
    raise LedgerError(f"unknown event kind: {kind}")


class PaperEngine:
    """New-object engine. No legacy account JSON, no exchange, no model call."""

    def __init__(self, ledger: EventLedger, *, symbol: str = "BTCUSDT", initial_equity: float = 1000.0,
                 risk_config: RiskConfig | None = None, fee_bps: float = 7.0, start_ts: int = 0) -> None:
        self.ledger = ledger
        self.symbol = symbol
        self.risk = RiskKernel(risk_config or RiskConfig())
        self.fee_bps = fee_bps
        self.state = PaperState()
        if not ledger.events:
            self._emit(start_ts, "ACCOUNT_OPENED", {"equity": initial_equity, "symbol": symbol})
        self.state = self._replay()

    def _replay(self) -> PaperState:
        self.ledger.verify()
        s = PaperState()
        for e in self.ledger.events:
            s = apply_event(s, e.as_dict())
        return s

    def _emit(self, ts: int, kind: str, payload: dict[str, Any]) -> None:
        e = self.ledger.append(ts=ts, kind=kind, payload=payload)
        self.state = apply_event(self.state, e.as_dict())

    @property
    def step(self) -> float:
        return self.risk.config.step_size

    def _floor_qty(self, qty: float) -> float:
        return round((int(qty / self.step + 1e-9)) * self.step, 10)

    def kill(self, ts: int, reason: str) -> None:
        self._emit(ts, "KILL_SWITCH", {"reason": reason})

    def _fee(self, notional: float) -> float:
        return round(abs(notional) * self.fee_bps / 10000.0, 8)

    def _tighten(self, side: str, current: float, candidate: float) -> float:
        if side == "SHORT":
            return min(current, candidate)
        return max(current, candidate)

    def _partial(self, ts: int, bar: dict[str, Any], reason: str, target: float) -> None:
        s = self.state
        if not s.side or s.qty <= 0:
            return
        if reason in ("TP1", "TP2"):
            qty = self._floor_qty(s.initial_qty / 3.0)
        else:
            qty = self._floor_qty(s.qty / 2.0)
        qty = min(qty, s.qty)
        if qty <= 0:
            return
        fill = min(float(bar["open"]), target) if s.side == "SHORT" else max(float(bar["open"]), target)
        pnl = qty * (s.avg - fill) if s.side == "SHORT" else qty * (fill - s.avg)
        fee = self._fee(fill * qty)
        new_stop = s.stop
        if reason == "TP1":
            new_stop = self._tighten(s.side, s.stop, s.entry_price)
        elif reason == "TP2":
            tp1_target = s.entry_price - s.initial_stop_distance if s.side == "SHORT" else s.entry_price + s.initial_stop_distance
            new_stop = self._tighten(s.side, s.stop, tp1_target)
        self._emit(ts, "PARTIAL_EXIT", {"reason": reason, "price": fill, "qty": qty,
                                        "pnl": round(pnl, 8), "fee": fee,
                                        "new_stop": round(new_stop, 8)})

    def on_bar(self, bar: dict[str, Any], signal: TradeSignal | None = None,
               model_action: str | None = None, model_confidence: float | None = None) -> dict[str, Any]:
        """Process one bar. Signals are evaluated at close and filled next open."""
        ts = int(bar["ts"])
        # 1. pending entry fills at this bar open
        if self.state.pending and not self.state.halted:
            p = self.state.pending
            fill = float(bar["open"])
            stop = fill + p["stop_distance"] if p["side"] == "SHORT" else fill - p["stop_distance"]
            fee = self._fee(fill * p["qty"])
            self._emit(ts, "ENTRY_FILLED", {"side": p["side"], "qty": p["qty"], "price": fill,
                                            "stop": round(stop, 8), "fee": fee})
        # 2. stop check: hard stop first, gap-aware
        stopped = False
        if self.state.side and self.state.qty > 0:
            stop = self.state.stop
            hi, lo, op = float(bar["high"]), float(bar["low"]), float(bar["open"])
            hit = (self.state.side == "SHORT" and hi >= stop) or (self.state.side == "LONG" and lo <= stop)
            if hit:
                fill = max(op, stop) if self.state.side == "SHORT" else min(op, stop)
                pnl = self.state.qty * (self.state.avg - fill) if self.state.side == "SHORT" else self.state.qty * (fill - self.state.avg)
                fee = self._fee(fill * self.state.qty)
                self._emit(ts, "STOP_FILLED", {"price": fill, "qty": self.state.qty,
                                                "pnl": round(pnl, 8), "fee": fee, "reason": "hard stop"})
                stopped = True
        # 3. TP partials (only if still open; fixed order TP1 -> TP2 -> TP4)
        if not stopped and self.state.side and self.state.qty > 0:
            s = self.state
            side = s.side.lower()
            initial_stop = s.entry_price + s.initial_stop_distance if s.side == "SHORT" else s.entry_price - s.initial_stop_distance
            levels = tp_targets(side, s.entry_price, initial_stop) or {}
            hi, lo = float(bar["high"]), float(bar["low"])
            for reason in ("TP1", "TP2", "TP4"):
                if reason == "TP1" and s.tp1_done:
                    continue
                if reason == "TP2" and s.tp2_done:
                    continue
                if reason == "TP4" and s.tp4_done:
                    continue
                target = float(levels.get(reason.lower(), 0.0))
                if target <= 0:
                    continue
                hit = lo <= target if s.side == "SHORT" else hi >= target
                if hit:
                    self._partial(ts, bar, reason, target)
        # 4. mark + extreme update
        self._emit(ts, "MARK", {"price": float(bar["close"]), "high": float(bar["high"]),
                                "low": float(bar["low"]), "atr": float(bar.get("atr") or 0.0)})
        # 5. trailing stop after TP2; apply at bar close for next bar (no same-bar trigger)
        s = self.state
        if s.trailing_active and s.side and s.qty > 0:
            atr = float(bar.get("atr") or 0.0)
            if atr > 0:
                tr = trailing_stop_4h(side=s.side.lower(), current_stop=s.stop,
                                      extreme_price=s.extreme, atr4h=atr,
                                      tp2_done=True)
                if tr["changed"]:
                    self._emit(ts, "TRAIL_STOP", {"old_stop": tr["old_stop"],
                                                   "candidate": tr["candidate"],
                                                   "new_stop": tr["new_stop"]})
        # 6. new signal at close, only if flat, not halted
        if signal is not None and not self.state.halted and self.state.qty <= 0 and self.state.pending is None:
            self._emit(ts, "SIGNAL", {"symbol": signal.symbol, "module": signal.module.value,
                                      "permission": signal.permission.value, "side": signal.side.value,
                                      "reference_price": signal.reference_price,
                                      "stop_distance": signal.stop_distance})
            ctx = RiskContext(equity=self.state.equity, high_water_equity=self.state.high_water,
                              consecutive_losses=self.state.consecutive_losses,
                              has_position=self.state.qty > 0, model_action=model_action,
                              model_confidence=model_confidence)
            dec: RiskDecision = self.risk.evaluate(signal, ctx)
            self._emit(ts, "RISK_DECISION", {
                "allowed": dec.allowed, "reason": dec.reason, "side": signal.side.value,
                "qty": dec.quantity, "stop_distance": signal.stop_distance, "stop": dec.stop,
                "notional": dec.notional, "risk_usdt": dec.risk_usdt, "risk_pct": dec.risk_pct,
                "leverage": dec.leverage, "stress_loss_pct": dec.stress_loss_pct,
                "governor_state": dec.governor_state, "model_brake": dec.model_brake,
                "tail_capped": dec.tail_capped,
            })
        return {"ts": ts, "equity": round(self.state.equity, 2), "qty": self.state.qty,
                "side": self.state.side, "halted": self.state.halted, "stop": self.state.stop,
                "events": len(self.ledger.events), "ledger_hash": self.ledger.last_hash}

"""Deterministic, event-sourced paper engine (first kernel slice)."""
from __future__ import annotations

from dataclasses import dataclass
from typing import Any

from emergenzix_api.risk_kernel import RiskConfig, RiskContext, RiskDecision, RiskKernel, Side, TradeSignal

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


def _unrealized(s: PaperState, price: float) -> float:
    if not s.side or s.qty <= 0:
        return 0.0
    return s.qty * (s.avg - price) if s.side == "SHORT" else s.qty * (price - s.avg)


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
        s.side = p["side"]
        s.qty = float(p["qty"])
        s.avg = float(p["price"])
        s.stop = float(p["stop"])
        s.pending = None
        s.realized += -float(p.get("fee", 0.0))
        s.unrealized = 0.0
        s.equity = s.initial_equity + s.realized
        s.last_price = float(p["price"])
        s.last_ts = ts
        return s
    if kind == "MARK":
        s.last_price = float(p["price"])
        s.unrealized = _unrealized(s, s.last_price)
        s.equity = s.initial_equity + s.realized + s.unrealized
        s.high_water = max(s.high_water, s.equity)
        s.last_ts = ts
        return s
    if kind == "STOP_FILLED":
        pnl = float(p["pnl"]) - float(p.get("fee", 0.0))
        s.realized += pnl
        s.qty = 0.0
        s.side = None
        s.avg = 0.0
        s.stop = 0.0
        s.unrealized = 0.0
        s.equity = s.initial_equity + s.realized
        s.pending = None
        s.consecutive_losses = 0 if pnl >= 0 else s.consecutive_losses + 1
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

    def kill(self, ts: int, reason: str) -> None:
        self._emit(ts, "KILL_SWITCH", {"reason": reason})

    def _fee(self, notional: float) -> float:
        return round(abs(notional) * self.fee_bps / 10000.0, 8)

    def on_bar(self, bar: dict[str, Any], signal: TradeSignal | None = None,
               model_action: str | None = None, model_confidence: float | None = None) -> dict[str, Any]:
        """Process one bar. A signal is evaluated at this bar's close and filled next open."""
        ts = int(bar["ts"])
        # 1. pending entry fills at this bar open
        if self.state.pending and not self.state.halted:
            p = self.state.pending
            fill = float(bar["open"])
            stop = fill + p["stop_distance"] if p["side"] == "SHORT" else fill - p["stop_distance"]
            fee = self._fee(fill * p["qty"])
            self._emit(ts, "ENTRY_FILLED", {"side": p["side"], "qty": p["qty"], "price": fill,
                                            "stop": round(stop, 8), "fee": fee})
        # 2. stop check after fill / existing position; gap-aware fill if bar opens beyond stop
        if self.state.side and self.state.qty > 0:
            stop = self.state.stop
            hit = (self.state.side == "SHORT" and float(bar["high"]) >= stop) or (
                self.state.side == "LONG" and float(bar["low"]) <= stop)
            if hit:
                fill = stop
                if self.state.side == "SHORT":
                    fill = max(float(bar["open"]), stop)
                else:
                    fill = min(float(bar["open"]), stop)
                pnl = self.state.qty * (self.state.avg - fill) if self.state.side == "SHORT" else self.state.qty * (fill - self.state.avg)
                fee = self._fee(fill * self.state.qty)
                self._emit(ts, "STOP_FILLED", {"price": fill, "qty": self.state.qty,
                                                "pnl": round(pnl, 8), "fee": fee, "reason": "hard stop"})
        # 3. mark at this bar close
        self._emit(ts, "MARK", {"price": float(bar["close"])})
        # 4. new deterministic signal at close, only if flat and not halted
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
                "side": self.state.side, "halted": self.state.halted,
                "events": len(self.ledger.events), "ledger_hash": self.ledger.last_hash}

"""Event-sourced 15m scalp engine for the EMX kernel (adapter slice).

Separate from the 4h PaperEngine because 15m has different rules:
- 5 batches, each 2% equity risk, total hard-stop risk cap 10%;
- initial stop 1.5x ATR15 (provided as signal.stop_distance);
- +1R..+4R pyramid levels (one add per bar close), stop only tightens;
- +4R closes 50% and moves stop to entry;
- 2.5x ATR15 trailing;
- 96-bar time stop; 4h trend flip exit;
- no live, no legacy account writes.
"""
from __future__ import annotations

from dataclasses import dataclass
from typing import Any

from emergenzix_api.decision_grammar import Module
from emergenzix_api.model_brake import evaluate_entry_model_brake
from emergenzix_api.risk_governor import evaluate_risk_governor
from emergenzix_api.risk_kernel import RiskConfig, Side, TradeSignal
from emergenzix_api.tail_risk import evaluate_tail_risk

from .ledger import EventLedger, LedgerError


@dataclass
class Scalp15State:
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
    initial_risk: float = 0.0
    extreme: float = 0.0
    batches: int = 0
    bars_in: int = 0
    tp4_done: bool = False
    trend_4h: str = ""


def _unrealized(s: Scalp15State, price: float) -> float:
    if not s.side or s.qty <= 0:
        return 0.0
    return s.qty * (s.avg - price) if s.side == "SHORT" else s.qty * (price - s.avg)


def _flat(s: Scalp15State) -> Scalp15State:
    s.side = None
    s.qty = 0.0
    s.avg = 0.0
    s.stop = 0.0
    s.unrealized = 0.0
    s.pending = None
    s.batches = 0
    s.bars_in = 0
    s.tp4_done = False
    s.extreme = 0.0
    s.initial_risk = 0.0
    s.equity = s.initial_equity + s.realized
    return s


def apply_event(s: Scalp15State, event: dict[str, Any]) -> Scalp15State:
    k = event["kind"]
    p = event["payload"]
    ts = int(event["ts"])
    if k == "S15_OPENED":
        eq = float(p["equity"])
        return Scalp15State(initial_equity=eq, equity=eq, high_water=eq, last_ts=ts)
    if k in ("S15_SIGNAL",):
        s.last_ts = ts
        return s
    if k == "S15_ENTRY_DECISION":
        s.last_ts = ts
        s.pending = ({"kind": "ENTRY", "side": p["side"], "qty": float(p["qty"]),
                      "stop_distance": float(p["stop_distance"]), "trend_4h": p["trend_4h"]}
                     if p.get("allowed") else None)
        return s
    if k == "S15_ADD_DECISION":
        s.last_ts = ts
        s.pending = ({"kind": "ADD", "side": p["side"], "qty": float(p["qty"]),
                      "stop": float(p["stop"])} if p.get("allowed") else None)
        return s
    if k == "S15_ENTRY_FILLED":
        price = float(p["price"])
        s.side = p["side"]
        s.qty = float(p["qty"])
        s.avg = price
        s.entry_price = price
        s.stop = float(p["stop"])
        s.initial_risk = abs(s.stop - price)
        s.extreme = price
        s.batches = 1
        s.bars_in = 0
        s.tp4_done = False
        s.trend_4h = p["trend_4h"]
        s.pending = None
        s.realized += -float(p.get("fee", 0.0))
        s.unrealized = 0.0
        s.equity = s.initial_equity + s.realized
        s.last_price = price
        s.last_ts = ts
        return s
    if k == "S15_ADD_FILLED":
        qty = float(p["qty"])
        price = float(p["price"])
        new_qty = round(s.qty + qty, 10)
        if new_qty > 0:
            s.avg = (s.qty * s.avg + qty * price) / new_qty
        s.qty = new_qty
        s.batches += 1
        s.stop = float(p["stop"])
        s.realized += -float(p.get("fee", 0.0))
        s.pending = None
        s.last_price = price
        s.unrealized = _unrealized(s, price)
        s.equity = s.initial_equity + s.realized + s.unrealized
        s.high_water = max(s.high_water, s.equity)
        s.last_ts = ts
        return s
    if k == "S15_TP4":
        qty = float(p["qty"])
        price = float(p["price"])
        s.realized += float(p["pnl"]) - float(p.get("fee", 0.0))
        s.qty = round(s.qty - qty, 10)
        s.tp4_done = True
        s.stop = float(p["new_stop"])
        s.last_price = price
        if s.qty <= 1e-12:
            _flat(s)
        else:
            s.unrealized = _unrealized(s, price)
            s.equity = s.initial_equity + s.realized + s.unrealized
            s.high_water = max(s.high_water, s.equity)
        s.last_ts = ts
        return s
    if k == "S15_TRAIL":
        s.stop = float(p["new_stop"])
        s.last_ts = ts
        return s
    if k == "S15_STOP":
        pnl = float(p["pnl"]) - float(p.get("fee", 0.0))
        s.realized += pnl
        s.consecutive_losses = 0 if pnl >= 0 else s.consecutive_losses + 1
        _flat(s)
        s.last_price = float(p["price"])
        s.last_ts = ts
        return s
    if k == "S15_MARK":
        s.last_price = float(p["price"])
        if s.side and s.qty > 0:
            hi, lo = float(p["high"]), float(p["low"])
            s.extreme = min(s.extreme, lo) if s.side == "SHORT" else max(s.extreme, hi)
            s.bars_in += 1
        s.unrealized = _unrealized(s, s.last_price)
        s.equity = s.initial_equity + s.realized + s.unrealized
        s.high_water = max(s.high_water, s.equity)
        s.last_ts = ts
        return s
    if k == "S15_HALT":
        s.halted = True
        s.pending = None
        s.last_ts = ts
        return s
    raise LedgerError(f"unknown 15m event kind: {k}")


class Scalp15Engine:
    def __init__(self, ledger: EventLedger, *, symbol: str = "BTCUSDT", initial_equity: float = 1000.0,
                 fee_bps: float = 7.0, start_ts: int = 0) -> None:
        self.ledger = ledger
        self.symbol = symbol
        self.fee_bps = fee_bps
        self.config = RiskConfig()
        self.state = Scalp15State()
        if not ledger.events:
            self._emit(start_ts, "S15_OPENED", {"equity": initial_equity, "symbol": symbol})
        self.state = self._replay()

    def _replay(self) -> Scalp15State:
        self.ledger.verify()
        s = Scalp15State()
        for e in self.ledger.events:
            s = apply_event(s, e.as_dict())
        return s

    def _emit(self, ts: int, kind: str, payload: dict[str, Any]) -> None:
        e = self.ledger.append(ts=ts, kind=kind, payload=payload)
        self.state = apply_event(self.state, e.as_dict())

    @property
    def step(self) -> float:
        return self.config.step_size

    def _floor(self, v: float) -> float:
        return round(int(v / self.step + 1e-9) * self.step, 10)

    def _fee(self, notional: float) -> float:
        return round(abs(notional) * self.fee_bps / 10000.0, 8)

    def _tighten(self, side: str, current: float, candidate: float) -> float:
        return min(current, candidate) if side == "SHORT" else max(current, candidate)

    def halt(self, ts: int, reason: str) -> None:
        self._emit(ts, "S15_HALT", {"reason": reason})

    def _risk_frac(self, model_action: str | None, model_confidence: float | None) -> float:
        gov = evaluate_risk_governor(equity=self.state.equity, high_water_equity=self.state.high_water,
                                     consecutive_losses=self.state.consecutive_losses, base_risk_pct=2.0)
        if gov["state"] == "PAUSE_NEW_ENTRIES":
            return 0.0
        brake = evaluate_entry_model_brake(model_action, model_confidence)
        if not brake["allow_entry"]:
            return -1.0
        return 2.0 * brake["risk_fraction"] * gov["risk_multiplier"]

    def _entry(self, ts: int, signal: TradeSignal, price: float,
               model_action: str | None, model_confidence: float | None) -> None:
        if signal.module != Module.SCALP_15M:
            return
        risk_pct = self._risk_frac(model_action, model_confidence)
        if risk_pct <= 0:
            self._emit(ts, "S15_ENTRY_DECISION", {"allowed": False, "side": signal.side.value, "qty": 0.0,
                                                  "stop_distance": signal.stop_distance, "trend_4h": ""})
            return
        risk_usdt = self.state.equity * risk_pct / 100.0
        qty = self._floor(risk_usdt / signal.stop_distance)
        gap = self.config.gap_shocks.get(self.symbol.upper())
        if gap is None:
            return
        cap = self.state.equity * self.config.tail_max_loss_pct / gap
        qty = min(qty, self._floor(cap / price))
        qty = min(qty, self._floor(self.state.equity * self.config.max_leverage / price))
        if qty <= 0:
            return
        self._emit(ts, "S15_SIGNAL", {"symbol": self.symbol, "side": signal.side.value,
                                      "reference_price": signal.reference_price,
                                      "stop_distance": signal.stop_distance})
        self._emit(ts, "S15_ENTRY_DECISION", {"allowed": True, "side": signal.side.value, "qty": qty,
                                              "stop_distance": signal.stop_distance, "trend_4h": ""})

    def _add(self, ts: int, signal: TradeSignal, price: float, bar: dict[str, Any],
             model_action: str | None, model_confidence: float | None) -> None:
        s = self.state
        if s.qty <= 0 or s.batches >= 5 or s.side != signal.side.value:
            return
        # +1R..+4R level for the next batch, evaluated at bar close
        level = s.entry_price - s.batches * s.initial_risk if s.side == "SHORT" else s.entry_price + s.batches * s.initial_risk
        hit = price <= level if s.side == "SHORT" else price >= level
        if not hit:
            return
        risk_pct = self._risk_frac(model_action, model_confidence)
        if risk_pct <= 0:
            return
        stop_distance = abs(s.stop - price)
        if stop_distance <= 0:
            return
        qty = self._floor(self.state.equity * risk_pct / 100.0 / stop_distance)
        gap = self.config.gap_shocks.get(self.symbol.upper())
        if gap is None:
            return
        current_notional = s.qty * price
        cap = s.equity * self.config.tail_max_loss_pct / gap
        qty = min(qty, self._floor(max(0.0, cap - current_notional) / price))
        qty = min(qty, self._floor(max(0.0, s.equity * self.config.max_leverage - current_notional) / price))
        if qty <= 0:
            return
        new_qty = s.qty + qty
        new_avg = (s.qty * s.avg + qty * price) / new_qty
        stop_risk = new_qty * abs(s.stop - new_avg)
        if stop_risk > s.equity * 0.10:
            return
        self._emit(ts, "S15_ADD_DECISION", {"allowed": True, "side": s.side, "qty": qty, "stop": s.stop})

    def on_bar(self, bar: dict[str, Any], signal: TradeSignal | None = None,
               model_action: str | None = None, model_confidence: float | None = None) -> dict[str, Any]:
        ts = int(bar["ts"])
        # 1 pending fill
        if self.state.pending and not self.state.halted:
            p = self.state.pending
            fill = float(bar["open"])
            fee = self._fee(fill * p["qty"])
            if p.get("kind") == "ADD":
                self._emit(ts, "S15_ADD_FILLED", {"side": p["side"], "qty": p["qty"], "price": fill,
                                                  "stop": float(p["stop"]), "fee": fee})
            else:
                stop = fill + p["stop_distance"] if p["side"] == "SHORT" else fill - p["stop_distance"]
                self._emit(ts, "S15_ENTRY_FILLED", {"side": p["side"], "qty": p["qty"], "price": fill,
                                                    "stop": round(stop, 8), "fee": fee,
                                                    "trend_4h": str(bar.get("trend_4h", ""))})
        stopped = False
        # 2 hard stop (gap-aware)
        if self.state.side and self.state.qty > 0:
            stop = self.state.stop
            hi, lo, op = float(bar["high"]), float(bar["low"]), float(bar["open"])
            hit = (self.state.side == "SHORT" and hi >= stop) or (self.state.side == "LONG" and lo <= stop)
            if hit:
                fill = max(op, stop) if self.state.side == "SHORT" else min(op, stop)
                pnl = self.state.qty * (self.state.avg - fill) if self.state.side == "SHORT" else self.state.qty * (fill - self.state.avg)
                self._emit(ts, "S15_STOP", {"price": fill, "qty": self.state.qty, "pnl": round(pnl, 8),
                                            "fee": self._fee(fill * self.state.qty), "reason": "hard stop"})
                stopped = True
        # 3 TP4 close 50%
        if not stopped and self.state.side and self.state.qty > 0 and not self.state.tp4_done:
            s = self.state
            target = s.entry_price - 4 * s.initial_risk if s.side == "SHORT" else s.entry_price + 4 * s.initial_risk
            hit = float(bar["low"]) <= target if s.side == "SHORT" else float(bar["high"]) >= target
            if hit:
                q = min(s.qty, self._floor(s.qty / 2.0))
                if q > 0:
                    pnl = q * (s.avg - target) if s.side == "SHORT" else q * (target - s.avg)
                    new_stop = self._tighten(s.side, s.stop, s.entry_price)
                    self._emit(ts, "S15_TP4", {"price": target, "qty": q, "pnl": round(pnl, 8),
                                                "fee": self._fee(target * q), "new_stop": round(new_stop, 8)})
        # 4 trailing update at close for next bar
        s = self.state
        if s.side and s.qty > 0:
            atr = float(bar.get("atr", 0.0))
            extreme = min(s.extreme, float(bar["low"])) if s.side == "SHORT" else max(s.extreme, float(bar["high"]))
            if atr > 0:
                cand = extreme + 2.5 * atr if s.side == "SHORT" else extreme - 2.5 * atr
                new_stop = self._tighten(s.side, s.stop, cand)
                if new_stop != s.stop:
                    self._emit(ts, "S15_TRAIL", {"old_stop": s.stop, "candidate": round(cand, 8),
                                                  "new_stop": round(new_stop, 8)})
        # 5 time stop / 4h trend flip
        s = self.state
        if s.side and s.qty > 0:
            reason = None
            if s.bars_in >= 96:
                reason = "time_stop_96"
            elif str(bar.get("trend_4h", s.trend_4h)) != s.trend_4h:
                reason = "4h_trend_flip"
            if reason:
                px = float(bar["close"])
                pnl = s.qty * (s.avg - px) if s.side == "SHORT" else s.qty * (px - s.avg)
                self._emit(ts, "S15_STOP", {"price": px, "qty": s.qty, "pnl": round(pnl, 8),
                                            "fee": self._fee(px * s.qty), "reason": reason})
        # 6 mark
        self._emit(ts, "S15_MARK", {"price": float(bar["close"]), "high": float(bar["high"]),
                                     "low": float(bar["low"])})
        # 7 signal at close
        if signal is not None and not self.state.halted and self.state.pending is None:
            if self.state.qty > 0:
                self._add(ts, signal, float(bar["close"]), bar, model_action, model_confidence)
            else:
                self._entry(ts, signal, float(bar["close"]), model_action, model_confidence)
        return {"ts": ts, "equity": round(self.state.equity, 2), "qty": self.state.qty,
                "side": self.state.side, "batches": self.state.batches,
                "events": len(self.ledger.events)}

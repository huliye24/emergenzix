"""Deterministic replay adapters: BACKTEST and PAPER share the same event semantics.

Mode is an adapter/source concern, not an event payload. Therefore the same
bars + signals must produce the same event stream and final ledger hash.
"""
from __future__ import annotations

from dataclasses import dataclass
from pathlib import Path
from typing import Any

from .data import Bar, read_bars, read_signals
from .engine import PaperEngine
from .ledger import EventLedger


@dataclass(frozen=True)
class ReplayResult:
    mode: str
    ledger_path: str
    last_hash: str
    events: int
    equity: float
    qty: float
    side: str | None


def replay(bars: list[Bar], signals: dict[int, Any], ledger_path: str | Path, *,
           mode: str, symbol: str = "BTCUSDT", initial_equity: float = 1000.0,
           fee_bps: float = 7.0, start_ts: int | None = None,
           seed: dict[str, Any] | None = None) -> ReplayResult:
    if mode not in ("BACKTEST", "PAPER"):
        raise ValueError("mode must be BACKTEST or PAPER")
    ledger = EventLedger(ledger_path)
    engine = PaperEngine(ledger, symbol=symbol, initial_equity=initial_equity,
                         fee_bps=fee_bps, start_ts=start_ts if start_ts is not None else (bars[0].ts if bars else 0),
                         seed=seed)
    for bar in bars:
        engine.on_bar(bar.as_dict(), signal=signals.get(bar.ts))
    return ReplayResult(mode=mode, ledger_path=str(ledger_path), last_hash=ledger.last_hash,
                        events=len(ledger.events), equity=round(engine.state.equity, 2),
                        qty=engine.state.qty, side=engine.state.side)


def replay_files(bars_path: str | Path, signals_path: str | Path, ledger_path: str | Path, *,
                 mode: str, symbol: str = "BTCUSDT", initial_equity: float = 1000.0,
                 fee_bps: float = 7.0) -> ReplayResult:
    return replay(read_bars(bars_path), read_signals(signals_path), ledger_path, mode=mode,
                  symbol=symbol, initial_equity=initial_equity, fee_bps=fee_bps)

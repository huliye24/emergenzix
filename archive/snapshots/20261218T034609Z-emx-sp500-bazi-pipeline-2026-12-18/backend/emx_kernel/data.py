"""Deterministic data contracts and JSONL adapters for the EMX kernel."""
from __future__ import annotations

import json
from dataclasses import dataclass
from pathlib import Path
from typing import Any, Iterable

from emergenzix_api.decision_grammar import Module, Permission
from emergenzix_api.risk_kernel import Side, TradeSignal


@dataclass(frozen=True)
class Bar:
    ts: int
    open: float
    high: float
    low: float
    close: float
    atr: float = 0.0

    def __post_init__(self) -> None:
        vals = (self.open, self.high, self.low, self.close)
        if any(not isinstance(v, (int, float)) or v != v for v in vals):
            raise ValueError("Bar prices must be finite numbers")
        if min(vals) <= 0:
            raise ValueError("Bar prices must be positive")
        if self.high < max(self.open, self.close) or self.low > min(self.open, self.close):
            raise ValueError("Bar high/low inconsistent with open/close")
        if self.low > self.high:
            raise ValueError("Bar low > high")
        if self.atr < 0:
            raise ValueError("Bar ATR must be non-negative")

    def as_dict(self) -> dict[str, Any]:
        return {"ts": self.ts, "open": self.open, "high": self.high,
                "low": self.low, "close": self.close, "atr": self.atr}


def read_bars(path: str | Path) -> list[Bar]:
    bars: list[Bar] = []
    last_ts: int | None = None
    for i, line in enumerate(Path(path).read_text(encoding="utf-8").splitlines(), start=1):
        if not line.strip():
            continue
        try:
            d = json.loads(line)
            b = Bar(int(d["ts"]), float(d["open"]), float(d["high"]), float(d["low"]),
                    float(d["close"]), float(d.get("atr", 0.0)))
        except Exception as exc:
            raise ValueError(f"invalid bar line {i}: {exc}") from exc
        if last_ts is not None and b.ts <= last_ts:
            raise ValueError(f"bars must be strictly increasing: line {i}")
        bars.append(b)
        last_ts = b.ts
    return bars


def signal_from_dict(d: dict[str, Any]) -> TradeSignal:
    return TradeSignal(
        symbol=str(d["symbol"]),
        module=Module(str(d["module"])),
        permission=Permission(str(d["permission"])),
        side=Side(str(d["side"])),
        reference_price=float(d["reference_price"]),
        stop_distance=float(d["stop_distance"]),
    )


def read_signals(path: str | Path) -> dict[int, TradeSignal]:
    out: dict[int, TradeSignal] = {}
    for i, line in enumerate(Path(path).read_text(encoding="utf-8").splitlines(), start=1):
        if not line.strip():
            continue
        try:
            d = json.loads(line)
            ts = int(d["ts"])
            if ts in out:
                raise ValueError(f"duplicate signal ts {ts}")
            out[ts] = signal_from_dict(d)
        except Exception as exc:
            raise ValueError(f"invalid signal line {i}: {exc}") from exc
    return out

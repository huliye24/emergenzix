"""Causal 4h perpetual-candle stop evidence for human-directed PAPER plans."""

from __future__ import annotations

import hashlib
import json
import math
from dataclasses import dataclass, replace
from datetime import datetime, timedelta, timezone
from typing import Sequence

from .human_direction_plan import (
    HumanDirectionPlan, HumanDirectionRequest, SYMBOLS, plan_human_direction,
)
from .schemas import Bar


FOUR_HOURS = timedelta(hours=4)


@dataclass(frozen=True, slots=True)
class CompletedBarStopRequest:
    symbol: str
    side: str
    entry_price: float
    as_of: datetime
    source: str
    bars: Sequence[Bar]


@dataclass(frozen=True, slots=True)
class CompletedBarStopEvidence:
    status: str
    reason: str
    symbol: str
    side: str
    source: str
    stop: float | None = None
    atr_14: float | None = None
    structure_high_20: float | None = None
    structure_low_20: float | None = None
    last_completed_at: str | None = None
    evidence_sha256: str | None = None
    completed_bars_used: int = 0
    mode: str = "PAPER"
    order_permission: bool = False


def _blocked(request: CompletedBarStopRequest, reason: str) -> CompletedBarStopEvidence:
    return CompletedBarStopEvidence("BLOCKED", reason, request.symbol, request.side, request.source)


def derive_completed_bar_stop(request: CompletedBarStopRequest) -> CompletedBarStopEvidence:
    """Ignore forming candles; reject gaps and stale evidence before deriving a stop."""
    if request.symbol not in SYMBOLS or request.side not in ("LONG", "SHORT"):
        return _blocked(request, "UNSUPPORTED_SYMBOL_OR_SIDE")
    if request.source != "BINANCE_USDM_PUBLIC_KLINE":
        return _blocked(request, "UNSUPPORTED_CANDLE_SOURCE")
    if not isinstance(request.as_of, datetime) or request.as_of.tzinfo is None \
            or request.as_of.utcoffset() is None:
        return _blocked(request, "AWARE_AS_OF_REQUIRED")
    if isinstance(request.entry_price, bool) or not isinstance(request.entry_price, (int, float)) \
            or not math.isfinite(request.entry_price) or request.entry_price <= 0:
        return _blocked(request, "INVALID_ENTRY_PRICE")
    if not isinstance(request.bars, Sequence) or any(not isinstance(bar, Bar) for bar in request.bars):
        return _blocked(request, "VALID_BARS_REQUIRED")
    times = [bar.timestamp.astimezone(timezone.utc) for bar in request.bars]
    if any(current <= previous for previous, current in zip(times, times[1:])):
        return _blocked(request, "UNORDERED_OR_DUPLICATE_BARS")

    as_of = request.as_of.astimezone(timezone.utc)
    completed = [bar for bar in request.bars
                 if bar.timestamp.astimezone(timezone.utc) + FOUR_HOURS <= as_of]
    if len(completed) < 21:
        return _blocked(request, "INSUFFICIENT_COMPLETED_BARS")
    selected = completed[-21:]
    selected_times = [bar.timestamp.astimezone(timezone.utc) for bar in selected]
    if any(stamp.minute or stamp.second or stamp.microsecond or stamp.hour % 4
           for stamp in selected_times):
        return _blocked(request, "OFF_GRID_CANDLES")
    if any(current - previous != FOUR_HOURS
           for previous, current in zip(selected_times, selected_times[1:])):
        return _blocked(request, "CANDLE_GAP")
    last_completed_at = selected_times[-1] + FOUR_HOURS
    if as_of - last_completed_at > FOUR_HOURS * 2:
        return _blocked(request, "STALE_COMPLETED_BARS")

    true_ranges = [
        max(current.high - current.low,
            abs(current.high - previous.close), abs(current.low - previous.close))
        for previous, current in zip(selected[-15:-1], selected[-14:])
    ]
    atr = sum(true_ranges) / 14
    if not math.isfinite(atr) or atr <= 0:
        return _blocked(request, "INVALID_ATR")
    high = max(bar.high for bar in selected[-20:])
    low = min(bar.low for bar in selected[-20:])
    buffer = .15 * atr
    if request.side == "SHORT":
        stop = max(request.entry_price + 2 * atr, high + buffer)
    else:
        stop = min(request.entry_price - 2 * atr, low - buffer)
    if not math.isfinite(stop) or stop <= 0:
        return _blocked(request, "INVALID_STOP_CANDIDATE")

    evidence = {
        "symbol": request.symbol, "side": request.side,
        "entry_price": request.entry_price, "source": request.source,
        "as_of": as_of.isoformat(), "bars": [bar.model_dump(mode="json") for bar in selected],
        "atr_multiple": 2.0, "structure_buffer_atr": .15,
    }
    digest = hashlib.sha256(json.dumps(evidence, sort_keys=True,
        separators=(",", ":")).encode("utf-8")).hexdigest()
    return CompletedBarStopEvidence(
        "CANDIDATE", "WIDER_OF_2ATR_AND_20_BAR_STRUCTURE", request.symbol,
        request.side, request.source, stop, atr, high, low,
        last_completed_at.isoformat(), digest, len(selected),
    )


def plan_with_completed_bar_stop(
    risk_request: HumanDirectionRequest,
    *, bars: Sequence[Bar], as_of: datetime, source: str,
) -> tuple[CompletedBarStopEvidence, HumanDirectionPlan]:
    """Pass a derived stop to the risk planner without granting order permission."""
    if risk_request.protective_stop is not None:
        evidence = CompletedBarStopEvidence(
            "BLOCKED", "EXPLICIT_STOP_MUST_USE_DIRECT_PLANNER", risk_request.symbol,
            risk_request.side, source,
        )
    else:
        evidence = derive_completed_bar_stop(CompletedBarStopRequest(
            risk_request.symbol, risk_request.side, risk_request.entry_price,
            as_of, source, bars,
        ))
    if evidence.status != "CANDIDATE" or evidence.stop is None:
        return evidence, HumanDirectionPlan(
            "BLOCKED", f"STOP_EVIDENCE_{evidence.reason}",
            risk_request.symbol, risk_request.side,
        )
    return evidence, plan_human_direction(replace(risk_request, protective_stop=evidence.stop))

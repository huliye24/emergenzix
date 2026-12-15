"""Tests for the web state machine and trace gating."""

from __future__ import annotations

import math
import random

import pytest

from emergenzix_api.four_hour_roll import run_four_hour_roll
from emergenzix_api.trace_web_4h import (
    BEARISH_REGIMES,
    BULLISH_REGIMES,
    build_gates,
    slice_klines,
    web_sequences,
)

STEP = 900_000
BASE = 1797000000000 - (1797000000000 % STEP)


def _row(index: int, *, high: float, low: float, open_: float, close: float,
         regime: str | None = None, return_pct: float | None = None) -> dict:
    return {
        "open_ms": BASE + index * STEP,
        "close_ms": BASE + index * STEP + STEP - 1,
        "open": open_, "high": high, "low": low, "close": close,
        "trace_regime": regime,
        "return_pct": (close / open_ - 1) * 100 if return_pct is None else return_pct,
        "strength_score": 4 if regime else 0,
        "spot_taker_buy_share": 0.6 if regime else 0.5,
    }


def _quiet_prefix(count: int = 16, high: float = 100.0, low: float = 99.0) -> list[dict]:
    return [
        _row(i, high=high, low=low, open_=99.5, close=99.6, regime=None, return_pct=0.0)
        for i in range(count)
    ]


def test_upward_web_attack_breakout_accepted_support() -> None:
    rows = _quiet_prefix()
    rows.append(_row(16, high=99.2, low=98.4, open_=98.6, close=99.0,
                     regime="LEVERAGED_RISE"))
    rows.append(_row(17, high=100.7, low=100.1, open_=99.2, close=100.5))
    rows.append(_row(18, high=100.8, low=100.2, open_=100.5, close=100.6))
    rows.append(_row(19, high=100.8, low=100.3, open_=100.6, close=100.7))
    acceptances, completed = web_sequences(rows, 1)
    accepted = [r for r in completed if r["outcome"] == "ACCEPTED_SUPPORT"]
    assert len(accepted) == 1
    record = accepted[0]
    assert record["state"] == "BREAKOUT"
    assert record["support"] == pytest.approx(100.0)
    assert record["available_ms"] == rows[19]["open_ms"] + STEP
    assert rows[19]["open_ms"] in acceptances
    assert not any(r["outcome"] in ("UP_REJECTED", "FALSE_BREAK") for r in completed)


def test_upward_web_rejection_and_false_break() -> None:
    rejected_rows = _quiet_prefix()
    rejected_rows.append(_row(16, high=99.2, low=97.5, open_=98.6, close=98.9,
                              regime="LEVERAGED_RISE"))
    rejected_rows.append(_row(17, high=98.2, low=96.5, open_=97.8, close=97.0))
    _, rejected = web_sequences(rejected_rows, 1)
    assert any(r["outcome"] == "UP_REJECTED" for r in rejected)

    false_rows = _quiet_prefix()
    false_rows.append(_row(16, high=99.2, low=98.4, open_=98.6, close=99.0,
                           regime="LEVERAGED_RISE"))
    false_rows.append(_row(17, high=100.7, low=100.1, open_=99.2, close=100.5))
    false_rows.append(_row(18, high=100.0, low=98.8, open_=100.4, close=99.0))
    _, false = web_sequences(false_rows, 1)
    assert any(r["outcome"] == "FALSE_BREAK" for r in false)


def test_downward_web_mirror() -> None:
    rows = _quiet_prefix(high=101.0, low=100.0)
    rows.append(_row(16, high=101.6, low=100.7, open_=101.4, close=100.9,
                     regime="SPOT_SELL_IMPULSE"))
    rows.append(_row(17, high=100.4, low=99.3, open_=100.8, close=99.5))
    rows.append(_row(18, high=99.8, low=99.2, open_=99.5, close=99.4))
    rows.append(_row(19, high=99.8, low=99.1, open_=99.4, close=99.3))
    acceptances, completed = web_sequences(rows, -1)
    accepted = [r for r in completed if r["outcome"] == "ACCEPTED_RESISTANCE"]
    assert len(accepted) == 1
    assert accepted[0]["resistance"] == pytest.approx(100.4)
    assert rows[19]["open_ms"] in acceptances


def _klines_from_rows(rows: list[dict], count_4h: int) -> list[list[float]]:
    klines = []
    for k in range(count_4h):
        chunk = rows[k * 16:(k + 1) * 16]
        if len(chunk) < 16:
            break
        open_ms = chunk[0]["open_ms"]
        klines.append([
            open_ms,
            chunk[0]["open"], max(r["high"] for r in chunk),
            min(r["low"] for r in chunk), chunk[-1]["close"], 1.0,
            open_ms + 16 * STEP - 1,
        ])
    return klines


def test_gates_and_web_stop_use_latest_accepted_node() -> None:
    rows = _quiet_prefix(16)
    # Block 16..31: attack, breakout, two holds, acceptance at row 19.
    rows.extend([
        _row(16, high=99.2, low=98.4, open_=98.6, close=99.0, regime="LEVERAGED_RISE"),
        _row(17, high=100.7, low=100.1, open_=99.2, close=100.5),
        _row(18, high=100.8, low=100.2, open_=100.5, close=100.6),
        _row(19, high=100.8, low=100.3, open_=100.6, close=100.7),
    ])
    while len(rows) < 48:
        rows.append(_row(len(rows), high=101.0, low=100.4, open_=100.7, close=100.9))
    klines = _klines_from_rows(rows, 3)
    gates = build_gates(rows, klines)
    assert gates["stats"]["accepted_support"] >= 1
    # Decision at the close of 4h bar index 1 (covers rows 16..31): acceptance is visible.
    assert gates["gate_web"](1, 1) is True
    # Decision at the close of bar index 0 (rows 0..15): nothing accepted yet.
    assert gates["gate_web"](0, 1) is False
    node = gates["stop_nodes"](1, 1)
    assert node is not None
    stop, _ = node
    assert stop < 100.0
    assert gates["gate_trace"](1, 1) is True  # LEVERAGED_RISE inside last 4h


def test_engine_entry_and_add_gates() -> None:
    rng = random.Random(11)
    bars = []
    price = 100.0
    for index in range(400):
        open_price = price
        price = price * math.exp(rng.gauss(0.0015, 0.01))
        high = max(open_price, price) * 1.002
        low = min(open_price, price) * 0.998
        bars.append([index * 4 * 3600 * 1000, open_price, high, low, price, 1.0,
                     (index + 1) * 4 * 3600 * 1000 - 1])
    blocked = run_four_hour_roll(bars, trail_mult=3.0, entry_gate=lambda i, s: False)
    assert blocked["campaigns"] == 0 and blocked["tranches_opened"] == 0
    baseline = run_four_hour_roll(bars, trail_mult=3.0)
    allowed = run_four_hour_roll(bars, trail_mult=3.0, entry_gate=lambda i, s: True,
                                 add_gate=lambda i, s: False)
    assert allowed["campaigns"] > 0
    assert allowed["tranches_opened"] == allowed["campaigns"]  # no D+ adds
    assert baseline["campaigns"] > 0


def test_slice_klines_requires_cover() -> None:
    rows = [{"open_ms": BASE + i * STEP, "close_ms": BASE + (i + 1) * STEP - 1}
            for i in range(16)]
    bars = [[BASE, 1, 2, 0.5, 1.5, 1, BASE + 16 * STEP - 1] for _ in range(3)]
    with pytest.raises(ValueError, match="not enough 4h bars"):
        slice_klines(rows, bars)


def test_regime_sets_are_disjoint() -> None:
    assert BULLISH_REGIMES.isdisjoint(BEARISH_REGIMES)

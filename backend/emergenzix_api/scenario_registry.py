"""Scenario registry for live WDC/STXX model context.

It classifies the current structural state and exposes the allowed action set
and next levels. It is a model-visible playbook, not an execution authority.
"""
from __future__ import annotations

from dataclasses import dataclass
from typing import Any, Mapping


@dataclass(frozen=True)
class ScenarioLevels:
    symbol: str
    swing_high: float
    shallow: float
    p382: float
    p500: float
    p618: float
    p700: float
    hard_stop: float


WDC_LEVELS = ScenarioLevels("WDCUSDT", 384.02, 366.41, 355.52, 346.72, 337.92, 331.80, 295.5)
STXX_LEVELS = ScenarioLevels("STXXUSDT", 636.45, 580.85, 563.67, 546.49, 534.56, 534.56, 485.0)
LEVELS = {x.symbol: x for x in (WDC_LEVELS, STXX_LEVELS)}

PLAYBOOK = {
    "WDCUSDT": [
        ("BREAKOUT", "4h close above 384.02 and retest holds", ["HOLD", "ADD", "ENTER_LONG"], "no pre-order; wait confirmation"),
        ("SHALLOW_PULLBACK", "between 366.41 and 384.02", ["HOLD", "REDUCE"], "no ADD"),
        ("PULLBACK_0382", "between 355.52 and 366.41", ["HOLD", "REDUCE"], "no ADD"),
        ("PULLBACK_050", "between 346.72 and 355.52", ["HOLD", "REDUCE", "EXIT"], "4h close confirmation"),
        ("PULLBACK_0618", "between 337.92 and 346.72", ["REDUCE", "EXIT", "HOLD"], "trend defense"),
        ("PULLBACK_070", "between 331.80 and 337.92", ["REDUCE", "EXIT"], "deep retracement"),
        ("DEEP_PULLBACK", "above 295.5 but below 331.80", ["REDUCE", "EXIT"], "tail only; hard stop fixed"),
        ("HARD_STOP", "at or below 295.5", ["EXIT"], "exchange hard stop authoritative"),
    ],
    "STXXUSDT": [
        ("BREAKOUT", "4h close above 636.45 and retest holds", ["HOLD", "ADD", "ENTER_LONG"], "no pre-order; wait confirmation"),
        ("SHALLOW_PULLBACK", "between 580.85 and 636.45", ["HOLD", "REDUCE"], "no ADD"),
        ("PULLBACK_0382", "between 563.67 and 580.85", ["HOLD", "REDUCE"], "no ADD"),
        ("PULLBACK_050", "between 546.49 and 563.67", ["HOLD", "REDUCE", "EXIT"], "4h close confirmation"),
        ("PULLBACK_0618", "between 534.56 and 546.49", ["REDUCE", "EXIT", "HOLD"], "trend defense"),
        ("DEEP_PULLBACK", "above 485.0 but below 534.56", ["REDUCE", "EXIT"], "hard stop fixed"),
        ("HARD_STOP", "at or below 485.0", ["EXIT"], "exchange hard stop authoritative"),
    ],
}


def classify(symbol: str, close: float, position_amt: float = 0.0) -> dict[str, Any]:
    sym = symbol.upper()
    lv = LEVELS.get(sym)
    if lv is None:
        return {"symbol": sym, "scenario": "UNKNOWN", "allowed_actions": ["HOLD"],
                "reason": "no scenario levels", "position_amt": position_amt}
    if position_amt == 0:
        sid = "FLAT"
        allowed = ["HOLD", "ENTER_LONG"]
    elif close > lv.swing_high:
        sid, allowed = "BREAKOUT", ["HOLD", "ADD", "ENTER_LONG"]
    elif close >= lv.shallow:
        sid, allowed = "SHALLOW_PULLBACK", ["HOLD", "REDUCE"]
    elif close >= lv.p382:
        sid, allowed = "PULLBACK_0382", ["HOLD", "REDUCE"]
    elif close >= lv.p500:
        sid, allowed = "PULLBACK_050", ["HOLD", "REDUCE", "EXIT"]
    elif close >= lv.p618:
        sid, allowed = "PULLBACK_0618", ["REDUCE", "EXIT", "HOLD"]
    elif close >= lv.p700:
        sid, allowed = "PULLBACK_070", ["REDUCE", "EXIT"]
    elif close > lv.hard_stop:
        sid, allowed = "DEEP_PULLBACK", ["REDUCE", "EXIT"]
    else:
        sid, allowed = "HARD_STOP", ["EXIT"]
    return {"symbol": sym, "scenario": sid, "close": close, "position_amt": position_amt,
            "swing_high": lv.swing_high, "next_pullback": lv.shallow,
            "hard_stop": lv.hard_stop, "allowed_actions": allowed,
            "playbook": PLAYBOOK.get(sym, [])}


def scenario_context(symbol: str, close: float, position_amt: float) -> dict[str, Any]:
    return classify(symbol, close, position_amt)

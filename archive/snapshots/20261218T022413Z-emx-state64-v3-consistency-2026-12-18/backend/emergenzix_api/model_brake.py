"""Asymmetric model risk brake (paper-only risk reduction).

The model can never authorize entries, adds, size, leverage or a wider stop.
It may only trigger a risk-reducing paper action:
- EXIT / RISK_EXIT_STOP (confidence >= 0.70) -> close remaining position;
- REDUCE (confidence >= 0.70, once per position) -> close 50%;
- HIGH_RISK / RISK_BLOCK_NEW_ADDS -> block new pyramid adds, no close.

Hard stops remain independent and always win. No live orders are placed here.
"""
from __future__ import annotations

from typing import Any

DEFAULT_MIN_CONFIDENCE = 0.70
RISK_REDUCING_ACTIONS = {"EXIT", "REDUCE", "RISK_EXIT_STOP", "HIGH_RISK", "RISK_BLOCK_NEW_ADDS"}
ENTRY_BLOCK_ACTIONS = {"EXIT", "RISK_EXIT_STOP", "HIGH_RISK", "RISK_BLOCK_NEW_ADDS"}


def evaluate_entry_model_brake(
    action: str | None,
    confidence: float | None,
    *,
    min_confidence: float = DEFAULT_MIN_CONFIDENCE,
) -> dict[str, Any]:
    """Asymmetric entry brake at a deterministic setup.

    The model may only reduce/block risk:
    - EXIT/RISK_EXIT_STOP/HIGH_RISK/RISK_BLOCK_NEW_ADDS, confidence >= 0.70:
      block the entry completely;
    - REDUCE, confidence >= 0.70: allow entry with 50% of the planned risk;
    - HOLD/ENTER/ADD: model cannot authorize an entry; deterministic rules decide
      and the planned risk is unchanged.
    """
    a = (action or "").upper()
    try:
        conf = float(confidence or 0.0)
    except (TypeError, ValueError):
        conf = 0.0
    out: dict[str, Any] = {"action": a, "confidence": conf, "allow_entry": True,
                           "risk_fraction": 1.0, "applied": False, "reason": ""}
    if conf < min_confidence:
        out["reason"] = f"confidence {conf:.2f} below {min_confidence:.2f}; no model brake"
        return out
    if a in ENTRY_BLOCK_ACTIONS:
        out.update({"allow_entry": False, "risk_fraction": 0.0, "applied": True,
                    "reason": "model risk brake blocks new entry"})
    elif a == "REDUCE":
        out.update({"allow_entry": True, "risk_fraction": 0.5, "applied": True,
                    "reason": "model REDUCE halves planned entry risk"})
    else:
        out["reason"] = "model HOLD/ENTER/ADD does not authorize or increase risk; deterministic setup decides"
    return out


def evaluate_model_brake(
    action: str | None,
    confidence: float | None,
    *,
    already_reduced: bool = False,
    min_confidence: float = DEFAULT_MIN_CONFIDENCE,
) -> dict[str, Any]:
    a = (action or "").upper()
    try:
        conf = float(confidence or 0.0)
    except (TypeError, ValueError):
        conf = 0.0
    out: dict[str, Any] = {"action": a, "confidence": conf, "reduce_fraction": 0.0,
                           "block_adds": False, "applied": False, "reason": ""}
    if a not in RISK_REDUCING_ACTIONS:
        out["reason"] = "not a risk-reducing model action"
        return out
    if conf < min_confidence:
        out["reason"] = f"confidence {conf:.2f} below {min_confidence:.2f}"
        return out
    if a in ("EXIT", "RISK_EXIT_STOP"):
        out.update({"reduce_fraction": 1.0, "applied": True, "reason": "model EXIT risk brake"})
    elif a == "REDUCE":
        if already_reduced:
            out["reason"] = "REDUCE already applied to this position"
        else:
            out.update({"reduce_fraction": 0.5, "applied": True, "reason": "model REDUCE risk brake (half)"})
    else:
        out.update({"block_adds": True, "applied": True, "reason": "model HIGH_RISK blocks new adds"})
    return out

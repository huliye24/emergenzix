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

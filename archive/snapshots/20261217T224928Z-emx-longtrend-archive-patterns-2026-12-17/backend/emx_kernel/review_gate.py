"""Pre-day model review gate (asymmetric; advisory cannot increase risk).

Maps the two-pass analyst's final_risk_stance to deterministic model actions:
- NORMAL  -> no brake; risk fraction 1.0
- REDUCE  -> entry/add risk fraction 0.5 (model action REDUCE)
- BLOCK   -> block new entries and adds (model action HIGH_RISK)
- missing/invalid review -> fail closed (block new entries/adds)

The gate never authorizes a trade, never increases risk, and never changes stops.
"""
from __future__ import annotations

import json
from dataclasses import dataclass
from pathlib import Path
from typing import Any, Mapping

STANCES = ("NORMAL", "REDUCE", "BLOCK")


@dataclass(frozen=True)
class ReviewGateResult:
    stance: str
    valid: bool
    allow_new_entries: bool
    risk_fraction: float
    model_action: str | None
    model_confidence: float
    reason: str
    source: str = ""


def evaluate_review_gate(report: Mapping[str, Any] | None, *, required: bool = True) -> ReviewGateResult:
    if report is None:
        return ReviewGateResult("INVALID", False, False, 0.0, "HIGH_RISK", 1.0,
                                "missing review; fail closed", "missing")
    valid = bool(report.get("valid")) and bool(report.get("advisory_only", False))
    stance = str(report.get("final_risk_stance", "")).upper()
    if not valid or stance not in STANCES:
        return ReviewGateResult("INVALID", False, False, 0.0, "HIGH_RISK", 1.0,
                                "invalid/incomplete review; fail closed", "invalid")
    if stance == "NORMAL":
        return ReviewGateResult("NORMAL", True, True, 1.0, None, 0.0,
                                "review NORMAL; deterministic rules unchanged", "review")
    if stance == "REDUCE":
        return ReviewGateResult("REDUCE", True, True, 0.5, "REDUCE", 1.0,
                                "review REDUCE; halve new entry/add risk", "review")
    return ReviewGateResult("BLOCK", True, False, 0.0, "HIGH_RISK", 1.0,
                            "review BLOCK; block new entries and adds", "review")


def load_review_report(path: str | Path) -> Mapping[str, Any] | None:
    try:
        obj = json.loads(Path(path).read_text(encoding="utf-8"))
        return obj if isinstance(obj, dict) else None
    except Exception:
        return None


def evaluate_review_file(path: str | Path | None, *, required: bool = True) -> ReviewGateResult:
    if path is None:
        return evaluate_review_gate(None if required else {"valid": True, "advisory_only": True,
                                                            "final_risk_stance": "NORMAL"})
    return evaluate_review_gate(load_review_report(path), required=required)

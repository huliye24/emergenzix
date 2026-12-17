"""Equity-curve risk governor (core survival/compounding advantage).

Rules affect NEW entries/adds only; active stops/exits keep working.
- drawdown from equity high-water mark >= 20%: PAUSE new entries;
- drawdown >= 10%: HALF new risk;
- 2 consecutive losses: HALF new risk;
- otherwise NORMAL.
It only reduces risk; it never increases risk or overrides a stop. Never live by itself.
"""
from __future__ import annotations

from typing import Any

DEFAULT_HALF_DD = 0.10
DEFAULT_PAUSE_DD = 0.20
DEFAULT_CONSECUTIVE_LOSSES = 2


def evaluate_risk_governor(
    *,
    equity: float,
    high_water_equity: float,
    consecutive_losses: int = 0,
    base_risk_pct: float = 8.0,
    half_dd: float = DEFAULT_HALF_DD,
    pause_dd: float = DEFAULT_PAUSE_DD,
    consecutive_losses_threshold: int = DEFAULT_CONSECUTIVE_LOSSES,
) -> dict[str, Any]:
    out: dict[str, Any] = {"state": "NORMAL", "risk_multiplier": 1.0,
                           "base_risk_pct": base_risk_pct, "effective_risk_pct": base_risk_pct,
                           "drawdown_pct": 0.0, "consecutive_losses": max(0, int(consecutive_losses)),
                           "reason": "normal"}
    if equity <= 0 or high_water_equity <= 0:
        out.update({"state": "PAUSE_NEW_ENTRIES", "risk_multiplier": 0.0,
                    "effective_risk_pct": 0.0, "reason": "invalid equity/high-water; fail closed"})
        return out
    dd = max(0.0, (high_water_equity - equity) / high_water_equity)
    out["drawdown_pct"] = round(dd * 100.0, 2)
    if dd >= pause_dd:
        out.update({"state": "PAUSE_NEW_ENTRIES", "risk_multiplier": 0.0,
                    "effective_risk_pct": 0.0,
                    "reason": f"drawdown {dd*100:.1f}% >= {pause_dd*100:.0f}%: pause new entries"})
    elif dd >= half_dd:
        out.update({"state": "HALF_RISK", "risk_multiplier": 0.5,
                    "effective_risk_pct": round(base_risk_pct * 0.5, 2),
                    "reason": f"drawdown {dd*100:.1f}% >= {half_dd*100:.0f}%: half new risk"})
    elif out["consecutive_losses"] >= consecutive_losses_threshold:
        out.update({"state": "HALF_RISK", "risk_multiplier": 0.5,
                    "effective_risk_pct": round(base_risk_pct * 0.5, 2),
                    "reason": f"{out['consecutive_losses']} consecutive losses: half new risk"})
    return out

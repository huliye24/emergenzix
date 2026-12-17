"""Tail-risk / gap-stress guard (hard boundary, not a prediction).

Stops are not guaranteed in a gap. Before any new position, cap notional so an
assumed adverse gap cannot destroy more than a fixed share of equity.
This is a hard risk boundary, independent of win rate, model, stop size, R:R,
or signal quality. It reduces size; it never increases risk.
"""
from __future__ import annotations

from typing import Any

DEFAULT_MAX_GAP_LOSS_PCT = 0.25
DEFAULT_GAP_SHOCKS = {
    "BTCUSDT": 0.30,
    "ETHUSDT": 0.30,
    "WDCUSDT": 0.50,
    "STXXUSDT": 0.50,
}


def max_notional_for_gap(equity: float, gap_pct: float, max_loss_pct: float = DEFAULT_MAX_GAP_LOSS_PCT) -> float:
    if equity <= 0 or gap_pct <= 0 or max_loss_pct <= 0:
        return 0.0
    return round(equity * max_loss_pct / gap_pct, 2)


def evaluate_tail_risk(
    *,
    notional: float,
    equity: float,
    gap_pct: float,
    max_loss_pct: float = DEFAULT_MAX_GAP_LOSS_PCT,
) -> dict[str, Any]:
    """Return whether a proposed notional survives an assumed adverse gap."""
    out: dict[str, Any] = {"allowed": False, "notional": notional, "equity": equity,
                           "gap_pct": round(gap_pct * 100, 2), "max_gap_loss_pct": round(max_loss_pct * 100, 2),
                           "stress_loss_pct": 0.0, "max_notional": 0.0, "reason": ""}
    if equity <= 0 or gap_pct <= 0 or max_loss_pct <= 0 or notional < 0:
        out["reason"] = "invalid inputs; fail closed"
        return out
    stress_loss_pct = notional * gap_pct / equity
    cap = equity * max_loss_pct / gap_pct
    out.update({"stress_loss_pct": round(stress_loss_pct * 100, 2),
                "max_notional": round(cap, 2)})
    if notional <= cap:
        out.update({"allowed": True, "reason": "gap stress within hard loss boundary"})
    else:
        out["reason"] = (
            f"gap stress loss {stress_loss_pct*100:.2f}% > {max_loss_pct*100:.0f}% equity; "
            f"max notional {cap:.2f}; reduce size or use a tail hedge"
        )
    return out

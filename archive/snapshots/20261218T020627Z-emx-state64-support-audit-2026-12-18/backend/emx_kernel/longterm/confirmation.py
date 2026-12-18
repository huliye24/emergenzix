"""One-parameter taker-flow confirmation for radar candidates (research only).

Long candidate is confirmed only if taker buy share >= 0.5 + threshold.
Short candidate is confirmed only if taker buy share <= 0.5 - threshold.
No model, no orders.
"""
from __future__ import annotations

from dataclasses import dataclass
from typing import Any

H4_MS = 4 * 3600 * 1000


@dataclass(frozen=True)
class TakerFlowConfig:
    threshold: float = 0.05  # one parameter: 50% +/- 5 percentage points


def taker_buy_share(bar: dict[str, Any]) -> float | None:
    qv = float(bar.get("quote_volume") or 0.0)
    tbq = float(bar.get("taker_buy_quote") or 0.0)
    if qv > 0 and tbq > 0:
        return tbq / qv
    v = float(bar.get("volume") or 0.0)
    tb = float(bar.get("taker_buy_base") or 0.0)
    if v > 0 and tb > 0:
        return tb / v
    return None


def confirmed_candidate(candidate: dict[str, Any], h4: list[dict],
                        config: TakerFlowConfig | None = None) -> bool:
    c = config or TakerFlowConfig()
    ts = int(candidate["signal_ts"])
    bar = next((r for r in h4 if int(r["t"]) + H4_MS == ts), None)
    if bar is None:
        return False
    share = taker_buy_share(bar)
    if share is None:
        return False
    side = str(candidate.get("side", "")).upper()
    if side == "LONG":
        return share >= 0.5 + c.threshold
    if side == "SHORT":
        return share <= 0.5 - c.threshold
    return False

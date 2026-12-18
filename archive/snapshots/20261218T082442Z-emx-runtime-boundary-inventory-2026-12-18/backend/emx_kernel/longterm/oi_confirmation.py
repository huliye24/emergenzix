"""OI-change confirmation for long-term radar candidates (research only).

One parameter: threshold_pct. The lookback of 3 snapshots is fixed and is not
tuned. Only snapshots with ts <= signal_ts are usable. No orders, no model.
"""
from __future__ import annotations

from dataclasses import dataclass
from typing import Any, Iterable


@dataclass(frozen=True)
class OIConfirmationConfig:
    threshold_pct: float = 0.5  # pre-registered single threshold


def oi_change_pct(latest: dict[str, Any], prior: dict[str, Any]) -> float | None:
    try:
        now = float(latest["open_interest"]["openInterest"])
        before = float(prior["open_interest"]["openInterest"])
    except (KeyError, TypeError, ValueError):
        return None
    if before <= 0:
        return None
    return (now / before - 1.0) * 100.0


def oi_series(snapshots: Iterable[dict[str, Any]], symbol: str,
              signal_ts: int) -> list[dict[str, Any]]:
    out = [s for s in snapshots if s.get("symbol") == symbol and int(s["ts"]) <= int(signal_ts)]
    out.sort(key=lambda s: int(s["ts"]))
    return out


def confirmed_oi(candidate: dict[str, Any], snapshots: Iterable[dict[str, Any]],
                 config: OIConfirmationConfig | None = None) -> bool:
    c = config or OIConfirmationConfig()
    series = oi_series(snapshots, str(candidate.get("symbol")), int(candidate["signal_ts"]))
    # latest vs 3 snapshots earlier (15m at the 5m collector cadence)
    if len(series) < 4:
        return False
    latest, prior = series[-1], series[-4]
    change = oi_change_pct(latest, prior)
    if change is None:
        return False
    side = str(candidate.get("side", "")).upper()
    if side not in ("LONG", "SHORT"):
        return False
    return change >= c.threshold_pct

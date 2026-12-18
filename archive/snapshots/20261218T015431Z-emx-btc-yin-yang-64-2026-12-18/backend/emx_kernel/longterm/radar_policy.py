"""Adaptive long-term radar view/frequency policy (observation only).

The radar can zoom in or out and change scan frequency, but this never grants
risk permission or places orders. Risk permission remains with 1D/4h and the
portfolio risk kernel.
"""
from __future__ import annotations

from dataclasses import dataclass

VIEWS = ("WIDE", "NORMAL", "CLOSE")
VIEW_FRAMES = {
    "WIDE": ("1D", "4H"),
    "NORMAL": ("1D", "4H", "15M"),
    "CLOSE": ("4H", "15M", "5M"),
}
VIEW_INTERVAL_MINUTES = {"WIDE": 240, "NORMAL": 60, "CLOSE": 15}


@dataclass(frozen=True)
class RadarPolicy:
    wide_interval_minutes: int = 240
    normal_interval_minutes: int = 60
    close_interval_minutes: int = 15
    zoom_on_target: bool = True
    zoom_on_uncertainty: bool = True
    uncertainty_threshold: float = 0.70
    manual_view: str | None = None  # None = automatic, else WIDE/NORMAL/CLOSE

    def interval(self, view: str) -> int:
        if view not in VIEWS:
            raise ValueError("unknown radar view")
        return {"WIDE": self.wide_interval_minutes,
                "NORMAL": self.normal_interval_minutes,
                "CLOSE": self.close_interval_minutes}[view]

    def frames(self, view: str) -> tuple[str, ...]:
        if view not in VIEWS:
            raise ValueError("unknown radar view")
        return VIEW_FRAMES[view]


@dataclass(frozen=True)
class RadarState:
    view: str = "WIDE"
    active_side: str | None = None
    next_scan_ts: int = 0
    manual_view: str | None = None


def next_radar_state(state: RadarState, now_ms: int, *,
                     target_present: bool, target_side: str | None = None,
                     uncertainty: float = 0.0,
                     policy: RadarPolicy | None = None) -> RadarState:
    p = policy or RadarPolicy()
    manual = p.manual_view or state.manual_view
    if manual is not None:
        if manual not in VIEWS:
            raise ValueError("unknown manual radar view")
        view = manual
    elif target_present and p.zoom_on_target:
        view = "CLOSE"
    elif p.zoom_on_uncertainty and uncertainty >= p.uncertainty_threshold:
        view = "CLOSE"
    elif target_present or uncertainty >= 0.35:
        view = "NORMAL"
    else:
        view = "WIDE"
    side = target_side if target_present else None
    return RadarState(view=view, active_side=side,
                      next_scan_ts=int(now_ms) + p.interval(view) * 60 * 1000,
                      manual_view=manual)

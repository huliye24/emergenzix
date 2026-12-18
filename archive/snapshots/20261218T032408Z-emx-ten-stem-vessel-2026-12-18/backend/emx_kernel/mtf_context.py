"""Multi-timeframe analysis context: 1D / 4h / 15m / 5m, both directions.

Analysis only: no orders, no position sizing, no execution permission. The
priority router remains the execution authority.
"""
from __future__ import annotations

from dataclasses import dataclass
from typing import Any, Mapping

from emergenzix_api.v4_signal import trend_state

FRAMES = ("1D", "4H", "15M", "5M")
EXECUTION_PRIORITY = ("4H_V3", "15M_SCALP", "5M_SCALP")


@dataclass(frozen=True)
class FrameRegime:
    timeframe: str
    trend: str
    slope_pct: float | None
    permission: str
    bars: int
    valid: bool

    def as_dict(self) -> dict[str, Any]:
        return {"timeframe": self.timeframe, "trend": self.trend,
                "slope_pct": self.slope_pct, "permission": self.permission,
                "bars": self.bars, "valid": self.valid,
                "long_analysis": self.trend == "up",
                "short_analysis": self.trend == "down"}


def analyze_frame(timeframe: str, rows: list[dict], *, ema_period: int = 200,
                  slope_bars: int = 20, threshold: float = 0.5) -> FrameRegime:
    if timeframe not in FRAMES:
        raise ValueError("unknown timeframe")
    closings = len(rows)
    if closings < max(ema_period, slope_bars + 1):
        return FrameRegime(timeframe, "unknown", None, "NO_TRADE", closings, False)
    out = trend_state(rows, ema_period=ema_period, slope_bars=slope_bars, threshold=threshold)
    return FrameRegime(timeframe, out["trend"], out["slope_pct"], out["permission"],
                       closings, out["trend"] in ("up", "down", "range"))


def build_mtf_context(daily: list[dict] | None = None, four_h: list[dict] | None = None,
                      fifteen_m: list[dict] | None = None, five_m: list[dict] | None = None,
                      *, ema_period: int = 200, slope_bars: int = 20,
                      threshold: float = 0.5) -> dict[str, Any]:
    rows_map = {"1D": daily or [], "4H": four_h or [],
                "15M": fifteen_m or [], "5M": five_m or []}
    frames = {tf: analyze_frame(tf, rows_map[tf], ema_period=ema_period,
                                slope_bars=slope_bars, threshold=threshold)
              for tf in FRAMES}
    d, h = frames["1D"].trend, frames["4H"].trend
    if d == h and d in ("up", "down"):
        macro_bias = "LONG" if d == "up" else "SHORT"
        agreement = "AGREE"
    elif d in ("range", "unknown") or h in ("range", "unknown"):
        macro_bias = "NEUTRAL"
        agreement = "NEUTRAL"
    else:
        macro_bias = "NEUTRAL"
        agreement = "CONFLICT"
    return {
        "frames": {tf: f.as_dict() for tf, f in frames.items()},
        "macro_bias": macro_bias,
        "daily_4h_agreement": agreement,
        "execution_priority": list(EXECUTION_PRIORITY),
        "analysis_only": True,
        "note": "All frames analyze long and short; daily is macro context, execution still uses the priority router.",
    }

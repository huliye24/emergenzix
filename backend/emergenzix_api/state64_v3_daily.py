"""State64 v3-Daily: calendar-aware daily market states.

Six daily bits:
  1d_trend      long-term daily EMA200 slope
  mid_trend     intermediate daily EMA50 slope
  momentum      close above prior daily close
  volume        volume above prior 20-day median
  close_location close above daily high/low midpoint
  volatility    ATR above prior 20-day median

Each asset uses its own daily/trading-day bars. No 24/7 UTC bucket is forced on
stocks or futures. Research only; no orders.
"""
from __future__ import annotations

from typing import Iterable

BIT_NAMES = ("1d_trend", "mid_trend", "momentum", "volume", "close_location", "volatility")


def encode_state(bits: Iterable[int]) -> dict:
    values = [1 if bool(x) else 0 for x in bits]
    if len(values) != 6:
        raise ValueError("state64 v3 daily requires exactly 6 bits")
    label = "".join(str(x) for x in values)
    return {"state": int(label, 2), "label": label, "bits": dict(zip(BIT_NAMES, values))}

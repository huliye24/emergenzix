"""Current-calculation bridge for State64 v3-Daily (research/live read-only)."""
from __future__ import annotations

import statistics
import time
from typing import Any

from emx_kernel.longterm.research import LongTermConfig, _trends, atr

from .state64_v3_daily import BIT_NAMES, encode_state


def rows_from_binance_klines(body: list[list[Any]]) -> list[dict[str, Any]]:
    out = []
    for x in body:
        try:
            out.append({"t": int(x[0]), "open": float(x[1]), "high": float(x[2]),
                        "low": float(x[3]), "close": float(x[4]), "volume": float(x[5]),
                        "close_t": int(x[6]) if len(x) > 6 else None})
        except (IndexError, TypeError, ValueError):
            continue
    out.sort(key=lambda r: r["t"])
    return out


def current_state(rows: list[dict[str, Any]]) -> dict[str, Any]:
    now_ms = int(time.time() * 1000)
    closed = [r for r in rows if r.get("close_t") is None or int(r["close_t"]) <= now_ms]
    if len(closed) < 120:
        raise ValueError("need at least 120 closed daily bars")
    rows = closed
    closes = [float(r["close"]) for r in rows]
    cfg200 = LongTermConfig(ema_period=200, slope_bars=20, threshold=0.5)
    cfg50 = LongTermConfig(ema_period=50, slope_bars=5, threshold=0.5)
    t200 = _trends(closes, cfg200)
    t50 = _trends(closes, cfg50)
    atr14 = atr(rows, 14)
    i = len(rows) - 1
    vol_high = float(rows[i]["volume"]) > statistics.median(float(x["volume"]) for x in rows[i - 20:i])
    atr_high = float(atr14[i]) > statistics.median(float(x) for x in atr14[i - 20:i])
    state = encode_state([
        1 if t200[i] == "up" else 0,
        1 if t50[i] == "up" else 0,
        1 if i and closes[i] > closes[i - 1] else 0,
        1 if vol_high else 0,
        1 if float(rows[i]["close"]) > (float(rows[i]["high"]) + float(rows[i]["low"])) / 2 else 0,
        1 if atr_high else 0,
    ])
    return {"label": state["label"], "bits": state["bits"], "bit_names": BIT_NAMES,
            "bars": len(rows), "date": int(rows[i]["t"]), "close": float(rows[i]["close"])}

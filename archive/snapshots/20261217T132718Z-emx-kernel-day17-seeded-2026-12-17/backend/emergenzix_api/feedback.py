"""Decision feedback dataset helpers.

All labels are forward-looking only from the entry bar onward and are intended
for offline ML / walk-forward evaluation, never for live execution decisions.
"""
from __future__ import annotations

from pathlib import Path
from typing import Any, Iterable


def forward_labels(
    bars: list[dict[str, Any]],
    entry_idx: int,
    direction: str,
    entry: float,
    stop: float,
    *,
    horizon_bars: int = 6,
    fee_bps: float = 7.0,
) -> dict[str, Any]:
    """Label a candidate from the entry bar's open over the next horizon.

    bars: sequential OHLC dicts (t/open/high/low/close) containing entry_idx.
    direction: 'long' or 'short'. stop: hypothetical hard stop.
    Returns MFE/MAE in R, return, net return and R hit flags. Does not modify data.
    """
    if direction not in ("long", "short"):
        raise ValueError("direction must be long or short")
    if entry_idx < 0 or entry_idx >= len(bars) or entry <= 0:
        raise ValueError("invalid entry")
    r = abs(entry - stop)
    if r <= 0:
        raise ValueError("stop must differ from entry")
    window = bars[entry_idx:entry_idx + horizon_bars]
    if not window:
        raise ValueError("no bars at entry")
    highs = [float(b["high"]) for b in window]
    lows = [float(b["low"]) for b in window]
    if direction == "long":
        mfe = max(highs) - entry
        mae = entry - min(lows)
    else:
        mfe = entry - min(lows)
        mae = max(highs) - entry
    last_close = float(window[-1]["close"])
    raw_ret = (last_close / entry - 1.0) * (1 if direction == "long" else -1.0)
    fees = 2.0 * fee_bps / 10_000.0
    return {
        "entry_price": round(entry, 4),
        "stop_price": round(stop, 4),
        "risk_per_unit": round(r, 4),
        "horizon_bars": len(window),
        "mfe_r": round(mfe / r, 3),
        "mae_r": round(mae / r, 3),
        "stop_hit": bool(mae >= r),
        "return_pct": round(raw_ret * 100, 3),
        "net_return_pct": round((raw_ret - fees) * 100, 3),
        "hit_1R": bool(mfe >= r),
        "hit_2R": bool(mfe >= 2 * r),
        "hit_4R": bool(mfe >= 4 * r),
        "close": last_close,
    }


def append_jsonl(path: str | Path, record: dict[str, Any]) -> None:
    """Append a single decision record (JSONL) for future feedback/ML."""
    p = Path(path)
    p.parent.mkdir(parents=True, exist_ok=True)
    import json
    with p.open("a", encoding="utf-8") as f:
        f.write(json.dumps(record, ensure_ascii=False) + "\n")


def summarize(records: Iterable[dict[str, Any]]) -> dict[str, Any]:
    """Summarise decision rows for a quick feedback report."""
    rows = list(records)
    out: dict[str, Any] = {"n": len(rows)}
    for symbol in sorted({r.get("symbol") for r in rows if r.get("symbol")}):
        out[symbol] = {
            "n": sum(1 for r in rows if r.get("symbol") == symbol),
            "long_A": sum(1 for r in rows if r.get("symbol") == symbol and r.get("long_grade") == "A"),
            "long_B": sum(1 for r in rows if r.get("symbol") == symbol and r.get("long_grade") == "B"),
            "short_A": sum(1 for r in rows if r.get("symbol") == symbol and r.get("short_grade") == "A"),
            "short_B": sum(1 for r in rows if r.get("symbol") == symbol and r.get("short_grade") == "B"),
        }
    for key in ("long_labels", "short_labels"):
        vals = [r.get(key) for r in rows if isinstance(r.get(key), dict)]
        if vals:
            out[key] = {
                "n": len(vals),
                "hit_1R_rate": round(sum(1 for v in vals if v.get("hit_1R")) / len(vals), 3),
                "hit_2R_rate": round(sum(1 for v in vals if v.get("hit_2R")) / len(vals), 3),
                "hit_4R_rate": round(sum(1 for v in vals if v.get("hit_4R")) / len(vals), 3),
                "avg_mfe_r": round(sum(float(v.get("mfe_r") or 0) for v in vals) / len(vals), 3),
                "avg_mae_r": round(sum(float(v.get("mae_r") or 0) for v in vals) / len(vals), 3),
            }
    return out

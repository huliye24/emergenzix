"""Single canonical live-model context for legacy V3 WDC/STXX.

Both the live watcher and the V3 shadow bridge must use this builder so the
model sees the same facts. Advisory only; no order code.
"""
from __future__ import annotations

from datetime import UTC, datetime
from typing import Any, Mapping

from .scenario_registry import scenario_context
from .upside_plan import ensure_upside_plan

WDC_FIB = {"0.236": 366.41, "0.382": 355.52, "0.500": 346.72,
           "0.618": 337.92, "0.786": 325.38, "1.000": 309.42}
ENTRY_ACTIONS = ("ENTRY_A_CANDIDATE", "ENTRY_A_SHADOW_PLAN", "ENTRY_A_NEEDS_STOP")


def build_v3_live_context(snapshot: Mapping[str, Any], symbol: str, *,
                          position_amt: float, stop: float | None,
                          wallet: float, now: datetime | None = None,
                          state64_v3: str | None = None) -> dict[str, Any]:
    now = now or datetime.now(UTC)
    row = (snapshot.get("symbols") or {}).get(symbol, {}) or {}
    dvl = row.get("dvl") or {}
    v2 = dvl.get("v2") or {}
    action = (row.get("v3_action") or {}).get("action") or "NO_TRADE_WAIT"
    side = "LONG" if position_amt > 0 else ("SHORT" if position_amt < 0 else "FLAT")
    return {
        "time": now.isoformat(),
        "price": row.get("last_close"),
        "4h_trend": (row.get("trend") or {}).get("state"),
        "trend": (row.get("trend") or {}).get("state"),
        "wave": (row.get("wave") or {}).get("state"),
        "spectral": (row.get("spectral") or {}).get("state"),
        "E": dvl.get("e_line"),
        "e_state": dvl.get("e_state"),
        "v_state": v2.get("v_state"),
        "v2_low": v2.get("low"), "v2_mid": v2.get("mid"), "v2_high": v2.get("high"),
        "short_grade": dvl.get("short_entry_grade"),
        "long_grade": dvl.get("entry_grade"),
        "setup": action in ENTRY_ACTIONS,
        "v3_action": action,
        "position": {
            "symbol": symbol, "side": side, "qty": abs(position_amt),
            "stop": stop, "v3_action": action,
            "fib_levels": WDC_FIB if symbol == "WDCUSDT" else None,
        },
        "account_equity": wallet,
        "scenario": scenario_context(symbol, float(row.get("last_close") or 0), position_amt),
        "upside_plan": ensure_upside_plan(symbol),
        **({"state64_v3": state64_v3} if state64_v3 else {}),
        "rules": ("Legacy V3 live WDC/STXX. Follow V3 action + deterministic risk. "
                  "Model is advisory only; cannot set size/leverage/stop, cancel hard stops, "
                  "or average down. Output HOLD/ENTER/ADD/REDUCE/EXIT/HIGH_RISK."),
    }

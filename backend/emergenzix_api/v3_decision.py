"""V3 deterministic shadow decision planner.

Maps the filter/DVL state into a research action suggestion. It NEVER places orders.
Action suggestions are for shadow logging / model notes / Telegram only.
"""

from __future__ import annotations

from typing import Any, Mapping


def plan_symbol(symbol: str, row: Mapping[str, Any], *, held: bool = False) -> dict[str, Any]:
    dvl = row.get("dvl") or {}
    v2 = dvl.get("v2") or {}
    trend = (row.get("trend") or {}).get("state")
    wave = (row.get("wave") or {}).get("state")
    spectral = (row.get("spectral") or {}).get("state")
    dq = row.get("data_quality") or {}
    e_state = dvl.get("e_state")
    e_slope = dvl.get("e_slope")
    e_dir = dvl.get("e_direction")
    grade = dvl.get("entry_grade") or "NO_TRADE"
    short_grade = dvl.get("short_entry_grade") or "NO_TRADE"
    state = dvl.get("state")
    pos = v2.get("price_position")
    v_state = v2.get("v_state")
    v_mid = v2.get("mid")
    web = dvl.get("web") or {}
    web_state = web.get("web_state")
    reasons = []

    if dq.get("last_outlier"):
        action = "RISK_REDUCE_IMMEDIATE" if held else "NO_TRADE_WAIT"
        reasons.append("当前bar异常/冲击：风控优先，信号等待")
    elif grade == "A":
        action = "ENTRY_A_CANDIDATE"
        reasons.append("V3 A级：趋势/E斜率/主波/V2/3×15m共振；需确定性执行器再校验数量/止损")
    elif grade == "B":
        action = "WATCH_B_CANDIDATE"
        reasons.append("V3 B级：观察/小仓试仓/回踩确认，不直接加满")
    elif short_grade == "A" and not held:
        action = "SHORT_ENTRY_A_CANDIDATE"
        reasons.append("V3空头A级：趋势down+E下行+主波未超卖+3×15m向下；需执行器/风控校验")
    elif short_grade == "B" and not held:
        action = "SHORT_WATCH_B_CANDIDATE"
        reasons.append("V3空头B级：观察/小仓试空/反抽确认")
    elif held:
        if e_state == "extreme_bear" or (e_state == "bearish" and v_state == "down"):
            action = "REDUCE_OR_EXIT_REVIEW"
            reasons.append("持有中：E偏空且V下行，按V2下跌计划减浮层/退出；不补仓")
        elif pos == "above_value_range" and (e_state in ("extreme_bull", "bullish") or wave == "extreme_hot"):
            action = "HARVEST_FLOATING_REVIEW"
            reasons.append("持有中：价格高于V2区间且情绪/主波过热，先收割浮动层、保留种子")
        elif web_state in ("below_resistance",) and grade == "NO_TRADE":
            action = "HOLD_NO_ADD"
            reasons.append("持有中：当前NO_TRADE，维持底仓/硬止损，不加仓")
        else:
            action = "HOLD_NO_ADD"
            reasons.append("持有中：NO_TRADE/等待，维持现有仓位与硬止损，不加仓")
    else:
        action = "NO_TRADE_WAIT"
        reasons.append("空仓/观察：V3 NO_TRADE，等待A/B信号；不追高不抄底")
    if e_slope is not None and e_dir:
        reasons.append(f"E={dvl.get('e_line')}({e_state}) 斜率{e_slope}({e_dir})")
    if v_mid is None:
        reasons.append("V2价值锚缺失，降低频率")
    return {
        "symbol": symbol, "held": held, "action": action, "entry_grade": grade,
        "state": state, "e_line": dvl.get("e_line"), "e_state": e_state,
        "e_slope": e_slope, "e_direction": e_dir,
        "v2_mid": v_mid, "price_position": pos, "v_state": v_state,
        "web_state": web_state, "trend": trend, "wave": wave, "spectral": spectral,
        "reasons": reasons,
        "execution": "SHADOW_ONLY — no order; needs deterministic executor/risk check",
    }

"""Sync wave-filter snapshots to model memory notes and Telegram (state-change/periodic only)."""

from __future__ import annotations

import json
import os
import re
from datetime import UTC, datetime
from pathlib import Path

from .telegram_notify import send_text

STATE_MD = "wave-filter-state.md"
STATE_JSON = "data/research/wave-filter-notify-state.json"
DAILY_MARKER_START = "<!-- WAVE-FILTER-STATE-V1 -->"
DAILY_MARKER_END = "<!-- /WAVE-FILTER-STATE-V1 -->"


def _sig(snapshot: dict) -> dict:
    out = {}
    for sym, row in (snapshot.get("symbols") or {}).items():
        if "error" in row:
            out[sym] = "error"
            continue
        out[sym] = "|".join(str((row.get(k) or {}).get("state")) for k in ("trend", "wave", "spectral"))
        dvl = row.get("dvl") or {}
        if dvl:
            v2 = dvl.get("v2") or {}
            out[sym] += "|" + str(dvl.get("state")) + "|" + str((dvl.get("web") or {}).get("web_state"))
            out[sym] += "|" + str((row.get("v3_action") or {}).get("action"))
            out[sym] += "|" + str(v2.get("price_position")) + "|" + str(v2.get("v_state"))
            out[sym] += "|" + str(dvl.get("entry_grade"))
        if (row.get("data_quality") or {}).get("last_outlier"):
            out[sym] += "|outlier"
    return out


def _state_text(snapshot: dict, max_chars: int = 1600) -> str:
    ts = snapshot.get("generated_at")
    lines = [f"## 实时波滤波状态（{ts}，DF-2 双滤波 + DF-3 谱诊断，研究过滤，不构成下单）"]
    for sym, row in (snapshot.get("symbols") or {}).items():
        if "error" in row:
            lines.append(f"- {sym}: 数据错误 {row['error'][:80]}")
            continue
        tr = (row.get("trend") or {}).get("state")
        wv = (row.get("wave") or {}).get("state")
        sp = (row.get("spectral") or {}).get("state")
        pct = (row.get("wave") or {}).get("pct_b")
        z = (row.get("wave") or {}).get("wave_z")
        ent = (row.get("spectral") or {}).get("entropy")
        per = (row.get("spectral") or {}).get("dominant_period")
        lines.append(f"- {sym}: 价格{(row.get('last_close') or '—')} | 趋势{tr} | 主波{wv} "
                     f"(%B={pct}, z={z}) | 谱{sp} (熵={ent}, 主周期={per}bar)")
        dvl = row.get("dvl") or {}
        if dvl and "error" not in dvl:
            v2 = dvl.get("v2") or {}
            lines.append(f"  DVL: E={dvl.get('e_line')}×({dvl.get('e_state')}) | "
                         f"V2={v2.get('low')}/{v2.get('mid')}/{v2.get('high')} ({v2.get('price_position')}, conf={v2.get('confidence')}, v_state={v2.get('v_state')}) | "
                         f"蛛网={((dvl.get('web') or {}).get('web_state'))} "
                         f"支撑={((dvl.get('web') or {}).get('nearest_support'))} 阻力={((dvl.get('web') or {}).get('nearest_resistance'))} | "
                         f"状态={dvl.get('state')} | E斜率={dvl.get('e_slope')}({dvl.get('e_direction')}) | "
                         f"等级={dvl.get('entry_grade')}({dvl.get('entry_grade_reason')}) | "
                         f"空头等级={dvl.get('short_entry_grade')} | 提示={dvl.get('prompt')}")
            act = row.get("v3_action") or {}
            if act:
                lines.append(f"  V3行动(影子): {act.get('action')} | "+"；".join(act.get("reasons") or []))
    text = "\n".join(lines)
    return text[:max_chars]


def update_model_notes(snapshot: dict, root: Path) -> dict:
    root = Path(root)
    notes = root / "data" / "user-notes"
    notes.mkdir(parents=True, exist_ok=True)
    text = _state_text(snapshot)
    (notes / STATE_MD).write_text(text + "\n", encoding="utf-8")
    daily_files = sorted(notes.glob("daily-*.md"))
    if not daily_files:
        return {"daily": None, "state_md": str(notes / STATE_MD)}
    daily = daily_files[-1]
    raw = daily.read_text(encoding="utf-8")
    # remove any prior latest-state block, keep all other policy content
    pattern = re.compile(re.escape(DAILY_MARKER_START) + r".*?" + re.escape(DAILY_MARKER_END) + r"\s*", re.S)
    raw = pattern.sub("", raw)
    block = DAILY_MARKER_START + "\n" + text + "\n" + DAILY_MARKER_END + "\n\n"
    daily.write_text(block + raw, encoding="utf-8")
    return {"daily": str(daily), "state_md": str(notes / STATE_MD)}


def maybe_notify(snapshot: dict, root: Path, proxy: str | None = None,
                 min_periodic_seconds: int = 4 * 3600) -> dict:
    root = Path(root)
    state_path = root / STATE_JSON
    state_path.parent.mkdir(parents=True, exist_ok=True)
    try:
        prev = json.loads(state_path.read_text(encoding="utf-8"))
    except (OSError, ValueError):
        prev = {}
    sig = _sig(snapshot)
    now = datetime.now(UTC)
    prev_sig = prev.get("signature") or {}
    try:
        last_sent = datetime.fromisoformat(prev.get("last_sent_at"))
    except (TypeError, ValueError):
        last_sent = None
    changed = sig != prev_sig
    due = last_sent is None or (now - last_sent).total_seconds() >= min_periodic_seconds
    if not (changed or due):
        return {"sent": False, "reason": "no_state_change_or_due"}
    text = _state_text(snapshot) + "\n（研究过滤，不构成下单；仅作V2加/减仓前置观察）"
    result = send_text(text, root=root, proxy=proxy)
    record = {"signature": sig, "last_attempt_at": now.isoformat(), "last_result": result,
              "snapshot_generated_at": snapshot.get("generated_at")}
    if result.get("sent"):
        record["last_sent_at"] = now.isoformat()
    else:
        record["last_sent_at"] = prev.get("last_sent_at")
    state_path.write_text(json.dumps(record, ensure_ascii=False, indent=1), encoding="utf-8")
    return {"sent": bool(result.get("sent")), "reason": result.get("reason"), "changed": changed,
            "due": due, "signature": sig}

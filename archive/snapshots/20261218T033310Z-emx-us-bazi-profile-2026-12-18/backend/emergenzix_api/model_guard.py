"""Guardrails for the only available GPU model (Qwen2.5-7B AWQ on A10G).

Purpose: keep the model as a low-frequency, short-context advisory:
- one model instance, no extra models / no long history (A10 memory constraint);
- advisory only: model can never set size, stop, leverage or place orders;
- risk engine always wins on stops/TP/limits;
- model approval is not required for deterministic entries in v4;
- invalid output / timeout / GPU error -> HOLD/no advisory;
- strict call budgets: 4h only when position/setup exists; 15m only on candidate setup.
"""
from __future__ import annotations

import json
from typing import Any, Callable, Mapping

MODEL = "qwen2.5-7b-instruct"
ALLOWED_ACTIONS = {"HOLD", "REDUCE", "EXIT", "ADD", "ENTER_LONG", "ENTER_SHORT", "HIGH_RISK"}
ALLOWED_FIELDS = ("action", "confidence", "risk_flag", "reason")
MAX_PROMPT_CHARS = 1200
MAX_OUTPUT_TOKENS = 128
MAX_4H_CALLS_PER_DAY = 24          # 4 symbols x 6 4h bars
MAX_15M_CANDIDATE_CALLS_PER_DAY_PER_SYMBOL = 3
MAX_15M_BAR_CALLS = 0               # never call model on every 15m bar
MAX_WATCH_CALLS_PER_DAY_PER_SYMBOL = 96  # 24/7 position watch: one per 15m max

SYSTEM_PROMPT = (
    "你是 Emergenzix 的顾问模型，不是交易执行器。只输出JSON："
    "{\"action\":\"HOLD|REDUCE|EXIT|ADD|ENTER_LONG|ENTER_SHORT|HIGH_RISK\","
    "\"confidence\":0.0-1.0,\"risk_flag\":\"normal|warning|high\",\"reason\":\"中文简短理由\"}。"
    "你不能设置数量、止损、杠杆，不能绕过风险引擎或止损。没有A/B设置时不能建议入场；"
    "价格已触及止损时不得建议HOLD/ADD。"
)


def compact_state(state: Mapping[str, Any]) -> dict[str, Any]:
    """Keep only short, decision-relevant fields to bound KV-cache/prompt size."""
    keep = ("time", "price", "4h_trend", "trend", "wave", "E", "e_state", "v_state",
            "v2_low", "v2_mid", "v2_high", "short_grade", "long_grade", "setup",
            "position", "account_equity", "scenario", "upside_plan", "state64_v3", "rules")
    out = {k: state[k] for k in keep if k in state}
    # do not pass full histories/nested raw payloads
    for k in list(out):
        if isinstance(out[k], (dict, list)):
            s = json.dumps(out[k], ensure_ascii=False)
            out[k] = json.loads(s) if len(s) <= 240 else s[:240]
    return out


def build_prompt(state: Mapping[str, Any]) -> str:
    prompt = json.dumps(compact_state(state), ensure_ascii=False)
    return prompt[:MAX_PROMPT_CHARS]


def validate_advisory(
    advisory: Any,
    *,
    position_side: str | None = None,
    price: float | None = None,
    stop: float | None = None,
    setup: bool = False,
    risk_allows_add: bool = False,
) -> dict[str, Any]:
    """Validate/strip model output; never let it override risk-engine exits."""
    clean: dict[str, Any] = {"action": "HOLD", "confidence": 0.0, "risk_flag": "unknown", "reason": ""}
    invalid = False
    if isinstance(advisory, Mapping):
        a = str(advisory.get("action") or "").upper()
        if a in ALLOWED_ACTIONS:
            clean["action"] = a
        else:
            invalid = True
        try:
            c = float(advisory.get("confidence", 0.0))
            clean["confidence"] = max(0.0, min(1.0, c))
        except (TypeError, ValueError):
            invalid = True
        rf = str(advisory.get("risk_flag") or "unknown").lower()
        clean["risk_flag"] = rf if rf in ("normal", "warning", "high", "unknown") else "unknown"
        clean["reason"] = str(advisory.get("reason") or "")[:300]
    else:
        invalid = True
    out = {"model_action": clean["action"], "effective_action": clean["action"],
           "advisory_only": True, "overridden": False, "invalid": invalid,
           "risk_flag": clean["risk_flag"], "clean": clean, "note": "model advisory; risk engine authoritative"}
    # hard stop / risk override: model cannot hold through a breached stop
    if position_side in ("long", "short") and price is not None and stop is not None:
        breached = (position_side == "short" and price >= stop) or (position_side == "long" and price <= stop)
        if breached:
            out["overridden"] = True
            out["effective_action"] = "RISK_EXIT_STOP"
            out["note"] = "price breached hard stop; risk engine exits regardless of model advice"
            return out
    # model cannot create entries/adds without deterministic setup/risk permission
    if clean["action"] in ("ENTER_LONG", "ENTER_SHORT", "ADD"):
        if not setup:
            out["overridden"] = True
            out["effective_action"] = "HOLD_REJECTED_NO_SETUP"
        elif clean["action"] == "ADD" and (not risk_allows_add or clean["risk_flag"] == "high"):
            out["overridden"] = True
            out["effective_action"] = "HOLD_REJECTED_RISK"
    if clean["action"] == "HIGH_RISK":
        out["effective_action"] = "RISK_BLOCK_NEW_ADDS"
    return out


def can_call(*, kind: str, setup: bool = False, has_position: bool = False,
             calls_today: int = 0, symbol_calls_today: int = 0) -> tuple[bool, str]:
    """A10 call budget: no calls on flat/no-signal bars, no per-15m-bar calls."""
    if kind == "4h":
        if not (setup or has_position):
            return False, "no setup and no position; skip 4h model call"
        if calls_today >= MAX_4H_CALLS_PER_DAY:
            return False, "daily 4h model call budget reached"
        return True, "ok"
    if kind == "15m":
        if not setup:
            return False, "no 15m setup; skip model call"
        if symbol_calls_today >= MAX_15M_CANDIDATE_CALLS_PER_DAY_PER_SYMBOL:
            return False, "per-symbol 15m candidate call budget reached"
        return True, "ok"
    if kind == "watch":
        if not has_position:
            return False, "watch only when a position exists"
        if symbol_calls_today >= MAX_WATCH_CALLS_PER_DAY_PER_SYMBOL:
            return False, "per-symbol watch call budget reached"
        return True, "ok"
    return False, "unknown kind"


def ask_guarded(
    state: Mapping[str, Any],
    *,
    call_brain: Callable[..., Any],
    kind: str,
    setup: bool,
    has_position: bool,
    calls_today: int = 0,
    symbol_calls_today: int = 0,
    position_side: str | None = None,
    price: float | None = None,
    stop: float | None = None,
    risk_allows_add: bool = False,
    url: str = "http://127.0.0.1:18100",
    timeout: int = 30,
    extract_json: Callable[[str], Any] | None = None,
) -> dict[str, Any]:
    """Guarded advisory call. Returns validation + raw/model flags, never places orders."""
    allow, why = can_call(kind=kind, setup=setup, has_position=has_position,
                          calls_today=calls_today, symbol_calls_today=symbol_calls_today)
    if not allow:
        return {"called": False, "skip_reason": why, "advisory_only": True}
    prompt = build_prompt(state)
    try:
        res = call_brain(url, MODEL, SYSTEM_PROMPT, prompt, timeout=timeout,
                         max_tokens=MAX_OUTPUT_TOKENS, temperature=0.1)
        raw = res.get("content") if isinstance(res, Mapping) else ""
        if extract_json is None:
            parsed = None
        else:
            parsed = extract_json(raw or "")
        val = validate_advisory(parsed, position_side=position_side, price=price, stop=stop,
                                setup=setup, risk_allows_add=risk_allows_add)
        return {"called": True, "raw": (raw or "")[:500], "validation": val,
                "prompt_chars": len(prompt), "advisory_only": True}
    except Exception as exc:
        return {"called": True, "error": repr(exc)[:200], "advisory_only": True,
                "validation": {"invalid": True, "effective_action": "HOLD", "note": "model failure; deterministic rules continue"}}

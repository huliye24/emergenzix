"""Two-pass model analyst for the EMX kernel (advisory only).

Pass 1 (Analyst): market thesis, evidence for/against, main risk, black-swan
scenario, agreement with deterministic decision, risk stance.
Pass 2 (Critic): challenge the thesis, counter-scenario, final risk stance.

The model cannot authorize or size a trade. Its risk stance may only reduce
risk: NORMAL < REDUCE < BLOCK. Invalid/empty output fails safe to NORMAL.
No orders, no exchange, no live.
"""
from __future__ import annotations

import json
from typing import Any, Callable, Mapping

MODEL = "qwen2.5-7b-instruct"
MAX_PROMPT_CHARS = 4000
MAX_OUTPUT_TOKENS = 512
STANCES = ("NORMAL", "REDUCE", "BLOCK")
STANCE_RANK = {"NORMAL": 0, "REDUCE": 1, "BLOCK": 2}
AGREEMENTS = ("AGREE", "DISAGREE", "UNCERTAIN")

ANALYST_SYSTEM = (
    "你是 Emergenzix 的研究分析师。只做证据分析，不执行交易，不设置数量/止损/杠杆。"
    "只输出 JSON，字段：market_thesis(string), evidence_for(list[string]), "
    "evidence_against(list[string]), main_risk(string), black_swan_scenario(string), "
    "agreement(AGREE|DISAGREE|UNCERTAIN), risk_stance(NORMAL|REDUCE|BLOCK), "
    "confidence(0..1), missing_information(list[string]), what_would_change_mind(string)。"
    "risk_stance 只能降低风险：NORMAL<REDUCE<BLOCK。必须给出反方证据。"
)

CRITIC_SYSTEM = (
    "你是 Emergenzix 的红队批评者。检查分析师论证的漏洞、数据缺口、"
    "反趋势/跳空/流动性风险。只输出 JSON：fatal_flaw(string), counter_scenario(string), "
    "final_risk_stance(NORMAL|REDUCE|BLOCK), confidence(0..1), what_would_change_mind(string)。"
    "不能放大小风险：你只能维持或降低风险立场。"
)


def compact_context(raw: Mapping[str, Any]) -> dict[str, Any]:
    """Bound the evidence pack for A10 memory and short prompts."""
    out: dict[str, Any] = {}
    for k in ("window", "symbol", "strategy", "permission", "state", "risk_governor",
              "risk_policy", "position", "portfolio", "questions"):
        if k in raw:
            out[k] = raw[k]
    bars = raw.get("bars") or []
    # latest 8 bars are enough for a review; trim long values
    out["bars"] = bars[-8:]
    signals = raw.get("signals") or []
    out["signals"] = signals[-5:]
    return out


def build_analyst_prompt(context: Mapping[str, Any]) -> str:
    return json.dumps(compact_context(context), ensure_ascii=False, sort_keys=True)[:MAX_PROMPT_CHARS]


def _parse(raw: str) -> dict[str, Any] | None:
    text = (raw or "").strip()
    if text.startswith("```"):
        text = text.strip("`")
        if text.lower().startswith("json"):
            text = text[4:]
    start, end = text.find("{"), text.rfind("}")
    if start < 0 or end <= start:
        return None
    try:
        obj = json.loads(text[start:end + 1])
        return obj if isinstance(obj, dict) else None
    except Exception:
        return None


def _validate_analyst(obj: dict[str, Any] | None) -> dict[str, Any] | None:
    if not isinstance(obj, dict):
        return None
    try:
        stance = str(obj.get("risk_stance", "")).upper()
        agreement = str(obj.get("agreement", "")).upper()
        if stance not in STANCES or agreement not in AGREEMENTS:
            return None
        conf = float(obj.get("confidence", 0.0))
        conf = max(0.0, min(1.0, conf))
        out = {
            "market_thesis": str(obj.get("market_thesis", ""))[:800],
            "evidence_for": [str(x)[:240] for x in (obj.get("evidence_for") or [])][:6],
            "evidence_against": [str(x)[:240] for x in (obj.get("evidence_against") or [])][:6],
            "main_risk": str(obj.get("main_risk", ""))[:400],
            "black_swan_scenario": str(obj.get("black_swan_scenario", ""))[:400],
            "agreement": agreement, "risk_stance": stance, "confidence": conf,
            "missing_information": [str(x)[:200] for x in (obj.get("missing_information") or [])][:6],
            "what_would_change_mind": str(obj.get("what_would_change_mind", ""))[:400],
        }
        return out
    except Exception:
        return None


def _validate_critic(obj: dict[str, Any] | None) -> dict[str, Any] | None:
    if not isinstance(obj, dict):
        return None
    try:
        stance = str(obj.get("final_risk_stance", "")).upper()
        if stance not in STANCES:
            return None
        return {
            "fatal_flaw": str(obj.get("fatal_flaw", ""))[:500],
            "counter_scenario": str(obj.get("counter_scenario", ""))[:500],
            "final_risk_stance": stance,
            "confidence": max(0.0, min(1.0, float(obj.get("confidence", 0.0)))),
            "what_would_change_mind": str(obj.get("what_would_change_mind", ""))[:400],
        }
    except Exception:
        return None


def run_deep_review(
    context: Mapping[str, Any],
    *,
    call_brain: Callable[..., Any],
    url: str = "http://127.0.0.1:18100",
    timeout: int = 90,
) -> dict[str, Any]:
    """Run Analyst then Critic. Returns a structured review; never places orders."""
    prompt = build_analyst_prompt(context)
    base: dict[str, Any] = {"advisory_only": True, "valid": False, "final_risk_stance": "NORMAL",
                            "analyst": None, "critic": None, "raw_analyst": "", "raw_critic": "",
                            "model": MODEL, "prompt_chars": len(prompt)}
    try:
        r1 = call_brain(url, MODEL, ANALYST_SYSTEM, prompt, timeout=timeout,
                        max_tokens=MAX_OUTPUT_TOKENS, temperature=0.1)
        raw1 = r1.get("content") if isinstance(r1, Mapping) else ""
        base["raw_analyst"] = (raw1 or "")[:2000]
        analyst = _validate_analyst(_parse(raw1 or ""))
        if analyst is None:
            return base
        base["analyst"] = analyst
        critic_ctx = json.dumps({"context": compact_context(context), "analyst": analyst},
                                ensure_ascii=False, sort_keys=True)[:MAX_PROMPT_CHARS]
        r2 = call_brain(url, MODEL, CRITIC_SYSTEM, critic_ctx, timeout=timeout,
                        max_tokens=MAX_OUTPUT_TOKENS, temperature=0.1)
        raw2 = r2.get("content") if isinstance(r2, Mapping) else ""
        base["raw_critic"] = (raw2 or "")[:2000]
        critic = _validate_critic(_parse(raw2 or ""))
        if critic is None:
            # analyst was valid but the critic failed: retain only analyst's risk-reducing stance.
            base.update({"valid": True, "critic": None, "final_risk_stance": analyst["risk_stance"],
                         "note": "critic invalid; analyst stance used; no risk increase"})
            return base
        base["critic"] = critic
        final = analyst["risk_stance"]
        if STANCE_RANK[critic["final_risk_stance"]] > STANCE_RANK[final]:
            final = critic["final_risk_stance"]
        base.update({"valid": True, "final_risk_stance": final})
        return base
    except Exception as exc:
        base["error"] = repr(exc)[:300]
        return base

"""Candidate-bound pre-trade review (the core fix).

A model review is only valid for the exact candidate it evaluated. The report
must return the candidate_id; any mismatch, missing review, invalid JSON, or
model failure fails closed. The model still has no authority to size, set stops,
use leverage, or place orders; its stance can only reduce/block.

No network call in this module; call_brain is injected.
"""
from __future__ import annotations

import hashlib
import json
from typing import Any, Callable, Mapping

from .analyst import MAX_OUTPUT_TOKENS, MAX_PROMPT_CHARS, MODEL, STANCE_RANK, _parse
from .review_gate import ReviewGateResult, evaluate_review_gate

CANDIDATE_ANALYST_SYSTEM = (
    "你是 Emergenzix 的候选交易审查员。只评价给定 candidate 本身，不执行交易、不设置数量/止损/杠杆。"
    "必须引用 candidate_id、入场、止损、R、TP、失效条件和正反证据。只输出 JSON："
    "candidate_id(string), side(string), thesis(string), evidence_for(list[string]), "
    "evidence_against(list[string]), invalidation(string), risk_reward_comment(string), "
    "agreement(AGREE|DISAGREE|UNCERTAIN), risk_stance(NORMAL|REDUCE|BLOCK), confidence(0..1), "
    "what_would_change_mind(string)。risk_stance 只能降低风险。"
)

CANDIDATE_CRITIC_SYSTEM = (
    "你是候选交易的红队审查者。只针对同一个 candidate_id 找致命漏洞：止损是否过近/过远、"
    "入场是否追价、与4h趋势是否冲突、跳空风险、失效条件是否明确。只输出 JSON："
    "candidate_id(string), fatal_flaw(string), counter_scenario(string), "
    "final_risk_stance(NORMAL|REDUCE|BLOCK), confidence(0..1), what_would_change_mind(string)。"
    "只能维持或降低风险，不能放行或提高风险。"
)


def make_candidate(
    *,
    symbol: str,
    side: str,
    entry_reference: float,
    stop: float,
    reference_ts: int,
    planned_qty: float,
    planned_risk_usdt: float,
    planned_risk_pct: float,
    trend_4h: str,
    atr: float,
    setup: str = "",
    tp_levels: Mapping[str, float] | None = None,
    invalidation: str = "",
) -> dict[str, Any]:
    raw = f"{symbol}|{side}|{int(reference_ts)}|{entry_reference:.8f}|{stop:.8f}"
    cid = "C-" + hashlib.sha256(raw.encode("utf-8")).hexdigest()[:16]
    return {
        "candidate_id": cid, "symbol": symbol, "side": side,
        "entry_reference": round(float(entry_reference), 8),
        "stop": round(float(stop), 8),
        "r_distance": round(abs(float(entry_reference) - float(stop)), 8),
        "planned_qty": round(float(planned_qty), 10),
        "planned_risk_usdt": round(float(planned_risk_usdt), 4),
        "planned_risk_pct": round(float(planned_risk_pct), 4),
        "trend_4h": trend_4h, "atr": round(float(atr), 8), "setup": setup,
        "tp_levels": dict(tp_levels or {}), "reference_ts": int(reference_ts),
        "invalidation": invalidation or (
            "price closes beyond hard stop; 4h trend flips against the trade"
        ),
    }


def build_candidate_context(candidate: Mapping[str, Any], *, bars: list[dict] | None = None,
                            state: Mapping[str, Any] | None = None,
                            risk_policy: str | None = None,
                            questions: list[str] | None = None) -> dict[str, Any]:
    ctx: dict[str, Any] = {
        "candidate": dict(candidate),
        "bars": (bars or [])[-8:],
        "state": dict(state or {}),
        "risk_policy": risk_policy or (
            "A hard gap cap; total hard-stop risk 15%; 15m cap 10%; 4h A/B priority; "
            "model advisory only, can only reduce/block; no live orders."
        ),
        "questions": questions or [
            "Is this exact entry/stop structure justified by the evidence?",
            "What is the strongest reason this candidate fails?",
        ],
    }
    return ctx


def _compact(ctx: Mapping[str, Any]) -> dict[str, Any]:
    return {
        "candidate": ctx.get("candidate", {}),
        "bars": (ctx.get("bars") or [])[-8:],
        "state": ctx.get("state", {}),
        "risk_policy": ctx.get("risk_policy", ""),
        "questions": ctx.get("questions", []),
    }


def _validate_analyst(obj: dict[str, Any] | None, cid: str) -> dict[str, Any] | None:
    if not isinstance(obj, dict) or str(obj.get("candidate_id", "")) != cid:
        return None
    stance = str(obj.get("risk_stance", "")).upper()
    agreement = str(obj.get("agreement", "")).upper()
    if stance not in ("NORMAL", "REDUCE", "BLOCK") or agreement not in ("AGREE", "DISAGREE", "UNCERTAIN"):
        return None
    try:
        conf = max(0.0, min(1.0, float(obj.get("confidence", 0.0))))
    except Exception:
        return None
    return {
        "candidate_id": cid, "side": str(obj.get("side", ""))[:20],
        "thesis": str(obj.get("thesis", ""))[:800],
        "evidence_for": [str(x)[:240] for x in (obj.get("evidence_for") or [])][:6],
        "evidence_against": [str(x)[:240] for x in (obj.get("evidence_against") or [])][:6],
        "invalidation": str(obj.get("invalidation", ""))[:400],
        "risk_reward_comment": str(obj.get("risk_reward_comment", ""))[:400],
        "agreement": agreement, "risk_stance": stance, "confidence": conf,
        "what_would_change_mind": str(obj.get("what_would_change_mind", ""))[:400],
    }


def _validate_critic(obj: dict[str, Any] | None, cid: str) -> dict[str, Any] | None:
    if not isinstance(obj, dict) or str(obj.get("candidate_id", "")) != cid:
        return None
    stance = str(obj.get("final_risk_stance", "")).upper()
    if stance not in ("NORMAL", "REDUCE", "BLOCK"):
        return None
    try:
        conf = max(0.0, min(1.0, float(obj.get("confidence", 0.0))))
    except Exception:
        return None
    return {
        "candidate_id": cid, "fatal_flaw": str(obj.get("fatal_flaw", ""))[:500],
        "counter_scenario": str(obj.get("counter_scenario", ""))[:500],
        "final_risk_stance": stance, "confidence": conf,
        "what_would_change_mind": str(obj.get("what_would_change_mind", ""))[:400],
    }


def run_candidate_review(
    context: Mapping[str, Any],
    *,
    call_brain: Callable[..., Any],
    url: str = "http://127.0.0.1:18100",
    timeout: int = 90,
) -> dict[str, Any]:
    candidate = context.get("candidate") or {}
    cid = str(candidate.get("candidate_id", ""))
    base: dict[str, Any] = {
        "advisory_only": True, "valid": False, "candidate_id": cid,
        "candidate": dict(candidate), "final_risk_stance": "BLOCK",
        "analyst": None, "critic": None, "raw_analyst": "", "raw_critic": "",
        "model": MODEL, "prompt_chars": 0,
    }
    if not cid:
        base["error"] = "missing candidate_id; fail closed"
        return base
    prompt = json.dumps(_compact(context), ensure_ascii=False, sort_keys=True)[:MAX_PROMPT_CHARS]
    base["prompt_chars"] = len(prompt)
    try:
        r1 = call_brain(url, MODEL, CANDIDATE_ANALYST_SYSTEM, prompt, timeout=timeout,
                        max_tokens=MAX_OUTPUT_TOKENS, temperature=0.1)
        raw1 = r1.get("content") if isinstance(r1, Mapping) else ""
        base["raw_analyst"] = (raw1 or "")[:2000]
        analyst = _validate_analyst(_parse(raw1 or ""), cid)
        if analyst is None:
            base["error"] = "candidate analyst invalid/mismatched; fail closed"
            return base
        base["analyst"] = analyst
        critic_prompt = json.dumps({"context": _compact(context), "analyst": analyst},
                                   ensure_ascii=False, sort_keys=True)[:MAX_PROMPT_CHARS]
        r2 = call_brain(url, MODEL, CANDIDATE_CRITIC_SYSTEM, critic_prompt, timeout=timeout,
                        max_tokens=MAX_OUTPUT_TOKENS, temperature=0.1)
        raw2 = r2.get("content") if isinstance(r2, Mapping) else ""
        base["raw_critic"] = (raw2 or "")[:2000]
        critic = _validate_critic(_parse(raw2 or ""), cid)
        if critic is None:
            base.update({"valid": True, "final_risk_stance": analyst["risk_stance"],
                         "error": "critic invalid; analyst stance used; fail-closed on candidate mismatch"})
            return base
        base["critic"] = critic
        final = analyst["risk_stance"]
        if STANCE_RANK[critic["final_risk_stance"]] > STANCE_RANK[final]:
            final = critic["final_risk_stance"]
        base.update({"valid": True, "final_risk_stance": final, "error": None})
        return base
    except Exception as exc:
        base["valid"] = False
        base["final_risk_stance"] = "BLOCK"
        base["error"] = repr(exc)[:300]
        return base


def evaluate_candidate_gate(report: Mapping[str, Any] | None, candidate_id: str) -> ReviewGateResult:
    """A review can only gate the exact candidate; mismatch is fail-closed."""
    if not isinstance(report, Mapping) or str(report.get("candidate_id", "")) != str(candidate_id):
        return ReviewGateResult("INVALID", False, False, 0.0, "HIGH_RISK", 1.0,
                                "candidate_id mismatch/missing; fail closed")
    return evaluate_review_gate(report)

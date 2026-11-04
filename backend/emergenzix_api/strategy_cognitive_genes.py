"""Three cognitive-response genes shared by strategy research assets."""

from __future__ import annotations

import json
import re
from typing import Any, Iterable


STATE_RESPONSE = "STATE_RESPONSE"
PATH_FOLLOWING = "PATH_FOLLOWING"
PROBE_THEN_CONFIRM = "PROBE_THEN_CONFIRM"
COGNITIVE_MODES = {STATE_RESPONSE, PATH_FOLLOWING, PROBE_THEN_CONFIRM}
GENE_VERSION = "strategy-cognitive-gene/v1"

HYBRID_TOKENS = (
    "eami", "nemt", "probe", "试仓", "ensemble",
    "regime-router", "regime_router", "dual-horizon", "多周期状态路由",
)
STATE_TOKENS = (
    "mean-reversion", "reversion", "rsi", "zscore", "vwap", "stochastic",
    "order-flow", "order_flow", "depth", "absorption", "liquidity",
    "funding", "basis", "liquidation", "回归", "订单流", "盘口", "吸收",
    "资金费率", "基差", "强平", "状态响应",
)
PATH_TOKENS = (
    "turtle", "trend", "breakout", "momentum", "moving-average", "ema",
    "sma", "macd", "donchian", "趋势", "突破", "均线", "动量", "路径跟随",
)


def infer_cognitive_mode(payload: dict[str, Any]) -> tuple[str, str]:
    """Return a mode plus whether it was explicit or provisionally inferred."""
    explicit = payload.get("cognitive_mode")
    if explicit is not None:
        if explicit not in COGNITIVE_MODES:
            raise ValueError(f"invalid cognitive_mode: {explicit}")
        return str(explicit), "EXPLICIT"
    semantic_fields = {
        key: payload.get(key)
        for key in ("strategy_id", "title", "family", "hypothesis", "rules")
        if payload.get(key) is not None
    }
    searchable = json.dumps(semantic_fields, ensure_ascii=False, sort_keys=True).lower()

    def contains(token: str) -> bool:
        if token.isascii():
            return re.search(
                rf"(?<![a-z0-9]){re.escape(token)}(?![a-z0-9])", searchable
            ) is not None
        return token in searchable

    if any(contains(token) for token in HYBRID_TOKENS):
        return PROBE_THEN_CONFIRM, "PROVISIONAL_INFERENCE"
    if any(contains(token) for token in STATE_TOKENS):
        return STATE_RESPONSE, "PROVISIONAL_INFERENCE"
    if any(contains(token) for token in PATH_TOKENS):
        return PATH_FOLLOWING, "PROVISIONAL_INFERENCE"
    return PROBE_THEN_CONFIRM, "PROVISIONAL_INFERENCE"


def combine_cognitive_modes(payloads: Iterable[dict[str, Any]]) -> str:
    modes = {infer_cognitive_mode(payload)[0] for payload in payloads}
    if not modes:
        raise ValueError("at least one parent definition is required")
    if len(modes) == 1:
        return next(iter(modes))
    return PROBE_THEN_CONFIRM


def cognitive_profile(
    *, strategy_id: str, payloads: list[dict[str, Any]], evidence_inputs: list[str]
) -> dict[str, Any]:
    resolved = [infer_cognitive_mode(payload) for payload in payloads]
    modes = {item[0] for item in resolved}
    mode = next(iter(modes)) if len(modes) == 1 else PROBE_THEN_CONFIRM
    status = (
        "EXPLICIT" if resolved and all(item[1] == "EXPLICIT" for item in resolved)
        else "PROVISIONAL_INFERENCE"
    )
    evidence = evidence_inputs or ["UNSPECIFIED_REQUIRES_REVIEW"]
    if mode == STATE_RESPONSE:
        details = {
            "early_probe_allowed": True,
            "price_confirmation": "价格确认不是初始试仓的必要条件，但必须用于验证或否定状态判断。",
            "pyramiding_trigger": "内部市场状态持续且风险层允许时才可增加仓位。",
            "conflict_policy": "内部状态与价格路径冲突时停止加仓，缩减到试仓或退出。",
            "exit_trigger": "状态失效、反向力量出现或保护性价格止损任一触发。",
        }
    elif mode == PATH_FOLLOWING:
        details = {
            "early_probe_allowed": False,
            "price_confirmation": "必须等待突破、趋势或其他已完成价格路径确认。",
            "pyramiding_trigger": "只有价格继续沿确认方向运行时才可增加仓位。",
            "conflict_policy": "解释性状态不得覆盖已定义的价格路径与风险退出规则。",
            "exit_trigger": "价格路径失效、反向确认或保护性价格止损任一触发。",
        }
    else:
        details = {
            "early_probe_allowed": True,
            "price_confirmation": "状态模型可以触发小仓试探；扩大仓位必须等待价格路径确认。",
            "pyramiding_trigger": "内部状态与价格路径方向一致后分级加仓。",
            "conflict_policy": "状态与价格冲突时不得扩大仓位，应保留试仓、减仓或退出。",
            "exit_trigger": "内部状态失效、路径反转或保护性价格止损任一触发。",
        }
    return {
        "gene_version": GENE_VERSION,
        "strategy_id": strategy_id,
        "cognitive_mode": mode,
        "classification_status": status,
        "market_evidence": evidence,
        **details,
    }

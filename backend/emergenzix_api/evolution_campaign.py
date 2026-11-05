"""Fail-closed contract and lineage helpers for GPU evolution campaigns."""

from __future__ import annotations

import hashlib
import json
import math
from typing import Any, Mapping, Sequence


SCHEMA_VERSION = "emergenzix-evolution-campaign-v1"
FITNESS = (
    "median_return", "p05_return", "max_drawdown", "turnover", "regime_coverage",
)
MAXIMIZE = {"median_return", "p05_return", "regime_coverage"}
MINIMIZE = {"max_drawdown", "turnover"}


def canonical_sha256(value: object) -> str:
    payload = json.dumps(
        value, sort_keys=True, separators=(",", ":"), ensure_ascii=True,
        allow_nan=False,
    ).encode()
    return hashlib.sha256(payload).hexdigest()


def validate_campaign(config: Mapping[str, Any]) -> dict[str, Any]:
    """Validate the deliberately narrow v1 campaign contract."""
    required = {
        "campaign", "parent", "candidate_budget", "generation_budget",
        "gpu_node", "fitness", "blind_validation", "automatic_promotion",
    }
    missing = sorted(required - set(config))
    if missing:
        raise ValueError(f"campaign is missing required fields: {', '.join(missing)}")
    if not str(config["campaign"]).strip() or not str(config["parent"]).strip():
        raise ValueError("campaign and parent must be non-empty")
    if not 2 <= int(config["candidate_budget"]) <= 256:
        raise ValueError("candidate_budget must be between 2 and 256")
    if not 1 <= int(config["generation_budget"]) <= 50:
        raise ValueError("generation_budget must be between 1 and 50")
    if config["gpu_node"] != "a10g":
        raise ValueError("v1 campaigns must be routed to a10g")
    if tuple(config["fitness"]) != FITNESS:
        raise ValueError("fitness objectives must match the fixed v1 contract")
    if config["blind_validation"] != "cpu":
        raise ValueError("blind validation must remain on cpu")
    if config["automatic_promotion"] is not False:
        raise ValueError("automatic promotion must be explicitly disabled")
    normalized = {
        **dict(config),
        "schema_version": SCHEMA_VERSION,
        "mode": "RESEARCH_ONLY",
        "orders_created": False,
        "paper_order_permission": False,
        "testnet_order_permission": False,
        "live_order_permission": False,
    }
    normalized["campaign_id"] = canonical_sha256(normalized)
    return normalized


def candidate_record(
    *, campaign_id: str, generation: int, ordinal: int, parent_ids: Sequence[str],
    parameters: Mapping[str, float | int], fitness: Mapping[str, float],
    seed: int, environment: Mapping[str, Any],
    diagnostics: Mapping[str, Any] | None = None,
    qualification: Mapping[str, Any] | None = None,
) -> dict[str, Any]:
    if generation < 1 or ordinal < 0 or not parent_ids:
        raise ValueError("candidate lineage is incomplete")
    if set(fitness) != set(FITNESS):
        raise ValueError("candidate fitness is incomplete")
    if any(not math.isfinite(float(value)) for value in fitness.values()):
        raise ValueError("candidate fitness must be finite")
    body = {
        "schema_version": "emergenzix-evolution-candidate-v1",
        "campaign_id": campaign_id,
        "generation": generation,
        "ordinal": ordinal,
        "parent_ids": list(parent_ids),
        "parameters": dict(parameters),
        "fitness": {name: float(fitness[name]) for name in FITNESS},
        "seed": int(seed),
        "environment": dict(environment),
        "diagnostics": dict(diagnostics or {}),
        "qualification": dict(qualification or {}),
        "automatic_promotion": False,
        "order_permission": False,
    }
    return {**body, "candidate_id": canonical_sha256(body)}


def qualification_gate(
    *, fitness: Mapping[str, float], diagnostics: Mapping[str, float],
    parent_fitness: Mapping[str, float], min_median_rebalances: float,
    min_active_path_rate: float, min_regime_coverage: float,
    min_parent_objectives_improved: int,
) -> dict[str, Any]:
    """Apply pre-registered anti-inactivity and parent-relative gates."""
    improved = [
        name for name in FITNESS
        if (fitness[name] > parent_fitness[name] if name in MAXIMIZE
            else fitness[name] < parent_fitness[name])
    ]
    checks = {
        "minimum_median_rebalances": (
            float(diagnostics.get("median_rebalances", 0)) >= min_median_rebalances
        ),
        "minimum_active_path_rate": (
            float(diagnostics.get("active_path_rate", 0)) >= min_active_path_rate
        ),
        "minimum_regime_coverage": (
            float(fitness["regime_coverage"]) >= min_regime_coverage
        ),
        "relative_parent_improvement": (
            len(improved) >= min_parent_objectives_improved
        ),
        "parent_tail_not_worse": fitness["p05_return"] >= parent_fitness["p05_return"],
    }
    return {
        "eligible_for_cpu_blind_validation": all(checks.values()),
        "checks": checks,
        "parent_objectives_improved": improved,
        "parent_objectives_improved_count": len(improved),
    }


def dominates(left: Mapping[str, float], right: Mapping[str, float]) -> bool:
    no_worse = all(
        left[name] >= right[name] if name in MAXIMIZE else left[name] <= right[name]
        for name in FITNESS
    )
    strictly_better = any(
        left[name] > right[name] if name in MAXIMIZE else left[name] < right[name]
        for name in FITNESS
    )
    return no_worse and strictly_better


def pareto_front(records: Sequence[Mapping[str, Any]]) -> list[Mapping[str, Any]]:
    return [
        candidate for index, candidate in enumerate(records)
        if not any(
            index != other_index
            and dominates(other["fitness"], candidate["fitness"])
            for other_index, other in enumerate(records)
        )
    ]


def build_cpu_validation_export(
    campaign: Mapping[str, Any], candidates: Sequence[Mapping[str, Any]], *, limit: int = 8,
) -> dict[str, Any]:
    if campaign.get("blind_validation") != "cpu":
        raise ValueError("campaign is not eligible for CPU blind validation")
    front = sorted(pareto_front(candidates), key=lambda row: row["candidate_id"])
    selected = front[:limit]
    body = {
        "schema_version": "emergenzix-cpu-blind-validation-queue-v1",
        "campaign_id": campaign["campaign_id"],
        "candidate_packages": [row["candidate_id"] for row in selected],
        "selection": "pareto-front-id-order",
        "hidden_data_disclosed_to_gpu": False,
        "automatic_promotion": False,
        "order_permission": False,
        "status": (
            "AWAITING_CPU_BLIND_VALIDATION" if selected
            else "NO_QUALIFIED_CANDIDATES"
        ),
    }
    return {**body, "export_id": canonical_sha256(body)}

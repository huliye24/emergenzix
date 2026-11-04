"""Deterministic two-parent genome crossover for research strategy proposals."""

from __future__ import annotations

import copy
import hashlib
import json
import random
from typing import Any


class BreedingError(ValueError):
    pass


def _canonical(value: Any) -> bytes:
    return json.dumps(value, sort_keys=True, separators=(",", ":"), allow_nan=False).encode()


def _is_numeric_range(value: Any) -> bool:
    return (
        isinstance(value, list) and len(value) == 2
        and all(isinstance(item, (int, float)) and not isinstance(item, bool) for item in value)
    )


def _merge_action_space(left: dict[str, Any], right: dict[str, Any]) -> dict[str, Any]:
    merged: dict[str, Any] = {}
    for key in sorted(set(left) | set(right)):
        if key not in left:
            merged[key] = copy.deepcopy(right[key])
        elif key not in right:
            merged[key] = copy.deepcopy(left[key])
        elif left[key] == right[key]:
            merged[key] = copy.deepcopy(left[key])
        elif _is_numeric_range(left[key]) and _is_numeric_range(right[key]):
            low, high = max(left[key][0], right[key][0]), min(left[key][1], right[key][1])
            if low > high:
                raise BreedingError(f"parents have incompatible action range: {key}")
            merged[key] = [low, high]
        elif isinstance(left[key], list) and isinstance(right[key], list):
            overlap = [item for item in left[key] if item in right[key]]
            if not overlap:
                raise BreedingError(f"parents have incompatible action choices: {key}")
            merged[key] = overlap
        else:
            raise BreedingError(f"parents have incompatible action definition: {key}")
    return merged


def _merge_regimes(left: dict[str, Any], right: dict[str, Any]) -> dict[str, Any]:
    merged: dict[str, Any] = {}
    for key in sorted(set(left) | set(right)):
        values = []
        for source in (left.get(key, []), right.get(key, [])):
            if not isinstance(source, list):
                raise BreedingError(f"target regime field must be a list: {key}")
            values.extend(source)
        merged[key] = sorted(set(values))
    return merged


def breed_member_proposal(
    *, parent_a: dict[str, Any], parent_b: dict[str, Any],
    child_member_id: str, child_strategy_id: str, child_strategy_version: str,
    random_seed: int, mutation_overrides: dict[str, Any] | None = None,
    created_by: str = "eami-breeding-engine",
) -> dict[str, Any]:
    """Create an auditable child payload without registering or promoting it."""
    if parent_a["member_id"] == parent_b["member_id"]:
        raise BreedingError("two distinct parents are required")
    if parent_a["population_id"] != parent_b["population_id"]:
        raise BreedingError("parents must belong to the same population")
    left, right = copy.deepcopy(parent_a["genome"]), copy.deepcopy(parent_b["genome"])
    rng = random.Random(random_seed)
    genome, provenance = {}, {}
    for gene in sorted(set(left) | set(right)):
        if gene not in left:
            genome[gene], provenance[gene] = right[gene], parent_b["member_id"]
        elif gene not in right:
            genome[gene], provenance[gene] = left[gene], parent_a["member_id"]
        elif left[gene] == right[gene]:
            genome[gene], provenance[gene] = left[gene], "BOTH"
        elif rng.random() < 0.5:
            genome[gene], provenance[gene] = left[gene], parent_a["member_id"]
        else:
            genome[gene], provenance[gene] = right[gene], parent_b["member_id"]
    overrides = copy.deepcopy(mutation_overrides or {})
    for gene, value in overrides.items():
        genome[gene], provenance[gene] = value, "EXPLICIT_MUTATION"
    payload = {
        "member_id": child_member_id,
        "population_id": parent_a["population_id"],
        "generation": max(int(parent_a["generation"]), int(parent_b["generation"])) + 1,
        "strategy_id": child_strategy_id,
        "strategy_version": child_strategy_version,
        "parent_member_ids": [parent_a["member_id"], parent_b["member_id"]],
        "random_seed": random_seed,
        "genome": genome,
        "action_space": _merge_action_space(parent_a["action_space"], parent_b["action_space"]),
        "mutation": {
            "operator": "TWO_PARENT_CROSSOVER",
            "source": f"{parent_a['member_id']} x {parent_b['member_id']}",
            "gene_provenance": provenance,
            "changed_genes": sorted(overrides),
        },
        "target_regimes": _merge_regimes(parent_a["target_regimes"], parent_b["target_regimes"]),
        "created_by": created_by,
        "review_required": True,
        "automatic_promotion": False,
        "order_permission": False,
    }
    payload["proposal_sha256"] = hashlib.sha256(_canonical(payload)).hexdigest()
    return payload

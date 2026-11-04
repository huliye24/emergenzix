import copy

import pytest

from emergenzix_api.strategy_breeding import BreedingError, breed_member_proposal


def _parent(member_id, generation, offset, target_range=(-0.5, 0.5)):
    return {
        "member_id": member_id, "population_id": "eami-core", "generation": generation,
        "genome": {f"gene_{index}": index + offset for index in range(12)},
        "action_space": {"target_position": list(target_range), "confirmation": [1, 6]},
        "target_regimes": {"states": ["TREND" if offset == 0 else "RANGE"]},
    }


def test_crossover_is_deterministic_and_does_not_mutate_parents():
    left, right = _parent("left", 1, 0), _parent("right", 2, 100)
    original_left, original_right = copy.deepcopy(left), copy.deepcopy(right)
    kwargs = dict(
        parent_a=left, parent_b=right, child_member_id="child-1",
        child_strategy_id="child-strategy", child_strategy_version="1.0.0",
        random_seed=42, mutation_overrides={"new_gene": 0.25},
    )
    first, second = breed_member_proposal(**kwargs), breed_member_proposal(**kwargs)
    assert first == second
    assert left == original_left and right == original_right
    assert first["parent_member_ids"] == ["left", "right"]
    assert first["generation"] == 3
    assert first["mutation"]["gene_provenance"]["new_gene"] == "EXPLICIT_MUTATION"
    assert first["automatic_promotion"] is False
    assert first["order_permission"] is False


def test_different_seed_changes_inherited_genome():
    left, right = _parent("left", 1, 0), _parent("right", 1, 100)
    common = dict(
        parent_a=left, parent_b=right, child_member_id="child",
        child_strategy_id="child-strategy", child_strategy_version="1.0.0",
    )
    assert breed_member_proposal(**common, random_seed=1)["genome"] != breed_member_proposal(**common, random_seed=2)["genome"]


def test_incompatible_action_spaces_fail_closed():
    left = _parent("left", 1, 0, (-0.5, -0.2))
    right = _parent("right", 1, 100, (0.2, 0.5))
    with pytest.raises(BreedingError, match="incompatible action range"):
        breed_member_proposal(
            parent_a=left, parent_b=right, child_member_id="child",
            child_strategy_id="child-strategy", child_strategy_version="1.0.0",
            random_seed=1,
        )

from __future__ import annotations

import json
from pathlib import Path

import pytest

from emergenzix_api.daily_evolution_loop import (
    DailyEvolutionError,
    run_daily_evolution,
)
from emergenzix_api.research_memory import ResearchMemory


def _seed_memory(root):
    memory = ResearchMemory(root)
    for ordinal in (1, 2):
        strategy_id = f"parent-{ordinal}"
        memory.register_strategy_payload({
            "strategy_id": strategy_id,
            "version": "1.0.0",
            "title": f"Parent {ordinal}",
            "status": "RESEARCH_CANDIDATE",
            "hypothesis": "parent evidence",
            "rules": {"threshold": ordinal},
            "automatic_promotion": False,
            "order_permission": False,
        })
        memory.register_population_member({
            "member_id": f"parent-{ordinal}-member",
            "population_id": "test-population",
            "generation": 0,
            "strategy_id": strategy_id,
            "strategy_version": "1.0.0",
            "parent_member_ids": [],
            "random_seed": ordinal,
            "genome": {"threshold": ordinal, "shared": 1},
            "action_space": {"target_position": [-0.5, 0.5]},
            "mutation": {"operator": "ROOT"},
            "target_regimes": {"states": ["TREND", "RANGE"]},
            "created_by": "test",
        })
    return memory


def test_session_ends_with_new_strategies_and_is_resumable(tmp_path):
    root = tmp_path / "memory"
    memory = _seed_memory(root)
    first = run_daily_evolution(
        research_root=root, budget_minutes=60, random_seed=20261104
    )

    assert first["new_strategy_count"] == 5
    assert {item["mode"] for item in first["new_strategies"]} == {
        "PARAMETER_MUTATION",
        "CROSSOVER",
        "DEFECT_REPAIR",
        "RANDOM_EXPLORATION",
        "COMPONENT_EXPLORATION",
    }
    assert all(item["current_stage"] == "EXPLORER" for item in first["new_strategies"])
    assert all(item["order_permission"] is False for item in first["new_strategies"])
    assert all(
        Path(item["strategy_markdown_path"]).is_file()
        and Path(item["definition_json_path"]).is_file()
        for item in first["new_strategies"]
    )
    assert len(memory.list_strategies()) == 7
    assert len(memory.list_population_members()) == 7

    assert memory.get_simulation(first["session_id"])["status"] == (
        "COMPLETED_REPRODUCTION_PENDING_EVALUATION"
    )
    checkpoint = json.loads((root / "daily_evolution_checkpoint.json").read_text())
    assert checkpoint["latest_session_id"] == first["session_id"]
    assert memory.verify() == {"ok": True, "failures": []}

    second = run_daily_evolution(
        research_root=root, budget_minutes=60, random_seed=20261104
    )
    assert second["report_sha256"] == first["report_sha256"]
    assert len(memory.list_strategies()) == 7
    assert len(memory.list_population_members()) == 7


def test_budget_is_bounded_and_population_is_required(tmp_path):
    with pytest.raises(DailyEvolutionError, match="between 60 and 120"):
        run_daily_evolution(
            research_root=tmp_path / "short", budget_minutes=59, random_seed=1
        )
    with pytest.raises(DailyEvolutionError, match="no active population"):
        run_daily_evolution(
            research_root=tmp_path / "empty", budget_minutes=90, random_seed=1
        )

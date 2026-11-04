from __future__ import annotations

import json
import sqlite3
from pathlib import Path

import pytest

from emergenzix_api.research_memory import ResearchMemory, ResearchMemoryError


def _strategy(path, *, title="Pyramid"):
    path.write_text(
        json.dumps(
            {
                "strategy_id": "pyramid",
                "version": "1.0.0",
                "title": title,
                "status": "RESEARCH_CANDIDATE",
                "hypothesis": "add to confirmed winners",
                "rules": {"add_only_to_winner": True},
            }
        ),
        encoding="utf-8",
    )


def test_strategy_and_simulation_are_immutable_and_verifiable(tmp_path):
    memory = ResearchMemory(tmp_path / "memory")
    source = tmp_path / "strategy.json"
    _strategy(source)
    strategy = memory.register_strategy(source)
    assert memory.register_strategy(source)["content_sha256"] == strategy["content_sha256"]

    artifact = tmp_path / "summary.log"
    artifact.write_text("20611 messages\n", encoding="utf-8")
    run = memory.record_simulation(
        run_id="abides-smoke-1",
        run_kind="ENGINE_VALIDATION",
        engine="ABIDES",
        engine_version="c4bf157",
        artifact_paths=[artifact],
        parameters={"seed": 20261104},
        metrics={"messages": 20611},
        status="COMPLETED",
        notes="isolated smoke",
        strategy_id="pyramid",
        strategy_version="1.0.0",
        random_seed=20261104,
        initial_cash=10000.0,
    )
    assert run["strategy_sha256"] == strategy["content_sha256"]
    assert memory.record_simulation(
        run_id="abides-smoke-1", run_kind="ENGINE_VALIDATION", engine="ABIDES",
        engine_version="c4bf157", artifact_paths=[artifact], parameters={"seed": 20261104},
        metrics={"messages": 20611}, status="COMPLETED", notes="isolated smoke",
        strategy_id="pyramid", strategy_version="1.0.0", random_seed=20261104,
        initial_cash=10000.0,
    )["record_sha256"] == run["record_sha256"]
    assert memory.verify() == {"ok": True, "failures": []}
    report = memory.root / run["report_path"]
    assert "pyramid · 1.0.0" in report.read_text(encoding="utf-8")

    with sqlite3.connect(memory.db_path) as connection, pytest.raises(sqlite3.IntegrityError):
        connection.execute("UPDATE simulation_runs SET status='DELETED' WHERE run_id='abides-smoke-1'")

    artifact.write_text("changed\n", encoding="utf-8")
    assert memory.verify()["ok"] is False


def test_same_strategy_version_rejects_different_content(tmp_path):
    memory = ResearchMemory(tmp_path / "memory")
    source = tmp_path / "strategy.json"
    _strategy(source)
    memory.register_strategy(source)
    _strategy(source, title="Changed")
    with pytest.raises(ResearchMemoryError, match="different content"):
        memory.register_strategy(source)


def test_base_catalog_registers_30_safe_immutable_definitions(tmp_path):
    memory = ResearchMemory(tmp_path / "memory")
    catalog = (
        Path(__file__).parents[2]
        / "research"
        / "strategy_catalog"
        / "eami_base_strategies_v1.json"
    )
    first = memory.register_strategy_catalog(catalog)
    second = memory.register_strategy_catalog(catalog)
    assert first["strategy_count"] == 30
    assert first["executable_count"] == 0
    assert first["automatic_promotion"] is False
    assert first["order_permission"] is False
    assert len(memory.list_strategies()) == 30
    assert [item["content_sha256"] for item in first["registered"]] == [
        item["content_sha256"] for item in second["registered"]
    ]
    assert memory.verify() == {"ok": True, "failures": []}


def test_base_catalog_rejects_unsafe_permission_and_wrong_size(tmp_path):
    source = (
        Path(__file__).parents[2]
        / "research"
        / "strategy_catalog"
        / "eami_base_strategies_v1.json"
    )
    payload = json.loads(source.read_text(encoding="utf-8"))
    unsafe = tmp_path / "unsafe.json"
    payload["strategies"][0]["order_permission"] = True
    unsafe.write_text(json.dumps(payload), encoding="utf-8")
    with pytest.raises(ResearchMemoryError, match="disable order permission"):
        ResearchMemory(tmp_path / "unsafe-memory").register_strategy_catalog(unsafe)

    payload["strategies"][0]["order_permission"] = False
    payload["strategies"].pop()
    short = tmp_path / "short.json"
    short.write_text(json.dumps(payload), encoding="utf-8")
    with pytest.raises(ResearchMemoryError, match="exactly 30"):
        ResearchMemory(tmp_path / "short-memory").register_strategy_catalog(short)


def test_run_id_rejects_different_evidence(tmp_path):
    memory = ResearchMemory(tmp_path / "memory")
    artifact = tmp_path / "artifact.txt"
    artifact.write_text("first", encoding="utf-8")
    kwargs = dict(
        run_id="run-1", run_kind="BACKTEST", engine="test", engine_version="1",
        artifact_paths=[artifact], parameters={}, metrics={}, status="COMPLETED", notes="",
    )
    memory.record_simulation(**kwargs)
    artifact.write_text("second", encoding="utf-8")
    with pytest.raises(ResearchMemoryError, match="different simulation evidence"):
        memory.record_simulation(**kwargs)


def _member(member_id="root-1", *, parents=None, generation=0):
    return {
        "member_id": member_id,
        "population_id": "eami-core",
        "generation": generation,
        "strategy_id": "pyramid",
        "strategy_version": "1.0.0",
        "parent_member_ids": parents or [],
        "random_seed": 20261104 + generation,
        "genome": {"probe_fraction": 0.1, "atr_multiple": 2.0 + generation},
        "action_space": {"target_position": [-1.0, 1.0]},
        "mutation": {"operator": "ROOT" if generation == 0 else "GAUSSIAN"},
        "target_regimes": {"allowed": ["TREND", "RANGE"]},
        "created_by": "test",
    }


def _bound_run(memory, tmp_path, run_id):
    artifact = tmp_path / f"{run_id}.json"
    artifact.write_text('{"equity": 10020}', encoding="utf-8")
    return memory.record_simulation(
        run_id=run_id,
        run_kind="PAPER_REPLAY",
        engine="FinRL",
        engine_version="test",
        artifact_paths=[artifact],
        parameters={"seed": 7},
        metrics={"return": 0.002},
        status="COMPLETED",
        notes="population evidence",
        strategy_id="pyramid",
        strategy_version="1.0.0",
        random_seed=7,
        initial_cash=10000,
    )


def _evaluation(member_id, run_id, evaluation_id, outcome):
    return {
        "evaluation_id": evaluation_id,
        "member_id": member_id,
        "run_id": run_id,
        "training_window": {"start": "2025-01-01", "end": "2025-06-30"},
        "oos_results": {"return": 0.01},
        "novelty_metrics": {"behavior_distance": 0.4},
        "risk_metrics": {"max_drawdown": 0.03},
        "outcome": outcome,
        "notes": "retained regardless of outcome",
    }


def test_population_tracks_ancestry_failures_and_evidence_gated_promotion(tmp_path):
    memory = ResearchMemory(tmp_path / "memory")
    source = tmp_path / "strategy.json"
    _strategy(source)
    memory.register_strategy(source)
    root = memory.register_population_member(_member())
    assert root["current_stage"] == "EXPLORER"
    assert root["automatic_promotion"] is False

    _bound_run(memory, tmp_path, "failed-run")
    failed = memory.record_population_evaluation(
        _evaluation("root-1", "failed-run", "eval-failed", "FAILURE")
    )
    assert failed["outcome"] == "FAILURE"
    with pytest.raises(ResearchMemoryError, match="SUCCESS"):
        memory.transition_population_member(
            {
                "member_id": "root-1",
                "to_stage": "CHALLENGER",
                "evaluation_id": "eval-failed",
                "rationale": "must not promote",
                "recorded_by": "test",
            }
        )

    _bound_run(memory, tmp_path, "success-run")
    memory.record_population_evaluation(
        _evaluation("root-1", "success-run", "eval-success", "SUCCESS")
    )
    event = memory.transition_population_member(
        {
            "member_id": "root-1",
            "to_stage": "CHALLENGER",
            "evaluation_id": "eval-success",
            "rationale": "reviewed OOS evidence",
            "recorded_by": "test",
        }
    )
    assert event["from_stage"] == "EXPLORER"
    assert memory.get_population_member("root-1")["current_stage"] == "CHALLENGER"

    child = memory.register_population_member(
        _member("child-1", parents=["root-1"], generation=1)
    )
    assert child["parent_member_ids"] == ["root-1"]
    assert child["mutation"]["operator"] == "GAUSSIAN"
    assert memory.verify() == {"ok": True, "failures": []}

    with sqlite3.connect(memory.db_path) as connection, pytest.raises(
        sqlite3.IntegrityError
    ):
        connection.execute(
            "UPDATE population_members SET generation=99 WHERE member_id='child-1'"
        )


def test_population_rejects_unbound_simulation_evidence(tmp_path):
    memory = ResearchMemory(tmp_path / "memory")
    source = tmp_path / "strategy.json"
    _strategy(source)
    memory.register_strategy(source)
    memory.register_population_member(_member())
    artifact = tmp_path / "engine.json"
    artifact.write_text("{}", encoding="utf-8")
    memory.record_simulation(
        run_id="engine-only", run_kind="ENGINE_VALIDATION", engine="FinRL",
        engine_version="test", artifact_paths=[artifact], parameters={}, metrics={},
        status="COMPLETED", notes="not a strategy evaluation",
    )
    with pytest.raises(ResearchMemoryError, match="exact strategy version"):
        memory.record_population_evaluation(
            _evaluation("root-1", "engine-only", "eval-invalid", "SUCCESS")
        )

from __future__ import annotations

import json
import sqlite3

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

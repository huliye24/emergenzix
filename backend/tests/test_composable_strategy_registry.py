from __future__ import annotations

import json
import sqlite3
from pathlib import Path

import pytest

from emergenzix_api.composable_strategy_registry import (
    ComposableStrategyError, ComposableStrategyRegistry,
)


CATALOG = (
    Path(__file__).parents[2]
    / "research"
    / "strategy_catalog"
    / "eami_composable_strategy_genome_v1.json"
)
EXTENSION = (
    Path(__file__).parents[2]
    / "research"
    / "strategy_catalog"
    / "eami_composable_strategy_genome_institutional_v1_1.json"
)
QBOT_EXTENSION = (
    Path(__file__).parents[2]
    / "research"
    / "strategy_catalog"
    / "eami_composable_strategy_genome_qbot_v1_2.json"
)


def test_catalog_registers_immutable_components_and_compositions(tmp_path):
    registry = ComposableStrategyRegistry(tmp_path / "memory")
    first = registry.register_catalog(CATALOG)
    second = registry.register_catalog(CATALOG)

    assert first == second == {
        "catalog_id": "eami-composable-strategy-genome",
        "version": "1.0.0",
        "components": 16,
        "compositions": 7,
        "automatic_promotion": False,
        "order_permission": False,
    }
    assert len(registry.list_components()) == 16
    assert len(registry.list_compositions()) == 7
    assert registry.verify() == {"ok": True, "failures": []}

    with sqlite3.connect(registry.db_path) as connection, pytest.raises(
        sqlite3.IntegrityError
    ):
        connection.execute(
            "UPDATE component_versions SET title='changed' "
            "WHERE component_id='pyramid-nemt-v4b-atr'"
        )


def test_catalog_rejects_conflicts_and_incompatible_roles(tmp_path):
    payload = json.loads(CATALOG.read_text(encoding="utf-8"))
    registry = ComposableStrategyRegistry(tmp_path / "memory")
    registry.register_catalog(CATALOG)

    payload["components"][0]["title"] = "silently changed"
    conflict = tmp_path / "conflict.json"
    conflict.write_text(json.dumps(payload), encoding="utf-8")
    with pytest.raises(ComposableStrategyError, match="different content"):
        registry.register_catalog(conflict)

    incompatible_payload = json.loads(CATALOG.read_text(encoding="utf-8"))
    incompatible_payload["compositions"][0]["components"]["entry_exit"] = {
        "component_id": "sizing-turtle-atr-risk-unit",
        "version": "1.0.0",
    }
    incompatible = tmp_path / "incompatible.json"
    incompatible.write_text(json.dumps(incompatible_payload), encoding="utf-8")
    with pytest.raises(ComposableStrategyError, match="incompatible with role"):
        ComposableStrategyRegistry(tmp_path / "other").register_catalog(incompatible)


def test_catalog_registration_does_not_change_arena_evidence(tmp_path):
    evidence = (
        Path(__file__).parents[2]
        / "research"
        / "simulations"
        / "nemt_v47_six_state_arena_20261104_summary.json"
    )
    before = evidence.read_bytes()
    ComposableStrategyRegistry(tmp_path / "memory").register_catalog(CATALOG)
    assert evidence.read_bytes() == before
    summary = json.loads(before)
    assert summary["summary_sha256"] == (
        "2bb3a5382c39ad97a57900640ac82df840131eefb1acf87b2a8c62255fe9349b"
    )
    assert summary["strategy_runs"] == 42


def test_institutional_extension_adds_eami_and_research_definitions(tmp_path):
    registry = ComposableStrategyRegistry(tmp_path / "memory")
    registry.register_catalog(CATALOG)
    result = registry.register_catalog(EXTENSION)

    assert result["components"] == 9
    assert result["compositions"] == 1
    assert len(registry.list_components()) == 25
    assert len(registry.list_compositions()) == 8
    eami = registry.get_composition(
        "composition-eami-market-fluid-adaptive-g1", "1.0.0"
    )["payload"]
    assert eami["components"]["market_state"]["component_id"] == (
        "state-eami-market-fluid-g1"
    )
    definitions = [
        item["payload"] for item in registry.list_components()
        if item["payload"]["status"] == "RESEARCH_DEFINITION"
    ]
    assert len(definitions) == 5
    assert all(item["implementation_ref"] == "RESEARCH_DEFINITION_ONLY" for item in definitions)
    assert all(item["order_permission"] is False for item in definitions)
    assert registry.verify() == {"ok": True, "failures": []}


def test_qbot_extension_adds_definitions_without_fake_compositions(tmp_path):
    registry = ComposableStrategyRegistry(tmp_path / "memory")
    registry.register_catalog(CATALOG)
    registry.register_catalog(EXTENSION)
    result = registry.register_catalog(QBOT_EXTENSION)

    assert result["components"] == 5
    assert result["compositions"] == 0
    assert len(registry.list_components()) == 30
    assert len(registry.list_compositions()) == 8
    qbot_components = [
        registry.get_component(component_id, "1.0.0")["payload"]
        for component_id in (
            "entry-pair-spread-zscore-definition",
            "state-arbr-sentiment-proxy-definition",
            "state-ssa-trend-filter-definition",
            "entry-adx-macd-confirmation-definition",
            "state-sma-rsi-regime-filter-definition",
        )
    ]
    assert all(item["status"] == "RESEARCH_DEFINITION" for item in qbot_components)
    assert all(item["implementation_ref"] == "RESEARCH_DEFINITION_ONLY" for item in qbot_components)
    assert all(item["order_permission"] is False for item in qbot_components)
    assert registry.verify() == {"ok": True, "failures": []}


def test_empty_compositions_require_explicit_component_extension(tmp_path):
    payload = json.loads(QBOT_EXTENSION.read_text(encoding="utf-8"))
    payload.pop("catalog_kind")
    unsafe = tmp_path / "unsafe-empty-compositions.json"
    unsafe.write_text(json.dumps(payload), encoding="utf-8")

    with pytest.raises(ComposableStrategyError, match="must contain compositions"):
        ComposableStrategyRegistry(tmp_path / "memory").register_catalog(unsafe)

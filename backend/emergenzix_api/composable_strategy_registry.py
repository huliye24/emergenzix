"""Immutable component and composition registry for strategy genomes."""

from __future__ import annotations

import hashlib
import json
import re
import sqlite3
from datetime import datetime, timezone
from pathlib import Path
from typing import Any


class ComposableStrategyError(ValueError):
    """Raised when a component catalog is unsafe or inconsistent."""


ROLE_TYPES = {
    "entry_exit": "ENTRY_EXIT",
    "position_sizing": "POSITION_SIZING",
    "pyramiding": "PYRAMIDING",
    "protective_exit": "PROTECTIVE_EXIT",
    "execution": "EXECUTION",
}
OPTIONAL_ROLE_TYPES = {"market_state": "MARKET_STATE"}
ALL_ROLE_TYPES = {**ROLE_TYPES, **OPTIONAL_ROLE_TYPES}
COMPONENT_TYPES = set(ALL_ROLE_TYPES.values())


def _canonical(value: Any) -> str:
    try:
        return json.dumps(
            value, ensure_ascii=False, sort_keys=True,
            separators=(",", ":"), allow_nan=False,
        )
    except (TypeError, ValueError) as exc:
        raise ComposableStrategyError("records must contain finite JSON values") from exc


def _sha(value: str) -> str:
    return hashlib.sha256(value.encode("utf-8")).hexdigest()


def _safe_id(value: str, field: str) -> str:
    if not re.fullmatch(r"[A-Za-z0-9][A-Za-z0-9_.-]{0,127}", value):
        raise ComposableStrategyError(f"{field} must be a safe identifier")
    return value


def _now() -> str:
    return datetime.now(timezone.utc).isoformat()


class ComposableStrategyRegistry:
    """Own immutable strategy components in the shared research-memory DB."""

    def __init__(self, root: Path):
        self.root = root.resolve()
        self.db_path = self.root / "research_memory.sqlite3"

    def _connection(self) -> sqlite3.Connection:
        connection = sqlite3.connect(self.db_path)
        connection.row_factory = sqlite3.Row
        connection.execute("PRAGMA foreign_keys=ON")
        return connection

    def initialize(self) -> None:
        self.root.mkdir(parents=True, exist_ok=True)
        with self._connection() as connection:
            connection.executescript(
                """
                CREATE TABLE IF NOT EXISTS component_versions (
                    component_id TEXT NOT NULL,
                    version TEXT NOT NULL,
                    component_type TEXT NOT NULL,
                    title TEXT NOT NULL,
                    payload_json TEXT NOT NULL,
                    content_sha256 TEXT NOT NULL CHECK(length(content_sha256) = 64),
                    record_sha256 TEXT NOT NULL CHECK(length(record_sha256) = 64),
                    created_at TEXT NOT NULL,
                    PRIMARY KEY(component_id, version),
                    UNIQUE(content_sha256)
                );
                CREATE TABLE IF NOT EXISTS strategy_compositions (
                    composition_id TEXT NOT NULL,
                    version TEXT NOT NULL,
                    title TEXT NOT NULL,
                    source_strategy_id TEXT NOT NULL,
                    source_strategy_version TEXT NOT NULL,
                    payload_json TEXT NOT NULL,
                    content_sha256 TEXT NOT NULL CHECK(length(content_sha256) = 64),
                    record_sha256 TEXT NOT NULL CHECK(length(record_sha256) = 64),
                    created_at TEXT NOT NULL,
                    PRIMARY KEY(composition_id, version),
                    UNIQUE(content_sha256)
                );
                CREATE TRIGGER IF NOT EXISTS component_versions_no_update
                BEFORE UPDATE ON component_versions BEGIN
                    SELECT RAISE(ABORT, 'component versions are immutable');
                END;
                CREATE TRIGGER IF NOT EXISTS component_versions_no_delete
                BEFORE DELETE ON component_versions BEGIN
                    SELECT RAISE(ABORT, 'component versions are immutable');
                END;
                CREATE TRIGGER IF NOT EXISTS strategy_compositions_no_update
                BEFORE UPDATE ON strategy_compositions BEGIN
                    SELECT RAISE(ABORT, 'strategy compositions are immutable');
                END;
                CREATE TRIGGER IF NOT EXISTS strategy_compositions_no_delete
                BEFORE DELETE ON strategy_compositions BEGIN
                    SELECT RAISE(ABORT, 'strategy compositions are immutable');
                END;
                """
            )

    def register_catalog(self, source: Path) -> dict[str, Any]:
        self.initialize()
        payload = json.loads(source.read_text(encoding="utf-8"))
        if not isinstance(payload, dict):
            raise ComposableStrategyError("catalog must contain one JSON object")
        catalog_kind = payload.get("catalog_kind", "STRATEGY_CATALOG")
        if catalog_kind not in {"STRATEGY_CATALOG", "COMPONENT_EXTENSION"}:
            raise ComposableStrategyError("invalid catalog_kind")
        components = payload.get("components")
        compositions = payload.get("compositions")
        if not isinstance(components, list) or not components:
            raise ComposableStrategyError("catalog must contain components")
        if not isinstance(compositions, list):
            raise ComposableStrategyError("catalog must contain compositions")
        if not compositions and catalog_kind != "COMPONENT_EXTENSION":
            raise ComposableStrategyError(
                "strategy catalog must contain compositions"
            )
        if payload.get("automatic_promotion") is not False:
            raise ComposableStrategyError("catalog must disable automatic promotion")
        if payload.get("order_permission") is not False:
            raise ComposableStrategyError("catalog must disable order permission")

        registered_components = [self._register_component(item) for item in components]
        registered_compositions = [
            self._register_composition(item) for item in compositions
        ]
        return {
            "catalog_id": payload.get("catalog_id"),
            "version": payload.get("version"),
            "components": len(registered_components),
            "compositions": len(registered_compositions),
            "automatic_promotion": False,
            "order_permission": False,
        }

    def _register_component(self, payload: Any) -> dict[str, Any]:
        if not isinstance(payload, dict):
            raise ComposableStrategyError("component must be a JSON object")
        for field in (
            "component_id", "version", "component_type", "title",
            "interface_version", "implementation_ref", "config", "compatibility",
        ):
            if field not in payload:
                raise ComposableStrategyError(f"component is missing {field}")
        component_id = _safe_id(str(payload["component_id"]), "component_id")
        version = _safe_id(str(payload["version"]), "version")
        if payload["component_type"] not in COMPONENT_TYPES:
            raise ComposableStrategyError("invalid component_type")
        if not isinstance(payload["config"], dict) or not isinstance(
            payload["compatibility"], dict
        ):
            raise ComposableStrategyError("config and compatibility must be objects")
        if payload.get("automatic_promotion") is not False:
            raise ComposableStrategyError("component must disable automatic promotion")
        if payload.get("order_permission") is not False:
            raise ComposableStrategyError("component must disable order permission")
        canonical = _canonical(payload)
        content_sha = _sha(canonical)
        with self._connection() as connection:
            existing = connection.execute(
                "SELECT * FROM component_versions WHERE component_id=? AND version=?",
                (component_id, version),
            ).fetchone()
            if existing is not None:
                if existing["content_sha256"] != content_sha:
                    raise ComposableStrategyError(
                        "component ID and version already identify different content"
                    )
                return self._component(existing)
            created_at = _now()
            record_sha = _sha(_canonical({
                "payload": payload, "content_sha256": content_sha,
                "created_at": created_at,
            }))
            connection.execute(
                """INSERT INTO component_versions
                   (component_id, version, component_type, title, payload_json,
                    content_sha256, record_sha256, created_at)
                   VALUES (?, ?, ?, ?, ?, ?, ?, ?)""",
                (
                    component_id, version, payload["component_type"], payload["title"],
                    canonical, content_sha, record_sha, created_at,
                ),
            )
        return self.get_component(component_id, version)

    def _register_composition(self, payload: Any) -> dict[str, Any]:
        if not isinstance(payload, dict):
            raise ComposableStrategyError("composition must be a JSON object")
        for field in (
            "composition_id", "version", "title", "source_strategy_id",
            "source_strategy_version", "components", "compatibility_status",
        ):
            if field not in payload:
                raise ComposableStrategyError(f"composition is missing {field}")
        composition_id = _safe_id(str(payload["composition_id"]), "composition_id")
        version = _safe_id(str(payload["version"]), "version")
        refs = payload["components"]
        if (
            not isinstance(refs, dict)
            or not set(ROLE_TYPES).issubset(refs)
            or not set(refs).issubset(ALL_ROLE_TYPES)
        ):
            raise ComposableStrategyError(
                "composition must fill every required role and use only known optional roles"
            )
        if payload["compatibility_status"] != "VERIFIED_CURRENT_BEHAVIOR":
            raise ComposableStrategyError("composition compatibility is not verified")
        if payload.get("automatic_promotion") is not False:
            raise ComposableStrategyError("composition must disable automatic promotion")
        if payload.get("order_permission") is not False:
            raise ComposableStrategyError("composition must disable order permission")
        for role, reference in refs.items():
            if not isinstance(reference, dict):
                raise ComposableStrategyError("component reference must be an object")
            component = self.get_component(
                str(reference.get("component_id", "")),
                str(reference.get("version", "")),
            )
            if component["component_type"] != ALL_ROLE_TYPES[role]:
                raise ComposableStrategyError(f"component type is incompatible with role {role}")
        canonical = _canonical(payload)
        content_sha = _sha(canonical)
        with self._connection() as connection:
            existing = connection.execute(
                "SELECT * FROM strategy_compositions WHERE composition_id=? AND version=?",
                (composition_id, version),
            ).fetchone()
            if existing is not None:
                if existing["content_sha256"] != content_sha:
                    raise ComposableStrategyError(
                        "composition ID and version already identify different content"
                    )
                return self._composition(existing)
            created_at = _now()
            record_sha = _sha(_canonical({
                "payload": payload, "content_sha256": content_sha,
                "created_at": created_at,
            }))
            connection.execute(
                """INSERT INTO strategy_compositions
                   (composition_id, version, title, source_strategy_id,
                    source_strategy_version, payload_json, content_sha256,
                    record_sha256, created_at)
                   VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)""",
                (
                    composition_id, version, payload["title"],
                    payload["source_strategy_id"], payload["source_strategy_version"],
                    canonical, content_sha, record_sha, created_at,
                ),
            )
        return self.get_composition(composition_id, version)

    @staticmethod
    def _component(row: sqlite3.Row) -> dict[str, Any]:
        result = dict(row)
        result["payload"] = json.loads(result.pop("payload_json"))
        result.update({"automatic_promotion": False, "order_permission": False})
        return result

    @staticmethod
    def _composition(row: sqlite3.Row) -> dict[str, Any]:
        result = dict(row)
        result["payload"] = json.loads(result.pop("payload_json"))
        result.update({"automatic_promotion": False, "order_permission": False})
        return result

    def get_component(self, component_id: str, version: str) -> dict[str, Any]:
        with self._connection() as connection:
            row = connection.execute(
                "SELECT * FROM component_versions WHERE component_id=? AND version=?",
                (component_id, version),
            ).fetchone()
        if row is None:
            raise ComposableStrategyError("component version is not registered")
        return self._component(row)

    def get_composition(self, composition_id: str, version: str) -> dict[str, Any]:
        with self._connection() as connection:
            row = connection.execute(
                "SELECT * FROM strategy_compositions WHERE composition_id=? AND version=?",
                (composition_id, version),
            ).fetchone()
        if row is None:
            raise ComposableStrategyError("composition version is not registered")
        return self._composition(row)

    def list_components(self) -> list[dict[str, Any]]:
        self.initialize()
        with self._connection() as connection:
            rows = connection.execute(
                "SELECT * FROM component_versions ORDER BY component_type, component_id, version"
            ).fetchall()
        return [self._component(row) for row in rows]

    def list_compositions(self) -> list[dict[str, Any]]:
        self.initialize()
        with self._connection() as connection:
            rows = connection.execute(
                "SELECT * FROM strategy_compositions ORDER BY composition_id, version"
            ).fetchall()
        return [self._composition(row) for row in rows]

    def verify(self) -> dict[str, Any]:
        failures: list[str] = []
        for item in [*self.list_components(), *self.list_compositions()]:
            payload = item["payload"]
            content_sha = _sha(_canonical(payload))
            record_sha = _sha(_canonical({
                "payload": payload, "content_sha256": item["content_sha256"],
                "created_at": item["created_at"],
            }))
            identifier = payload.get("component_id", payload.get("composition_id"))
            if content_sha != item["content_sha256"] or record_sha != item["record_sha256"]:
                failures.append(f"composable-strategy:{identifier}:{payload['version']}")
        return {"ok": not failures, "failures": failures}

"""Persistent, append-only strategy library and simulation history."""

from __future__ import annotations

import hashlib
import json
import re
import sqlite3
from datetime import datetime, timezone
from pathlib import Path
from typing import Any, Iterable


class ResearchMemoryError(ValueError):
    """Raised when immutable research evidence is missing or inconsistent."""


POPULATION_STAGE_TRANSITIONS = {
    "EXPLORER": {"CHALLENGER", "RETIRED"},
    "CHALLENGER": {"CHAMPION", "RETIRED"},
    "CHAMPION": {"CHALLENGER", "RETIRED"},
    "RETIRED": set(),
}
EVALUATION_OUTCOMES = {"SUCCESS", "FAILURE", "INCONCLUSIVE"}


def _canonical(value: Any) -> str:
    try:
        return json.dumps(
            value, ensure_ascii=False, sort_keys=True, separators=(",", ":"), allow_nan=False
        )
    except (TypeError, ValueError) as exc:
        raise ResearchMemoryError("research records must contain finite JSON values") from exc


def _sha256_bytes(value: bytes) -> str:
    return hashlib.sha256(value).hexdigest()


def _sha256_file(path: Path) -> str:
    digest = hashlib.sha256()
    with path.open("rb") as handle:
        for chunk in iter(lambda: handle.read(1024 * 1024), b""):
            digest.update(chunk)
    return digest.hexdigest()


def _now() -> str:
    return datetime.now(timezone.utc).isoformat()


def _safe_id(value: str, field: str) -> str:
    if not re.fullmatch(r"[A-Za-z0-9][A-Za-z0-9_.-]{0,127}", value):
        raise ResearchMemoryError(f"{field} must be a safe, non-empty identifier")
    return value


class ResearchMemory:
    """Owns a portable SQLite ledger plus content-addressed strategy/report files."""

    def __init__(self, root: Path):
        self.root = root.resolve()
        self.db_path = self.root / "research_memory.sqlite3"
        self.strategy_objects = self.root / "strategy_objects"
        self.reports = self.root / "simulation_reports"

    def initialize(self) -> None:
        self.strategy_objects.mkdir(parents=True, exist_ok=True)
        self.reports.mkdir(parents=True, exist_ok=True)
        with self._connection() as connection:
            connection.executescript(
                """
                PRAGMA journal_mode=WAL;
                PRAGMA foreign_keys=ON;
                CREATE TABLE IF NOT EXISTS strategy_versions (
                    strategy_id TEXT NOT NULL,
                    version TEXT NOT NULL,
                    title TEXT NOT NULL,
                    status TEXT NOT NULL,
                    content_sha256 TEXT NOT NULL CHECK(length(content_sha256) = 64),
                    object_path TEXT NOT NULL,
                    registered_at TEXT NOT NULL,
                    PRIMARY KEY(strategy_id, version),
                    UNIQUE(content_sha256)
                );
                CREATE TABLE IF NOT EXISTS simulation_runs (
                    run_id TEXT PRIMARY KEY,
                    strategy_id TEXT,
                    strategy_version TEXT,
                    strategy_sha256 TEXT,
                    run_kind TEXT NOT NULL,
                    engine TEXT NOT NULL,
                    engine_version TEXT NOT NULL,
                    dataset_ref TEXT,
                    random_seed INTEGER,
                    initial_cash REAL,
                    status TEXT NOT NULL,
                    parameters_json TEXT NOT NULL,
                    metrics_json TEXT NOT NULL,
                    artifacts_json TEXT NOT NULL,
                    notes TEXT NOT NULL,
                    report_path TEXT NOT NULL,
                    report_sha256 TEXT NOT NULL CHECK(length(report_sha256) = 64),
                    request_sha256 TEXT NOT NULL CHECK(length(request_sha256) = 64),
                    record_sha256 TEXT NOT NULL CHECK(length(record_sha256) = 64),
                    created_at TEXT NOT NULL,
                    FOREIGN KEY(strategy_id, strategy_version)
                        REFERENCES strategy_versions(strategy_id, version),
                    CHECK (
                        (strategy_id IS NULL AND strategy_version IS NULL AND strategy_sha256 IS NULL)
                        OR
                        (strategy_id IS NOT NULL AND strategy_version IS NOT NULL AND strategy_sha256 IS NOT NULL)
                    )
                );
                CREATE TABLE IF NOT EXISTS population_members (
                    member_id TEXT PRIMARY KEY,
                    population_id TEXT NOT NULL,
                    generation INTEGER NOT NULL CHECK(generation >= 0),
                    strategy_id TEXT NOT NULL,
                    strategy_version TEXT NOT NULL,
                    strategy_sha256 TEXT NOT NULL CHECK(length(strategy_sha256) = 64),
                    parent_member_ids_json TEXT NOT NULL,
                    random_seed INTEGER NOT NULL,
                    genome_json TEXT NOT NULL,
                    action_space_json TEXT NOT NULL,
                    mutation_json TEXT NOT NULL,
                    target_regimes_json TEXT NOT NULL,
                    created_by TEXT NOT NULL,
                    request_sha256 TEXT NOT NULL CHECK(length(request_sha256) = 64),
                    record_sha256 TEXT NOT NULL CHECK(length(record_sha256) = 64),
                    created_at TEXT NOT NULL,
                    FOREIGN KEY(strategy_id, strategy_version)
                        REFERENCES strategy_versions(strategy_id, version)
                );
                CREATE TABLE IF NOT EXISTS population_evaluations (
                    evaluation_id TEXT PRIMARY KEY,
                    member_id TEXT NOT NULL REFERENCES population_members(member_id),
                    run_id TEXT NOT NULL UNIQUE REFERENCES simulation_runs(run_id),
                    training_window_json TEXT NOT NULL,
                    oos_results_json TEXT NOT NULL,
                    novelty_metrics_json TEXT NOT NULL,
                    risk_metrics_json TEXT NOT NULL,
                    outcome TEXT NOT NULL CHECK(outcome IN ('SUCCESS', 'FAILURE', 'INCONCLUSIVE')),
                    notes TEXT NOT NULL,
                    request_sha256 TEXT NOT NULL CHECK(length(request_sha256) = 64),
                    record_sha256 TEXT NOT NULL CHECK(length(record_sha256) = 64),
                    created_at TEXT NOT NULL
                );
                CREATE TABLE IF NOT EXISTS population_stage_events (
                    event_id TEXT PRIMARY KEY,
                    member_id TEXT NOT NULL REFERENCES population_members(member_id),
                    evaluation_id TEXT REFERENCES population_evaluations(evaluation_id),
                    from_stage TEXT,
                    to_stage TEXT NOT NULL,
                    rationale TEXT NOT NULL,
                    recorded_by TEXT NOT NULL,
                    record_sha256 TEXT NOT NULL CHECK(length(record_sha256) = 64),
                    created_at TEXT NOT NULL
                );
                CREATE TRIGGER IF NOT EXISTS strategy_versions_no_update
                BEFORE UPDATE ON strategy_versions BEGIN
                    SELECT RAISE(ABORT, 'strategy versions are immutable');
                END;
                CREATE TRIGGER IF NOT EXISTS strategy_versions_no_delete
                BEFORE DELETE ON strategy_versions BEGIN
                    SELECT RAISE(ABORT, 'strategy versions are immutable');
                END;
                CREATE TRIGGER IF NOT EXISTS simulation_runs_no_update
                BEFORE UPDATE ON simulation_runs BEGIN
                    SELECT RAISE(ABORT, 'simulation runs are immutable');
                END;
                CREATE TRIGGER IF NOT EXISTS simulation_runs_no_delete
                BEFORE DELETE ON simulation_runs BEGIN
                    SELECT RAISE(ABORT, 'simulation runs are immutable');
                END;
                CREATE TRIGGER IF NOT EXISTS population_members_no_update
                BEFORE UPDATE ON population_members BEGIN
                    SELECT RAISE(ABORT, 'population members are immutable');
                END;
                CREATE TRIGGER IF NOT EXISTS population_members_no_delete
                BEFORE DELETE ON population_members BEGIN
                    SELECT RAISE(ABORT, 'population members are immutable');
                END;
                CREATE TRIGGER IF NOT EXISTS population_evaluations_no_update
                BEFORE UPDATE ON population_evaluations BEGIN
                    SELECT RAISE(ABORT, 'population evaluations are immutable');
                END;
                CREATE TRIGGER IF NOT EXISTS population_evaluations_no_delete
                BEFORE DELETE ON population_evaluations BEGIN
                    SELECT RAISE(ABORT, 'population evaluations are immutable');
                END;
                CREATE TRIGGER IF NOT EXISTS population_stage_events_no_update
                BEFORE UPDATE ON population_stage_events BEGIN
                    SELECT RAISE(ABORT, 'population stage events are immutable');
                END;
                CREATE TRIGGER IF NOT EXISTS population_stage_events_no_delete
                BEFORE DELETE ON population_stage_events BEGIN
                    SELECT RAISE(ABORT, 'population stage events are immutable');
                END;
                """
            )
        from .composable_strategy_registry import ComposableStrategyRegistry
        ComposableStrategyRegistry(self.root).initialize()

    def _connection(self) -> sqlite3.Connection:
        connection = sqlite3.connect(self.db_path)
        connection.row_factory = sqlite3.Row
        connection.execute("PRAGMA foreign_keys=ON")
        return connection

    def register_strategy(self, source: Path) -> dict[str, Any]:
        self.initialize()
        payload = json.loads(source.read_text(encoding="utf-8"))
        if not isinstance(payload, dict):
            raise ResearchMemoryError("strategy file must contain one JSON object")
        return self._register_strategy_payload(payload)

    def register_strategy_payload(self, payload: dict[str, Any]) -> dict[str, Any]:
        """Register one in-memory strategy definition using the same immutable gate."""
        self.initialize()
        if not isinstance(payload, dict):
            raise ResearchMemoryError("strategy payload must be one JSON object")
        return self._register_strategy_payload(payload)

    def _register_strategy_payload(self, payload: dict[str, Any]) -> dict[str, Any]:
        for field in ("strategy_id", "version", "title", "status", "hypothesis", "rules"):
            if not payload.get(field):
                raise ResearchMemoryError(f"strategy file is missing {field}")
        strategy_id = _safe_id(str(payload["strategy_id"]), "strategy_id")
        version = _safe_id(str(payload["version"]), "version")
        canonical = (_canonical(payload) + "\n").encode("utf-8")
        content_sha = _sha256_bytes(canonical)
        object_path = self.strategy_objects / f"{content_sha}.json"
        with self._connection() as connection:
            existing = connection.execute(
                "SELECT * FROM strategy_versions WHERE strategy_id=? AND version=?",
                (strategy_id, version),
            ).fetchone()
            if existing is not None:
                if existing["content_sha256"] != content_sha:
                    raise ResearchMemoryError("strategy ID and version already identify different content")
                return dict(existing)
            object_path.write_bytes(canonical)
            connection.execute(
                """INSERT INTO strategy_versions
                   (strategy_id, version, title, status, content_sha256, object_path, registered_at)
                   VALUES (?, ?, ?, ?, ?, ?, ?)""",
                (
                    strategy_id,
                    version,
                    payload["title"],
                    payload["status"],
                    content_sha,
                    str(object_path.relative_to(self.root)),
                    _now(),
                ),
            )
        return self.get_strategy(strategy_id, version)

    def register_strategy_catalog(self, source: Path) -> dict[str, Any]:
        """Validate and idempotently register a bounded base-strategy catalog."""
        self.initialize()
        payload = json.loads(source.read_text(encoding="utf-8"))
        if not isinstance(payload, dict) or not isinstance(payload.get("strategies"), list):
            raise ResearchMemoryError("strategy catalog must contain a strategies list")
        strategies = payload["strategies"]
        if len(strategies) != 30:
            raise ResearchMemoryError("base strategy catalog v1 must contain exactly 30 strategies")
        ids: set[str] = set()
        registered = []
        for strategy in strategies:
            if not isinstance(strategy, dict):
                raise ResearchMemoryError("every catalog strategy must be a JSON object")
            strategy_id = str(strategy.get("strategy_id", ""))
            if strategy_id in ids:
                raise ResearchMemoryError(f"duplicate catalog strategy_id: {strategy_id}")
            ids.add(strategy_id)
            if strategy.get("execution_mode") != "PAPER_ONLY":
                raise ResearchMemoryError(f"{strategy_id} must be PAPER_ONLY")
            if strategy.get("automatic_promotion") is not False:
                raise ResearchMemoryError(f"{strategy_id} must disable automatic promotion")
            if strategy.get("order_permission") is not False:
                raise ResearchMemoryError(f"{strategy_id} must disable order permission")
            if strategy.get("implementation_status") not in {
                "DEFINITION_ONLY", "PARTIAL_REFERENCE_EXISTS"
            }:
                raise ResearchMemoryError(f"{strategy_id} has invalid implementation status")
            registered.append(self._register_strategy_payload(strategy))
        return {
            "catalog_id": payload.get("catalog_id"),
            "catalog_version": payload.get("version"),
            "strategy_count": len(registered),
            "registered": registered,
            "executable_count": 0,
            "automatic_promotion": False,
            "order_permission": False,
        }

    def get_strategy(self, strategy_id: str, version: str) -> dict[str, Any]:
        with self._connection() as connection:
            row = connection.execute(
                "SELECT * FROM strategy_versions WHERE strategy_id=? AND version=?",
                (strategy_id, version),
            ).fetchone()
        if row is None:
            raise ResearchMemoryError("strategy version is not registered")
        return dict(row)

    def list_strategies(self) -> list[dict[str, Any]]:
        self.initialize()
        with self._connection() as connection:
            rows = connection.execute(
                "SELECT * FROM strategy_versions ORDER BY strategy_id, registered_at"
            ).fetchall()
        return [dict(row) for row in rows]

    def record_simulation(
        self,
        *,
        run_id: str,
        run_kind: str,
        engine: str,
        engine_version: str,
        artifact_paths: Iterable[Path],
        parameters: dict[str, Any],
        metrics: dict[str, Any],
        status: str,
        notes: str,
        strategy_id: str | None = None,
        strategy_version: str | None = None,
        dataset_ref: str | None = None,
        random_seed: int | None = None,
        initial_cash: float | None = None,
    ) -> dict[str, Any]:
        self.initialize()
        run_id = _safe_id(run_id, "run_id")
        initial_cash = None if initial_cash is None else float(initial_cash)
        random_seed = None if random_seed is None else int(random_seed)
        if (strategy_id is None) != (strategy_version is None):
            raise ResearchMemoryError("strategy_id and strategy_version must be provided together")
        strategy_sha = None
        if strategy_id is not None and strategy_version is not None:
            strategy_sha = self.get_strategy(strategy_id, strategy_version)["content_sha256"]
        artifacts = []
        for raw_path in artifact_paths:
            path = raw_path.resolve()
            if not path.is_file():
                raise ResearchMemoryError(f"simulation artifact is not a file: {path}")
            artifacts.append(
                {"path": str(path), "size_bytes": path.stat().st_size, "sha256": _sha256_file(path)}
            )
        if not artifacts:
            raise ResearchMemoryError("at least one simulation artifact is required")
        request = {
            "run_id": run_id,
            "strategy_id": strategy_id,
            "strategy_version": strategy_version,
            "strategy_sha256": strategy_sha,
            "run_kind": run_kind,
            "engine": engine,
            "engine_version": engine_version,
            "dataset_ref": dataset_ref,
            "random_seed": random_seed,
            "initial_cash": initial_cash,
            "status": status,
            "parameters": parameters,
            "metrics": metrics,
            "artifacts": artifacts,
            "notes": notes,
        }
        request_sha = _sha256_bytes(_canonical(request).encode("utf-8"))
        with self._connection() as connection:
            existing = connection.execute(
                "SELECT * FROM simulation_runs WHERE run_id=?", (run_id,)
            ).fetchone()
        if existing is not None:
            if existing["request_sha256"] != request_sha:
                raise ResearchMemoryError("run_id already identifies different simulation evidence")
            return self.get_simulation(run_id)
        created_at = _now()
        report = self._render_report(request, created_at)
        report_sha = _sha256_bytes(report.encode("utf-8"))
        report_path = self.reports / f"{run_id}.md"
        try:
            with report_path.open("x", encoding="utf-8", newline="\n") as handle:
                handle.write(report)
        except FileExistsError as exc:
            raise ResearchMemoryError("simulation report already exists without a ledger record") from exc
        record = {
            **request,
            "report_path": str(report_path.relative_to(self.root)),
            "report_sha256": report_sha,
            "request_sha256": request_sha,
            "created_at": created_at,
        }
        record_sha = _sha256_bytes(_canonical(record).encode("utf-8"))
        try:
            with self._connection() as connection:
                connection.execute(
                    """INSERT INTO simulation_runs
                       (run_id, strategy_id, strategy_version, strategy_sha256, run_kind,
                        engine, engine_version, dataset_ref, random_seed, initial_cash,
                        status, parameters_json, metrics_json, artifacts_json, notes,
                        report_path, report_sha256, request_sha256, record_sha256, created_at)
                       VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)""",
                    (
                        run_id, strategy_id, strategy_version, strategy_sha, run_kind,
                        engine, engine_version, dataset_ref, random_seed, initial_cash,
                        status, _canonical(parameters), _canonical(metrics), _canonical(artifacts), notes,
                        record["report_path"], report_sha, request_sha, record_sha, created_at,
                    ),
                )
        except Exception:
            report_path.unlink(missing_ok=True)
            raise
        return self.get_simulation(run_id)

    def get_simulation(self, run_id: str) -> dict[str, Any]:
        with self._connection() as connection:
            row = connection.execute("SELECT * FROM simulation_runs WHERE run_id=?", (run_id,)).fetchone()
        if row is None:
            raise ResearchMemoryError("simulation run is not recorded")
        result = dict(row)
        for field in ("parameters_json", "metrics_json", "artifacts_json"):
            result[field.removesuffix("_json")] = json.loads(result.pop(field))
        return result

    def list_simulations(self) -> list[dict[str, Any]]:
        self.initialize()
        with self._connection() as connection:
            ids = [row["run_id"] for row in connection.execute(
                "SELECT run_id FROM simulation_runs ORDER BY created_at, run_id"
            )]
        return [self.get_simulation(run_id) for run_id in ids]

    def register_population_member(self, payload: dict[str, Any]) -> dict[str, Any]:
        """Register one immutable strategy genome and its ancestry."""

        self.initialize()
        member_id = _safe_id(str(payload.get("member_id", "")), "member_id")
        population_id = _safe_id(
            str(payload.get("population_id", "")), "population_id"
        )
        strategy_id = str(payload.get("strategy_id", ""))
        strategy_version = str(payload.get("strategy_version", ""))
        strategy = self.get_strategy(strategy_id, strategy_version)
        parent_ids = payload.get("parent_member_ids")
        if not isinstance(parent_ids, list) or len(parent_ids) != len(set(parent_ids)):
            raise ResearchMemoryError("parent_member_ids must be a unique JSON list")
        if member_id in parent_ids:
            raise ResearchMemoryError("a population member cannot be its own parent")
        generation = payload.get("generation")
        if not isinstance(generation, int) or generation < 0:
            raise ResearchMemoryError("generation must be a non-negative integer")
        with self._connection() as connection:
            parents = []
            for parent_id in parent_ids:
                parent = connection.execute(
                    "SELECT * FROM population_members WHERE member_id=?", (parent_id,)
                ).fetchone()
                if parent is None:
                    raise ResearchMemoryError(f"parent member is not registered: {parent_id}")
                if parent["population_id"] != population_id:
                    raise ResearchMemoryError("parents must belong to the same population")
                parents.append(parent)
        if not parents and generation != 0:
            raise ResearchMemoryError("a root member must be generation zero")
        if parents and generation != max(parent["generation"] for parent in parents) + 1:
            raise ResearchMemoryError("child generation must be one greater than its parents")
        for field in ("genome", "action_space", "mutation", "target_regimes"):
            if not isinstance(payload.get(field), dict):
                raise ResearchMemoryError(f"{field} must be a JSON object")
        request = {
            "member_id": member_id,
            "population_id": population_id,
            "generation": generation,
            "strategy_id": strategy_id,
            "strategy_version": strategy_version,
            "strategy_sha256": strategy["content_sha256"],
            "parent_member_ids": parent_ids,
            "random_seed": int(payload["random_seed"]),
            "genome": payload["genome"],
            "action_space": payload["action_space"],
            "mutation": payload["mutation"],
            "target_regimes": payload["target_regimes"],
            "created_by": str(payload["created_by"]),
        }
        request_sha = _sha256_bytes(_canonical(request).encode("utf-8"))
        with self._connection() as connection:
            existing = connection.execute(
                "SELECT * FROM population_members WHERE member_id=?", (member_id,)
            ).fetchone()
            if existing is not None:
                if existing["request_sha256"] != request_sha:
                    raise ResearchMemoryError("member_id already identifies another genome")
                return self.get_population_member(member_id)
            created_at = _now()
            record = {**request, "request_sha256": request_sha, "created_at": created_at}
            record_sha = _sha256_bytes(_canonical(record).encode("utf-8"))
            connection.execute(
                """INSERT INTO population_members
                   (member_id, population_id, generation, strategy_id, strategy_version,
                    strategy_sha256, parent_member_ids_json, random_seed, genome_json,
                    action_space_json, mutation_json, target_regimes_json, created_by,
                    request_sha256, record_sha256, created_at)
                   VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)""",
                (
                    member_id, population_id, generation, strategy_id, strategy_version,
                    strategy["content_sha256"], _canonical(parent_ids), payload["random_seed"],
                    _canonical(payload["genome"]), _canonical(payload["action_space"]),
                    _canonical(payload["mutation"]), _canonical(payload["target_regimes"]),
                    payload["created_by"], request_sha, record_sha, created_at,
                ),
            )
            self._insert_population_stage_event(
                connection,
                member_id=member_id,
                evaluation_id=None,
                from_stage=None,
                to_stage="EXPLORER",
                rationale="Immutable population member registered.",
                recorded_by=str(payload["created_by"]),
                created_at=created_at,
            )
        return self.get_population_member(member_id)

    def get_population_member(self, member_id: str) -> dict[str, Any]:
        with self._connection() as connection:
            row = connection.execute(
                "SELECT * FROM population_members WHERE member_id=?", (member_id,)
            ).fetchone()
            if row is None:
                raise ResearchMemoryError("population member is not registered")
            stage = connection.execute(
                """SELECT to_stage FROM population_stage_events
                   WHERE member_id=? ORDER BY rowid DESC LIMIT 1""",
                (member_id,),
            ).fetchone()
        result = dict(row)
        for field in (
            "parent_member_ids_json", "genome_json", "action_space_json",
            "mutation_json", "target_regimes_json",
        ):
            result[field.removesuffix("_json")] = json.loads(result.pop(field))
        result.update(
            {
                "current_stage": stage["to_stage"],
                "automatic_promotion": False,
                "order_permission": False,
            }
        )
        return result

    def list_population_members(self) -> list[dict[str, Any]]:
        self.initialize()
        with self._connection() as connection:
            ids = [
                row["member_id"]
                for row in connection.execute(
                    """SELECT member_id FROM population_members
                       ORDER BY population_id, generation, created_at, member_id"""
                )
            ]
        return [self.get_population_member(member_id) for member_id in ids]

    def record_population_evaluation(self, payload: dict[str, Any]) -> dict[str, Any]:
        """Attach one successful, failed, or inconclusive run to a member."""

        self.initialize()
        evaluation_id = _safe_id(
            str(payload.get("evaluation_id", "")), "evaluation_id"
        )
        member = self.get_population_member(str(payload.get("member_id", "")))
        run = self.get_simulation(str(payload.get("run_id", "")))
        if (
            run["strategy_id"] != member["strategy_id"]
            or run["strategy_version"] != member["strategy_version"]
            or run["strategy_sha256"] != member["strategy_sha256"]
        ):
            raise ResearchMemoryError(
                "evaluation run must pin the member's exact strategy version"
            )
        outcome = str(payload.get("outcome", ""))
        if outcome not in EVALUATION_OUTCOMES:
            raise ResearchMemoryError("invalid population evaluation outcome")
        for field in (
            "training_window", "oos_results", "novelty_metrics", "risk_metrics"
        ):
            if not isinstance(payload.get(field), dict):
                raise ResearchMemoryError(f"{field} must be a JSON object")
        request = {
            "evaluation_id": evaluation_id,
            "member_id": member["member_id"],
            "run_id": run["run_id"],
            "training_window": payload["training_window"],
            "oos_results": payload["oos_results"],
            "novelty_metrics": payload["novelty_metrics"],
            "risk_metrics": payload["risk_metrics"],
            "outcome": outcome,
            "notes": str(payload.get("notes", "")),
        }
        request_sha = _sha256_bytes(_canonical(request).encode("utf-8"))
        with self._connection() as connection:
            existing = connection.execute(
                "SELECT * FROM population_evaluations WHERE evaluation_id=?",
                (evaluation_id,),
            ).fetchone()
            if existing is not None:
                if existing["request_sha256"] != request_sha:
                    raise ResearchMemoryError(
                        "evaluation_id already identifies different evidence"
                    )
                return self.get_population_evaluation(evaluation_id)
            created_at = _now()
            record = {**request, "request_sha256": request_sha, "created_at": created_at}
            record_sha = _sha256_bytes(_canonical(record).encode("utf-8"))
            connection.execute(
                """INSERT INTO population_evaluations
                   (evaluation_id, member_id, run_id, training_window_json,
                    oos_results_json, novelty_metrics_json, risk_metrics_json,
                    outcome, notes, request_sha256, record_sha256, created_at)
                   VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)""",
                (
                    evaluation_id, member["member_id"], run["run_id"],
                    _canonical(payload["training_window"]),
                    _canonical(payload["oos_results"]),
                    _canonical(payload["novelty_metrics"]),
                    _canonical(payload["risk_metrics"]), outcome,
                    payload.get("notes", ""), request_sha, record_sha, created_at,
                ),
            )
        return self.get_population_evaluation(evaluation_id)

    def get_population_evaluation(self, evaluation_id: str) -> dict[str, Any]:
        with self._connection() as connection:
            row = connection.execute(
                "SELECT * FROM population_evaluations WHERE evaluation_id=?",
                (evaluation_id,),
            ).fetchone()
        if row is None:
            raise ResearchMemoryError("population evaluation is not recorded")
        result = dict(row)
        for field in (
            "training_window_json", "oos_results_json", "novelty_metrics_json",
            "risk_metrics_json",
        ):
            result[field.removesuffix("_json")] = json.loads(result.pop(field))
        result.update({"automatic_promotion": False, "order_permission": False})
        return result

    def transition_population_member(self, payload: dict[str, Any]) -> dict[str, Any]:
        """Append one evidence-gated promotion, demotion, or retirement event."""

        member = self.get_population_member(str(payload.get("member_id", "")))
        from_stage = member["current_stage"]
        to_stage = str(payload.get("to_stage", ""))
        if to_stage not in POPULATION_STAGE_TRANSITIONS[from_stage]:
            raise ResearchMemoryError(
                f"invalid population stage transition: {from_stage} -> {to_stage}"
            )
        evaluation_id = payload.get("evaluation_id")
        is_promotion = (from_stage, to_stage) in {
            ("EXPLORER", "CHALLENGER"),
            ("CHALLENGER", "CHAMPION"),
        }
        is_demotion = (from_stage, to_stage) == ("CHAMPION", "CHALLENGER")
        if is_promotion:
            if not evaluation_id:
                raise ResearchMemoryError("promotion requires successful evaluation evidence")
            evaluation = self.get_population_evaluation(str(evaluation_id))
            if evaluation["member_id"] != member["member_id"]:
                raise ResearchMemoryError("stage evidence belongs to another member")
            if evaluation["outcome"] != "SUCCESS":
                raise ResearchMemoryError("promotion evidence must have SUCCESS outcome")
        elif is_demotion:
            if not evaluation_id:
                raise ResearchMemoryError("demotion requires weakening evaluation evidence")
            evaluation = self.get_population_evaluation(str(evaluation_id))
            if evaluation["member_id"] != member["member_id"]:
                raise ResearchMemoryError("stage evidence belongs to another member")
            if evaluation["outcome"] == "SUCCESS":
                raise ResearchMemoryError(
                    "demotion evidence must be FAILURE or INCONCLUSIVE"
                )
        elif evaluation_id is not None:
            evaluation = self.get_population_evaluation(str(evaluation_id))
            if evaluation["member_id"] != member["member_id"]:
                raise ResearchMemoryError("stage evidence belongs to another member")
        created_at = _now()
        with self._connection() as connection:
            event = self._insert_population_stage_event(
                connection,
                member_id=member["member_id"],
                evaluation_id=evaluation_id,
                from_stage=from_stage,
                to_stage=to_stage,
                rationale=str(payload["rationale"]),
                recorded_by=str(payload["recorded_by"]),
                created_at=created_at,
            )
        return {
            **event,
            "automatic_promotion": False,
            "order_permission": False,
        }

    @staticmethod
    def _insert_population_stage_event(
        connection: sqlite3.Connection,
        *,
        member_id: str,
        evaluation_id: str | None,
        from_stage: str | None,
        to_stage: str,
        rationale: str,
        recorded_by: str,
        created_at: str,
    ) -> dict[str, Any]:
        record = {
            "member_id": member_id,
            "evaluation_id": evaluation_id,
            "from_stage": from_stage,
            "to_stage": to_stage,
            "rationale": rationale,
            "recorded_by": recorded_by,
            "created_at": created_at,
        }
        event_id = _sha256_bytes(_canonical(record).encode("utf-8"))
        connection.execute(
            """INSERT INTO population_stage_events
               (event_id, member_id, evaluation_id, from_stage, to_stage,
                rationale, recorded_by, record_sha256, created_at)
               VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)""",
            (
                event_id, member_id, evaluation_id, from_stage, to_stage,
                rationale, recorded_by, event_id, created_at,
            ),
        )
        return {"event_id": event_id, **record, "record_sha256": event_id}

    def verify(self) -> dict[str, Any]:
        failures: list[str] = []
        for strategy in self.list_strategies():
            path = self.root / strategy["object_path"]
            if not path.is_file() or _sha256_file(path) != strategy["content_sha256"]:
                failures.append(f"strategy:{strategy['strategy_id']}:{strategy['version']}")
        for run in self.list_simulations():
            request = {
                key: run[key]
                for key in (
                    "run_id", "strategy_id", "strategy_version", "strategy_sha256",
                    "run_kind", "engine", "engine_version", "dataset_ref", "random_seed",
                    "initial_cash", "status", "parameters", "metrics", "artifacts", "notes",
                )
            }
            request_sha = _sha256_bytes(_canonical(request).encode("utf-8"))
            record = {
                **request,
                "report_path": run["report_path"],
                "report_sha256": run["report_sha256"],
                "request_sha256": run["request_sha256"],
                "created_at": run["created_at"],
            }
            record_sha = _sha256_bytes(_canonical(record).encode("utf-8"))
            if request_sha != run["request_sha256"] or record_sha != run["record_sha256"]:
                failures.append(f"record:{run['run_id']}")
            report = self.root / run["report_path"]
            if not report.is_file() or _sha256_file(report) != run["report_sha256"]:
                failures.append(f"report:{run['run_id']}")
            for artifact in run["artifacts"]:
                path = Path(artifact["path"])
                if not path.is_file() or _sha256_file(path) != artifact["sha256"]:
                    failures.append(f"artifact:{run['run_id']}:{path}")
        for member in self.list_population_members():
            request = {
                key: member[key]
                for key in (
                    "member_id", "population_id", "generation", "strategy_id",
                    "strategy_version", "strategy_sha256", "parent_member_ids",
                    "random_seed", "genome", "action_space", "mutation",
                    "target_regimes", "created_by",
                )
            }
            request_sha = _sha256_bytes(_canonical(request).encode("utf-8"))
            record = {
                **request,
                "request_sha256": member["request_sha256"],
                "created_at": member["created_at"],
            }
            record_sha = _sha256_bytes(_canonical(record).encode("utf-8"))
            if request_sha != member["request_sha256"] or record_sha != member["record_sha256"]:
                failures.append(f"population-member:{member['member_id']}")
        with self._connection() as connection:
            evaluation_ids = [
                row["evaluation_id"]
                for row in connection.execute(
                    "SELECT evaluation_id FROM population_evaluations ORDER BY rowid"
                )
            ]
            stage_events = connection.execute(
                "SELECT * FROM population_stage_events ORDER BY rowid"
            ).fetchall()
        for evaluation_id in evaluation_ids:
            evaluation = self.get_population_evaluation(evaluation_id)
            request = {
                key: evaluation[key]
                for key in (
                    "evaluation_id", "member_id", "run_id", "training_window",
                    "oos_results", "novelty_metrics", "risk_metrics", "outcome", "notes",
                )
            }
            request_sha = _sha256_bytes(_canonical(request).encode("utf-8"))
            record = {
                **request,
                "request_sha256": evaluation["request_sha256"],
                "created_at": evaluation["created_at"],
            }
            record_sha = _sha256_bytes(_canonical(record).encode("utf-8"))
            if (
                request_sha != evaluation["request_sha256"]
                or record_sha != evaluation["record_sha256"]
            ):
                failures.append(f"population-evaluation:{evaluation_id}")
        for row in stage_events:
            record = {
                key: row[key]
                for key in (
                    "member_id", "evaluation_id", "from_stage", "to_stage",
                    "rationale", "recorded_by", "created_at",
                )
            }
            event_sha = _sha256_bytes(_canonical(record).encode("utf-8"))
            if event_sha != row["event_id"] or event_sha != row["record_sha256"]:
                failures.append(f"population-stage-event:{row['event_id']}")
        from .composable_strategy_registry import ComposableStrategyRegistry
        failures.extend(ComposableStrategyRegistry(self.root).verify()["failures"])
        return {"ok": not failures, "failures": failures}

    @staticmethod
    def _render_report(request: dict[str, Any], created_at: str) -> str:
        strategy = "未绑定（引擎/基础设施验证）"
        if request["strategy_id"] is not None:
            strategy = f"{request['strategy_id']} · {request['strategy_version']} · {request['strategy_sha256']}"
        lines = [
            f"# 模拟记录：{request['run_id']}", "", f"- 登记时间：{created_at}",
            f"- 类型：{request['run_kind']}", f"- 状态：{request['status']}",
            f"- 引擎：{request['engine']} · {request['engine_version']}",
            f"- 策略：{strategy}", f"- 数据：{request['dataset_ref'] or '未提供'}",
            f"- 随机种子：{request['random_seed'] if request['random_seed'] is not None else '未提供'}",
            f"- 初始资金：{request['initial_cash'] if request['initial_cash'] is not None else '不适用'}", "",
            "## 参数", "", "```json", json.dumps(request["parameters"], ensure_ascii=False, indent=2, sort_keys=True), "```", "",
            "## 结果", "", "```json", json.dumps(request["metrics"], ensure_ascii=False, indent=2, sort_keys=True), "```", "",
            "## 证据文件", "",
        ]
        lines.extend(
            f"- `{item['path']}` · {item['size_bytes']} bytes · `{item['sha256']}`"
            for item in request["artifacts"]
        )
        lines.extend(["", "## 说明", "", request["notes"] or "无", "", "本记录只保存研究证据，不授予任何订单权限。", ""])
        return "\n".join(lines)

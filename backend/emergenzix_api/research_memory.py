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
                """
            )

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

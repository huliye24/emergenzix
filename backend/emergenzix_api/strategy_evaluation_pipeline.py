"""Durable five-stage strategy evaluation jobs with an optional AI reporter."""

from __future__ import annotations

from datetime import datetime, timezone
import hashlib
import json
import os
from pathlib import Path, PurePosixPath
import re
import subprocess
import time
from typing import Any, Callable, Mapping

from .deepseek_analysis import DeepSeekAnalysisError, analyze_research_evidence


SCHEMA_VERSION = "emergenzix-strategy-evaluation/v1"
STAGE_IDS = (
    "01-six-state",
    "02-random-stress",
    "03-path-distribution",
    "04-overfitting-tribunal",
    "05-execution-stress",
)
_SAFE_ID = re.compile(r"^[a-z0-9][a-z0-9._-]{1,95}$")
_ALLOWED_ENV = {"PYTHONPATH"}
Reporter = Callable[..., dict[str, Any]]


def load_manifest(path: str | Path) -> dict[str, Any]:
    manifest = json.loads(Path(path).read_text(encoding="utf-8"))
    if not isinstance(manifest, dict) or manifest.get("schema_version") != SCHEMA_VERSION:
        raise ValueError("unsupported strategy evaluation manifest")
    if not _SAFE_ID.fullmatch(str(manifest.get("strategy_id", ""))):
        raise ValueError("invalid strategy_id")
    if not str(manifest.get("strategy_version", "")).strip():
        raise ValueError("strategy_version is required")
    stages = manifest.get("stages")
    if not isinstance(stages, list) or [item.get("id") for item in stages] != list(STAGE_IDS):
        raise ValueError("the five registered stages are required in protocol order")
    for stage in stages:
        command = stage.get("command")
        if not isinstance(command, list) or not command or not all(
            isinstance(item, str) and item for item in command
        ):
            raise ValueError("stage command must be a non-empty argument list")
        if any("\x00" in item or "\n" in item for item in command):
            raise ValueError("stage command contains unsafe characters")
        cwd_value = str(stage.get("cwd", ""))
        if not Path(cwd_value).is_absolute() and not PurePosixPath(cwd_value).is_absolute():
            raise ValueError("stage cwd must be absolute")
        required = stage.get("required_outputs")
        if not isinstance(required, list) or not required:
            raise ValueError("stage required_outputs are required")
        for value in required:
            candidate = Path(str(value))
            if candidate.is_absolute() or ".." in candidate.parts:
                raise ValueError("stage output must stay inside its stage directory")
        environment = stage.get("environment", {})
        if not isinstance(environment, dict) or not set(environment).issubset(_ALLOWED_ENV):
            raise ValueError("stage environment contains a disallowed key")
        if any(not isinstance(value, str) for value in environment.values()):
            raise ValueError("stage environment values must be strings")
        pointers = stage.get("report_pointers", [])
        if not isinstance(pointers, list) or len(pointers) > 12:
            raise ValueError("stage report_pointers must be a bounded list")
        if any(
            not isinstance(pointer, str) or not pointer.startswith("/")
            or "~" in pointer or ".." in pointer.split("/")
            for pointer in pointers
        ):
            raise ValueError("stage report pointer is invalid")
    if manifest.get("order_permission") is not False:
        raise ValueError("strategy evaluation must deny order permission")
    return manifest


def prepare_job(
    *, manifest_path: str | Path, jobs_root: str | Path,
    now: datetime | None = None, with_ai_report: bool = False,
    force_new: bool = False,
) -> dict[str, str]:
    manifest = load_manifest(manifest_path)
    canonical = _canonical_json(manifest)
    digest = hashlib.sha256(canonical.encode()).hexdigest()
    root = Path(jobs_root).resolve()
    if not force_new and root.is_dir():
        for candidate in sorted(root.iterdir(), reverse=True):
            status_path = candidate / "status.json"
            try:
                existing = json.loads(status_path.read_text(encoding="utf-8"))
            except (OSError, json.JSONDecodeError):
                continue
            if existing.get("manifest_sha256") == digest and existing.get("state") in {
                "QUEUED", "RUNNING", "COMPLETED",
            }:
                if (with_ai_report and existing.get("state") == "QUEUED"
                        and not existing.get("ai_report_requested")):
                    existing["ai_report_requested"] = True
                    _write_json_atomic(status_path, existing)
                return {"job_id": existing["job_id"], "job_dir": str(candidate),
                        "status": existing["state"], "reused": True}
    timestamp = (now or datetime.now(timezone.utc)).astimezone(timezone.utc)
    job_id = f"{timestamp.strftime('%Y%m%dT%H%M%SZ')}-{digest[:12]}"
    job_dir = root / job_id
    job_dir.mkdir(parents=True, exist_ok=False)
    _write_json_atomic(job_dir / "manifest.json", manifest)
    status = _base_status(job_id=job_id, manifest=manifest, manifest_sha256=digest)
    status["ai_report_requested"] = with_ai_report
    _write_json_atomic(job_dir / "status.json", status)
    return {"job_id": job_id, "job_dir": str(job_dir), "status": "QUEUED", "reused": False}


def drain_queue(jobs_root: str | Path, *, idle_poll_seconds: float = 1.0) -> list[str]:
    """Run queued jobs one at a time under a cross-process queue lock."""
    root = Path(jobs_root).resolve()
    root.mkdir(parents=True, exist_ok=True)
    completed = []
    with _queue_lock(root / ".dispatcher.lock"):
        while True:
            statuses = []
            for candidate in sorted(root.iterdir()):
                status_path = candidate / "status.json"
                if not status_path.is_file():
                    continue
                try:
                    statuses.append((candidate, json.loads(status_path.read_text(encoding="utf-8"))))
                except (OSError, json.JSONDecodeError):
                    continue
            if any(status.get("state") == "RUNNING" for _, status in statuses):
                time.sleep(idle_poll_seconds)
                continue
            queued = [(path, status) for path, status in statuses if status.get("state") == "QUEUED"]
            if not queued:
                return completed
            job_dir, status = queued[0]
            try:
                run_job(job_dir, with_ai_report=bool(status.get("ai_report_requested")))
            except Exception:
                pass
            completed.append(status["job_id"])


def run_job(
    job_dir: str | Path, *, with_ai_report: bool = False,
    reporter: Reporter = analyze_research_evidence,
) -> dict[str, Any]:
    directory = Path(job_dir).resolve()
    manifest = load_manifest(directory / "manifest.json")
    status = json.loads((directory / "status.json").read_text(encoding="utf-8"))
    if status.get("state") != "QUEUED":
        raise ValueError("job is not runnable")
    status.update(state="RUNNING", started_at=_now(), finished_at=None, error_code=None)
    _write_json_atomic(directory / "status.json", status)
    try:
        for stage_index, stage in enumerate(manifest["stages"]):
            _run_stage(directory, status, stage_index, stage)
        report_input = _build_report_input(directory, manifest, status)
        _write_json_atomic(directory / "report-input.json", report_input)
        decision = {
            "schema_version": "emergenzix-strategy-evaluation-decision/v1",
            "job_id": status["job_id"], "strategy_id": manifest["strategy_id"],
            "state": "EVIDENCE_READY", "automatic_strategy_promotion": False,
            "paper_order_permission": False, "testnet_order_permission": False,
            "live_order_permission": False,
            "reason": "All five registered experiments completed; promotion requires a separate gate.",
        }
        decision["record_sha256"] = _record_sha256(decision)
        _write_json_atomic(directory / "decision.json", decision)
        report_status = _write_report(
            directory, report_input, with_ai_report=with_ai_report, reporter=reporter,
        )
        status.update(
            state="COMPLETED", finished_at=_now(), report_status=report_status,
            decision="EVIDENCE_READY", automatic_strategy_promotion=False,
            order_permission=False,
        )
        _write_json_atomic(directory / "status.json", status)
        return status
    except Exception as exc:
        status.update(
            state="FAILED", finished_at=_now(), error_code=_error_code(exc),
            automatic_strategy_promotion=False, order_permission=False,
        )
        _write_json_atomic(directory / "status.json", status)
        raise


def _run_stage(
    job_dir: Path, status: dict[str, Any], stage_index: int, stage: Mapping[str, Any],
) -> None:
    stage_dir = job_dir / "stages" / str(stage["id"])
    stage_dir.mkdir(parents=True, exist_ok=False)
    stage_status = status["stages"][stage_index]
    stage_status.update(state="RUNNING", started_at=_now())
    _write_json_atomic(job_dir / "status.json", status)
    replacements = {
        "{job_dir}": str(job_dir), "{stage_dir}": str(stage_dir),
        "{output_dir}": str(stage_dir / "artifacts"),
    }
    command = [replacements.get(item, item) for item in stage["command"]]
    environment = os.environ.copy()
    environment.update(stage.get("environment", {}))
    stdout_path, stderr_path = stage_dir / "stdout.log", stage_dir / "stderr.log"
    with stdout_path.open("wb") as stdout, stderr_path.open("wb") as stderr:
        completed = subprocess.run(
            command, cwd=stage["cwd"], env=environment,
            stdin=subprocess.DEVNULL, stdout=stdout, stderr=stderr,
            check=False, shell=False,
        )
    if completed.returncode != 0:
        stage_status.update(
            state="FAILED", finished_at=_now(), exit_code=completed.returncode,
            error_code="stage_process_failed",
        )
        _write_json_atomic(job_dir / "status.json", status)
        raise RuntimeError(f"stage failed: {stage['id']}")
    artifacts = []
    for relative in stage["required_outputs"]:
        target = stage_dir / relative
        if not target.is_file():
            stage_status.update(
                state="FAILED", finished_at=_now(), exit_code=0,
                error_code="required_output_missing",
            )
            _write_json_atomic(job_dir / "status.json", status)
            raise RuntimeError(f"stage output missing: {stage['id']}")
        artifacts.append({
            "path": str(relative), "bytes": target.stat().st_size,
            "sha256": _file_sha256(target),
        })
    stage_status.update(
        state="COMPLETED", finished_at=_now(), exit_code=0,
        artifacts=artifacts, error_code=None,
    )
    _write_json_atomic(job_dir / "status.json", status)


def _build_report_input(
    job_dir: Path, manifest: Mapping[str, Any], status: Mapping[str, Any],
) -> dict[str, Any]:
    stages = []
    for spec, stage_status in zip(manifest["stages"], status["stages"]):
        stage_dir = job_dir / "stages" / str(spec["id"])
        result_relative = next(
            (Path(value) for value in spec["required_outputs"] if Path(value).name == "result.json"),
            Path("result.json"),
        )
        result_path = stage_dir / result_relative
        result = json.loads(result_path.read_text(encoding="utf-8")) if result_path.is_file() else {}
        selected = {}
        for pointer in spec.get("report_pointers", []):
            selected[pointer] = _json_pointer(result, pointer)
        stages.append({
            "id": spec["id"], "result_sha256": result.get("result_sha256"),
            "experiment": result.get("configuration", {}).get("experiment"),
            "evidence": selected or {
                "summary": result.get("summary"), "judgement": result.get("judgement"),
            },
            "artifacts": stage_status["artifacts"],
        })
    value = {
        "schema_version": "emergenzix-strategy-report-input/v1",
        "job_id": status["job_id"], "strategy_id": manifest["strategy_id"],
        "strategy_version": manifest["strategy_version"], "stages": stages,
        "automatic_strategy_promotion": False, "order_permission": False,
    }
    value["record_sha256"] = _record_sha256(value)
    return value


def _write_report(
    job_dir: Path, evidence: dict[str, Any], *, with_ai_report: bool,
    reporter: Reporter,
) -> str:
    analysis = None
    report_status = "NOT_REQUESTED"
    if with_ai_report:
        try:
            reviewed = reporter(
                title="Emergenzix five-stage strategy evaluation",
                question=("Write a detailed Simplified Chinese research report from the five "
                          "completed experiment summaries. Separate facts from inference, explain "
                          "failure modes and limitations, and never authorize promotion or orders."),
                evidence=evidence,
            )
            analysis = reviewed.get("analysis")
            if not isinstance(analysis, Mapping):
                raise DeepSeekAnalysisError("invalid_response")
            _write_json_atomic(job_dir / "ai-report.json", reviewed)
            report_status = "GENERATED"
        except (DeepSeekAnalysisError, OSError, ValueError):
            report_status = "UNAVAILABLE"
    lines = [
        f"# {evidence['strategy_id']} · 五实验报告", "",
        f"- Job: `{evidence['job_id']}`",
        f"- Version: `{evidence['strategy_version']}`",
        "- State: `EVIDENCE_READY`",
        "- Automatic promotion: `false`", "- Order permission: `false`", "",
        "## 实验资产", "",
    ]
    for stage in evidence["stages"]:
        lines.append(f"- `{stage['id']}` · `{stage.get('result_sha256') or 'artifact-only'}`")
    if analysis:
        lines.extend(["", "## DeepSeek 证据解读", "", str(analysis.get("summary", ""))])
        for title, key in (("观察", "observations"), ("风险", "risks"),
                           ("数据质量", "data_quality"), ("限制", "limitations"),
                           ("后续研究", "recommended_research")):
            lines.extend(["", f"### {title}", ""])
            lines.extend(f"- {item}" for item in analysis.get(key, []))
    else:
        lines.extend(["", "## 报告器状态", "", f"`{report_status}`。实验结果不受报告器状态影响。"])
    (job_dir / "report.md").write_text("\n".join(lines) + "\n", encoding="utf-8")
    return report_status


def _base_status(*, job_id: str, manifest: Mapping[str, Any], manifest_sha256: str) -> dict[str, Any]:
    return {
        "schema_version": "emergenzix-strategy-evaluation-status/v1",
        "job_id": job_id, "strategy_id": manifest["strategy_id"],
        "strategy_version": manifest["strategy_version"], "state": "QUEUED",
        "queued_at": _now(), "started_at": None, "finished_at": None,
        "manifest_sha256": manifest_sha256,
        "stages": [{"id": stage_id, "state": "QUEUED"} for stage_id in STAGE_IDS],
        "automatic_strategy_promotion": False, "order_permission": False,
    }


def _record_sha256(value: Mapping[str, Any]) -> str:
    unsigned = dict(value)
    unsigned.pop("record_sha256", None)
    return hashlib.sha256(_canonical_json(unsigned).encode()).hexdigest()


def _file_sha256(path: Path) -> str:
    digest = hashlib.sha256()
    with path.open("rb") as stream:
        for chunk in iter(lambda: stream.read(1024 * 1024), b""):
            digest.update(chunk)
    return digest.hexdigest()


def _canonical_json(value: Any) -> str:
    return json.dumps(value, sort_keys=True, separators=(",", ":"), ensure_ascii=False, allow_nan=False)


def _json_pointer(value: Any, pointer: str) -> Any:
    current = value
    for component in pointer.removeprefix("/").split("/"):
        if isinstance(current, dict) and component in current:
            current = current[component]
        elif isinstance(current, list) and component.isdigit() and int(component) < len(current):
            current = current[int(component)]
        else:
            raise ValueError(f"report pointer not found: {pointer}")
    return current


def _write_json_atomic(path: Path, value: Mapping[str, Any]) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    temporary = path.with_suffix(path.suffix + ".tmp")
    temporary.write_text(json.dumps(value, indent=2, ensure_ascii=False) + "\n", encoding="utf-8")
    temporary.replace(path)


def _now() -> str:
    return datetime.now(timezone.utc).isoformat()


def _error_code(exc: Exception) -> str:
    if isinstance(exc, (json.JSONDecodeError, ValueError)):
        return "invalid_evidence"
    if isinstance(exc, OSError):
        return "io_error"
    return "pipeline_stage_failed"


class _queue_lock:
    def __init__(self, path: Path) -> None:
        self.path = path
        self.stream = None

    def __enter__(self):
        self.stream = self.path.open("a+b")
        if self.stream.tell() == 0:
            self.stream.write(b"0")
            self.stream.flush()
        self.stream.seek(0)
        if os.name == "nt":
            import msvcrt
            msvcrt.locking(self.stream.fileno(), msvcrt.LK_LOCK, 1)
        else:
            import fcntl
            fcntl.flock(self.stream.fileno(), fcntl.LOCK_EX)
        return self

    def __exit__(self, *_args):
        if self.stream is not None:
            self.stream.seek(0)
            if os.name == "nt":
                import msvcrt
                msvcrt.locking(self.stream.fileno(), msvcrt.LK_UNLCK, 1)
            else:
                import fcntl
                fcntl.flock(self.stream.fileno(), fcntl.LOCK_UN)
            self.stream.close()

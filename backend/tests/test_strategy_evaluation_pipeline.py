from __future__ import annotations

from datetime import datetime, timezone
import json
import os
from pathlib import Path
import subprocess
import sys
import time

import pytest

from emergenzix_api.strategy_evaluation_pipeline import drain_queue, prepare_job, run_job


NOW = datetime(2026, 11, 5, 12, tzinfo=timezone.utc)
STAGES = (
    "01-six-state", "02-random-stress", "03-path-distribution",
    "04-overfitting-tribunal", "05-execution-stress",
)


def _manifest(tmp_path: Path, *, fail_stage: str | None = None) -> Path:
    success = (
        "import json,sys; from pathlib import Path; "
        "p=Path(sys.argv[1]); "
        "(p/'result.json').write_text(json.dumps({"
        "'result_sha256':'a'*64,'configuration':{'experiment':sys.argv[2]},"
        "'summary':{'runs':1}}),encoding='utf-8')"
    )
    stages = []
    for stage_id in STAGES:
        command = ([sys.executable, "-c", "import sys; sys.exit(7)"]
                   if stage_id == fail_stage
                   else [sys.executable, "-c", success, "{stage_dir}", stage_id])
        stages.append({
            "id": stage_id, "cwd": str(tmp_path), "command": command,
            "required_outputs": ["result.json"],
            "report_pointers": ["/summary/runs"],
        })
    value = {
        "schema_version": "emergenzix-strategy-evaluation/v1",
        "strategy_id": "test-strategy", "strategy_version": "1.0.0",
        "order_permission": False, "stages": stages,
    }
    path = tmp_path / "manifest.json"
    path.write_text(json.dumps(value), encoding="utf-8")
    return path


def test_output_directory_placeholder_is_separate_from_stage_logs(tmp_path: Path) -> None:
    manifest = json.loads(_manifest(tmp_path).read_text())
    code = (
        "import json,sys; from pathlib import Path; p=Path(sys.argv[1]); p.mkdir(); "
        "(p/'result.json').write_text(json.dumps({'result_sha256':'b'*64,'summary':{'runs':1}}))"
    )
    manifest["stages"][0]["command"] = [sys.executable, "-c", code, "{output_dir}"]
    manifest["stages"][0]["required_outputs"] = ["artifacts/result.json"]
    path = tmp_path / "separate-output.json"
    path.write_text(json.dumps(manifest), encoding="utf-8")
    submitted = prepare_job(manifest_path=path, jobs_root=tmp_path / "jobs", now=NOW)
    status = run_job(submitted["job_dir"])
    stage = Path(submitted["job_dir"]) / "stages" / "01-six-state"
    assert status["state"] == "COMPLETED"
    assert (stage / "stdout.log").is_file()
    assert (stage / "artifacts" / "result.json").is_file()


def _reporter(**kwargs):
    assert len(kwargs["evidence"]["stages"]) == 5
    assert kwargs["evidence"]["stages"][0]["evidence"]["/summary/runs"] == 1
    return {"provider": "deepseek", "model": "test", "analysis": {
        "summary": "五项实验已完成。", "observations": ["证据完整。"],
        "risks": ["仅为测试。"], "data_quality": ["哈希完整。"],
        "limitations": ["不代表盈利。"], "recommended_research": ["继续反证。"],
    }}


def test_five_stage_job_compiles_evidence_and_optional_report(tmp_path: Path) -> None:
    submitted = prepare_job(
        manifest_path=_manifest(tmp_path), jobs_root=tmp_path / "jobs", now=NOW,
    )
    status = run_job(submitted["job_dir"], with_ai_report=True, reporter=_reporter)
    job_dir = Path(submitted["job_dir"])
    assert status["state"] == "COMPLETED"
    assert status["report_status"] == "GENERATED"
    assert [stage["state"] for stage in status["stages"]] == ["COMPLETED"] * 5
    assert json.loads((job_dir / "decision.json").read_text())["state"] == "EVIDENCE_READY"
    assert "DeepSeek 证据解读" in (job_dir / "report.md").read_text(encoding="utf-8")
    assert status["order_permission"] is False


def test_stage_failure_stops_pipeline_and_fails_closed(tmp_path: Path) -> None:
    submitted = prepare_job(
        manifest_path=_manifest(tmp_path, fail_stage="03-path-distribution"),
        jobs_root=tmp_path / "jobs", now=NOW,
    )
    with pytest.raises(RuntimeError, match="03-path-distribution"):
        run_job(submitted["job_dir"])
    status = json.loads((Path(submitted["job_dir"]) / "status.json").read_text())
    assert status["state"] == "FAILED"
    assert status["stages"][2]["state"] == "FAILED"
    assert status["stages"][3]["state"] == "QUEUED"
    assert status["order_permission"] is False
    assert not (Path(submitted["job_dir"]) / "decision.json").exists()


def test_submit_returns_before_detached_worker_finishes(tmp_path: Path) -> None:
    manifest = _manifest(tmp_path)
    environment = os.environ.copy()
    backend_root = str(Path(__file__).resolve().parents[1])
    environment["PYTHONPATH"] = backend_root + os.pathsep + environment.get("PYTHONPATH", "")
    started = time.monotonic()
    completed = subprocess.run([
        sys.executable, "-m", "emergenzix_api.strategy_evaluation_cli", "submit",
        "--manifest", str(manifest), "--jobs-root", str(tmp_path / "jobs"),
    ], capture_output=True, text=True, check=True, env=environment)
    assert time.monotonic() - started < 2
    submitted = json.loads(completed.stdout)
    job_dir = Path(submitted["job_dir"])
    deadline = time.monotonic() + 10
    status = {"state": "QUEUED"}
    while time.monotonic() < deadline:
        try:
            status = json.loads((job_dir / "status.json").read_text())
        except OSError:
            time.sleep(0.01)
            continue
        if status["state"] in {"COMPLETED", "FAILED"}:
            break
        time.sleep(0.05)
    assert status["state"] == "COMPLETED"
    assert (job_dir / "worker.log").is_file()


def test_prepare_is_idempotent_unless_force_new(tmp_path: Path) -> None:
    manifest = _manifest(tmp_path)
    first = prepare_job(manifest_path=manifest, jobs_root=tmp_path / "jobs", now=NOW)
    second = prepare_job(
        manifest_path=manifest, jobs_root=tmp_path / "jobs", now=NOW,
        with_ai_report=True,
    )
    forced = prepare_job(
        manifest_path=manifest, jobs_root=tmp_path / "jobs",
        now=NOW.replace(second=1), force_new=True,
    )
    assert second["reused"] is True and second["job_id"] == first["job_id"]
    queued = json.loads((Path(first["job_dir"]) / "status.json").read_text())
    assert queued["ai_report_requested"] is True
    assert forced["reused"] is False and forced["job_id"] != first["job_id"]


def test_queue_drains_jobs_in_fifo_order(tmp_path: Path) -> None:
    first_manifest = _manifest(tmp_path)
    first = prepare_job(manifest_path=first_manifest, jobs_root=tmp_path / "jobs", now=NOW)
    value = json.loads(first_manifest.read_text())
    value["strategy_id"] = "test-strategy-two"
    second_manifest = tmp_path / "manifest-two.json"
    second_manifest.write_text(json.dumps(value), encoding="utf-8")
    second = prepare_job(
        manifest_path=second_manifest, jobs_root=tmp_path / "jobs", now=NOW.replace(second=1),
    )
    drained = drain_queue(tmp_path / "jobs", idle_poll_seconds=0.01)
    assert drained == [first["job_id"], second["job_id"]]
    for submitted in (first, second):
        status = json.loads((Path(submitted["job_dir"]) / "status.json").read_text())
        assert status["state"] == "COMPLETED"

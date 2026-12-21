#!/usr/bin/env python3
"""Observability drills for the Kairos Testbed worker lifecycle.

The drills intentionally use local files, local clocks and local process
checks only. They never call exchanges or place orders.
"""
from __future__ import annotations

import argparse
import json
import os
import shutil
import subprocess
import sys
from datetime import UTC, datetime
from pathlib import Path


def check_heartbeat(path: str | Path, now: datetime, timeout_seconds: float) -> dict:
    p = Path(path)
    if not p.is_file():
        return {"name": "heartbeat", "ok": False, "reason": "heartbeat_missing"}
    try:
        payload = json.loads(p.read_text(encoding="utf-8"))
        stamp = datetime.fromisoformat(payload["timestamp"])
        if stamp.tzinfo is None:
            stamp = stamp.replace(tzinfo=UTC)
    except Exception as exc:
        return {"name": "heartbeat", "ok": False, "reason": f"heartbeat_invalid: {exc}"}
    age = (now - stamp).total_seconds()
    if age > timeout_seconds:
        return {
            "name": "heartbeat",
            "ok": False,
            "reason": "heartbeat_stale",
            "age_seconds": age,
        }
    return {"name": "heartbeat", "ok": True, "age_seconds": age}


def check_disk(path: str | Path, min_free_bytes: int) -> dict:
    usage = shutil.disk_usage(str(path))
    ok = usage.free >= min_free_bytes
    return {
        "name": "disk",
        "ok": ok,
        "free_bytes": usage.free,
        "min_free_bytes": min_free_bytes,
        "reason": "" if ok else "disk_free_below_threshold",
    }


def check_cpu(load_1m: float, max_load_1m: float) -> dict:
    ok = load_1m <= max_load_1m
    return {
        "name": "cpu",
        "ok": ok,
        "load_1m": load_1m,
        "max_load_1m": max_load_1m,
        "reason": "" if ok else "cpu_load_above_threshold",
    }


def check_process_crash(command: list[str]) -> dict:
    proc = subprocess.run(command, capture_output=True, text=True)
    return {
        "name": "process_crash",
        "ok": proc.returncode == 0,
        "exit_code": proc.returncode,
        "stderr": proc.stderr[-1000:],
        "reason": "" if proc.returncode == 0 else "process_crash_detected",
    }


def check_stale_task(path: str | Path, now: datetime, timeout_seconds: float) -> dict:
    """A task heartbeat is stale if its state is running and the stamp is old."""
    p = Path(path)
    if not p.is_file():
        return {"name": "stale_task", "ok": False, "reason": "task_state_missing"}
    try:
        payload = json.loads(p.read_text(encoding="utf-8"))
        stamp = datetime.fromisoformat(payload["timestamp"])
        if stamp.tzinfo is None:
            stamp = stamp.replace(tzinfo=UTC)
        state = payload.get("state", "running")
    except Exception as exc:
        return {"name": "stale_task", "ok": False, "reason": f"task_state_invalid: {exc}"}
    age = (now - stamp).total_seconds()
    stale = state == "running" and age > timeout_seconds
    return {
        "name": "stale_task",
        "ok": not stale,
        "state": state,
        "age_seconds": age,
        "reason": "stale_running_task" if stale else "",
    }


def run_drill(run_dir: str | Path, disk_path: str | Path, min_free_bytes: int = 10**9,
              heartbeat_timeout: float = 30, max_load_1m: float = 16.0) -> dict:
    run_dir = Path(run_dir)
    now = datetime.now(UTC)
    checks = [
        check_heartbeat(run_dir / "heartbeat.json", now, heartbeat_timeout),
        check_disk(disk_path, min_free_bytes),
        check_cpu(os.getloadavg()[0], max_load_1m),
        check_stale_task(run_dir / "task-state.json", now, heartbeat_timeout),
        check_process_crash([sys.executable, "-c", "raise SystemExit(0)"]),
    ]
    report = {
        "run_id": run_dir.name,
        "created_at": now.isoformat(),
        "status": "passed" if all(item["ok"] for item in checks) else "failed",
        "checks": checks,
        "live_trading": False,
    }
    run_dir.mkdir(parents=True, exist_ok=True)
    (run_dir / "incident-drill.json").write_text(
        json.dumps(report, ensure_ascii=False, indent=2), encoding="utf-8"
    )
    return report


def main() -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument("--run-dir", required=True)
    parser.add_argument("--disk-path", default="/data")
    parser.add_argument("--min-free-bytes", type=int, default=10**9)
    parser.add_argument("--heartbeat-timeout", type=float, default=30)
    parser.add_argument("--max-load-1m", type=float, default=16.0)
    args = parser.parse_args()
    report = run_drill(args.run_dir, args.disk_path, args.min_free_bytes,
                       args.heartbeat_timeout, args.max_load_1m)
    print(json.dumps(report, ensure_ascii=False, indent=2))
    return 0 if report["status"] == "passed" else 1


if __name__ == "__main__":
    raise SystemExit(main())


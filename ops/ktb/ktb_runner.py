#!/usr/bin/env python3
"""Submit a worktree to Kairos Testbed and capture structured test feedback."""
from __future__ import annotations

import argparse
import json
import os
import shlex
import subprocess
import tempfile
import uuid
from datetime import UTC, datetime
from pathlib import Path

KTB_HOST = os.environ.get("KTB_HOST", "ubuntu@172.31.8.166")
KTB_KEY = os.environ.get("KTB_SSH_KEY", os.path.expanduser("~/.ssh/id_ed25519_kairos_r1"))
KTB_ROOT = os.environ.get("KTB_ROOT", "/data/kairos-testbed")
SSH_OPTS = ["-i", KTB_KEY, "-o", "BatchMode=yes", "-o", "StrictHostKeyChecking=accept-new"]


def run(cmd: list[str], *, input_text: str | None = None) -> subprocess.CompletedProcess[str]:
    return subprocess.run(cmd, input=input_text, text=True, capture_output=True)


def ssh(command: str) -> subprocess.CompletedProcess[str]:
    return run(["ssh", *SSH_OPTS, KTB_HOST, command])


def main() -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument("--task", required=True)
    parser.add_argument("--worktree", required=True)
    parser.add_argument("--commit", default="")
    parser.add_argument("--command", action="append", required=True)
    args = parser.parse_args()

    worktree = Path(args.worktree).resolve()
    commit = args.commit or run(
        ["git", "-C", str(worktree), "rev-parse", "HEAD"]
    ).stdout.strip()
    run_id = f"{args.task}-{datetime.now(UTC).strftime('%Y%m%dT%H%M%SZ')}-{uuid.uuid4().hex[:8]}"
    remote = f"{KTB_ROOT}/incoming/{run_id}"
    feedback_path = f"{KTB_ROOT}/reports/feedback/{args.task}/{run_id}.json"

    with tempfile.NamedTemporaryFile(suffix=".tgz", delete=False) as tf:
        archive = tf.name
    try:
        tar = run([
            "tar", "--exclude=.git", "--exclude=.env", "--exclude=*.pem",
            "--exclude=*.key", "-czf", archive, "-C", str(worktree), ".",
        ])
        if tar.returncode != 0:
            raise RuntimeError(f"tar failed: {tar.stderr}")
        mk = ssh(f"mkdir -p {shlex.quote(remote)} {shlex.quote(str(Path(feedback_path).parent))}")
        if mk.returncode != 0:
            raise RuntimeError(f"remote mkdir failed: {mk.stderr}")
        up = run(["scp", *SSH_OPTS, archive, f"{KTB_HOST}:{remote}/repo.tgz"])
        if up.returncode != 0:
            raise RuntimeError(f"scp failed: {up.stderr}")
        extract = ssh(f"tar -xzf {shlex.quote(remote)}/repo.tgz -C {shlex.quote(remote)}")
        if extract.returncode != 0:
            raise RuntimeError(f"remote extract failed: {extract.stderr}")

        results = []
        for command in args.command:
            proc = ssh(f"cd {shlex.quote(remote)} && {command}")
            results.append({
                "command": command,
                "exit_code": proc.returncode,
                "stdout": proc.stdout[-20000:],
                "stderr": proc.stderr[-8000:],
            })
        status = "passed" if all(item["exit_code"] == 0 for item in results) else "failed"
        feedback = {
            "task_id": args.task,
            "run_id": run_id,
            "commit": commit,
            "status": status,
            "commands": results,
            "remote_dir": remote,
            "created_at": datetime.now(UTC).isoformat(),
        }
        local_feedback = Path(tempfile.gettempdir()) / f"{run_id}.json"
        local_feedback.write_text(json.dumps(feedback, ensure_ascii=False, indent=2), encoding="utf-8")
        scp = run(["scp", *SSH_OPTS, str(local_feedback), f"{KTB_HOST}:{feedback_path}"])
        if scp.returncode != 0:
            raise RuntimeError(f"feedback upload failed: {scp.stderr}")
        print(json.dumps({
            "status": status,
            "run_id": run_id,
            "commit": commit,
            "feedback": feedback_path,
        }, ensure_ascii=False))
        return 0 if status == "passed" else 1
    finally:
        try:
            os.unlink(archive)
        except FileNotFoundError:
            pass


if __name__ == "__main__":
    raise SystemExit(main())

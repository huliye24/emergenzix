#!/usr/bin/env python3
"""Submit a worktree to Kairos Testbed and capture structured test feedback."""
from __future__ import annotations

import argparse
import re, hashlib, tarfile
import json
import os
import shlex
import sys
import subprocess
import tempfile
import uuid
from datetime import UTC, datetime
from pathlib import Path

KTB_HOST = os.environ.get("KTB_HOST", "ubuntu@172.31.8.166")
KTB_KEY = os.environ.get("KTB_SSH_KEY", os.path.expanduser("~/.ssh/id_ed25519_kairos_r1"))
KTB_ROOT = os.environ.get("KTB_ROOT", "/data/kairos-testbed")
SSH_OPTS = ["-i", KTB_KEY, "-o", "BatchMode=yes", "-o", "StrictHostKeyChecking=yes"]


def run(cmd: list[str], *, input_text: str | None = None) -> subprocess.CompletedProcess[str]:
    return subprocess.run(cmd, input=input_text, text=True, capture_output=True)


def ssh(command: str) -> subprocess.CompletedProcess[str]:
    return run(["ssh", *SSH_OPTS, KTB_HOST, command])


def issue_snapshot(archive, worktree, commit):
    # Digest the actual archive sent, including untracked files and modes.
    with open(archive, "rb") as stream:
        checksum = hashlib.file_digest(stream, "sha256").hexdigest()
    with tempfile.TemporaryDirectory() as td:
        index = Path(td)
        subprocess.run(["git","init","-q",td],check=True)
        with tarfile.open(archive) as pack:
            for item in pack:
                if item.isdir():continue
                if not item.isfile() or ".git" in Path(item.name).parts:
                    raise ValueError("unexpected archive member")
                pack.extract(item,index,filter="data")
        subprocess.run(["git","-C",td,"-c","core.autocrlf=false","add","-f","--all"],check=True)
        tree = subprocess.check_output(["git","-C",td,"write-tree"],text=True).strip()
        def entries(folder, rev):
            output=subprocess.check_output(["git","-C",str(folder),"ls-tree","-rz",rev])
            return {item.split(b"\t",1)[1].decode():item.split(b"\t",1)[0] for item in output.split(b"\0") if item}
        before,after=entries(worktree,commit),entries(index,tree)
        changed=sorted(k for k in before.keys()|after.keys() if before.get(k)!=after.get(k))
    return {"archive_sha256":checksum,"tested_tree":tree,"changed_files":changed}


# Import the reviewed controller beside this runner, never the candidate worktree.
sys.path.insert(0, str(Path(__file__).resolve().parents[1] / "workloop"))
try:
    from workloop import CORE_PLAN as COMMANDS, history_commands_ok, ktb_plan
finally:
    sys.path.pop(0)

ISSUE_REPORTS = Path("/data/kairos-lab/emx-work/reports/ktb-issue")


def archive_source(worktree, archive):
    subprocess.run(["tar", "--exclude=.git", "--exclude=.env", "--exclude=*.pem",
                    "--exclude=*.key", "-czf", str(archive), "-C", str(worktree), "."],
                   check=True, capture_output=True)


def candidate(worktree, commit):
    if subprocess.check_output(["git", "rev-parse", "HEAD"], cwd=worktree, text=True).strip() != commit:
        raise ValueError("worktree base changed")
    with tempfile.TemporaryDirectory() as folder:
        archive = Path(folder) / "candidate.tgz"
        archive_source(worktree, archive)
        return issue_snapshot(archive, worktree, commit)


def require_scope(snapshot, allowed):
    paths = snapshot["changed_files"]
    if not paths or not allowed or not set(paths).issubset(allowed):
        raise ValueError("empty change or outside claim scope")


def main() -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument("--task", required=True)
    parser.add_argument("--worktree", required=True)
    parser.add_argument("--commit", default="")
    parser.add_argument("--claim-id")
    parser.add_argument("--allowed-file", action="append", default=[])
    parser.add_argument("--command", action="append", required=True)
    args = parser.parse_args()

    worktree = Path(args.worktree).resolve()
    plan = ktb_plan(args.task, args.allowed_file)
    history = plan != COMMANDS
    if history or args.claim_id or args.task.startswith("T900."):
        if (not re.fullmatch(r"claim-[0-9a-f]{12}", args.claim_id or "")
                or not re.fullmatch(r"T[0-9]+[.][0-9]+", args.task)
                or tuple(args.command) != plan or not args.allowed_file
                or not re.fullmatch("[a-f0-9]{40}", args.commit)
                or run(["git", "-C", str(worktree), "rev-parse", "HEAD"]).stdout.strip() != args.commit):
            parser.error("invalid claim, revision or KTB plan")
    commit = args.commit or run(
        ["git", "-C", str(worktree), "rev-parse", "HEAD"]
    ).stdout.strip()
    run_id = f"{args.task}-{datetime.now(UTC).strftime('%Y%m%dT%H%M%SZ')}-{uuid.uuid4().hex[:8]}"
    remote = f"{KTB_ROOT}/incoming/{run_id}"
    feedback_path = f"{KTB_ROOT}/reports/feedback/{args.task}/{run_id}.json"

    with tempfile.NamedTemporaryFile(suffix=".tgz", delete=False) as tf:
        archive = tf.name
    try:
        archive_source(worktree, archive)
        binding = {}
        if args.claim_id:
            binding = issue_snapshot(archive, worktree, commit)
            require_scope(binding, args.allowed_file)
            binding["claim_id"] = args.claim_id
        mk = ssh(f"mkdir -p {shlex.quote(remote)} {shlex.quote(str(Path(feedback_path).parent))}")
        if mk.returncode != 0:
            raise RuntimeError(f"remote mkdir failed: {mk.stderr}")
        up = run(["scp", *SSH_OPTS, archive, f"{KTB_HOST}:{remote}/repo.tgz"])
        if up.returncode != 0:
            raise RuntimeError(f"scp failed: {up.stderr}")
        if binding:
            check=ssh("sha256sum "+shlex.quote(remote+"/repo.tgz"))
            if check.returncode or check.stdout.split()[0]!=binding["archive_sha256"]:
                raise RuntimeError("KTB upload mismatch")
        extract = ssh(f"tar -xzf {shlex.quote(remote)}/repo.tgz -C {shlex.quote(remote)}")
        if extract.returncode != 0:
            raise RuntimeError(f"remote extract failed: {extract.stderr}")

        results = []
        for command in args.command:
            proc = ssh(f"cd {shlex.quote(remote)} && {command}")
            results.append({
                "command": command,
                "truncated": len(proc.stdout) > 20000 or len(proc.stderr) > 8000,
                "exit_code": proc.returncode,
                "stdout": proc.stdout[-20000:],
                "stderr": proc.stderr[-8000:],
            })
        status = "passed" if all(item["exit_code"] == 0 for item in results) else "failed"
        if history and not history_commands_ok(results):
            status = "failed"
        feedback = {
            "task_id": args.task,
            "run_id": run_id,
            "commit": commit,
            "status": status,
            "commands": results, **binding,
            "remote_dir": remote,
            "created_at": datetime.now(UTC).isoformat(),
        }
        local_feedback = Path(tempfile.gettempdir()) / f"{run_id}.json"
        local_feedback.write_text(json.dumps(feedback, ensure_ascii=False, indent=2), encoding="utf-8")
        scp = run(["scp", *SSH_OPTS, str(local_feedback), f"{KTB_HOST}:{feedback_path}"])
        if scp.returncode != 0:
            raise RuntimeError(f"feedback upload failed: {scp.stderr}")
        if binding:
            folder=ISSUE_REPORTS
            folder.mkdir(mode=0o700,parents=True,exist_ok=True)
            with (folder/(run_id+".json")).open("x") as stream:
                json.dump(feedback,stream)
        print(json.dumps({
            **{k:v for k,v in binding.items() if k!="changed_files"},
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

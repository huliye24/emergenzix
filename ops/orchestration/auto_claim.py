#!/usr/bin/env python3
"""Autonomous task claimer for GPT-OSS workloop.

Claims one READY micro-task at a time, creates its own worktree, runs the
workloop with a per-run MCP sandbox and KTB tests, and writes a claim report.
It never merges and never marks a task done; ARCH/VERIFIER remains the acceptor.
"""
from __future__ import annotations

import argparse
import research_director as director
import fcntl
import json
import os
import subprocess
import sys
import time
import uuid
from datetime import UTC, datetime
from pathlib import Path

ROOT = Path("/data/kairos-lab")
PLATFORM = ROOT / "emx-platform"
WORK = ROOT / "emx-work"
BOARD = PLATFORM / "ops" / "orchestration" / "board.json"
TASKS = PLATFORM / "ops" / "orchestration" / "tasks"
CLAIMS = WORK / "claims"
REPORTS = WORK / "reports" / "auto_claim"
DONE = {"done", "reviewed", "reported"}
SKIP_ADR = {"T9.7", "T9.8", "T9.9", "T9.10", "T9.11", "T9.12", "T9.13", "T9.14"}


def now() -> str:
    return datetime.now(UTC).isoformat()


def run(cmd: list[str], cwd: Path | None = None, timeout: int | None = None) -> subprocess.CompletedProcess:
    return subprocess.run(cmd, cwd=str(cwd) if cwd else None, text=True,
                          capture_output=True, timeout=timeout)


def load_board() -> dict:
    return json.loads(BOARD.read_text(encoding="utf-8"))


def update_task(task_id: str, **fields) -> None:
    """Single-writer board update under a lock; never marks done."""
    CLAIMS.mkdir(parents=True, exist_ok=True)
    lock_path = WORK / "board.lock"
    with lock_path.open("w") as lock:
        fcntl.flock(lock, fcntl.LOCK_EX)
        board = load_board()
        for task in board.get("tasks", []):
            if task.get("id") == task_id:
                task.update(fields)
                task["auto_claim_updated_at"] = now()
                break
        tmp = BOARD.with_suffix(".json.tmp")
        tmp.write_text(json.dumps(board, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
        tmp.replace(BOARD)


def eligible(task: dict, by_id: dict[str, dict], programs: set[str]) -> bool:
    if task.get("kind") != "micro":
        return False
    if task.get("status") not in {"backlog", "ready"}:
        return False
    if task.get("id") in SKIP_ADR:
        return False
    if programs and task.get("program") not in programs:
        return False
    reason = str(task.get("blocked_reason") or "").lower()
    if "adr-015" in reason or "owner acceptance" in reason:
        return False
    deps = task.get("dependencies") or []
    return all(by_id.get(dep, {}).get("status") in DONE for dep in deps)



def _stale_claim(task: dict, claim_path: Path) -> bool:
    """A claim file is stale unless the board still marks this task running
    with the same claim id. Stale claims must not block the daemon forever."""
    try:
        existing = json.loads(claim_path.read_text(encoding="utf-8"))
    except Exception:
        return True
    if existing.get("task_id") != task["id"]:
        return True
    board = load_board()
    current = next((t for t in board.get("tasks", []) if t.get("id") == task["id"]), None)
    if current is None:
        return True
    if current.get("status") != "running":
        return True
    return current.get("claim_id") != existing.get("claim_id")

def claim_task(task: dict) -> tuple[bool, dict, Path, Path]:
    with (WORK/"claim-selection.lock").open("a") as guard:
        fcntl.flock(guard,fcntl.LOCK_EX)
        rows = load_board()["tasks"]
        current = next((t for t in rows if t["id"] == task["id"]), None)
        if current and os.environ.get("KSL_DISPATCH_SLOT"):
            import fnmatch
            active = [t for t in rows if t["status"] == "running"]
            if any(fnmatch.fnmatchcase(p, q) for t in active for q in t.get("allowed_files", [])
                   for p in current["allowed_files"]):
                return False, {}, Path(), Path()
            if any(current.get(k) for k in ("v1_hold", "live_dispatch", "auto_merge",
                                            "owner_one_time", "owner_retry_authorizations")):
                return False, {}, Path(), Path()
        if not current or current.get("status") not in ("backlog","ready","needs_fix") or any(current.get(k)!=task.get(k) for k in ("claim_id","status","allowed_files","dependencies","blocked_reason")):
            return False,{},Path(),Path()
        return _reserve(current)

def _reserve(task):
    CLAIMS.mkdir(parents=True, exist_ok=True)
    claim_path = CLAIMS / f"{task['id']}.json"
    for attempt in range(2):
        try:
            fd = os.open(claim_path, os.O_CREAT | os.O_EXCL | os.O_WRONLY, 0o644)
            break
        except FileExistsError:
            if attempt == 0 and _stale_claim(task, claim_path):
                claim_path.unlink(missing_ok=True)
                continue
            return False, {}, Path(), Path()
    else:
        return False, {}, Path(), Path()
    worktree = WORK / f"v1-{task['id'].lower()}"
    branch = f"agent/v1-{task['id'].lower()}"
    if not worktree.exists():
        r = run(["git", "-C", str(PLATFORM), "worktree", "add", "-b", branch, str(worktree), "HEAD"])
        if r.returncode != 0:
            r = run(["git", "-C", str(PLATFORM), "worktree", "add", str(worktree), branch])
        if r.returncode != 0:
            os.close(fd)
            claim_path.unlink(missing_ok=True)
            return False, {}, Path(), Path()
    task_cards = sorted(TASKS.glob(f"{task['id']}-*.md"))
    if not task_cards:
        exact_card = TASKS / f"{task['id']}.md"
        if exact_card.exists():
            task_cards = [exact_card]
    if not task_cards:
        os.close(fd)
        claim_path.unlink(missing_ok=True)
        return False, {}, Path(), Path()
    task_file = WORK / ".tasks" / f"{task['id']}.md"
    task_file.parent.mkdir(parents=True, exist_ok=True)
    task_file.write_text(task_cards[0].read_text(encoding="utf-8"), encoding="utf-8")
    claim = {
        "schema_version": "emx.task-claim.v1",
        "claim_id": f"claim-{uuid.uuid4().hex[:12]}",
        "task_id": task["id"],
        "agent_id": "auto-claim",
        "worker_id": "gpt-oss-workloop",
        "worktree": str(worktree),
        "task_file": str(task_file),
        "claimed_at": now(),
    }
    with os.fdopen(fd, "w", encoding="utf-8") as fh:
        fh.write(json.dumps(claim, ensure_ascii=False, indent=2) + "\n")
    update_task(task["id"], status="running", claim_id=claim["claim_id"],
                claimed_at=claim["claimed_at"], worktree=str(worktree))
    return True, claim, worktree, task_file


def workloop_command(task_file: Path, worktree: Path, claim_id: str, base: str, allowed: list[str]) -> list[str]:
    return [sys.executable, str(PLATFORM / "ops" / "workloop" / "workloop.py"),
            "--task", str(task_file), "--worktree", str(worktree),
            "--mode", "direct", "--max-attempts", "1", "--ktb-tests",
            "--ktb-claim", claim_id, "--ktb-base", base,
            *[item for path in allowed for item in ("--ktb-file", path)]]


def exact_candidate(fields, worktree, base, allowed):
    # Recompute from the worktree after the remote test, independently of both receipts.
    sys.path.insert(0, str(Path(__file__).resolve().parents[1] / "ktb"))
    try:
        import ktb_runner
        counts = fields["ktb_package_counts"]
        if (not base or fields["tested_commit"] != base or fields["ktb_go_test_exit"] != 0
                or fields["ktb_go_vet_exit"] != 0 or counts["ok"] <= 0 or counts["fail"] != 0):
            return False
        actual = ktb_runner.candidate(worktree, base)
        ktb_runner.require_scope(actual, allowed)
        return (fields["tested_tree"] == actual["tested_tree"] and
                fields["changed_files"] == actual["changed_files"])
    except (OSError, subprocess.SubprocessError, ValueError, KeyError, TypeError, RuntimeError):
        return False
    finally:
        sys.path.pop(0)


def run_one(task: dict, claim: dict, worktree: Path, task_file: Path, timeout: int) -> dict:
    log_path = REPORTS / f"{task['id']}.log"
    REPORTS.mkdir(parents=True, exist_ok=True)
    base = run(["git", "rev-parse", "HEAD"], cwd=worktree, timeout=30).stdout.strip()
    allowed = task.get("allowed_files") or []
    cmd = workloop_command(task_file, worktree, claim["claim_id"], base, allowed)
    started = now()
    try:
        proc = subprocess.run(cmd, text=True, stdout=subprocess.PIPE,
                              stderr=subprocess.STDOUT, timeout=timeout)
        rc, output = proc.returncode, proc.stdout
    except subprocess.TimeoutExpired as exc:
        rc, output = 124, (exc.stdout.decode(errors="replace") if isinstance(exc.stdout,bytes) else (exc.stdout or "")) + f"\nAUTO_CLAIM_TIMEOUT after {timeout}s\n"
    log_path.write_text(output, encoding="utf-8")
    accepted = rc == 0 and "status=ACCEPTED" in output
    if accepted:
        from issue_evidence import evidence
        bound={**task,**claim}
        sample=dict(task_id=task['id'],claim=claim,strict_claim=True,started_at=started,finished_at=now(),accepted=True,output_tail=output[-4000:])
        fields, _ = evidence(WORK, bound, sample, local_diagnostics=True)
        valid = exact_candidate(fields, worktree, base, allowed)
        if not valid:
            accepted=False
            output+="\nKTB evidence incomplete or changed paths outside allowed scope"
    report = {
        "task_id": task["id"], "claim": claim, "worktree": str(worktree), "strict_claim": True,
        "started_at": started, "finished_at": now(), "returncode": rc,
        "accepted": accepted, "log": str(log_path),
        "output_tail": output[-4000:],
    }
    (REPORTS / f"{task['id']}.json").write_text(
        json.dumps(report, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
    update_task(task["id"], status="reported" if accepted else "needs_fix",
                reported_at=now(), report_path=str(REPORTS / f"{task['id']}.json"),
                auto_claim_result=rc)
    return report


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--once", action="store_true", help="claim at most one task")
    ap.add_argument("--loop", action="store_true", help="keep scanning for ready tasks")
    ap.add_argument("--task-id", help="claim only this task id")
    ap.add_argument("--programs", default="", help="comma-separated program filter")
    ap.add_argument("--timeout", type=int, default=1800)
    ap.add_argument("--sleep", type=int, default=60)
    args = ap.parse_args()
    programs = {p.strip() for p in args.programs.split(",") if p.strip()}
    while True:
        board = load_board()
        by_id = {t["id"]: t for t in board.get("tasks", [])}
        candidates = [t for t in board.get("tasks", []) if eligible(t, by_id, programs)]
        view=director.current(WORK)
        candidates=[t for t in candidates if director.permitted(t,view)]
        candidates.sort(key=lambda t:(t["id"] not in view.get("priority",[]),
                          t.get("priority")!="P0",t.get("github_issue") or 0))
        if not args.task_id and candidates:
            import auto_repair as repair
            state=repair.load_state()
            next_repair=repair.pick_candidate(board,state,programs,2,None,view)
            if director.prefer_repairs(state,view,next_repair):
                print(json.dumps(dict(at=now(),state="standby",reason="original repair priority",
                                       task=next_repair["id"])),flush=True)
                if args.once or not args.loop:return 0
                time.sleep(max(1,args.sleep))
                continue
        if args.task_id:
            candidates = [t for t in candidates if t["id"] == args.task_id]
        if not candidates:
            print(json.dumps({"at": now(), "state": "standby", "reason": "no ready micro-task"}), flush=True)
            if args.once or not args.loop:
                return 0
            time.sleep(max(1, args.sleep))
            continue
        task = candidates[0]
        ok, claim, worktree, task_file = claim_task(task)
        if not ok:
            print(json.dumps({"at": now(), "state": "claim_race", "task": task["id"]}))
            if args.once:
                return 1
            time.sleep(2)
            continue
        if not args.task_id and state.get("repair_streak"):
            state["repair_streak"]=0
            repair.save_state(state)
        print(json.dumps({"at": now(), "state": "claimed", "task": task["id"],
                          "claim_id": claim["claim_id"], "worktree": str(worktree)}))
        report = run_one(task, claim, worktree, task_file, args.timeout)
        print(json.dumps({"at": now(), "state": "reported", "task": task["id"],
                          "accepted": report["accepted"], "log": report["log"]}))
        if args.once:
            return 0 if report["accepted"] else 2
        time.sleep(1)


if __name__ == "__main__":
    raise SystemExit(main())

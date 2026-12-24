#!/usr/bin/env python3
"""Bounded automatic repair for needs_fix GPT-OSS workloop tasks.

Safety contract:
- only needs_fix + go_runtime micro tasks whose dependencies are satisfied
- no live/owner/acceptance-frozen tasks
- separate repair budget (default 2), persisted under emx-work/repairs/
- one repair at a time through the same ktb-duty lock as normal claims
- KTB verification stays inside workloop --ktb-tests
- never marks done, never merges, never promotes live
"""
from __future__ import annotations

import argparse
import fcntl
import json
import sys
import time
from datetime import UTC, datetime
from pathlib import Path

# Reuse the single-writer claim/run primitives and board lock.
sys.path.insert(0, str(Path(__file__).resolve().parent))
import auto_claim as ac

WORK = ac.WORK
REPAIR_DIR = WORK / "repairs"
STATE = REPAIR_DIR / "state.json"
REPORTS = WORK / "reports" / "repair"
MAX_REPAIRS = 2
SKIP_IDS = {"T5.4", "T100.8", "T252.7", "T252.8", "T253.7", "T253.8",
            "T254.7", "T254.8", "T255.8", "T256.7", "T256.8", "T243.8", "T244.8"}


def now() -> str:
    return datetime.now(UTC).isoformat()


def load_state() -> dict:
    try:
        return json.loads(STATE.read_text(encoding="utf-8"))
    except Exception:
        return {"schema_version": "emx.repair-state.v1", "tasks": {}}


def save_state(state: dict) -> None:
    REPAIR_DIR.mkdir(parents=True, exist_ok=True)
    state["updated_at"] = now()
    tmp = STATE.with_suffix(".json.tmp")
    tmp.write_text(json.dumps(state, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
    tmp.replace(STATE)


def classify(task_id: str) -> str:
    """Best-effort triage from the last auto-claim/workloop artifacts."""
    texts: list[str] = []
    for base in (ac.REPORTS, WORK / "reports" / "workloop"):
        if not base.exists():
            continue
        for p in base.glob(f"{task_id}*"):
            try:
                if p.is_file() and p.stat().st_size < 2_000_000:
                    texts.append(p.read_text(encoding="utf-8", errors="replace"))
            except OSError:
                pass
    text = "\n".join(texts).lower()
    checks = [
        ("timeout", ("timeout", "timed out", "deadline exceeded")),
        ("syntax/escape", ("syntax error", "illegal character", "expected declaration", "***")),
        ("type/name conflict", ("redeclared", "undefined:", "cannot use", "no field", "no new variables")),
        ("test assertion", ("--- fail:", "expected", "got ", "fatal")),
        ("merge/worktree", ("merge conflict", "conflict", "not a git repository")),
    ]
    for label, needles in checks:
        if any(n in text for n in needles):
            return label
    return "unclassified"


def repair_eligible(task: dict, by_id: dict[str, dict], programs: set[str],
                    state: dict, max_repairs: int) -> bool:
    if task.get("status") != "needs_fix":
        return False
    if task.get("kind") != "micro":
        return False
    if task.get("id") in SKIP_IDS or task.get("id") in ac.SKIP_ADR:
        return False
    if programs and task.get("program") not in programs:
        return False
    if task.get("system") in {"live", "operations", "owner"}:
        return False
    reason = str(task.get("blocked_reason") or "").lower()
    if "owner" in reason or "live" in reason or "adr-015" in reason:
        return False
    title = f"{task.get('id', '')} {task.get('title', '')}".lower()
    if any(word in title for word in ("实盘", "live", "owner", "晋升", "promotion")):
        return False
    if int(task.get("attempts") or 0) >= 2:
        return False
    deps = task.get("dependencies") or []
    if not all(by_id.get(dep, {}).get("status") in ac.DONE for dep in deps):
        return False
    used = int((state.get("tasks", {}).get(task["id"], {}) or {}).get("attempts", 0))
    return used < max_repairs


def pick_candidate(board: dict, state: dict, programs: set[str], max_repairs: int,
                   only: str | None = None) -> dict | None:
    by_id = {t["id"]: t for t in board.get("tasks", [])}
    candidates = [t for t in board.get("tasks", [])
                  if repair_eligible(t, by_id, programs, state, max_repairs)]
    if only:
        candidates = [t for t in candidates if t["id"] == only]
    if not candidates:
        return None
    # Deterministic oldest/lowest-ID first; leave human-frozen areas alone.
    return sorted(candidates, key=lambda t: t.get("id", ""))[0]


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--once", action="store_true", help="repair at most one task")
    ap.add_argument("--task-id", help="repair only this task id")
    ap.add_argument("--programs", default="", help="comma-separated program filter")
    ap.add_argument("--max-repairs", type=int, default=MAX_REPAIRS)
    ap.add_argument("--timeout", type=int, default=1800)
    ap.add_argument("--dry-run", action="store_true")
    args = ap.parse_args()

    programs = {p.strip() for p in args.programs.split(",") if p.strip()}
    state = load_state()
    board = ac.load_board()
    max_repairs = max(1, args.max_repairs)
    task = pick_candidate(board, state, programs, max_repairs, args.task_id)
    if not task:
        print(json.dumps({"at": now(), "state": "standby", "reason": "no eligible needs_fix"},
                         ensure_ascii=False), flush=True)
        return 0

    triage = classify(task["id"])
    if args.dry_run:
        print(json.dumps({"at": now(), "state": "dry_run", "task": task["id"],
                          "title": task.get("title"), "triage": triage,
                          "repair_attempts": (state.get("tasks", {}).get(task["id"], {}) or {}).get("attempts", 0),
                          "max_repairs": max_repairs}, ensure_ascii=False), flush=True)
        return 0

    # Serialize with normal GPT-OSS claims using the same duty lock. If a
    # normal claim/repair already owns it, this is a normal standby exit, not
    # a failed service; keep the timer healthy for the next window.
    WORK.mkdir(parents=True, exist_ok=True)
    lock_handle = (WORK / "ktb-duty.lock").open("w")
    try:
        fcntl.flock(lock_handle, fcntl.LOCK_EX | fcntl.LOCK_NB)
    except BlockingIOError:
        print(json.dumps({"at": now(), "state": "standby", "reason": "duty lock busy",
                          "task": task["id"]}, ensure_ascii=False), flush=True)
        return 0

    ok, claim, worktree, task_file = ac.claim_task(task)
    if not ok:
        print(json.dumps({"at": now(), "state": "claim_race", "task": task["id"]}, ensure_ascii=False), flush=True)
        return 1
    state.setdefault("tasks", {}).setdefault(task["id"], {})
    rec = state["tasks"][task["id"]]
    rec["attempts"] = int(rec.get("attempts", 0)) + 1
    rec["last_triage"] = triage
    rec["last_started_at"] = now()
    save_state(state)
    print(json.dumps({"at": now(), "state": "repairing", "task": task["id"],
                      "attempt": rec["attempts"], "max_repairs": max_repairs,
                      "triage": triage, "worktree": str(worktree)}, ensure_ascii=False), flush=True)

    report = ac.run_one(task, claim, worktree, task_file, args.timeout)
    rec["last_finished_at"] = now()
    rec["last_accepted"] = bool(report.get("accepted"))
    rec["last_report"] = str(REPORTS / f"{task['id']}.json")
    if report.get("accepted"):
        rec["status"] = "reported"
    elif rec["attempts"] >= max_repairs:
        rec["status"] = "quarantined"
    else:
        rec["status"] = "retry"
    save_state(state)
    REPORTS.mkdir(parents=True, exist_ok=True)
    (REPORTS / f"{task['id']}.json").write_text(
        json.dumps({"task_id": task["id"], "triage": triage,
                    "repair_attempt": rec["attempts"], "max_repairs": max_repairs,
                    "accepted": report.get("accepted"), "status": rec["status"],
                    "workloop_report": str(ac.REPORTS / f"{task['id']}.json"),
                    "at": now()}, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
    print(json.dumps({"at": now(), "state": "finished", "task": task["id"],
                      "accepted": report.get("accepted"), "repair_status": rec["status"],
                      "repair_attempt": rec["attempts"]}, ensure_ascii=False), flush=True)
    return 0 if report.get("accepted") else 2


if __name__ == "__main__":
    raise SystemExit(main())

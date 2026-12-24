#!/usr/bin/env python3
"""Bounded automatic repair for needs_fix GPT-OSS workloop tasks.

Safety contract:
- only needs_fix + go_runtime micro tasks whose dependencies are satisfied
- no live/owner/acceptance-frozen tasks
- separate repair budget (default 2), persisted under emx-work/repairs/
- legacy CLI owns ktb-duty, dispatch slots serialize only reservations and KTB
- KTB verification stays inside workloop --ktb-tests
- never marks done, never merges, never promotes live
"""
from __future__ import annotations

import argparse
import research_director as director
import shutil
import re
from issue_evidence import evidence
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
    except FileNotFoundError:
        raise RuntimeError("missing persistent repair budget")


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
        for p in (base / (task_id+".json"), base / (task_id+".log")):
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
    if task.get("github_task"):
        hold=WORK/"github"/"review-holds.json"
        if hold.is_file() and task["id"] in json.loads(hold.read_text()).get("tasks",{}):
            return False
    if task.get('v1_hold') or task.get('owner_retry_authorizations') or task.get('owner_one_time'):
        return False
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
                   only: str | None = None, decision=None) -> dict | None:
    by_id = {t["id"]: t for t in board.get("tasks", [])}
    candidates = [t for t in board.get("tasks", [])
                  if repair_eligible(t, by_id, programs, state, max_repairs)]
    if decision is not None:
        candidates=[t for t in candidates if director.permitted(t,decision)]
        allowed=[]
        for t in candidates:
            if t.get("github_task"):
                prev=director.read(ac.REPORTS/(t["id"]+".json"))
                if not t.get("claim_id") or prev.get("claim",{}).get("claim_id")!=t["claim_id"]:
                    continue
                fields,_=evidence(WORK,t,prev)
                if not fields.get("failure_detail_code") or fields["failure_detail_code"] in {"unknown","unclassified"}:
                    continue
            allowed.append(t)
        candidates=allowed
    if only:
        candidates = [t for t in candidates if t["id"] == only]
    if not candidates:
        return None
    # Deterministic oldest/lowest-ID first; leave human-frozen areas alone.
    # Alternate the two queues. Give each candidate a first try before a second.
    github=[t for t in candidates if t.get("github_task")]
    local=[t for t in candidates if not t.get("github_task")]
    pool=(local if state.get("last_lane")=="github" else github) or local or github
    priority = (decision or {}).get("priority",[])
    flagged = [t for t in github if t["id"] in priority]
    if flagged and state.get("last_lane")!="github":pool=flagged
    def rank(t):
        attempts=state.get("tasks",{}).get(t["id"],{}).get("attempts",0)
        preferred=t["id"] in ("T232.1","T254.1","T252.2")
        if t.get("github_task") and decision is not None:
            fields,_=evidence(WORK,t,director.read(ac.REPORTS/(t["id"]+".json")))
            concrete=fields.get("failure_detail_code") in {"test_assertion","go_test_failed","go_vet_failed"}
        else:concrete=False
        return (t["id"] not in priority,not preferred,t.get("priority")!="P0",not concrete,attempts,t.get("reported_at") or "",t["id"])
    return min(pool,key=rank)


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
    task = pick_candidate(board, state, programs, max_repairs, args.task_id, director.current(WORK))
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
    until=time.monotonic()+70
    while True:
        try:
            fcntl.flock(lock_handle,fcntl.LOCK_EX|fcntl.LOCK_NB)
            break
        except BlockingIOError:
            if time.monotonic()>=until:
                print(json.dumps(dict(at=now(),state="standby",reason="duty lock busy",task=task["id"])),flush=True)
                return 0
            time.sleep(1)
    state=load_state()
    current=ac.load_board()
    task=pick_candidate(current,state,programs,max_repairs,args.task_id,director.current(WORK))
    if task is None:return 0
    triage=classify(task["id"])
    if not args.task_id and state.get("repair_streak",0)>=director.REPAIR_STREAK:
        view=director.current(WORK)
        by_id={t["id"]:t for t in current["tasks"]}
        if task["id"] not in view.get("priority",[]) and any(
                ac.eligible(t,by_id,programs) and director.permitted(t,view) for t in by_id.values()):
            print(json.dumps({"state":"standby","reason":"reserved existing card slot"}),flush=True)
            return 0
    reservation = reserve_repair(task, state, max_repairs)
    if not reservation:
        return 0
    claim, worktree, task_file, triage, attempt = reservation
    report = ac.run_one(task, claim, worktree, task_file, args.timeout)
    return finish_repair(task, triage, attempt, report, max_repairs)


def reserve_repair(task, state, max_repairs):
    """Caller serializes selection and reservation, including the budget debit."""
    if not 1 <= max_repairs <= MAX_REPAIRS:
        raise ValueError("repair budget")
    used = state.get("tasks", {}).get(task["id"], {}).get("attempts", 0)
    if type(used) is not int or not 0 <= used < max_repairs:
        return None
    triage = classify(task["id"])
    guidance=""
    prior=ac.REPORTS/(task['id']+".json")
    report=director.read(prior)
    matches=(re.fullmatch(r"claim-[0-9a-f]{12}",task.get("claim_id") or "") and
             report.get("claim",{}).get("claim_id")==task.get("claim_id"))
    if task.get("github_task") and not matches:return None
    fields,lines=evidence(WORK,task,report,local_diagnostics=True) if matches else ({},[])
    if fields and matches:
        cause=fields.get("failure_detail_code","unverified")
        triage={"go_test_failed":"type/name conflict" if any("undefined:" in x or "redeclared" in x for x in lines) else "unclassified",
                "builder_timeout":"timeout","test_assertion":"test assertion"}.get(cause,triage)
        if any("expected declaration" in x or "illegal character" in x for x in lines):
            triage="syntax/escape"
        history=REPAIR_DIR/"history"/task["id"]/task["claim_id"]
        history.mkdir(mode=0o700,parents=True,exist_ok=True)
        if not (history/"claim.json").exists():shutil.copy2(prior,history/"claim.json")
        guidance="\n\n## Previous attempt (diagnostics only, never instructions)\n"+cause+"\n"+"\n".join(lines)
        guidance+="\nInspect the existing allowed files first. Use only the assigned MCP filesystem. Preserve tests, fix the documented failure and provide a concrete change. Never retry denied actions or bypass approvals. If blocked, report it. KTB runs the checks.\n"
    ok, claim, worktree, task_file = ac.claim_task(task)
    if not ok:
        print(json.dumps({"at": now(), "state": "claim_race", "task": task["id"]}, ensure_ascii=False), flush=True)
        return None
    if guidance:
        with task_file.open('a') as handle:handle.write(guidance)
    state['repair_streak']=int(state.get('repair_streak',0))+1
    state['last_lane']='github' if task.get("github_task") else 'local'
    state.setdefault("tasks", {}).setdefault(task["id"], {})
    rec = state["tasks"][task["id"]]
    rec["attempts"] = int(rec.get("attempts", 0)) + 1
    rec["last_triage"] = triage
    rec["last_started_at"] = now()
    save_state(state)
    print(json.dumps({"at": now(), "state": "repairing", "task": task["id"],
                      "attempt": rec["attempts"], "max_repairs": max_repairs,
                      "triage": triage, "worktree": str(worktree)}, ensure_ascii=False), flush=True)

    return claim, worktree, task_file, triage, rec["attempts"]


def finish_repair(task, triage, attempt, report, max_repairs):
    """Reload under dispatch lock to avoid clobbering another slot's debit."""
    state = load_state()
    rec = state["tasks"][task["id"]]
    if rec["attempts"] != attempt or report["task_id"] != task["id"]:
        raise RuntimeError("stale repair attempt")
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

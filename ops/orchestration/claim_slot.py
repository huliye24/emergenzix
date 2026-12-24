"""One bounded dispatch per systemd slot. Only selection and accounting serialize."""
from contextlib import contextmanager
import fcntl
import fnmatch
import json
import os
import re
import sys

import auto_claim as ac
import auto_repair as repair
import research_director as director

ROOT = ac.WORK / "dispatch"
PROGRAMS = {"go_runtime"}
MAX_SLOTS = 8


@contextmanager
def exclusive(path, nonblocking=False):
    with path.open("a") as f:
        try:
            fcntl.flock(f, fcntl.LOCK_EX | (fcntl.LOCK_NB if nonblocking else 0))
        except BlockingIOError:
            yield False
            return
        yield True


def limit(board):
    lim = board["limits"]
    policy = board["v1_stabilization"]
    if (lim.get("live_dispatch") is not False or policy.get("live_dispatch") is not False
            or policy.get("auto_merge") is not False or lim["max_heavy_ktb_jobs"] != 1
            or lim["max_attempts_per_task"] != 2):
        raise ValueError("board policy mismatch")
    values = [lim[k] for k in ("max_concurrent_workers", "max_active_workers", "execution_workers")]
    if any(type(v) is not int or not 1 <= v <= MAX_SLOTS for v in values):
        raise ValueError("invalid worker limit")
    return min(values)


def baseline_conflict(root):
    """Reject the pre-T279.5 duplicate declaration before a reservation is charged."""
    if not root.exists():
        return False
    if root.is_symlink() or not root.is_dir():
        return True
    for name in ("kil_publish_journal.go", "kil_backpressure.go"):
        file = root / "platform/core/ktb" / name
        try:
            if file.resolve() != file:
                return True
            if not file.exists():
                return False
            if not file.is_file() or file.stat().st_size > 4_000_000:
                return True
            if not re.search(rb"(?m)^\s*type\s+State\s+", file.read_bytes()):
                return False
        except (OSError, RuntimeError):
            return True
    return True


def safe(task):
    paths = task.get("allowed_files")
    return (bool(re.fullmatch(r"T[0-9]{1,4}\.[0-9]{1,5}", task["id"]))
            and isinstance(paths, list) and bool(paths)
            and all(isinstance(p, str) and re.fullmatch(r"platform/core/(?:[\w-]+/)+[\w.-]+\.go", p)
                    and ".." not in p and "/live" not in p.lower() and "secret" not in p.lower()
                    for p in paths)
            and not any(task.get(k) for k in ("live_dispatch", "auto_merge", "deploy", "v1_hold",
                                               "owner_one_time", "owner_retry_authorizations"))
            and not (ac.WORK / ("v1-" + task["id"].lower())).is_symlink()
            and not baseline_conflict(ac.WORK / ("v1-" + task["id"].lower())))


def acknowledged(task, issues):
    """Do not supersede a failed claim before its receipt has been synced."""
    if not task.get("github_task") or task["status"] != "needs_fix":
        return True
    rec = issues.get(str(task["github_issue"]), {})
    return (isinstance(rec, dict) and rec.get("task_id") == task["id"] and rec.get("last_status") == "needs_fix"
            and bool(task.get("claim_id")) and rec.get("receipt_claim") == task["claim_id"]
            and bool(re.fullmatch("[0-9a-f]{64}", str(rec.get("last_receipt_digest", "")))))


def choose(board, state, view, reserved):
    by_id = {t["id"]: t for t in board["tasks"]}
    if len(by_id) != len(board["tasks"]):
        raise ValueError("duplicate card")
    busy = [t for t in by_id.values() if t["status"] == "running" or t["id"] in reserved]
    if len({t["id"] for t in busy if t.get("claim_id") or t["id"] in reserved}) >= limit(board):
        return None
    occupied = {p for t in busy for p in t.get("allowed_files", [])}
    if any(t.get("claim_id") and not t.get("allowed_files") for t in busy):
        return None
    sync = director.read(ac.WORK / "github/issues.json")
    issues = sync.get("issues", {}) if isinstance(sync, dict) else {}
    if not isinstance(issues, dict):
        issues = {}

    def free(t):
        return (t["id"] not in reserved and t.get("status") in ("needs_fix", "ready", "backlog")
                and t.get("program") in PROGRAMS and safe(t) and director.permitted(t, view)
                and acknowledged(t, issues)
                and not any(fnmatch.fnmatchcase(p, q) for p in t["allowed_files"] for q in occupied))
    pool = [t for t in by_id.values() if free(t)]
    # Keep all records for dependency lookup, exclude busy paths only from dispatch.
    ids = {t["id"] for t in pool}
    filtered = {"tasks": [t if t["id"] in ids or t["status"] != "needs_fix"
                           else dict(t, v1_hold="dispatch_excluded") for t in by_id.values()]}
    candidate = repair.pick_candidate(filtered, state, PROGRAMS, 2, None, view)
    waiting = [t for t in pool if ac.eligible(t, by_id, PROGRAMS)
               and int(t.get("attempts") or 0) < 2
               and not state.get("tasks", {}).get(t["id"], {}).get("attempts")]
    if candidate and (not waiting or director.prefer_repairs(state, view, candidate)):
        return candidate
    return min(waiting, default=None, key=lambda t: (t["id"] not in view.get("priority", []),
               t.get("priority") != "P0", t.get("github_issue") or 0))


def emit(event, **values):
    print(json.dumps(dict(at=ac.now(), event=event, **values)), flush=True)


def dispatch(slot):
    if type(slot) is not int or not 1 <= slot <= MAX_SLOTS:
        raise ValueError("invalid slot")
    ROOT.mkdir(mode=0o700, exist_ok=True)
    guard = ROOT / "select.lock"
    record = ROOT / f"slot-{slot}.json"
    with exclusive(ROOT / f"slot-{slot}.lock", True) as owned:
        if not owned:
            return 0
        with exclusive(guard):
            os.environ["KSL_DISPATCH_SLOT"] = str(slot)
            board = ac.load_board()
            if slot > limit(board) or (ROOT / "pause").exists():
                return 0
            reserved = set()
            for f in ROOT.glob("slot-*.json"):
                row = json.loads(f.read_bytes())
                if row["phase"] == "running":
                    reserved.add(row["task"])
            state = repair.load_state()
            if baseline_conflict(ac.PLATFORM):
                emit("blocked_baseline", slot=slot)
                return 0
            task = choose(board, state, director.current(ac.WORK), reserved)
            if not task:
                emit("standby", slot=slot)
                return 0
            tid = task["id"]
            fixing = task["status"] == "needs_fix"
            if fixing:
                result = repair.reserve_repair(task, state, 2)
                if not result:
                    return 0
                claim, worktree, card, triage, attempt = result
            else:
                ok, claim, worktree, card = ac.claim_task(task)
                if not ok:
                    return 0
                attempt = 0
                if state.get("repair_streak"):
                    state["repair_streak"] = 0
                    repair.save_state(state)
            row = dict(slot=slot, task=tid, claim=claim["claim_id"], paths=task["allowed_files"],
                       worktree=str(worktree), started=ac.now(), phase="running", repair=attempt)
            director.save(record, row)
            emit("reserved", **row)
        # run_one starts a private workloop/MCP root. The KTB subprocess alone
        # holds the legacy heavy-test lock. Its run ID and receipt stay private.
        report = ac.run_one(task, claim, worktree, card, 2700)
        with exclusive(guard):
            if report["claim"]["claim_id"] != row["claim"]:
                raise RuntimeError("mismatched claim")
            if fixing:
                repair.finish_repair(task, triage, attempt, report, 2)
            row.update(phase="finished", finished=ac.now(), accepted=report["accepted"])
            director.save(record, row)
            director.save(ROOT / (row["claim"] + ".json"), row)
            emit("finished", **row)
        return 0 if report["accepted"] else 2


if __name__ == "__main__":
    sys.exit(dispatch(int(sys.argv[1])))


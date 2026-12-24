#!/usr/bin/env python3
"""Sync GitHub issues (label gpt-oss or title [GPT-OSS]) into the board.

Flow: GitHub issue -> task card T900.<issue_number> -> board ready/backlog
      -> existing auto_claim/workloop GPT-OSS/KTB -> status labels/comments.

No merge, no done promotion, no live action. Token is read from
GITHUB_TOKEN or /home/ubuntu/.config/emx/github.env (mode 600).
"""
from __future__ import annotations

import argparse
import research_director as director
import http.client, time, gzip
from issue_evidence import evidence
import fcntl
import hashlib
import json
import os
import re
import sys
import urllib.error
import urllib.request
from datetime import UTC, datetime
from pathlib import Path

ROOT = Path("/data/kairos-lab")
PLATFORM = ROOT / "emx-platform"
WORK = ROOT / "emx-work"
BOARD = PLATFORM / "ops" / "orchestration" / "board.json"
TASKS = PLATFORM / "ops" / "orchestration" / "tasks"
TOKEN_FILE = Path("/home/ubuntu/.config/emx/github.env")
STATE_FILE = WORK / "github" / "issues.json"
API = "https://api.github.com"
REPO = "huliye24/emergenzix"
LABEL = "gpt-oss"
STATUS_LABELS = {
    "ready": "emx:queued", "backlog": "emx:queued", "running": "emx:running",
    "reported": "emx:reported", "needs_fix": "emx:needs_fix", "done": "emx:done",
    "reviewed": "emx:reported", "blocked": "emx:blocked",
}
DONE = {"done", "reviewed", "reported"}
TASK_ID_RE = re.compile(r"^T900\.\d+$")
DEP_RE = re.compile(r"^T\d+\.\d+$")
SECTION_RE = re.compile(r"^##\s+(.+?)\s*$", re.M)
ALLOWED_RE = re.compile(r"^(platform/core/[A-Za-z0-9_./-]+)$")


def now() -> str:
    return datetime.now(UTC).isoformat()


def token() -> str | None:
    value = os.environ.get("GITHUB_TOKEN", "").strip()
    if value:
        return value
    try:
        for line in TOKEN_FILE.read_text(encoding="utf-8").splitlines():
            if line.startswith("GITHUB_TOKEN="):
                return line.split("=", 1)[1].strip()
    except OSError:
        pass
    return None


def api(method,path,body=None,expect=(200,201,204)):
    # Retry incomplete reads only. A failed write is reconciled on the next poll.
    for i in range(3):
        try:
            return _request(method,path,body,expect)
        except (EOFError,gzip.BadGzipFile,http.client.IncompleteRead, TimeoutError, ConnectionError, urllib.error.URLError, json.JSONDecodeError):
            if method!="GET" or i==2:raise
            time.sleep(1+i)


def _request(method: str, path: str, body: dict | None = None, expect=(200, 201, 204)):
    tok = token()
    if not tok:
        raise RuntimeError("GITHUB_TOKEN missing (env or ~/.config/emx/github.env)")
    data = None if body is None else json.dumps(body).encode("utf-8")
    req = urllib.request.Request(
        f"{API}{path}", data=data, method=method,
        headers={"Authorization": f"Bearer {tok}", "Accept": "application/vnd.github+json",
                 "X-GitHub-Api-Version": "2022-11-28", "Content-Type": "application/json",
                 "Accept-Encoding": "gzip", "User-Agent": "emx-gpt-oss-issue-sync/1"})
    try:
        with urllib.request.urlopen(req, timeout=25) as r:
            raw = r.read()
            raw = (gzip.decompress(raw) if r.headers.get("Content-Encoding")=="gzip" else raw).decode("utf-8")
            return r.status, (json.loads(raw) if raw else None)
    except urllib.error.HTTPError as e:
        raw = e.read().decode("utf-8", "replace")
        if e.code in expect:
            return e.code, (json.loads(raw) if raw else None)
        raise RuntimeError(f"GitHub {method} {path} -> {e.code}") from e


def load_state() -> dict:
    try:
        with STATE_FILE.open("r", encoding="utf8") as f:
            data = json.load(f)
    except FileNotFoundError:
        return {"schema_version": "emx.github-issues.v1", "issues": {}}
    except (OSError, ValueError) as exc:
        raise RuntimeError("invalid issue state") from exc
    if not isinstance(data, dict):
        raise RuntimeError("invalid issue state")
    if data.get("schema_version") != "emx.github-issues.v1":
        raise RuntimeError("invalid issue state")
    issues = data.get("issues")
    if not isinstance(issues, dict):
        raise RuntimeError("invalid issue state")
    for v in issues.values():
        if not isinstance(v, dict):
            raise RuntimeError("invalid issue state")
    return data


def save_state(state: dict) -> None:
    STATE_FILE.parent.mkdir(parents=True, exist_ok=True)
    state["updated_at"] = now()
    tmp = STATE_FILE.with_suffix(".json.tmp")
    tmp.write_text(json.dumps(state, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
    tmp.replace(STATE_FILE)


def sections(body: str) -> dict[str, str]:
    out: dict[str, str] = {}
    ms = list(SECTION_RE.finditer(body or ""))
    for i, m in enumerate(ms):
        end = ms[i + 1].start() if i + 1 < len(ms) else len(body)
        out[m.group(1).strip().lower()] = body[m.end():end].strip()
    return out


def pick(sec: dict[str, str], *names: str) -> str:
    for n in names:
        if sec.get(n):
            return sec[n]
    return ""


def parse_issue(issue: dict, board: dict) -> tuple[dict | None, str | None]:
    title = (issue.get("title") or "").strip()
    if title.startswith("[GPT-OSS]"):
        title = title[len("[GPT-OSS]"):].strip()
    elif title.startswith("[gpt-oss]"):
        title = title[len("[gpt-oss]"):].strip()
    number = int(issue["number"])
    tid = f"T900.{number}"
    sec = sections(issue.get("body") or "")
    objective = pick(sec, "objective", "目标", "任务目标")
    acceptance = pick(sec, "acceptance", "验收", "验收标准")
    allowed_raw = pick(sec, "allowed files", "allowed-files", "允许文件", "允许修改文件")
    deps_raw = pick(sec, "dependencies", "依赖")
    program = (pick(sec, "program", "程序") or "go_runtime").strip().strip("`")
    system = (pick(sec, "system", "系统") or "strategy").strip().strip("`")
    if not objective:
        return None, "missing `## Objective` / `## 目标`"
    if not acceptance:
        return None, "missing `## Acceptance` / `## 验收`"
    if not allowed_raw:
        return None, "missing `## Allowed files` / `## 允许文件`"
    allowed: list[str] = []
    for line in allowed_raw.splitlines():
        line = line.strip().lstrip("-*").strip().strip("`").strip()
        if not line or line.lower() in {"none", "无", "-"}:
            continue
        p = line.split()[0].strip("`,")
        if not ALLOWED_RE.fullmatch(p) or ".." in p or "live" in p.lower() or "secret" in p.lower() or not p.endswith(".go"):
            return None, f"invalid allowed file (must be platform/core/...): {p}"
        if p not in allowed:
            allowed.append(p)
    if not allowed:
        return None, "no allowed files found"
    deps: list[str] = []
    for d in re.findall(r"T\d+\.\d+", deps_raw or ""):
        if not DEP_RE.match(d):
            return None, f"invalid dependency {d}"
        if d not in deps:
            deps.append(d)
    known = {t["id"] for t in board.get("tasks", [])}
    unknown = [d for d in deps if d not in known]
    if unknown:
        return None, f"unknown dependencies: {', '.join(unknown)}"
    if program != "go_runtime":
        return None, f"unsupported program {program} (only go_runtime)"
    if system not in {"strategy", "historical", "paper", "feature/state64", "domain", "risk", "ktb"}:
        return None, f"unsupported system {system}"
    by_id = {t["id"]: t for t in board.get("tasks", [])}
    deps_ok = all(by_id.get(d, {}).get("status") in DONE for d in deps)
    return {
        "task_id": tid, "number": number, "title": title or f"GitHub issue {number}",
        "objective": objective, "acceptance": acceptance, "allowed": allowed,
        "dependencies": deps, "program": program, "system": system,
        "status": "ready" if deps_ok else "backlog",
        "labels": [l.get("name") for l in issue.get("labels", [])],
        "url": issue.get("html_url"),
        "body": issue.get("body") or "",
    }, None


import functools
@functools.lru_cache(maxsize=32)
def ensure_label(name: str, color: str, description: str) -> None:
    try:
        api("POST", f"/repos/{REPO}/labels", {"name": name, "color": color, "description": description}, expect=(201, 422))
    except RuntimeError:
        raise


def issue_label_names(issue: dict) -> set[str]:
    return {l.get("name") for l in issue.get("labels", [])}


def set_status_label(issue: dict, status: str) -> None:
    number = int(issue["number"])
    wanted = STATUS_LABELS.get(status)
    if not wanted:
        return
    names = issue_label_names(issue)
    if wanted not in names:
        api("POST", f"/repos/{REPO}/issues/{number}/labels", {"labels": [wanted]}, expect=(200, 201))
    for old in set(STATUS_LABELS.values()):
        if old != wanted and old in names:
            api("DELETE", f"/repos/{REPO}/issues/{number}/labels/{old}", expect=(200, 204, 404))


def comment(issue: dict, body: str) -> None:
    api("POST", f"/repos/{REPO}/issues/{int(issue['number'])}/comments", {"body": body}, expect=(201,))


def task_card(p: dict) -> str:
    allowed = "\n".join(f"- `{x}`" for x in p["allowed"])
    deps = ", ".join(p["dependencies"]) if p["dependencies"] else "-"
    return f"""# {p['task_id']} — {p['title']}

```text
ID: {p['task_id']}
System: {p['system']}
Priority: P1
Role: WORKER-CORE
Status: {p['status']}
Resource: ktb
Worktree: -
Dependencies: {deps}
Program: {p['program']}
Topic: github_issue
Source: {p['url']}
```

## Objective

{p['objective']}

## Acceptance

{p['acceptance']}

This task was created from GitHub issue #{p['number']}. Follow the card's
acceptance and KTB verification; do not touch live, keys, orders or services.
No auto-merge, no done promotion, no live authority.

## Allowed files

{allowed}

## Blocked reason

无

## Safety constraints

```text
live API key / account credentials: 禁止
Meta-rule M0：未来函数/数据泄漏/风险计算错误使结果无效
live 服务/订单/晋升: 禁止
只允许修改 Allowed files 中列出的文件
KTB 复验必须通过
```
"""


def create_task(issue: dict, parsed: dict) -> None:
    TASKS.mkdir(parents=True, exist_ok=True)
    path = TASKS / f"{parsed['task_id']}-github.md"
    path.write_text(task_card(parsed), encoding="utf-8")
    with (WORK / "board.lock").open("w") as lock:
        fcntl.flock(lock, fcntl.LOCK_EX)
        board = json.loads(BOARD.read_text(encoding="utf-8"))
        if any(t.get("id") == parsed["task_id"] for t in board.get("tasks", [])):
            return
        board["tasks"].append({
            "id": parsed["task_id"], "system": parsed["system"], "priority": "P1",
            "title": parsed["title"], "role": "WORKER-CORE",
            "dependencies": parsed["dependencies"], "status": parsed["status"],
            "allowed_files": parsed["allowed"], "resource": "ktb", "kind": "micro",
            "program": parsed["program"], "research_track": "github_issue",
            "topic": "github_issue", "source_doc": parsed["url"],
            "github_issue": parsed["number"], "github_url": parsed["url"],
            "blocked_reason": None,
            "acceptance": parsed["acceptance"] + " GitHub issue sourced task; KTB required; no live.",
            "created_at": now(), "github_task": True,
        })
        tmp = BOARD.with_suffix(".json.tmp")
        tmp.write_text(json.dumps(board, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
        tmp.replace(BOARD)


TERMINAL_RECEIPT_STATUSES = {"reported", "needs_fix", "done", "reviewed", "blocked"}
CLAIM_ID_RE = re.compile(r"claim-[0-9a-f]{12}\Z")
TRIAGE_CLASSES = {
    "timeout": "timeout", "syntax/escape": "compile",
    "type/name conflict": "compile", "test assertion": "test",
    "merge/worktree": "environment", "unclassified": "unknown",
}
UNKNOWN = "UNKNOWN"


def bounded_json(path: Path) -> dict:
    """Read only a known receipt file, never a path supplied by a worker."""
    try:
        # Reject symlinks escaping the operational work directory.
        if not path.resolve().is_relative_to(WORK.resolve()):
            return {}
        with path.open("rb") as f:
            raw = f.read(256 * 1024 + 1)
        if len(raw) > 256 * 1024:
            return {}
        data = json.loads(raw)
        return data if isinstance(data, dict) else {}
    except (OSError, ValueError, RuntimeError):
        return {}


def receipt_time(value):
    if not isinstance(value, str):
        return None
    try:
        result = datetime.fromisoformat(value)
        return result if result.tzinfo is not None else None
    except ValueError:
        return None


def public_receipt(issue: dict, task: dict) -> dict:
    """Allowlisted status evidence, never an acceptance decision.

    auto_claim's report binds a claim, task and wrapper exit. It does not
    contain the tested tree or independent KTB command receipts. Keep those
    fields explicitly UNKNOWN until an authoritative source is available.
    """
    tid = f"T900.{int(issue['number'])}"
    status = task.get("status")
    claim = task.get("claim_id")
    safe_claim = claim if isinstance(claim, str) and CLAIM_ID_RE.fullmatch(claim) else UNKNOWN
    out = {
        "task_id": tid, "status": status if status in TERMINAL_RECEIPT_STATUSES else UNKNOWN,
        "claim_attempt_id": safe_claim, "repair_attempt": UNKNOWN,
        "wrapper_exit_code": UNKNOWN, "failure_class": UNKNOWN,
        "failure_detail_code": UNKNOWN, "repair_class": UNKNOWN,
        "tested_commit": UNKNOWN, "tested_tree": UNKNOWN,
        "changed_files": UNKNOWN, "allowed_files": UNKNOWN,
        "ktb_go_test_exit": UNKNOWN, "ktb_go_vet_exit": UNKNOWN,
        "ktb_package_counts": UNKNOWN, "provenance": UNKNOWN,
    }
    # Allowed paths were already explicitly published in the issue. Do not
    # reflect arbitrary board or report data; only exact matching safe paths.
    section = pick(sections(issue.get("body") or ""), "allowed files", "allowed-files", "允许文件", "允许修改文件")
    public_paths = []
    for line in section.splitlines():
        p = line.strip().lstrip("-*").strip().strip("`").strip()
        if (ALLOWED_RE.fullmatch(p) and ".." not in p and "/live" not in p
                and "secret" not in p.lower() and p.endswith(".go")):
            public_paths.append(p)
    allowed = task.get("allowed_files")
    if isinstance(allowed, list) and all(isinstance(x, str) for x in allowed):
        if public_paths and set(allowed) == set(public_paths):
            out["allowed_files"] = sorted(set(public_paths))
    if task.get("id") != tid or safe_claim == UNKNOWN:
        return out

    report = bounded_json(WORK / "reports" / "auto_claim" / f"{tid}.json")
    claim_info = report.get("claim")
    if not isinstance(claim_info, dict):
        return out
    claimed = receipt_time(task.get("claimed_at"))
    started = receipt_time(report.get("started_at"))
    finished = receipt_time(report.get("finished_at"))
    reported = receipt_time(task.get("reported_at"))
    current = receipt_time(now())
    rc = report.get("returncode")
    accepted = report.get("accepted")
    if (report.get("task_id") != tid or claim_info.get("task_id") != tid
            or claim_info.get("claim_id") != safe_claim
            or receipt_time(claim_info.get("claimed_at")) != claimed
            or any(t is None for t in (claimed, started, finished, reported, current))
            or not (claimed <= started <= finished <= reported <= current)
            or type(rc) is not int or not 0 <= rc <= 255
            or type(task.get("auto_claim_result")) is not int
            or task.get("auto_claim_result") != rc or type(accepted) is not bool
            or (accepted and rc != 0)
            or (status == "reported" and not accepted)
            or (status == "needs_fix" and accepted)):
        return out
    out["provenance"] = "matched_auto_claim_wrapper_only"
    out["wrapper_exit_code"] = rc
    # Never emit output_tail itself. Match only fixed controller diagnostics.
    tail = report.get("output_tail")
    if not accepted:
        if rc == 124:
            out["failure_class"] = "timeout"
            out["failure_detail_code"] = "wrapper_timeout"
        elif isinstance(tail, str) and "unrecognized arguments: --ktb-tests" in tail:
            out["failure_class"] = "environment"
            out["failure_detail_code"] = "workloop_cli_contract"
        else:
            out["failure_class"] = "unknown"

    projection,_=evidence(WORK,task,report)
    if out["allowed_files"]==UNKNOWN:projection.pop("changed_files",None)
    out.update(projection)
    repair = bounded_json(WORK / "reports" / "repair" / f"{tid}.json")
    repair_state = bounded_json(WORK / "repairs" / "state.json").get("tasks")
    rep = repair_state.get(tid) if isinstance(repair_state, dict) else None
    if isinstance(rep, dict):
        rep_start, rep_end, rep_at = (receipt_time(rep.get("last_started_at")),
                                      receipt_time(rep.get("last_finished_at")),
                                      receipt_time(repair.get("at")))
        attempt = repair.get("repair_attempt")
        # Older repair report has no claim_id. Time-window agreement with the
        # matching claim plus matching repair state is the only available bind.
        if (repair.get("task_id") == tid and type(attempt) is int and 1 <= attempt <= 2
                and type(rep.get("attempts")) is int and attempt == rep.get("attempts")
                and type(repair.get("accepted")) is bool and repair["accepted"] == accepted
                and type(rep.get("last_accepted")) is bool and rep["last_accepted"] == accepted
                and all(t is not None for t in (rep_start, rep_end, rep_at))
                and claimed <= rep_start <= started <= finished <= rep_end <= rep_at <= current):
            out["repair_attempt"] = attempt
            triage = repair.get("triage")
            if isinstance(triage, str) and triage == rep.get("last_triage"):
                out["repair_class"] = TRIAGE_CLASSES.get(triage, UNKNOWN)
    return out


def receipt_comment_exists(number: int, expected_body: str) -> bool:
    # If state was lost after publishing, reconcile against the actual issue.
    # Never guess on API errors or a pagination limit.
    for page in range(1, 101):
        _, comments = api("GET", f"/repos/{REPO}/issues/{number}/comments?per_page=100&page={page}")
        if not isinstance(comments, list):
            raise RuntimeError("could not reconcile receipt comments")
        if any(isinstance(c, dict)
                and c.get("body") == expected_body
                and isinstance(c.get("user"), dict)
                and c["user"].get("login") == REPO.split("/")[0]
                for c in comments):
            return True
        if len(comments) < 100:
            return False
    raise RuntimeError("receipt reconciliation page limit")


def sync_public_receipt(issue: dict, task: dict, rec: dict) -> None:
    receipt = public_receipt(issue, task)
    payload = json.dumps(receipt, sort_keys=True, separators=(",", ":"), ensure_ascii=True)
    digest = hashlib.sha256(payload.encode("utf-8")).hexdigest()
    if rec.get("last_receipt_digest") == digest:
        return
    marker = f"<!-- emx-public-receipt-v1:{digest} -->"
    if rec.get("cutover_claim") and rec["cutover_claim"]==task.get("claim_id") and rec.get("cutover_status")==task.get("status"):
        rec["last_receipt_digest"]=digest
        rec.pop("cutover_claim",None)
        return
    body = ("GPT-OSS structured status receipt (not independent acceptance).\n\n"
            + "```json\n" + json.dumps(receipt, indent=2, sort_keys=True, ensure_ascii=True)
            + "\n```\n\n"
            + "Wrapper exit is not a KTB test result; UNKNOWN is not a pass. "
              "No merge, close, or live authority.\n" + marker)
    if not receipt_comment_exists(int(issue["number"]), body):
        comment(issue, body)
    director.note_return(WORK,receipt,digest,task)
    rec["last_receipt_digest"] = digest


def sync(issue: dict, board: dict, state: dict, dry_run: bool) -> str:
    number = int(issue["number"])
    key = str(number)
    rec = state.setdefault("issues", {}).get(key, {})
    tid = f"T900.{number}"
    task = next((t for t in board.get("tasks", []) if t.get("id") == tid), None)
    if task is None and (issue.get("user") or {}).get("login")!=REPO.split("/")[0] and issue.get("author_association") not in {"OWNER","MEMBER","COLLABORATOR"}:
        return "untrusted issue author; no intake"
    if task is None:
        parsed, err = parse_issue(issue, board)
        if err:
            if not dry_run:
                if LABEL not in issue_label_names(issue):
                    api("POST", f"/repos/{REPO}/issues/{number}/labels", {"labels": [LABEL]}, expect=(200, 201))
                ensure_label("emx:invalid", "d93f0b", "GPT-OSS issue could not be parsed")
                api("POST", f"/repos/{REPO}/issues/{number}/labels", {"labels": ["emx:invalid"]}, expect=(200, 201))
                if rec.get("invalid_reason") != err:
                    comment(issue, f"GPT-OSS issue intake rejected: {err}\n\nRequired sections: `## Objective`, `## Acceptance`, `## Allowed files` (paths under `platform/core/`).")
                    rec["invalid_reason"] = err
                    rec["last_status"] = "invalid"
                    state["issues"][key] = rec
                    save_state(state)
            return f"{tid}: invalid ({err})"
        if dry_run:
            return f"{tid}: would queue status={parsed['status']} allowed={len(parsed['allowed'])} deps={parsed['dependencies']}"
        ensure_label(LABEL, "1d76db", "GPT-OSS task intake")
        for name, color in (("emx:queued", "0e8a16"), ("emx:running", "fbca04"),
                            ("emx:reported", "1d76db"), ("emx:needs_fix", "d93f0b"),
                            ("emx:done", "5319e7"), ("emx:blocked", "000000")):
            ensure_label(name, color, "GPT-OSS task status")
        create_task(issue, parsed)
        rec.update({"task_id": tid, "last_status": "queued", "queued_at": now(), "invalid_reason": None})
        state["issues"][key] = rec
        save_state(state)
        set_status_label(issue, parsed["status"])
        comment(issue, f"GPT-OSS queued as `{tid}` (status `{parsed['status']}`, program `{parsed['program']}`, allowed files {len(parsed['allowed'])}).\n\nIt will be executed by auto_claim -> GPT-OSS -> KTB; live is not touched.")
        return f"{tid}: queued status={parsed['status']}"
    status = task.get("status")
    if dry_run:
        return f"{tid}: exists status={status}"
    want_label = STATUS_LABELS.get(status)
    if want_label and (rec.get("last_status") != status or (issue_label_names(issue) & set(STATUS_LABELS.values())) != {want_label}):
        ensure_label(want_label, "1d76db", "GPT-OSS task status")
        set_status_label(issue, status)
        if status == "running" and rec.get("last_status")!=status:
            comment(issue, f"GPT-OSS task `{tid}` status = `running`.\n\nKTB/workloop is running.")
        rec.update({"task_id": tid, "last_status": status, "last_synced_at": now()})
        state["issues"][key] = rec
        save_state(state)
    if status in TERMINAL_RECEIPT_STATUSES:
        previous = rec.get("last_receipt_digest")
        sync_public_receipt(issue, task, rec)
        if rec.get("last_receipt_digest") != previous or rec.get("receipt_claim") != task.get("claim_id"):
            rec["receipt_claim"] = task.get("claim_id")
            state["issues"][key] = rec
            save_state(state)
    return f"{tid}: status={status}"


def eligible_issues(issues: list[dict], label: str) -> list[dict]:
    out = []
    for issue in issues:
        if issue.get("pull_request"):
            continue
        names = issue_label_names(issue)
        title = (issue.get("title") or "").strip().lower()
        if label in names or title.startswith(("[gpt-oss]", "gpt-oss:")):
            out.append(issue)
    return out


def fetch_open_issues() -> list[dict]:
    """Read the complete open issue collection, or fail rather than drop pages."""
    out = []
    seen = set()
    for page in range(1, 101):
        _, items = api("GET", f"/repos/{REPO}/issues?state=open&sort=created&direction=asc&per_page=100&page={page}")
        if not isinstance(items, list):
            raise RuntimeError("incomplete open issue listing")
        for item in items:
            if not isinstance(item, dict) or type(item.get("number")) is not int or item["number"] <= 0:
                raise RuntimeError("invalid issue listing row")
            if item["number"] in seen:
                raise RuntimeError("issue listing changed during pagination")
            seen.add(item["number"])
            out.append(item)
        if len(items) < 100:
            return out
    raise RuntimeError("open issue listing page limit")


def select_issue_batch(issues: list[dict], state: dict, limit: int) -> tuple[list[dict], int, int]:
    """Bound each poll and complete a fixed-ceiling round before admitting new arrivals."""
    if limit <= 0:
        raise ValueError("max-issues must be positive")
    ordered = sorted(issues, key=lambda item: item["number"])
    if not ordered:
        return [], 0, 0
    cursor, ceiling = state.get("scan_cursor"), state.get("scan_ceiling")
    if type(cursor) is not int or type(ceiling) is not int or not (0 <= cursor < ceiling):
        cursor, ceiling = 0, ordered[-1]["number"]
    remaining = [item for item in ordered if cursor < item["number"] <= ceiling]
    if not remaining:
        cursor, ceiling = 0, ordered[-1]["number"]
        remaining = ordered
    selected = remaining[:limit]
    if len(selected) == len(remaining):
        return selected, 0, 0
    return selected, selected[-1]["number"], ceiling


def feedback_batch(issues, state, board, limit):
    """Reserve up to three places for transitions without advancing past unseen IDs."""
    cards = {t.get("github_issue"): t for t in board.get("tasks", []) if t.get("github_task")}
    urgent = []
    for issue in issues:
        number = issue["number"]
        card = cards.get(number)
        rec = state.get("issues", {}).get(str(number), {})
        if not card or card.get("id") != f"T900.{number}" or rec.get("task_id") != card["id"]:
            continue
        status = card.get("status")
        if status == "running" or status in TERMINAL_RECEIPT_STATUSES:
            if rec.get("last_status") != status or (status != "running" and
                    rec.get("receipt_claim") and card.get("claim_id") != rec["receipt_claim"]):
                urgent.append(issue)
    urgent.sort(key=lambda row: (cards[row["number"]]["status"] == "running", row["number"]))
    urgent = urgent[:min(3, max(0, limit // 4))]
    ordinary, cursor, ceiling = select_issue_batch(issues, state, limit - len(urgent))
    priority_ids = {item["number"] for item in urgent}
    return urgent + [item for item in ordinary if item["number"] not in priority_ids], cursor, ceiling


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--once", action="store_true")
    ap.add_argument("--dry-run", action="store_true")
    ap.add_argument("--label", default=LABEL)
    ap.add_argument("--max-issues", type=int, default=20)
    args = ap.parse_args()
    if args.max_issues <= 0:
        ap.error("--max-issues must be positive")
    try:
        issues = fetch_open_issues()
    except Exception as e:
        print(json.dumps({"at": now(), "state": "error", "error": str(e)}, ensure_ascii=False), flush=True)
        return 2
    board = json.loads(BOARD.read_text(encoding="utf-8"))
    state = load_state()
    plan = None
    if not args.dry_run:
        try:
            plan = director.publish(WORK,board,eligible_issues(issues,args.label),issues,api,REPO)
        except Exception as exc:
            print(json.dumps({"at":now(),"state":"director_degraded","error":type(exc).__name__}),flush=True)
            plan = {"admit":[]}
    known = {t.get("github_issue") for t in board["tasks"] if t.get("github_task")}
    selected, next_cursor, next_ceiling = feedback_batch(
        eligible_issues(issues, args.label), state, board, args.max_issues)
    if not selected:
        print(json.dumps({"at": now(), "state": "standby", "reason": "no gpt-oss issues"}, ensure_ascii=False), flush=True)
        return 0
    for issue in selected:
        try:
            if plan is not None and issue["number"] not in known and issue["number"] not in plan["admit"]:
                result = "intake held; remains on GitHub"
            else:
                result = sync(issue, board, state, args.dry_run)
            print(json.dumps({"at": now(), "state": "synced", "issue": issue.get("number"), "result": result}, ensure_ascii=False), flush=True)
        except Exception as e:
            print(json.dumps({"at": now(), "state": "error", "issue": issue.get("number"), "error": str(e)}, ensure_ascii=False), flush=True)
    if not args.dry_run:
        state.update({"scan_cursor": next_cursor, "scan_ceiling": next_ceiling, "last_successful_scan": now(), "last_batch":[i["number"] for i in selected]})
        save_state(state)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())

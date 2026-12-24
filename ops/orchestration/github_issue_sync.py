#!/usr/bin/env python3
"""Sync GitHub issues (label gpt-oss or title [GPT-OSS]) into the board.

Flow: GitHub issue -> task card T900.<issue_number> -> board ready/backlog
      -> existing auto_claim/workloop GPT-OSS/KTB -> status labels/comments.

No merge, no done promotion, no live action. Token is read from
GITHUB_TOKEN or /home/ubuntu/.config/emx/github.env (mode 600).
"""
from __future__ import annotations

import argparse
import fcntl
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


def api(method: str, path: str, body: dict | None = None, expect=(200, 201, 204)):
    tok = token()
    if not tok:
        raise RuntimeError("GITHUB_TOKEN missing (env or ~/.config/emx/github.env)")
    data = None if body is None else json.dumps(body).encode("utf-8")
    req = urllib.request.Request(
        f"{API}{path}", data=data, method=method,
        headers={"Authorization": f"Bearer {tok}", "Accept": "application/vnd.github+json",
                 "X-GitHub-Api-Version": "2022-11-28", "Content-Type": "application/json",
                 "User-Agent": "emx-gpt-oss-issue-sync/1"})
    try:
        with urllib.request.urlopen(req, timeout=25) as r:
            raw = r.read().decode("utf-8")
            return r.status, (json.loads(raw) if raw else None)
    except urllib.error.HTTPError as e:
        raw = e.read().decode("utf-8", "replace")
        if e.code in expect:
            return e.code, (json.loads(raw) if raw else None)
        raise RuntimeError(f"GitHub {method} {path} -> {e.code}: {raw[:500]}") from e


def load_state() -> dict:
    try:
        return json.loads(STATE_FILE.read_text(encoding="utf-8"))
    except Exception:
        return {"schema_version": "emx.github-issues.v1", "issues": {}}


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
        if not ALLOWED_RE.match(p) or ".." in p or "/live" in p or "secret" in p.lower():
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


def ensure_label(name: str, color: str, description: str) -> None:
    try:
        api("POST", f"/repos/{REPO}/labels", {"name": name, "color": color, "description": description}, expect=(201, 422))
    except RuntimeError:
        pass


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


def sync(issue: dict, board: dict, state: dict, dry_run: bool) -> str:
    number = int(issue["number"])
    key = str(number)
    rec = state.setdefault("issues", {}).get(key, {})
    tid = f"T900.{number}"
    task = next((t for t in board.get("tasks", []) if t.get("id") == tid), None)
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
    if want_label and rec.get("last_status") != status:
        ensure_label(want_label, "1d76db", "GPT-OSS task status")
        set_status_label(issue, status)
        if status in {"running", "reported", "needs_fix", "done", "blocked"}:
            comment(issue, f"GPT-OSS task `{tid}` status = `{status}`.\n\n" +
                    ("KTB/workloop is running." if status == "running" else
                     "Completed work is reported; no automatic merge or live promotion." if status == "reported" else
                     "Failure is queued for bounded repair; max repair attempts are enforced." if status == "needs_fix" else
                     "Task reached a terminal/blocked board state; review the board/KTB receipt."))
        rec.update({"task_id": tid, "last_status": status, "last_synced_at": now()})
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


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--once", action="store_true")
    ap.add_argument("--dry-run", action="store_true")
    ap.add_argument("--label", default=LABEL)
    ap.add_argument("--max-issues", type=int, default=20)
    args = ap.parse_args()
    try:
        _, issues = api("GET", f"/repos/{REPO}/issues?state=open&per_page=100")
    except Exception as e:
        print(json.dumps({"at": now(), "state": "error", "error": str(e)}, ensure_ascii=False), flush=True)
        return 2
    board = json.loads(BOARD.read_text(encoding="utf-8"))
    state = load_state()
    selected = eligible_issues(issues if isinstance(issues, list) else [], args.label)[:args.max_issues]
    if not selected:
        print(json.dumps({"at": now(), "state": "standby", "reason": "no gpt-oss issues"}, ensure_ascii=False), flush=True)
        return 0
    for issue in selected:
        try:
            result = sync(issue, board, state, args.dry_run)
            print(json.dumps({"at": now(), "state": "synced", "issue": issue.get("number"), "result": result}, ensure_ascii=False), flush=True)
        except Exception as e:
            print(json.dumps({"at": now(), "state": "error", "issue": issue.get("number"), "error": str(e)}, ensure_ascii=False), flush=True)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())

#!/usr/bin/env python3
"""Publish a public-safe daily data feedback Issue to GitHub.

This is feedback, not a task: it uses label `data-feedback` and never
`gpt-oss`/agent:ready. It contains counts, IDs, timer health and research
catalog stats only. No live balances, keys, orders, account state or secrets.
"""
from __future__ import annotations

import argparse
import json
import subprocess
import urllib.error
import urllib.request
from datetime import UTC, datetime
from pathlib import Path

ROOT = Path("/data/kairos-lab")
PLATFORM = ROOT / "emx-platform"
WORK = ROOT / "emx-work"
BOARD = PLATFORM / "ops" / "orchestration" / "board.json"
CATALOG = PLATFORM / "ops" / "orchestration" / "inputs" / "kra_existing_theory_strategy_catalog_20261223.json"
REPAIR_STATE = WORK / "repairs" / "state.json"
STATE = WORK / "github" / "feedback_state.json"
TOKEN_FILE = Path("/home/ubuntu/.config/emx/github.env")
API = "https://api.github.com"
REPO = "huliye24/emergenzix"
LABEL = "data-feedback"


def now() -> str:
    return datetime.now(UTC).isoformat()


def token() -> str | None:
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
        raise RuntimeError("GITHUB_TOKEN missing")
    data = None if body is None else json.dumps(body).encode("utf-8")
    req = urllib.request.Request(f"{API}{path}", data=data, method=method,
        headers={"Authorization": f"Bearer {tok}", "Accept": "application/vnd.github+json",
                 "X-GitHub-Api-Version": "2022-11-28", "Content-Type": "application/json",
                 "User-Agent": "emx-data-feedback/1"})
    try:
        with urllib.request.urlopen(req, timeout=25) as r:
            raw = r.read().decode("utf-8")
            return r.status, (json.loads(raw) if raw else None)
    except urllib.error.HTTPError as e:
        raw = e.read().decode("utf-8", "replace")
        if e.code in expect:
            return e.code, (json.loads(raw) if raw else None)
        raise RuntimeError(f"GitHub {method} {path} -> {e.code}: {raw[:400]}") from e


def load_json(path: Path, default):
    try:
        return json.loads(path.read_text(encoding="utf-8"))
    except Exception:
        return default


def cmd(args: list[str]) -> str:
    try:
        return subprocess.check_output(args, text=True, stderr=subprocess.DEVNULL, timeout=8).strip()
    except Exception:
        return "unknown"


def collect() -> dict:
    board = load_json(BOARD, {})
    tasks = board.get("tasks", [])
    counts: dict[str, int] = {}
    for t in tasks:
        s = t.get("status") or "unknown"
        counts[s] = counts.get(s, 0) + 1
    running = [t for t in tasks if t.get("status") == "running"]
    reported = sorted([t for t in tasks if t.get("status") == "reported" and t.get("auto_claim_updated_at")],
                      key=lambda t: t.get("auto_claim_updated_at") or "", reverse=True)[:8]
    needs_fix = sorted([t for t in tasks if t.get("status") == "needs_fix" and t.get("auto_claim_updated_at")],
                       key=lambda t: t.get("auto_claim_updated_at") or "", reverse=True)[:8]
    repair = load_json(REPAIR_STATE, {"tasks": {}}).get("tasks", {})
    repair_status: dict[str, int] = {}
    for rec in repair.values():
        k = rec.get("status") or "unknown"
        repair_status[k] = repair_status.get(k, 0) + 1
    catalog = load_json(CATALOG, {}).get("assets", {})
    prev = load_json(STATE, {})
    prev_counts = prev.get("counts", {})
    delta = {k: counts.get(k, 0) - int(prev_counts.get(k, 0)) for k in sorted(set(counts) | set(prev_counts))}
    branch = cmd(["git", "-C", str(PLATFORM), "rev-parse", "--abbrev-ref", "HEAD"])
    commit = cmd(["git", "-C", str(PLATFORM), "rev-parse", "--short", "HEAD"])
    timers = {}
    for unit in ("emx-gpt-oss.service", "emx-gpt-oss-proxy.service",
                 "emx-github-issue-sync.timer", "emx-local-repair.timer"):
        timers[unit] = cmd(["systemctl", "is-active", unit])
    return {"counts": counts, "delta": delta, "running": [t.get("id") for t in running],
            "reported": [(t.get("id"), t.get("title")) for t in reported],
            "needs_fix": [(t.get("id"), t.get("title")) for t in needs_fix],
            "repair_status": repair_status, "timers": timers,
            "kra": {"theories": len(catalog.get("theories", [])),
                    "strategies": len(catalog.get("strategies", [])),
                    "papers": len(catalog.get("papers", [])),
                    "methods": len(catalog.get("methods", []))},
            "branch": branch, "commit": commit}


def body(data: dict, day: str) -> str:
    c = data["counts"]
    d = data["delta"]
    def delta_text(k: str) -> str:
        v = d.get(k, 0)
        return f" ({v:+d} vs previous)" if v else ""
    def lines(items):
        return "\n".join(f"- `{i}` — {t}" for i, t in items) if items else "- none"
    questions = []
    if c.get("needs_fix", 0) >= 20:
        questions.append("needs_fix is high: which failure classes should become bounded repair tasks, and which need owner triage?")
    if c.get("reported", 0) >= 20:
        questions.append("reported is high: should review/merge automation (T316.2/T316.3) be prioritized?")
    if c.get("ready", 0) <= 5:
        questions.append("ready queue is thin: which existing needs_fix/backlog tasks are now worth unfreezing?")
    if not questions:
        questions.append("Review the latest board and propose the next smallest evidence-backed task.")
    return f"""# Data Feedback — {day}

Public-safe engineering feedback from the Kairos/GPT-OSS runtime. No live
balances, account state, keys, orders or credentials are included. This is
feedback, **not** an executable task: it has no `gpt-oss`/`agent:ready` label.

## Board snapshot

```text
total: {sum(c.values())}
""" + "\n".join(f"{k}: {c.get(k, 0)}{delta_text(k)}" for k in sorted(c)) + f"""
```

## Active work

```text
""" + ("\n".join(f"- {x}" for x in data["running"]) or "- none") + f"""
```

## Recent reported

{lines(data["reported"])}

## Recent needs_fix

{lines(data["needs_fix"])}

## Bounded repair state

```text
""" + "\n".join(f"{k}: {v}" for k, v in sorted(data["repair_status"].items())) + f"""
```

## Runtime health

```text
branch: {data['branch']} @ {data['commit']}
""" + "\n".join(f"{k}: {v}" for k, v in sorted(data["timers"].items())) + f"""
```

## KRA catalog inputs

```text
theories: {data['kra']['theories']}
strategies: {data['kra']['strategies']}
papers: {data['kra']['papers']}
methods: {data['kra']['methods']}
```

## Questions / next task inputs

""" + "\n".join(f"- {q}" for q in questions) + f"""

## How to write a task Issue

Use `.github/ISSUE_TEMPLATE/gpt-oss-task.md` and include `Objective`,
`Acceptance`, `Allowed files` (only `platform/core/`), `Dependencies`,
`Program=go_runtime`, and `System`. Current single-A10 intake accepts
`gpt-oss` or `[GPT-OSS]`; P1's distributed orchestrator and `agent:ready` are
not implemented yet. No live key/order/instruction in an Issue.

_Generated at {now()}._
"""


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--once", action="store_true")
    ap.add_argument("--dry-run", action="store_true")
    args = ap.parse_args()
    data = collect()
    day = datetime.now(UTC).strftime("%Y-%m-%d")
    md = body(data, day)
    if args.dry_run:
        print(md)
        return 0
    api("POST", f"/repos/{REPO}/labels", {"name": LABEL, "color": "006b75",
        "description": "Public-safe data feedback for GPT task planning"}, expect=(201, 422))
    code, existing = api("GET", f"/repos/{REPO}/issues?state=all&labels={LABEL}&per_page=20")
    today = next((x for x in (existing or []) if x.get("title") == f"[DATA-FEEDBACK] {day}"), None)
    if today:
        api("PATCH", f"/repos/{REPO}/issues/{today['number']}", {"body": md})
        number = today["number"]
        action = "updated"
    else:
        code, issue = api("POST", f"/repos/{REPO}/issues", {"title": f"[DATA-FEEDBACK] {day}", "body": md, "labels": [LABEL]})
        number = issue["number"]
        action = "created"
    state = {"schema_version": "emx.feedback-state.v1", "last_date": day,
             "last_issue": number, "counts": data["counts"], "updated_at": now()}
    STATE.parent.mkdir(parents=True, exist_ok=True)
    STATE.write_text(json.dumps(state, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
    print(json.dumps({"at": now(), "state": action, "issue": number, "day": day}, ensure_ascii=False))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())

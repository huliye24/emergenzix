#!/usr/bin/env python3
"""Deterministic three-model work loop for the Emergenzix/Kairos platform.

Roles:
  Controller: this script (state machine, gates, artifacts)
  Builder:    GLM-4.7-Flash via Codex CLI
  Reviewer:   Devstral Small 2 (direct API)
  Manager:    DeepSeek V4 Pro (next task / final report)

No live orders, no live keys, no automatic merge.
"""
from __future__ import annotations

import argparse
import json
import os
import shutil
import subprocess
import sys
import time
import urllib.parse
import urllib.request
from datetime import datetime, timezone
from pathlib import Path

ROOT = Path("/data/kairos-lab")
PLATFORM = ROOT / "emx-platform"
WORK = ROOT / "emx-work"
DEEPSEEK_KEY = Path("/home/ubuntu/.config/emx/deepseek.key")
TELEGRAM_ENV = Path("/home/ubuntu/.config/emx/telegram.env")
DEVSTRAL_URL = "http://172.31.6.54:8200/v1/chat/completions"
DEVSTRAL_MODEL = "devstral-small-2-24b"
DEVSTRAL_KEY = "local-devstral"
DEEPSEEK_URL = "https://api.deepseek.com/v1/chat/completions"
DEEPSEEK_MODEL = "deepseek-v4-pro"


def log(msg: str) -> None:
    print(f"[{datetime.now(timezone.utc).isoformat()}] {msg}", flush=True)


def run_cmd(cmd: list[str], cwd: Path, env: dict[str, str] | None, timeout: int) -> tuple[int, str]:
    e = os.environ.copy()
    if env:
        e.update(env)
    try:
        p = subprocess.run(cmd, cwd=str(cwd), env=e, text=True,
                           stdout=subprocess.PIPE, stderr=subprocess.STDOUT, timeout=timeout)
        return p.returncode, p.stdout
    except subprocess.TimeoutExpired as exc:
        out = exc.stdout.decode() if isinstance(exc.stdout, bytes) else (exc.stdout or "")
        return 124, out + f"\nTIMEOUT after {timeout}s\n"
    except Exception as exc:  # noqa: BLE001
        return 125, f"EXEC ERROR: {type(exc).__name__}: {exc}"


def snapshot(worktree: Path) -> str:
    """Return diff + untracked file contents (excluding secrets)."""
    _, status = run_cmd(["git", "status", "--porcelain"], worktree, None, 30)
    parts = ["# git status --porcelain\n" + status]
    for line in status.splitlines():
        if not line.strip():
            continue
        path = line[3:].strip()
        if " -> " in path:
            path = path.split(" -> ", 1)[1]
        if line.startswith("?? "):
            f = worktree / path
            if f.is_file():
                try:
                    parts.append(f"\n# untracked: {path}\n" + f.read_text(errors="replace"))
                except OSError:
                    pass
        elif line.startswith(" M ") or line.startswith("M  "):
            _, d = run_cmd(["git", "diff", "--", path], worktree, None, 30)
            parts.append(f"\n# diff: {path}\n" + d)
    return "\n".join(parts)[:120000]


def chat(url: str, token: str, model: str, prompt: str, max_tokens: int = 12000) -> str:
    payload = {
        "model": model,
        "messages": [{"role": "user", "content": prompt}],
        "temperature": 0.15,
        "max_tokens": max_tokens,
    }
    req = urllib.request.Request(
        url, data=json.dumps(payload).encode(),
        headers={"Content-Type": "application/json", "Authorization": "Bearer " + token},
    )
    try:
        with urllib.request.urlopen(req, timeout=300) as r:
            d = json.loads(r.read().decode())
        msg = d["choices"][0]["message"]
        return msg.get("content") or msg.get("reasoning_content") or ""
    except Exception as exc:  # noqa: BLE001
        return f"MODEL_ERROR: {type(exc).__name__}: {exc}"


def deepseek_key() -> str:
    return DEEPSEEK_KEY.read_text().strip()


def review_prompt(task: str, diff: str, tests: str) -> str:
    return f"""You are an independent code reviewer. Do not modify files.
Review the implementation against the task contract and test results.
You may not approve tautological tests, skipped tests, or scope violations.

TASK:
{task}

DIFF:
{diff[:90000]}

TEST OUTPUT:
{tests[:30000]}

Return exactly:
VERDICT: PASS or FAIL
FINDINGS: numbered concrete issues, or "none"
RATIONALE: one short paragraph
"""


def next_task_prompt(task: str, review: str, tests: str, diff: str) -> str:
    return f"""You are the loop manager for the Emergenzix engineering loop.
The builder's work was reviewed and failed the gate. Produce the next compact
task card for GLM+Codex. Keep the same scope unless the architect changes it.
Do not widen risk limits. Do not change acceptance criteria to make a failing
test pass. Output only a markdown task card with allowed files, exact fixes,
commands and acceptance checklist. Include Correctness First, Modularity,
Reproducibility and Independent Verification.

CURRENT TASK:
{task}

REVIEW:
{review}

TEST OUTPUT:
{tests}

DIFF:
{diff[:60000]}
"""


def final_prompt(task: str, review: str, tests: str, status: str) -> str:
    return f"""Report the final result of this workloop run concisely.
State: status, what was implemented, tests, independent review verdict, remaining
limitations and next step. Do not claim anything not evidenced in the inputs.

STATUS: {status}
TASK:
{task}
REVIEW:
{review}
TEST OUTPUT:
{tests}
"""


def wechat_notify(text: str) -> str:
    key = Path("/home/ubuntu/.ssh/emx-notify")
    if not key.exists():
        return "wechat skipped: notification key missing"
    cmd = [
        "ssh", "-i", str(key), "-o", "StrictHostKeyChecking=no",
        "-o", "UserKnownHostsFile=/dev/null", "-o", "BatchMode=yes",
        "-o", "ConnectTimeout=8", "ubuntu@172.31.43.176",
    ]
    try:
        p = subprocess.run(cmd, input=text[:3500], text=True,
                           stdout=subprocess.PIPE, stderr=subprocess.STDOUT,
                           timeout=90)
        return f"wechat rc={p.returncode} output={p.stdout[-500:]}"
    except Exception as exc:  # noqa: BLE001
        return f"wechat failed: {type(exc).__name__}"


def telegram_notify(text: str, run_dir: Path) -> str:
    if not TELEGRAM_ENV.exists():
        return "telegram skipped: env file missing"
    env: dict[str, str] = {}
    for line in TELEGRAM_ENV.read_text().splitlines():
        if "=" in line and not line.startswith("#"):
            k, v = line.split("=", 1)
            env[k.strip()] = v.strip()
    token, chat_id = env.get("TELEGRAM_BOT_TOKEN"), env.get("TELEGRAM_CHAT_ID")
    if not token or not chat_id:
        return "telegram skipped: token/chat missing"
    req = urllib.request.Request(
        f"https://api.telegram.org/bot{token}/sendMessage",
        data=urllib.parse.urlencode({"chat_id": chat_id, "text": text[:3900]}).encode(),
        headers={"Content-Type": "application/x-www-form-urlencoded"},
    )
    try:
        with urllib.request.urlopen(req, timeout=30) as r:
            return f"telegram sent: HTTP {r.status}"
    except Exception as exc:  # noqa: BLE001
        return f"telegram failed: {type(exc).__name__}"


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--task", type=Path, required=True)
    ap.add_argument("--worktree", type=Path, required=True)
    ap.add_argument("--max-attempts", type=int, default=3)
    ap.add_argument("--reviewer", choices=["devstral"], default="devstral")
    args = ap.parse_args()

    run_id = datetime.now(timezone.utc).strftime("%Y%m%dT%H%M%SZ")
    run_dir = ROOT / "workloop" / "runs" / run_id
    run_dir.mkdir(parents=True, exist_ok=True)
    original_task = args.task.read_text()
    (run_dir / "task-initial.md").write_text(original_task)
    task = original_task
    attempts = []
    accepted = False
    review = ""
    last_tests = ""
    last_diff = ""

    for attempt in range(1, args.max_attempts + 1):
        log(f"attempt {attempt}/{args.max_attempts}: GLM implementation")
        task_path = run_dir / f"task-attempt-{attempt}.md"
        task_path.write_text(task)
        (run_dir / f"attempt-{attempt}.task.md").write_text(task)
        env = {"GLM_API_KEY": "local-glm"}
        codex_prompt = (
            f"Read {task_path} and implement it exactly. Do not commit. "
            "Run the requested tests. Do not touch live, keys or out-of-scope files."
        )
        code, out = run_cmd(
            ["codex", "exec", "--sandbox", "danger-full-access",
             "-c", 'approval_policy="never"', codex_prompt],
            args.worktree, env, 1200,
        )
        (run_dir / f"attempt-{attempt}.builder.log").write_text(out)
        log(f"builder exit={code}")
        tests = ""
        for cmd in (["go", "test", "./..."], ["go", "vet", "./..."]):
            rc, o = run_cmd(cmd, args.worktree / "platform" / "core", None, 300)
            tests += f"\n$ {' '.join(cmd)}\nexit={rc}\n{o}"
        last_tests = tests
        diff = snapshot(args.worktree)
        last_diff = diff
        (run_dir / f"attempt-{attempt}.diff.txt").write_text(diff)
        (run_dir / f"attempt-{attempt}.tests.log").write_text(tests)
        log("calling Devstral review")
        review = chat(DEVSTRAL_URL, DEVSTRAL_KEY, DEVSTRAL_MODEL, review_prompt(task, diff, tests))
        (run_dir / f"attempt-{attempt}.review.md").write_text(review)
        passed = "VERDICT: PASS" in review and "exit=0" in tests
        attempts.append({"attempt": attempt, "builder_exit": code, "review_pass": passed})
        log(f"review passed={passed}")
        if passed:
            accepted = True
            break
        if attempt < args.max_attempts:
            log("calling DeepSeek V4 Pro for next task")
            task = chat(DEEPSEEK_URL, deepseek_key(), DEEPSEEK_MODEL,
                        next_task_prompt(task, review, tests, diff), 12000)
            (run_dir / f"attempt-{attempt}.next-task.md").write_text(task)

    status = "ACCEPTED" if accepted else "ESCALATED"
    report = chat(DEEPSEEK_URL, deepseek_key(), DEEPSEEK_MODEL,
                  final_prompt(task, review, last_tests, status), 8000)
    (run_dir / "final-report.md").write_text(report)
    result = {
        "run_id": run_id, "status": status, "task_initial": str(args.task),
        "worktree": str(args.worktree), "attempts": attempts,
        "review": review, "last_tests": last_tests, "final_report": report,
    }
    (run_dir / "result.json").write_text(json.dumps(result, ensure_ascii=False, indent=2))
    msg = f"[EMX-WORKLOOP]\nrun={run_id}\nstatus={status}\ntask={args.task.name}\nattempts={len(attempts)}\nartifacts={run_dir}"
    sent = wechat_notify(msg)
    (run_dir / "telegram.log").write_text(sent + "\n")
    log(f"done status={status} artifacts={run_dir} telegram={sent}")
    return 0 if accepted else 2


if __name__ == "__main__":
    raise SystemExit(main())

#!/usr/bin/env python3
"""Deterministic three-model work loop for the Emergenzix/Kairos platform.

Roles:
  Controller: this script (state machine, gates, artifacts)
  Builder:    GPT-OSS-20B via Codex CLI
  Reviewer:   Cloud DeepSeek V4 Pro (independent API review)
  Manager:    DeepSeek V4 Pro (next task / final report)

No live orders, no live keys, no automatic merge.
"""
from __future__ import annotations

import argparse
import json
import os
import re
import shutil
import signal
import socket
import subprocess
import uuid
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
DEEPSEEK_URL = "https://api.deepseek.com/v1/chat/completions"
DEEPSEEK_MODEL = "deepseek-v4-pro"


def log(msg: str) -> None:
    print(f"[{datetime.now(timezone.utc).isoformat()}] {msg}", flush=True)


def run_cmd(cmd: list[str], cwd: Path, env: dict[str, str] | None, timeout: int,
            clean_env: bool = False) -> tuple[int, str]:
    e = dict(env or {}) if clean_env else os.environ.copy()
    if env and not clean_env:
        e.update(env)
    if clean_env:
        e.setdefault("PATH", "/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin")
        e.setdefault("LANG", "C.UTF-8")
        e.setdefault("LC_ALL", "C.UTF-8")
    try:
        # New process group: Codex is a node wrapper around a Rust child; on
        # timeout we must kill the whole group or an orphan can keep editing.
        p = subprocess.Popen(cmd, cwd=str(cwd), env=e, text=True,
                             stdout=subprocess.PIPE, stderr=subprocess.STDOUT,
                             start_new_session=True)
        try:
            out, _ = p.communicate(timeout=timeout)
            return p.returncode, out
        except subprocess.TimeoutExpired:
            try:
                os.killpg(os.getpgid(p.pid), signal.SIGTERM)
            except ProcessLookupError:
                pass
            try:
                out, _ = p.communicate(timeout=5)
            except subprocess.TimeoutExpired:
                try:
                    os.killpg(os.getpgid(p.pid), signal.SIGKILL)
                except ProcessLookupError:
                    pass
                out, _ = p.communicate()
            return 124, out + f"\nTIMEOUT after {timeout}s\n"
    except Exception as exc:  # noqa: BLE001
        return 125, f"EXEC ERROR: {type(exc).__name__}: {exc}"


def _free_port() -> int:
    s = socket.socket()
    s.bind(("127.0.0.1", 0))
    port = s.getsockname()[1]
    s.close()
    return port


def start_mcp_server(worktree: Path, run_dir: Path, attempt: int):
    """Start a per-run MCP filesystem server rooted at this worktree."""
    port = _free_port()
    mcp_dir = run_dir / f"mcp-attempt-{attempt}"
    mcp_dir.mkdir(parents=True, exist_ok=True)
    log_path = mcp_dir / "server.log"
    handle = log_path.open("w", encoding="utf-8")
    env = {
        "PATH": "/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin",
        "HOME": str(mcp_dir),
        "PYTHONPATH": str(ROOT),
        "LANG": "C.UTF-8",
        "LC_ALL": "C.UTF-8",
    }
    proc = subprocess.Popen(
        ["/usr/bin/python3", "-m", "mcp_filesystem",
         "--workspace", str(worktree),
         "--audit-log", str(mcp_dir / "audit.jsonl"),
         "--host", "127.0.0.1", "--port", str(port)],
        cwd=str(ROOT), env=env, text=True,
        stdout=handle, stderr=subprocess.STDOUT, start_new_session=True,
    )
    deadline = time.time() + 15
    while time.time() < deadline:
        if proc.poll() is not None:
            handle.close()
            raise RuntimeError(f"mcp server exited: {log_path.read_text(errors='replace')[-2000:]}")
        try:
            with socket.create_connection(("127.0.0.1", port), timeout=0.5):
                return proc, port, log_path, handle
        except OSError:
            time.sleep(0.2)
    proc.terminate()
    handle.close()
    raise RuntimeError(f"mcp server did not start: {log_path.read_text(errors='replace')[-2000:]}")


def stop_mcp_server(proc, handle) -> None:
    try:
        os.killpg(os.getpgid(proc.pid), signal.SIGTERM)
    except ProcessLookupError:
        pass
    try:
        proc.wait(timeout=5)
    except subprocess.TimeoutExpired:
        try:
            os.killpg(os.getpgid(proc.pid), signal.SIGKILL)
        except ProcessLookupError:
            pass
    try:
        handle.close()
    except OSError:
        pass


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
            elif f.is_dir():
                # git status reports a new directory as one entry; the reviewer
                # must still receive every untracked file inside it.
                for p in sorted(f.rglob("*")):
                    if p.is_file():
                        rel = p.relative_to(worktree)
                        try:
                            parts.append(f"\n# untracked: {rel}\n" + p.read_text(errors="replace"))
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
If the task is documentation/specification only, review the contract itself and
do not demand production code changes.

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


def planner_prompt(original_task: str, worktree: Path) -> str:
    return f"""You are the task planner/filter for the Emergenzix workloop.
Reduce the raw task to ONE small micro-task that GLM+Codex can complete safely.
The raw task may be too broad; split it and give GLM only the first slice.

Current worktree for this run: {worktree}
Use relative repository paths in the task card. Do NOT copy any old absolute
worktree path from the raw task; the controller will execute in {worktree}.

Hard limits for the returned task card:
- at most 2200 characters
- exactly one primary objective
- at most one or two files
- target small diff (<= 150 lines)
- one focused verification command
- no repo-wide rewrite, no unrelated refactor, no risk-limit widening
- preserve the raw task's scope; if it contains docs + tests, prefer a capstone
  micro-task such as contract/spec first, then tests in a later loop
- state Correctness First, Modularity, Reproducibility, Independent Verification
- no commit, no live, no keys

Return ONLY one markdown task card. The controller will validate the size and
reject oversized output before it reaches GLM.

RAW TASK:
{original_task}
"""


def normalize_task(task: str, worktree: Path) -> str:
    """Replace any stale emx-work path with the actual run worktree."""
    import re
    return re.sub(r"/data/kairos-lab/emx-work/[A-Za-z0-9_-]+",
                  str(worktree), task)


def validate_task(task: str) -> tuple[bool, str]:
    if not task or len(task.strip()) < 80:
        return False, "task card is empty or too short"
    if len(task) > 2200:
        return False, f"task card is too large ({len(task)} chars > 2200)"
    return True, "ok"



def next_task_prompt(original_task: str, task: str, review: str, tests: str,
                     diff: str) -> str:
    return f"""You are the task planner/filter for the Emergenzix workloop.
The previous micro-task failed review. Produce ONE small next micro-task for
GLM+Codex that fixes the most important concrete finding, or an accepted
micro-task's next slice. Do not repeat the whole original task.

Hard limits:
- at most 1800 characters
- exactly one primary objective
- at most one or two files
- target small diff (<= 150 lines)
- no risk-limit widening, no acceptance-criteria weakening, no test bypass
- do not change risk.go unless the review proves an implementation bug
- prefer a single failing case or a single invariant per loop
- state the four principles and required verification command
- no commit, no live, no keys

Return ONLY one markdown task card. Oversized output will be rejected before
GLM sees it.

ORIGINAL SCOPE:
{original_task[:6000]}

CURRENT MICRO-TASK:
{task}

REVIEW:
{review}

TEST OUTPUT:
{tests}

DIFF:
{diff[:60000]}
"""


def final_prompt(original_task: str, task: str, review: str, tests: str,
                 status: str) -> str:
    return f"""Report the final result of this workloop run concisely.
State: status, what was implemented, tests, independent review verdict, remaining
limitations and next step. Do not claim anything not evidenced in the inputs.
This was a micro-task slice. Do not jump to a downstream work package such as
W2a; the next step is the next micro-task in the same W1a scope unless the
original task clearly records W1a as complete.

STATUS: {status}
ORIGINAL SCOPE:
{original_task[:4000]}
CURRENT MICRO-TASK:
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


def build_parser() -> argparse.ArgumentParser:
    ap = argparse.ArgumentParser()
    ap.add_argument("--task", type=Path, required=True)
    ap.add_argument("--worktree", type=Path, required=True)
    ap.add_argument("--max-attempts", type=int, default=2)
    ap.add_argument("--mode", choices=["direct", "filtered"], default="direct")
    ap.add_argument("--reviewer", choices=["deepseek"], default="deepseek")
    ap.add_argument("--ktb-tests", action="store_true",
                    help="run Go test/vet on KTB instead of the local CPU")
    ap.add_argument("--ktb-claim")
    ap.add_argument("--ktb-base")
    ap.add_argument("--ktb-file", action="append", default=[])
    return ap


CORE_PLAN = ("cd platform/core && go test -count=1 ./...", "cd platform/core && go vet ./...")
HISTORY_PREFIX = "cd platform/history-worker && export GOWORK=off GOPROXY=off GOTOOLCHAIN=local && "
HISTORY_PLAN = (
    HISTORY_PREFIX + "go test -json -count=1 ./...",
    HISTORY_PREFIX + "go vet ./...",
    HISTORY_PREFIX + """d=$(mktemp -d) && trap 'rm -f "$d/emx-history"; rmdir "$d"' EXIT && """
    """go build -o "$d/emx-history" . && test -s "$d/emx-history" && test -x "$d/emx-history" """
    """&& go version -m "$d/emx-history" && sha256sum "$d/emx-history" """.rstrip(),
)


def ktb_plan(task_id, files):
    # Select by bounded claim metadata only, never by card text.
    if re.fullmatch(r"T131\.(?:[2-9]|10)", task_id) or any(
            path.startswith("platform/history-worker/") for path in files):
        return CORE_PLAN + HISTORY_PLAN
    return CORE_PLAN


def history_events(stdout):
    """Require a complete JSON stream and actual passing tests in each package."""
    active, finished, started, passed = set(), set(), set(), set()
    for line in stdout.splitlines():
        event = json.loads(line)
        pkg, action, name = event["Package"], event["Action"], event.get("Test")
        if not isinstance(pkg, str) or not pkg or pkg in finished:
            return False
        if action == "start":
            if name is not None or pkg in active:
                return False
            active.add(pkg)
            continue
        if pkg not in active or action not in ("run", "output", "pause", "cont", "pass"):
            return False
        if name is None:
            if action == "pass":
                active.remove(pkg)
                finished.add(pkg)
            elif action != "output":
                return False
            continue
        if not isinstance(name, str) or not name:
            return False
        key = (pkg, name)
        if action == "run":
            if key in started:
                return False
            started.add(key)
        elif key not in started or key in passed:
            return False
        elif action == "pass":
            passed.add(key)
    return bool(finished and not active and started == passed and
                {pkg for pkg, _ in passed} == finished)


def history_commands_ok(rows):
    """Validate the exact fixed plan, including the Go executable inspection."""
    try:
        if tuple(row["command"] for row in rows) != CORE_PLAN + HISTORY_PLAN:
            return False
        if any(type(row["exit_code"]) is not int or row["exit_code"] != 0
               or row.get("truncated") for row in rows):
            return False
        tests, _, build = rows[-3:]
        # Older runners retain only the last 20k characters, with no flag.
        if any(len(row["stdout"]) >= 20000 for row in rows):
            return False
        if not history_events(tests["stdout"]):
            return False
        lines = build["stdout"].splitlines()
        artifact = re.fullmatch(r"[a-f0-9]{64}  (/[^\r\n]+/emx-history)", lines[-1])
        return bool(artifact and lines[0].startswith(artifact[1] + ": go") and
                    any(line.startswith("\tpath\t") and line[6:].strip() for line in lines[1:-1]))
    except (KeyError, ValueError, TypeError, AttributeError, IndexError):
        return False


def history_receipt(root, task_id, ref):
    """Validate the stored full receipt against the exact attempt and snapshot."""
    try:
        run = ref["run_id"]
        if not re.fullmatch(r"T[0-9]+\.[0-9]+", task_id) or not re.fullmatch(
                re.escape(task_id) + r"-[0-9]{8}T[0-9]{6}Z-[0-9a-f]{8}", run):
            return False
        if ref["status"] != "passed" or ref.get("task_id", task_id) != task_id:
            return False
        path = root / (run + ".json")
        if path.is_symlink() or not path.is_file() or path.stat().st_size > 300000:
            return False
        report = json.loads(path.read_bytes())
        if (report["task_id"] != task_id or report["run_id"] != run or
                report["status"] != "passed" or report.get("test_truncated")):
            return False
        patterns = {"claim_id": r"claim-[0-9a-f]{12}", "commit": r"[0-9a-f]{40}",
                    "tested_tree": r"[0-9a-f]{40}", "archive_sha256": r"[0-9a-f]{64}"}
        if any(not re.fullmatch(pattern, ref[k]) or report[k] != ref[k]
               for k, pattern in patterns.items()):
            return False
        return history_commands_ok(report["commands"])
    except (KeyError, TypeError, ValueError, OSError, AttributeError):
        return False


def main() -> int:
    parser = build_parser()
    args = parser.parse_args()
    if args.ktb_tests and not (args.ktb_claim and args.ktb_base and args.ktb_file):
        parser.error("KTB requires a bounded claim, base and allowed file list")

    run_id = datetime.now(timezone.utc).strftime("%Y%m%dT%H%M%SZ") + "-" + uuid.uuid4().hex[:8]
    run_dir = ROOT / "workloop" / "runs" / run_id
    run_dir.mkdir(parents=True, exist_ok=True)
    original_task = args.task.read_text()
    (run_dir / "task-initial.md").write_text(original_task)
    attempts = []
    accepted = False
    review = ""
    last_tests = ""
    last_diff = ""

    if args.mode == "filtered":
        # Optional legacy mode: DeepSeek V4 Pro plans and reviews; not default.
        log("calling DeepSeek V4 Pro planner/filter")
        task = chat(DEEPSEEK_URL, deepseek_key(), DEEPSEEK_MODEL,
                    planner_prompt(original_task, args.worktree), 12000)
        task = normalize_task(task, args.worktree)
        (run_dir / "task-planned.md").write_text(task)
        ok, why = validate_task(task)
        if not ok:
            log(f"planner task rejected: {why}")
            status = "PLAN_REJECTED"
            report = f"Planner output rejected: {why}\n\n{(task or '')[:2000]}"
            (run_dir / "final-report.md").write_text(report)
            (run_dir / "result.json").write_text(json.dumps({
                "run_id": run_id, "status": status, "task_initial": str(args.task),
                "worktree": str(args.worktree), "reason": why,
                "planned_task": task, "final_report": report,
            }, ensure_ascii=False, indent=2))
            sent = wechat_notify(f"[EMX-WORKLOOP]\nrun={run_id}\nstatus={status}\ntask={args.task.name}\nartifacts={run_dir}")
            (run_dir / "telegram.log").write_text(sent + "\n")
            log(f"done status={status} artifacts={run_dir} telegram={sent}")
            return 2
        log(f"planner accepted micro-task ({len(task)} chars)")
    else:
        task = original_task
        (run_dir / "task-direct.md").write_text(task)
        log(f"direct mode: GPT-OSS receives task ({len(task)} chars)")

    for attempt in range(1, args.max_attempts + 1):
        log(f"attempt {attempt}/{args.max_attempts}: GPT-OSS implementation")
        task_path = run_dir / f"task-attempt-{attempt}.md"
        task_path.write_text(task)
        (run_dir / f"attempt-{attempt}.task.md").write_text(task)
        worktree = args.worktree.resolve()
        mcp_proc, mcp_port, mcp_log, mcp_handle = start_mcp_server(worktree, run_dir, attempt)
        codex_home = run_dir / f"codex-home-{attempt}"
        codex_home.mkdir(parents=True, exist_ok=True)
        home_dir = run_dir / f"builder-home-{attempt}"
        home_dir.mkdir(parents=True, exist_ok=True)
        global_config = Path("/home/ubuntu/.codex/config.toml")
        if global_config.is_file():
            (codex_home / "config.toml").write_text(
                global_config.read_text(encoding="utf-8").replace(
                    "http://127.0.0.1:8765/mcp",
                    f"http://127.0.0.1:{mcp_port}/mcp",
                ), encoding="utf-8")
        builder_env = {
            "PATH": "/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin",
            "HOME": str(home_dir),
            "CODEX_HOME": str(codex_home),
            "XDG_CONFIG_HOME": str(home_dir / ".config"),
            "GPT_OSS_API_KEY": "local-gpt-oss",
            "LANG": "C.UTF-8",
            "LC_ALL": "C.UTF-8",
            "TMPDIR": str(home_dir / "tmp"),
        }
        (home_dir / "tmp").mkdir(exist_ok=True)
        codex_prompt = (
            "Implement the following task exactly. Do not commit. "
            "Use the MCP filesystem tools (mcp__emx_filesystem__list_files, read_file, "
            "write_file) for file edits. Every file edit MUST be a "
            "mcp__emx_filesystem__write_file call. The apply_patch tool is disabled and "
            "unsupported; NEVER call apply_patch. Do not use shell heredoc for file writes. "
            "A run that leaves no changed files is a failure: create or update every "
            "required implementation and test file under the allowed paths. If you believe "
            "no change is needed, re-read the task; no-diff is not accepted. Before "
            "finishing, list every created/modified path and run the requested tests. "
            "Do not touch live, keys or out-of-scope files.\n\n"
            f"WORKTREE: {worktree}\n"
            f"MCP_ROOT: {worktree}\n"
            "MCP_ROOT is the worktree. Pass MCP paths relative to MCP_ROOT, for example "
            "`docs/example.md`. Never read or write outside MCP_ROOT. Do not access "
            "keys, live configuration, or sibling worktrees.\n\nTASK:\n"
            + task
        )
        try:
            code, out = run_cmd(
                ["codex", "exec", "--approve-for-me",
                 "-c", f'mcp_servers.emx_filesystem.url="http://127.0.0.1:{mcp_port}/mcp"',
                 "-c", 'developer_instructions="Use MCP filesystem tools for all file reads and writes. apply_patch is disabled and unsupported; every file write must use mcp__emx_filesystem__write_file. No-diff runs fail. The MCP root is the assigned worktree. Never access live keys, live services, or sibling worktrees."',
                 codex_prompt],
                worktree, builder_env, 480, clean_env=True,
            )
        finally:
            stop_mcp_server(mcp_proc, mcp_handle)
        (run_dir / f"attempt-{attempt}.builder.log").write_text(out)
        (run_dir / f"attempt-{attempt}.mcp.json").write_text(json.dumps({
            "root": str(worktree), "port": mcp_port, "log": str(mcp_log),
        }, ensure_ascii=False, indent=2))
        log(f"builder exit={code}")
        tests = ""
        tests_ok = True
        if args.ktb_tests:
            task_id = args.task.stem.split("-", 1)[0]
            plan = ktb_plan(task_id, args.ktb_file)
            ktb_cmd = [
                "python3", str(PLATFORM / "ops" / "ktb" / "ktb_runner.py"),
                "--task", task_id, "--worktree", str(worktree),
                "--claim-id", args.ktb_claim, "--commit", args.ktb_base,
                *[item for path in args.ktb_file for item in ("--allowed-file", path)],
                *[item for command in plan for item in ("--command", command)],
            ]
            rc, o = run_cmd(ktb_cmd, worktree, None, 1200)
            tests += f"\n$ KTB {task_id}\nexit={rc}\n{o}"
            try:
                ref = json.loads(o)
                tests_ok = (rc == 0 and ref["status"] == "passed" and
                            ref["claim_id"] == args.ktb_claim and ref["commit"] == args.ktb_base
                            and bool(ref["tested_tree"]) and bool(ref["archive_sha256"]))
                if tests_ok and plan != CORE_PLAN:
                    tests_ok = history_receipt(WORK / "reports" / "ktb-issue", task_id, ref)
            except (KeyError, TypeError, ValueError, OSError, AttributeError):
                tests_ok = False
            if plan != CORE_PLAN and not tests_ok:
                tests += "\nUNVERIFIED: missing or failed history-worker checks"
        else:
            for cmd in (["go", "test", "-count=1", "./..."], ["go", "vet", "./..."]):
                rc, o = run_cmd(cmd, worktree / "platform" / "core", None, 300)
                tests += f"\n$ {' '.join(cmd)}\nexit={rc}\n{o}"
                if rc != 0:
                    tests_ok = False
        last_tests = tests
        diff = snapshot(args.worktree)
        last_diff = diff
        changed = "# untracked:" in diff or "# diff:" in diff
        (run_dir / f"attempt-{attempt}.diff.txt").write_text(diff)
        (run_dir / f"attempt-{attempt}.tests.log").write_text(tests)
        if args.mode == "filtered":
            log("calling DeepSeek independent review")
            review = chat(DEEPSEEK_URL, deepseek_key(), DEEPSEEK_MODEL,
                          review_prompt(task, diff, tests), 12000)
            (run_dir / f"attempt-{attempt}.review.md").write_text(review)
            passed = "VERDICT: PASS" in review and tests_ok and changed
        else:
            review = "SKIPPED: direct GPT mode (automated tests + diff gate)"
            (run_dir / f"attempt-{attempt}.review.md").write_text(review + "\n")
            passed = code == 0 and tests_ok and changed
        attempts.append({"attempt": attempt, "builder_exit": code, "changed": changed,
                         "review_pass": passed})
        log(f"tests/changed passed={passed}")
        if passed:
            accepted = True
            break
        if attempt < args.max_attempts:
            if args.mode == "filtered":
                log("calling DeepSeek V4 Pro planner for next micro-task")
                next_task = chat(DEEPSEEK_URL, deepseek_key(), DEEPSEEK_MODEL,
                                 next_task_prompt(original_task, task, review, tests, diff), 12000)
                next_task = normalize_task(next_task, args.worktree)
                (run_dir / f"attempt-{attempt}.next-task.md").write_text(next_task)
                ok, why = validate_task(next_task)
                if not ok:
                    log(f"next task rejected: {why}")
                    review += f"\n\nCONTROLLER: planner output rejected: {why}"
                    break
                task = next_task
            else:
                # Direct retry: give GPT-OSS the same task plus failure evidence.
                task = original_task + "\n\nPREVIOUS ATTEMPT FAILED; tests/changes:\n" + tests[-3000:]
                (run_dir / f"attempt-{attempt}.next-task.md").write_text(task)

    status = "ACCEPTED" if accepted else "ESCALATED"
    if args.mode == "filtered":
        report = chat(DEEPSEEK_URL, deepseek_key(), DEEPSEEK_MODEL,
                      final_prompt(original_task, task, review, last_tests, status), 8000)
    else:
        report = f"Direct GPT-OSS mode\nstatus={status}\nattempts={len(attempts)}\nlast_tests:\n{last_tests[-2500:]}"
    (run_dir / "final-report.md").write_text(report)
    result = {
        "run_id": run_id, "status": status, "task_initial": str(args.task),
        "worktree": str(args.worktree), "planned_task": task,
        "attempts": attempts, "review": review,
        "last_tests": last_tests, "final_report": report,
    }
    (run_dir / "result.json").write_text(json.dumps(result, ensure_ascii=False, indent=2))
    msg = f"[EMX-WORKLOOP]\nrun={run_id}\nstatus={status}\ntask={args.task.name}\nattempts={len(attempts)}\nartifacts={run_dir}"
    sent = wechat_notify(msg)
    (run_dir / "telegram.log").write_text(sent + "\n")
    log(f"done status={status} artifacts={run_dir} telegram={sent}")
    return 0 if accepted else 2


if __name__ == "__main__":
    raise SystemExit(main())

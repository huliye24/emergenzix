#!/usr/bin/env python3
"""Ingest KTB feedback and create bounded, focused fix tasks."""
from __future__ import annotations

import json
from datetime import UTC, datetime
from pathlib import Path

MAX_FIX_ATTEMPTS = 2


def _failed_evidence(feedback: dict) -> list[dict]:
    return [
        {
            "command": item.get("command", ""),
            "exit_code": item.get("exit_code"),
            "stderr": str(item.get("stderr", ""))[-2000:],
        }
        for item in feedback.get("commands", [])
        if item.get("exit_code", 1) != 0
    ]


def ingest_feedback(feedback: dict, out_dir: str | Path, max_attempts: int = MAX_FIX_ATTEMPTS) -> dict:
    """Return a status transition and persist a fix task when needed.

    No merge or live action is performed. A failed feedback result creates a
    markdown task with failing evidence; after max_attempts it is blocked.
    """
    task_id = str(feedback.get("task_id") or "").strip()
    if not task_id:
        raise ValueError("feedback.task_id is required")
    out = Path(out_dir)
    out.mkdir(parents=True, exist_ok=True)

    status = str(feedback.get("status", "failed"))
    attempt = int(feedback.get("fix_attempts", 0)) + 1
    record = {
        "task_id": task_id,
        "run_id": feedback.get("run_id"),
        "commit": feedback.get("commit"),
        "status": status,
        "attempt": attempt,
        "updated_at": datetime.now(UTC).isoformat(),
    }

    if status == "passed":
        record.update(state="accepted", next_action="arch_review")
        (out / f"{task_id}-accepted.json").write_text(
            json.dumps(record, ensure_ascii=False, indent=2), encoding="utf-8"
        )
        return record

    if attempt > max_attempts:
        record.update(state="blocked", next_action="arch_escalation", reason="max fix attempts reached")
        (out / f"{task_id}-blocked.json").write_text(
            json.dumps(record, ensure_ascii=False, indent=2), encoding="utf-8"
        )
        return record

    evidence = _failed_evidence(feedback)
    record.update(state="fix_required", next_action="worker_fix", evidence=evidence)
    path = out / f"fix-{task_id}-{attempt}.md"
    lines = [
        f"# Fix task {task_id} (attempt {attempt})",
        "",
        f"run_id: {feedback.get('run_id', '-')}",
        f"commit: {feedback.get('commit', '-')}",
        f"status: {status}",
        "",
        "## Failing evidence",
        "",
    ]
    if evidence:
        for item in evidence:
            lines.append(f"- `{item['command']}` exit={item['exit_code']}")
            if item["stderr"]:
                lines.append("```text")
                lines.append(item["stderr"])
                lines.append("```")
    else:
        lines.append("- status was not passed; inspect the feedback JSON")
    lines += [
        "",
        "## Constraints",
        "",
        "- fix only the failing evidence",
        "- no automatic merge",
        "- no live keys or live orders",
        "- at most two fix iterations",
        "",
    ]
    path.write_text("\n".join(lines), encoding="utf-8")
    record["fix_task"] = str(path)
    return record


def ingest_file(feedback_path: str | Path, out_dir: str | Path, max_attempts: int = MAX_FIX_ATTEMPTS) -> dict:
    feedback = json.loads(Path(feedback_path).read_text(encoding="utf-8"))
    return ingest_feedback(feedback, out_dir, max_attempts)

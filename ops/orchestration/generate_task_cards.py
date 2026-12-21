#!/usr/bin/env python3
"""Generate one standardized task card per board task."""
from __future__ import annotations

import json
from pathlib import Path

ROOT = Path(__file__).resolve().parent
BOARD = ROOT / "board.json"
OUT = ROOT / "tasks"

SLUGS = {
    "T0.1": "w1a-risk-review-merge",
    "T0.2": "w1c-risk-traceability-ci",
    "T0.3": "ktb-queue-artifacts-heartbeat",
    "T0.4": "alert-channel-repair",
    "T0.5": "project-handover-docs",
    "T0.6": "ktb-code-sync-feedback",
    "T0.7": "ktb-feedback-fix-iteration",
    "T0.8": "worker-supervisor-reward-ledger",
    "T1.1": "historical-new-strategy",
    "T1.2": "historical-data-cache-manifest",
    "T1.3": "historical-promotion-gate",
    "T1.4": "historical-failure-evidence",
    "T2.1": "paper-account-model",
    "T2.2": "paper-forward-runner",
    "T2.3": "paper-monitor-promotion",
    "T2.4": "paper-ktb-integration",
    "T3.1": "game-simulator-runner",
    "T3.2": "game-hypotheses-historical",
    "T4.1": "live-readonly-monitoring",
    "T4.2": "live-automatic-loop",
    "T5.1": "paper-30d-forward-campaign",
    "T5.2": "release-pipeline-packaging",
    "T5.3": "observability-incident-drills",
    "T5.4": "live-readiness-owner-gate",
    "T5.5": "manual-approval-live-canary",
    "T5.6": "portfolio-multi-strategy-risk",
    "T6.1": "game-simulator-reproducible-runner",
    "T6.2": "strategy-evidence-registry-promotion-audit",
    "T7.1": "v1-unified-final-acceptance",
}
WAVE_PRIORITY = {
    "wave-0": "P0",
    "wave-1": "P1",
    "wave-2": "P1",
    "wave-3": "P2",
    "wave-4": "P3",
}
WAVE_BY_SYSTEM = {
    "shared": "wave-0",
    "historical": "wave-1",
    "paper": "wave-2",
    "game_simulator": "wave-3",
    "live": "wave-4",
}


def card(task: dict) -> str:
    task_id = task["id"]
    priority = task.get("priority") or WAVE_PRIORITY[WAVE_BY_SYSTEM[task["system"]]]
    lines = [
        f"# {task_id} — {task['title']}",
        "",
        "```text",
        f"ID: {task_id}",
        f"System: {task['system']}",
        f"Priority: {priority}",
        f"Role: {task['role']}",
        f"Status: {task['status']}",
        f"Resource: {task.get('resource', 'none')}",
        f"Worktree: {task.get('worktree', '-')}",
        f"Dependencies: {', '.join(task.get('dependencies', [])) or '-'}",
        "```",
        "",
        "## Objective",
        "",
        task["title"],
        "",
        "## Acceptance",
        "",
        task["acceptance"],
        "",
        "## Allowed files",
        "",
    ]
    for item in task.get("allowed_files", []):
        lines.append(f"- `{item}`")
    lines += [
        "",
        "## Blocked reason",
        "",
        task.get("blocked_reason") or "无",
        "",
        "## Safety constraints",
        "",
        "```text",
        "live API key：禁止",
        "live 服务/订单：禁止",
        "自动 merge：禁止",
        "一个文件同时只能有一个写入者",
        "所有 worker 使用独立 worktree",
        "```",
        "",
    ]
    if task_id == "T0.2":
        lines += [
            "> 条件说明：如果 `T0.1` 被 ARCH 标记为 done，本任务成为主任务；",
            "> 在此之前真实状态保持 blocked。",
            "",
        ]
    if task_id == "T4.2":
        lines += [
            "> Live 任务不进入默认 worker 队列。只有在 OOS/Paper/告警和",
            "> 账户所有者明确授权全部满足后，才允许讨论。",
            "",
        ]
    lines += [
        "## Dispatch",
        "",
        "由 ARCH 检查依赖后，将任务复制到 MCP root 的 `.tasks/` 并用",
        "`ops/workloop/workloop.py --mode direct` 派发。",
        "",
    ]
    return "\n".join(lines)


def main() -> int:
    board = json.loads(BOARD.read_text(encoding="utf-8"))
    OUT.mkdir(parents=True, exist_ok=True)
    rows = ["# Task cards", "",
            "所有任务卡统一放在 `ops/orchestration/tasks/`。",
            "命名：`<TaskID>-<slug>.md`。", "",
            "| ID | 优先级 | 状态 | 角色 | 文件 |",
            "|---|---|---|---|---|"]
    for task in sorted(board["tasks"], key=lambda item: item["id"]):
        task_id = task["id"]
        slug = SLUGS[task_id]
        path = OUT / f"{task_id}-{slug}.md"
        path.write_text(card(task), encoding="utf-8")
        priority = task.get("priority") or WAVE_PRIORITY[WAVE_BY_SYSTEM[task["system"]]]
        rows.append(
            f"| {task_id} | {priority} | {task['status']} | {task['role']} | "
            f"[{path.name}]({path.name}) |"
        )
    rows += ["", "机器可读来源：`../board.json`。", ""]
    (OUT / "README.md").write_text("\n".join(rows), encoding="utf-8")
    print(f"wrote {len(board['tasks'])} task cards to {OUT}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())

# Emergenzix / Kairos orchestration

This directory holds the machine-readable task board and dispatch rules.

- Human-readable plan: `docs/TASK_ORCHESTRATION.md`
- Task board: `ops/orchestration/board.json`
- Task cards (all in one directory): `ops/orchestration/tasks/`
- Task card index: `ops/orchestration/tasks/README.md`
- Card generator: `ops/orchestration/generate_task_cards.py`
- Runtime worker controller: `ops/workloop/workloop.py`
- Supervisor and rewards: `docs/WORKER_SUPERVISOR.md`
- Reward rules: `ops/orchestration/rewards.json`

The board is the source of truth for task status and dependencies. A worker
must never change another task's status or merge its own work.

Safety invariants:

- No live order task is dispatchable without explicit owner authorization.
- `T0.1`/`T0.2` and historical OOS gates must pass before Paper promotion.
- KTB has no live API keys and must not run live services.
- One writer per file; independent worktrees; no automatic merges.

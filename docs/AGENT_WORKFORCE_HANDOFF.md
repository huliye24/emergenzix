# Agent Workforce — Current Handoff (2026-12-24)

Status: **working single-A10 GitHub intake + GPT-OSS execution; P1 distributed orchestration is not implemented yet.**

This is the current operator/agent handoff. It distinguishes what works now from
the P1 target so a new engineer or agent does not assume distributed claiming
already exists.

## 1. What works now

```text
GitHub Issue (gpt-oss label OR [GPT-OSS] title)
  -> A10 github_issue_sync.py (every 60s)
  -> board task T900.<issue number>
  -> auto_claim (A10 local board)
  -> GPT-OSS workloop
  -> KTB go test / go vet
  -> issue labels + comments back to GitHub
```

Current runtime:

```text
Host: kairos-r1 (new A10)
Repo: /data/kairos-lab/emx-platform
Board: /data/kairos-lab/emx-platform/ops/orchestration/board.json
Timer: emx-github-issue-sync.timer  (active, 60s)
Script: ops/orchestration/github_issue_sync.py
Issue state: /data/kairos-lab/emx-work/github/issues.json
Secret: /home/ubuntu/.config/emx/github.env (mode 600, never commit)
KSL branch on GitHub: agent/ksl-20261224
```

GitHub repository: `huliye24/emergenzix` (public).

## 2. How to write a task Issue

Use the template `.github/ISSUE_TEMPLATE/gpt-oss-task.md`. Create an issue with
either:

```text
title: [GPT-OSS] <short task title>
label: gpt-oss
```

The body must contain these sections. Keep explanatory HTML comments before the first section: the current parser reads raw Markdown, and comments inside `Allowed files` or `System` invalidate the task.

```markdown
## Objective

What must be done. One focused objective.

## Acceptance

Concrete tests and behavior that must be true. KTB runs go test and go vet.

## Allowed files

- platform/core/strategy/example.go
- platform/core/strategy/example_test.go

## Dependencies

- none

## Program

go_runtime

## System

strategy
```

Rules enforced by the current intake script:

- `Objective`, `Acceptance`, and `Allowed files` are mandatory.
- Allowed paths must start with `platform/core/`.
- Paths containing `live` or `secret`, and paths with `..`, are rejected.
- Only `program=go_runtime` is accepted now.
- `System` must be a supported board package:
  `strategy`, `historical`, `paper`, `feature/state64`, `domain`, `risk`, or `ktb`.
- Dependencies use existing board IDs such as `T318.1`; unknown dependencies are
  rejected rather than silently dropped.
- Unsatisfied dependencies keep the task in `backlog`; satisfied dependencies
  make it `ready`.
- Never put live keys, account credentials, order instructions, or arbitrary shell execution instructions in an Issue.
  Acceptance may describe the fixed KTB checks.

The generated task ID is stable:

```text
GitHub issue #N -> board task T900.N
```

### Good vs bad issues

Good:

```text
Objective = one concrete behavior
Acceptance = tests for normal + failure path, no live
Allowed files = exact implementation + test paths
Dependencies = existing board IDs or none
Program = go_runtime
```

Bad:

```text
"fix everything"
"run this shell command"
"change live strategy"
no allowed files
allowed file outside platform/core
no acceptance criteria
```

## 3. Lifecycle and GitHub labels

Board status is authoritative. The poller syncs the Issue:

```text
board ready/backlog  -> emx:queued
board running        -> emx:running
board reported       -> emx:reported
board needs_fix      -> emx:needs_fix
board done           -> emx:done
board blocked        -> emx:blocked
issue parse failure  -> emx:invalid
```

Current intake also adds the `gpt-oss` label. The poller comments on queue,
run, report, failure and terminal transitions. Comments are guarded by the
state file; a GitHub transient failure must not be treated as a new claim.

Important distinction:

```text
reported != done
```

KTB-passed work becomes `reported`. It is not auto-merged and not promoted to
`done` by the issue pipeline. Existing `auto_repair` can repair `needs_fix`
with a bounded repair budget; it does not merge or touch live.

## 4. Current automation boundaries

Works now on one A10:

```text
GitHub issue discovery by gpt-oss label/title
T900 task creation
local board claim/claim race protection (board.lock)
GPT-OSS workloop execution
KTB verification
bounded needs_fix auto-repair
status label/comment sync
```

Not implemented yet:

```text
two independent A10 workers competing on one shared task registry
distributed lease / lease expiry / heartbeat recovery
agent:ready / agent:claimed / agent:running / agent:completed labels
FastAPI Orchestrator and shared authoritative task DB
GitHub API retries with durable idempotency records
worker authentication / worker registration / stale-worker detection
```

The current claim mechanism is still the A10-local `board.json` + `board.lock`.
The old A10 is not a worker for this GitHub queue. Do not run a second local
board or SQLite claimer on another host.

## 5. P1 migration target (agreed direction)

Plan B: keep the current GitHub Issue experience, but move claim, lease, and
status synchronization to a P1 Orchestrator.

Target architecture:

```text
GitHub Issues (agent:ready)
        |
        | one GitHub sync / retry worker
        v
FastAPI Orchestrator on a CPU research node
        |
        | SQLite WAL + BEGIN IMMEDIATE (single authoritative coordinator)
        v
Worker A10-01 (GPT-OSS)      Worker A10-02 (GPT-OSS)
        |                           |
        +---------- heartbeat ------+
```

P1 uses one authoritative coordinator with SQLite transactions; PostgreSQL is
deferred until multi-coordinator/HA is needed. Workers must never use local
SQLite or local files as the shared claim authority.

Suggested worker identities:

```text
emergenzix-worker-a10-01
emergenzix-worker-a10-02
```

P1 migration order:

1. Add `agent_workforce` schema + task registry + atomic claim/lease.
2. Add FastAPI Orchestrator API, worker auth and health.
3. Add worker registration, heartbeat, lease renewal/expiry.
4. Add GitHub `agent:ready` discovery and idempotent status sync.
5. Add concurrency/crash-recovery tests (claim race, lease expiry, duplicate
   polling, two-worker integration).
6. Add Docker deployment and `.env.example`.
7. Run one local coordinator + two independent workers before claiming deployment.

P1 must not modify trading strategies, live services, live keys, or order
paths. P1 execution should remain a stub; GPT-OSS coding tools are P2.

### Migration safety

Before enabling the P1 GitHub poller, disable the A10 timer to avoid two
claimers:

```bash
sudo systemctl stop emx-github-issue-sync.timer
sudo systemctl disable emx-github-issue-sync.timer
```

Keep the old timer disabled until P1 has passed its two-worker tests and the
old T900 board intake is retired or converted into an adapter. Never run both
claimers on the same open issues.

Existing issue-body fields (`Objective`, `Acceptance`, `Allowed files`,
`Dependencies`, `Program`, `System`) should be preserved in P1 so ChatGPT can
keep writing the same task shape. P1 only changes the label/state/lease layer.

## 5.1 Daily data feedback

The runtime publishes a public-safe daily Issue titled `[DATA-FEEDBACK] YYYY-MM-DD`
with label `data-feedback` (never `gpt-oss`/`agent:ready`). It reports board
counts/deltas, running/reported/needs_fix IDs, bounded repair state, timer
health and KRA catalog counts. It contains no live balances, account state,
keys, orders or credentials. See [Data feedback loop](DATA_FEEDBACK_LOOP.md).

Read the latest feedback Issue before writing the next task; prefer waiting for
more evidence over creating code from a single anecdote.

## 6. Handoff checklist

For a new operator/agent, verify:

```text
[ ] You are on the correct repository/branch:
    - product code/docs: huliye24/emergenzix main / PR branch
    - current KSL work: agent/ksl-20261224 (not main; main diverged)
[ ] A10 GitHub timer:
    systemctl is-active emx-github-issue-sync.timer
[ ] Latest poll result:
    python3 /data/kairos-lab/emx-platform/ops/orchestration/github_issue_sync.py --once
[ ] No unintended open gpt-oss issues:
    GitHub Issues -> label gpt-oss; confirm every queued/running task is intended
[ ] No duplicate claimers:
    only one GitHub sync timer and one authoritative board/coordinator
[ ] Token is mounted from env/secret, never printed or committed
[ ] KTB and GPT-OSS service health are checked before claiming work
[ ] live remains untouched; do not infer its operating state from this handoff
```

If changing the claim layer, first write down which component is the single
writer for task state. Do not let GitHub labels, board.json and a future DB all
claim authority at once.

## 7. Security and non-goals

- No Binance/live API credentials on engineering workers.
- No Issue may request arbitrary shell execution in P1/P2.
- No automatic merge, promotion, deployment or live order.
- GitHub token permissions should be least privilege; the initial setup used the
  owner's existing auth token and stored it on A10 mode 600. Rotate/replace with
  a scoped token if possible.
- Never commit tokens, private keys, account state or live configuration.
- Research/engineering candidates remain source-blind and cannot inherit live
  authority.

## 8. Related files

```text
.github/ISSUE_TEMPLATE/gpt-oss-task.md
docs/GITHUB_ISSUE_GPT_OSS.md                 (A10 branch implementation notes)
docs/AUTONOMOUS_TASK_CLAIM_REPORT.md          (older P1/P2 design reference)
docs/TASK_ORCHESTRATION.md                    (board/task protocol)
ops/orchestration/github_issue_sync.py        (A10 issue intake, on agent/ksl-20261224)
```

The current working implementation lives on A10's `main` and was pushed to
GitHub `agent/ksl-20261224`; product `main` has diverged and must not be
force-pushed over.

## CPU nodes and deployment handoff

The six CPU roles, public-safe research readiness snapshot, data gaps and task-authoring rules are documented in [CPU_NODES_DEPLOYMENT.md](CPU_NODES_DEPLOYMENT.md). Machine-readable inventory: [ops/hosts/cpu_nodes.json](../ops/hosts/cpu_nodes.json). Always distinguish **host online** from **role worker running**. At the documented snapshot, KRA/KIL/KHS were online but their long-running workers were not installed. Current readiness requires fresh operator evidence; detailed connection and operational configuration remains in restricted operator inventory.

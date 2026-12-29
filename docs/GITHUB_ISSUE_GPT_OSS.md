# GitHub Issues -> GPT-OSS Task Pipeline

Status: implemented 2026-12-24. This turns ChatGPT-written issues into the
existing board/auto_claim/workloop/KTB path; no new task cards are required
for each issue.

## Issue contract

Write an issue with title prefix `[GPT-OSS]` or label `gpt-oss`. The issue body
should contain:

```markdown
## Objective
one concrete task; no live keys/orders/mutations

## Acceptance
concrete behavior; KTB runs go test ./... and go vet ./...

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

The template is `.github/ISSUE_TEMPLATE/gpt-oss-task.md`.

## Quant-model-first task admission

GPT-OSS issues are bounded implementation work, not a substitute for research design. Each task must produce a named data/model/evidence artifact or the smallest necessary infrastructure for one. It must identify its research purpose, exact allowed files, acceptance evidence, dependencies and prohibited actions.

- Do not ask GPT-OSS to invent Jiangliu equations, state thresholds, Bull/Bear semantics or trading rules. Those must come from a reviewed mathematical and empirical contract.
- The Jiangliu research sequence is MATLAB mathematical specification → independent Python experiments → Go implementation/parity after validation. The current Go-only intake must not be misused to pretend MATLAB/Python research has already happened.
- Keep tasks staged when their research or queue dependencies are not satisfied. A GitHub issue, queue label or passing synthetic test is not proof of a completed model or market alpha.
- Prefer reuse of existing RDAP/KIL/KTB/KRA/RHEO, data stores, schedulers and Go packages over new parallel infrastructure.
- See [Quant Model First Doctrine](QUANT_MODEL_FIRST_DOCTRINE.md) for the research lifecycle and promotion gates.

## Mapping

```text
GitHub issue #N -> board task T900.N -> auto_claim -> worktree v1-t900.n
                 -> GPT-OSS workloop -> KTB -> reported/needs_fix
```

- Issue parsing requires Objective, Acceptance, and Allowed files.
- Allowed files must be under `platform/core/`; paths containing `live` or
  `secret` are rejected; absolute/`..` paths are rejected.
- Only `program=go_runtime` is accepted initially.
- Dependencies are existing board task IDs; unsatisfied dependencies keep the
  task `backlog`.
- The poller labels the issue `gpt-oss` and `emx:queued`, then syncs
  `emx:running`, `emx:reported`, `emx:needs_fix`, `emx:done`/`emx:blocked`
  from the board and comments on status changes.
- No automatic merge, no done promotion, no live authority. Existing KTB and
  repair limits remain in force.

## Script and credentials

```text
ops/orchestration/github_issue_sync.py
/home/ubuntu/.config/emx/github.env   (mode 600, never in git)
```

`GITHUB_TOKEN` must have issue read/write and repository read; the initial
setup used the owner's existing GitHub auth token. Token values are never
printed or committed.

## Systemd

```text
emx-github-issue-sync.service
emx-github-issue-sync.timer   (poll every 60s)
```

## KSL branch

A10 KSL `main` was pushed to `agent/ksl-20261224` because GitHub `main` had
diverged; the poller executes tasks from the A10 board checkout, not from
GitHub `main`.

## Handoff

Current operator handoff and exact issue rules: [AGENT_WORKFORCE_HANDOFF.md](AGENT_WORKFORCE_HANDOFF.md).
The current pipeline is single-A10; P1 distributed worker/lease is not implemented yet.

Data feedback for planning: [DATA_FEEDBACK_LOOP.md](DATA_FEEDBACK_LOOP.md). Daily public-safe feedback Issues use `data-feedback` (not executable).

# Multi-Agent Claude Code Operations

Updated 2026-12-20.

## Cloud node

All coding agents run on the GPU/paper node `kairos-r1` (`43.193.10.182`),
never on the CPU live host.

```text
Platform repo:
  /data/kairos-lab/emx-platform

Worktrees:
  /data/kairos-lab/emx-work/agent-a    branch agent/a-t4b
  /data/kairos-lab/emx-work/agent-b    branch agent/b-game-sim
  /data/kairos-lab/emx-work/verifier   branch agent/c-verify
```

The old paper repo `/data/kairos-lab/emx-dev` is not the platform repo and must
not be used for platform work by these worktrees.

## Claude Code profiles

| Launcher | Model/API | Tools | Intended use |
|---|---|---|---|
| `claude` | cloud DeepSeek API (`deepseek-flash` family) | yes | implementation |
| `emx-claude <worktree>` | cloud DeepSeek API | yes | implementation in a worktree |
| `claude-r1` / `emx-claude-r1 <worktree>` | local vLLM `deepseek-r1-32b-awq` at `127.0.0.1:8100` | no reliable tool calls | reasoning/review only |

R1's Anthropic-compatible endpoint is:

```text
http://127.0.0.1:8100/v1/messages
model: deepseek-r1-32b-awq
```

The local R1 profile was tested with Claude Code: it returns text but does not
reliably invoke Read/Write/Bash tools. Therefore **do not use R1 as the
implementation model**. Use the cloud profile for editing and tests; use R1
only when a human/architect provides the code context and asks for reasoning.

The cloud DeepSeek `/models` endpoint currently exposes:

```text
deepseek-flash
deepseek-v4-pro
```

There is no cloud R1 model listed; do not claim that this configuration is
"R1 coding".

## Start an agent

Interactive coding agent:

```bash
/home/ubuntu/bin/emx-claude /data/kairos-lab/emx-work/agent-a
```

Non-interactive bounded task:

```bash
/home/ubuntu/bin/emx-claude /data/kairos-lab/emx-work/agent-a \
  -p "Implement <task card>. Run go test ./... and report changed files."
```

R1 review only (no repository editing expectation):

```bash
/home/ubuntu/bin/emx-claude-r1 /data/kairos-lab/emx-work/verifier \
  -p "Review the following diff: <paste diff>"
```

## Ownership rules

- One worktree and one branch per agent.
- One writer per package at a time.
- `platform/core/risk`, `ledger`, `state64` contracts are single-writer.
- Independent tasks may run concurrently: historical data adapter, game
  simulator, verification tests.
- No agent may touch CPU live, live API keys, or `emx-*live*` services.
- No agent may merge or deploy; the architect reviews the diff and runs tests.
- Independent verifier must not be the implementer of the same task.

## Required acceptance by the architect

- `git diff` reviewed.
- `gofmt -l` clean.
- `go test ./...` actually executed.
- `go vet ./...` clean.
- No secrets or live credentials in diff.
- Task acceptance criteria met.
- Commit made by the architect after review.

## Current status

```text
T1  Go core domain/risk/strategy      implemented
T2  ledger + tranche invariants       implemented
T3  State64 feature                   implemented
T4  historical replay core            implemented (single-symbol, synthetic tests)

Next:
  T4b real historical data loader / manifest
  T4c BTC/ETH shared-risk portfolio gate
  T5  run current State64 ladder and record historical failure
```

No live or paper process was changed by this configuration.

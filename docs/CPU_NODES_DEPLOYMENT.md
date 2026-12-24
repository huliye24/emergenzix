# CPU Nodes — Configuration, Deployment and Parameters

Status: handoff snapshot **2026-12-24T20:39Z**. Machine-readable companion:
[`ops/hosts/cpu_nodes.json`](../ops/hosts/cpu_nodes.json).

This document is for agents (including DOT/GPT-OSS task writers) and operators.
It records the six CPU hosts, their real running services, configuration paths,
parameters, health commands, data gaps and safe task-writing rules.

**No secret value belongs here.** Never copy SSH private keys, GitHub tokens,
exchange keys, live env files, account state or order data into this repo or
into a GitHub Issue.

## 1. Host map

| Alias | Role | Public IP | Private IP | OS | vCPU / RAM | Data disk |
|---|---|---|---:|---|---|---:|
| `moodify-cpu` | Emergenzix live control plane | 52.83.234.254 | 172.31.43.176 | Ubuntu 24.04.4 | 8 / 31.5 GB | root 290G (78% used) |
| `kairos-testbed-01` | KTB independent verification | 43.193.7.143 | 172.31.8.166 | Ubuntu 24.04.5 | 16 / 63.3 GB | `/data` 984G (1% used) |
| `kairos-arena-01` | KRA game simulator | 52.83.157.95 | 172.31.22.146 | Ubuntu 24.04.5 | 16 / 63.3 GB | `/data` 984G (1% used) |
| `kairos-kil-01` | KIL improvement loop | 68.79.15.191 | 172.31.18.236 | Ubuntu 24.04.5 | 16 / 63.3 GB | `/data` 984G (1% used) |
| `kairos-history-01` | KHS historical simulator | 43.192.2.119 | 172.31.1.177 | Ubuntu 24.04.5 | 16 / 63.3 GB | `/data` 984G (1% used) |
| `kairos-paper-01` | Kairos Paper forward engine | 52.83.254.82 | 172.31.0.45 | Ubuntu 24.04.5 | 16 / 63.3 GB | `/data` 984G (1% used) |

All nodes run Go 1.22.2 and Python 3.12.3. SSH aliases live in the operator's
local `~/.ssh/config`; private keys are never committed. Direct public SSH works
when the operator's VPN is off; A10/jump access is a separate operator path.

## 2. What is actually running

This distinction matters: **the host being online is not the same as its role
worker running**.

### moodify-cpu (live)

```text
emx-state64-live.service       active (dynamic risk state; owner-gated)
emx-state64-dryrun.service     active (no orders)
emx-model-watch.service        active
mihomo.service                 active
emergenzix-ai-analysis.service active
emergenzix-eth-research-view.service active
timers: emx-method-context, emx-state64-monitor,
        emergenzix-ai-research-report, emergenzix-research-cpu
```

Do not modify live services, keys, orders or risk state from research tasks.
Live state is dynamic; read it read-only with the configured scripts and never
publish balances or keys to GitHub.

### kairos-testbed-01 (KTB)

```text
ktb-scheduler.service          active
```

KTB runs independent verification; the model cannot self-approve its own
results. KTB receipts live on the host under `/data/kairos-testbed`.

### kairos-paper-01 (Paper)

```text
emx-paper-forward.service      active (paper only)
mihomo.service                 active
```

Paper uses public 1m klines, no exchange API key and no live orders. State and
report paths:

```text
/data/kairos-lab/paper-go/state/paper-state.json
/data/kairos-lab/paper-go/reports/paper-latest.json
/data/kairos-lab/paper-go-src
```

Static parameters: 10 baseline accounts + 3 system/shadow accounts; five
research symbols; 0.05% fee per side; 0.02% slippage. Campaign cycles and feed
errors are dynamic; the latest report is authoritative.

### kairos-arena-01 (KRA)

```text
role service:       none installed
entrypoint:         /home/ubuntu/bin/emx-game-run
```

The game simulator is currently a deterministic CLI runner, not a systemd
worker. T96.4's long-running Arena worker is not installed. Available inputs:

```text
/data/kairos-lab/arena/inputs/kra_live_strategy_snapshot_20261223.json
/data/kairos-lab/arena/inputs/kra_existing_theory_strategy_catalog_20261223.json
```

Smoke command:

```bash
/home/ubuntu/bin/emx-game-run /data/kairos-lab/arena/runs/smoke-seed1 1 60 120
```

Do not describe KRA as continuously running until T96.4 is installed and
verified.

### kairos-kil-01 (KIL)

```text
role service:       none installed
queue/state/evidence: /data/kairos-lab/kil/{queue,state,evidence}
```

README status: T101.2–T101.7 daily Improver/Verifier services are not installed;
current queue/state/evidence are empty. KIL must not self-approve; ARCH/owner
remains the acceptor and live is a separate owner gate.

### kairos-history-01 (KHS)

```text
role service:       none installed
root:               /data/kairos-lab/history
```

The standalone `emx-history` worker is pending T131.2–T131.8 / T132.9–T132.10.
The node is data-ready only for:

```text
BTC 1h / 4h / 1d snapshots
state64 cache: BTC 4h/1d and ETH 4h/1d
```

Missing inputs include ETH 1h/15m, funding, open interest, trades and orderbook.
Do not fabricate them or substitute BTC/4h data. Do not claim migration complete
until the worker is implemented, verified and independently accepted.

## 3. Parameters and configuration boundaries

### Live risk parameters (static contract; state is dynamic)

```text
symbols: BTCUSDT, ETHUSDT
max_tranches: 1
tranche_risk_usdt: 5
loss_limit_usdt: 6.9
hard_loss_limit_usdt: 7.45
add_states: []
owner gate: manual
```

Live env and state paths are operator-only; never copy their contents into a
task or issue. Live remains sensitive to owner-approved risk envelopes and
current state.

### Paper parameters

```text
paper only, public 1m klines
10 baseline accounts + 3 system/shadow accounts
fees 0.05% per side
slippage 0.02%
5 research symbols: AMDUSDT, BTCUSDT, ETHUSDT, STXXUSDT, WDCUSDT
```

### KRA/KIL/KHS parameters

```text
KRA runner default: seed=1, steps=60, period=120; live_trading=false
KIL queue/state/worktrees/evidence: /data/kairos-lab/kil/*
KHS inputs are read-only; missing data stays UNKNOWN
```

## 4. Health and verification commands

```bash
# basic host
hostname; date -u; uptime; free -m; df -h /; df -h /data

# failed/running services
systemctl --failed --no-pager
systemctl list-units --type=service --state=running --no-pager \
  | grep -Ei 'emx|ksl|ktb|kra|kil|paper|history|mihomo'

# timers
systemctl list-timers --all --no-pager \
  | grep -Ei 'emx|ksl|ktb|kra|kil|paper|history'

# KRA smoke (one-shot only)
/home/ubuntu/bin/emx-game-run /data/kairos-lab/arena/runs/smoke-seed1 1 60 120

# KHS input hashes (read-only)
cat /data/kairos-lab/history/state/inputs-sha256.txt

# Paper latest (read-only; dynamic)
cat /data/kairos-lab/paper-go/reports/paper-latest.json
```

## 5. How DOT should write tasks

Current intake (do not mistake it for the future P1 orchestrator):

```text
repo: huliye24/emergenzix
issue title: [GPT-OSS] <task>
or label: gpt-oss
```

Required body sections:

```markdown
## Objective
## Acceptance
## Allowed files
## Dependencies
## Program
## System
```

Rules enforced by the current intake:

```text
Objective, Acceptance, Allowed files are mandatory
Allowed files must be under platform/core/
Program: go_runtime
System: strategy | historical | paper | feature/state64 | domain | risk | ktb
Dependencies: existing board IDs, or none
No live key/account/order/service mutation in an Issue
No arbitrary shell commands in an Issue
No agent:ready label yet; P1 orchestrator/lease is not implemented
```

The current issue template is being added in
[`docs/AGENT_WORKFORCE_HANDOFF.md`](AGENT_WORKFORCE_HANDOFF.md) /
`.github/ISSUE_TEMPLATE/gpt-oss-task.md` in its PR. Use the exact sections and
keep tasks small, testable and evidence-backed.

Good task examples:

- implement one pure Go validator/manifest audit with table-driven tests;
- add one exact-tree KTB receipt check with missing/stale/scope failure cases;
- add one KHS data capability audit that reports UNKNOWN rather than substituting.

Bad task examples:

- “make live trade again”;
- “fix all CPU nodes” without a bounded acceptance;
- “use ETH 15m data” when the data is missing;
- tasks that read private keys, live state or account credentials;
- tasks without allowed files or acceptance.

## 6. Current known gaps (as of snapshot)

```text
KRA: long-running worker T96.4 not installed
KIL: T101.2-T101.7 daily worker not installed; queue/state empty
KHS: emx-history worker pending T131.2-T131.8/T132.9/T132.10
KHS: ETH 1h/15m, funding, OI, trades, orderbook missing
P1: distributed orchestrator/lease not implemented; current intake is single-A10 gpt-oss
Live: owner-gated; dynamic state must never be copied to GitHub
```

Until those are implemented, describe the node as **online/idle**, not
“running the role”.

# KSL / KRA Naming and Integration Contract

Status: naming contract, 2026-12-22. This is the canonical name map for the
research → historical → paper → owner gate → live → feedback system.

## Canonical names

| Short name | Full name | Role | Host / system |
|---|---|---|---|
| **KSL** | Kairos Strategy Loop | Whole four-system strategy lifecycle and feedback loop | Not a host; spans KRA, KTB, Kairos Paper and Emergenzix |
| **KRA** | Kairos Research Arena | Trading Game Simulator, population/opponent runs, game evidence | `kairos-arena-01` |
| **KTB** | Kairos Testbed | Independent tests, soak and heavy test lease | `kairos-testbed-01` |
| **KIL** | Kairos Improvement Loop | Daily bounded micro-improvements with Improver/Verifier agents | `kairos-kil-01` |
| **Kairos Paper** | Kairos Paper | Forward paper validation, virtual funds, drift observation | `kairos-paper-01` |
| **Emergenzix** | Emergenzix | Owner-authorized live trading system | CPU live host |

KSL is the umbrella. KRA is a subsystem, not a synonym for KSL and not live.
KTB is a testbed, not a strategy runtime. KIL is the daily micro-improvement
loop; it may propose and verify changes but cannot self-approve, merge or touch
live. Existing names KTB, Kairos Paper and Emergenzix remain unchanged.

## Loop

```text
KRA (Trading Game Simulator)
        ↓ candidates, opponents, negative results
Historical Simulator
        ↓ same-environment OOS, costs, no-lookahead
Kairos Paper
        ↓ independent forward evidence and drift
owner gate (T94/T95/T97, T5.4)
        ↓ exact version, scope, expiry, rollback
Emergenzix live
        ↓ owner-approved, redacted facts
KRA + research feedback
        ↺
```

KSL may generate candidates, evidence and owner-review packages. It does not
automatically promote a strategy, change the live version, read live keys or
place live orders. A strategy score, game result or paper result never
authorizes an order.

## Integration boundaries

```text
KRA -> historical    immutable game result/manifest/evidence hash
historical -> paper  frozen OOS evidence and cost/risk versions
paper -> owner gate  forward evidence, drift and gaps
live -> research     only redacted, owner-authorized, version-pinned receipts
```

- **KRA** runs only the Trading Game Simulator. It must not run KTB heavy tests,
  read live keys, hold live positions or modify live services.
- **KTB** remains a testbed. KTB heavy jobs use their own lease; KRA is not a
  second KTB.
- **Kairos Paper** never inherits live positions.
- **Emergenzix live** is changed only by the owner's explicit version-scoped
  approval and manual cutover. Research code has no live mutation path.
- KRA and KTB may share frozen artifacts read-only after hash verification, but
  they do not share writable state or accounts.

## Host map

```text
KRA   kairos-arena-01     CPU-only game/arena node (16 vCPU, 61 GiB, /data 984G)
KTB   kairos-testbed-01   testbed and heavy test lease
KIL   kairos-kil-01       CPU-only KIL scheduler/agent/worktree node (16 vCPU, 61 GiB, /data 984G)
KHS   kairos-history-01   CPU-only historical simulator node (16 vCPU, 61 GiB, /data 984G)
Kairos Paper  kairos-paper-01   CPU-only paper node (16 vCPU, 61 GiB, /data 984G)

GPU nodes run GPT-OSS-20B TP=2 only; CPU nodes run live/KTB/KRA/KIL/KHS/Paper. Current EIPs: see [CLOUD_HOSTS.md](CLOUD_HOSTS.md); model cluster: [GPT_OSS_CLUSTER.md](GPT_OSS_CLUSTER.md).
Emergenzix    moodify-cpu live control plane (untouched by research)
```

KRA/KIL access details and SSH aliases are maintained in the handover/server docs;
this file records the role boundary, not credentials.

## Current implementation status

As of 2026-12-22:

- `kairos-arena-01` is provisioned and deployed with the repository at
  `/data/kairos-lab/emx-platform`, workspace `/data/kairos-lab/arena`, Go 1.22.2
  and Python 3.12.
- `emx-game-run` runs the deterministic consensus-game CLI.
- A bounded 1,000,000-seed × 600-step game sweep was started in 16 shards with
  output under `/data/kairos-lab/arena/evidence`.
- The running KRA CLI is **not yet** the T96.4 long-running Arena worker; it has
  no production queue/heartbeat/systemd lifecycle yet. T96.4, T96.7 and T96.8
  remain the worker/isolation/owner-runbook chain.
- `kairos-paper-01` is provisioned for Kairos Paper on 2026-12-23; Paper was migrated from `kairos-r1` and A10 Paper is disabled; no live keys/orders.
- `kairos-history-01` is provisioned for KHS on 2026-12-23 with the repository, Go 1.22.2 and read-only BTC/ETH snapshots; standalone `emx-history` worker remains pending T131.2+.
- `kairos-kil-01` is provisioned as the KIL host with the repository at
  `/data/kairos-lab/emx-platform` and workspace `/data/kairos-lab/kil`
  (queue/state/worktrees/evidence/logs). Go 1.22.2 and Python 3.12 are installed.
  T101.1 is ready; T101.2–T101.7 are backlog. The daily KIL systemd loop is not
  installed or enabled yet.
- The T93–T97 strategy chain is not complete. KSL does not yet automatically
  produce a live-approved strategy. T5.4/T7.1 and the live gates remain open.
- KRA and KIL are separate CPU nodes. KIL does not run KTB heavy tests, does not
  read live keys and does not modify `emx-state64-live.service`.

## Naming rules

1. Use **KSL** for the overall loop, not for a single process or host.
2. Use **KRA** for the Trading Game Simulator and its `kairos-arena-01` node.
3. Use **KTB** only for the independent testbed.
4. Use **Kairos Paper** for paper forward; use **Emergenzix** only for live.
5. Use **KIL** only for the daily micro-improvement loop; Improver and Verifier
   are separate agent roles, never one self-approving actor.
6. Do not call the Arena node "live", "KTB2", or "Emergenzix game".
7. Prefix new KSL/KRA/KIL identifiers with `KSL`/`KRA`/`KIL` in prose and evidence metadata;
   code identifiers follow each task card's required prefix.

## Related documents

- [T93 · Horizon search](T93_HORIZON_SEARCH.md)
- [T94 · Closed-loop strategy production](T94_CLOSED_LOOP_STRATEGY.md)
- [T95 · Owner-approved live graduation](T95_LIVE_GRADUATION.md)
- [T96 · Isolated runtime fabric](T96_RUNTIME_FABRIC.md)
- [T97 · First live pilot](T97_FIRST_LIVE_PILOT.md)
- [T98 · KSL production operations](T98_KSL_PRODUCTION_OPERATIONS.md)
- [T99 · KSL portfolio rollout](T99_KSL_PORTFOLIO_ROLLOUT.md)
- [T100 · KSL v1.0 release](T100_KSL_V1_RELEASE.md)
- [T101 · KIL improvement loop](T101_KSL_IMPROVEMENT_LOOP.md)
- [T102 · KSL daily operations](T102_KSL_DAILY_OPERATIONS.md)
- [T103 · KSL duty activation](T103_KSL_DUTY_ACTIVATION.md)
- [T156 · nightly development](T156_NIGHT_DEVELOPMENT.md)
- [T157 · nightly development 2](T157_NIGHT_DEVELOPMENT_2.md)
- [T158 · night operations](T158_NIGHT_OPERATIONS.md)
- [T235 · horizontal tech research](T235_HORIZONTAL_TECH_RESEARCH.md)
- [T236 · horizontal tech research 2](T236_HORIZONTAL_TECH_RESEARCH_2.md)
- [T237 · horizontal tech research 3](T237_HORIZONTAL_TECH_RESEARCH_3.md)
- [T238 · deep detail optimization](T238_DEEP_DETAIL_OPTIMIZATION.md)
- [T239 · deep detail optimization 2](T239_DEEP_DETAIL_OPTIMIZATION_2.md)
- [T240 · deep detail optimization 3](T240_DEEP_DETAIL_OPTIMIZATION_3.md)
- [T241 · deep detail optimization 4](T241_DEEP_DETAIL_OPTIMIZATION_4.md)
- [T242 · deep detail optimization 5](T242_DEEP_DETAIL_OPTIMIZATION_5.md)
- [T243 · KOS optimal stopping](T243_OPTIMAL_STOPPING_37.md)
- [T244 · KOS rule systems](T244_KOS_RULE_SYSTEMS.md)
- [T245 · KOS advanced rules](T245_KOS_ADVANCED_RULES.md)
- [T246 · horizontal tech research 4](T246_HORIZONTAL_TECH_RESEARCH_4.md)
- [T247 · horizontal tech research 5](T247_HORIZONTAL_TECH_RESEARCH_5.md)
- [T248 · horizontal tech research 6](T248_HORIZONTAL_TECH_RESEARCH_6.md)
- [T249 · causal and experimental validity](T249_CAUSAL_EXPERIMENTAL_VALIDITY.md)
- [T250 · daily operations and maintenance](T250_DAILY_OPERATIONS.md)
- [T251 · weekly/monthly operations](T251_WEEKLY_MONTHLY_OPERATIONS.md)
- [T252 · vertical architecture progression](T252_VERTICAL_ARCHITECTURE.md)
- [T253 · vertical deployment and recovery](T253_VERTICAL_DEPLOYMENT_RECOVERY.md)
- [T254 · vertical strategy lifecycle](T254_VERTICAL_LIFECYCLE.md)
- [T255 · vertical KOS decision runtime](T255_VERTICAL_KOS_RUNTIME.md)
- [T256 · vertical risk and execution](T256_VERTICAL_RISK_EXECUTION.md)
- [T257 · engineering data foundation](T257_ENGINEERING_DATA_FOUNDATION.md)
- [T258 · engineering data acquisition](T258_ENGINEERING_DATA_ACQUISITION.md)
- [T259 · engineering features](T259_ENGINEERING_FEATURES.md)
- [T92 · Multi-timeframe timing](T92_MULTITIMEFRAME_TIMING.md)
- [Kairos Testbed](KAIROS_TESTBED.md)

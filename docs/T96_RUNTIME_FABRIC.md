# T96 · Isolated Four-Host Research Runtime Fabric

Status: architecture proposal, 2026-12-22. T96 is the operational layer below T93-T95.
It defines how the four systems run on separate hosts without sharing live authority.


Naming: this document is part of **KSL (Kairos Strategy Loop)**; the Arena CPU subsystem is **KRA (Kairos Research Arena)**. See [KSL naming](KSL_NAMING.md).

## Host roles

| Role | Host | Runs | Must not run |
|---|---|---|---|
| CPU_LIVE | `moodify-cpu` | owner-authorized Emergenzix live services | paper, game, history, research workers, model tasks |
| KAIROS_A10 | `kairos-r1` | Kairos Paper forward, GLM, research/dev orchestration | CPU live or unapproved strategy cutover |
| KTB_CPU | `kairos-testbed-01` | KTB tests, soak, heavy test lease | live, unauthorized game/history production loads |
| ARENA_CPU | `kairos-arena-01` (provisioned 2026-12-22) | Trading Game Simulator, population/opponent batches | KTB heavy lease, Kairos live state, live keys |

The new Arena CPU is intentionally dedicated to the Trading Game Simulator. KTB
remains a testbed; the Arena host does not become a second KTB.

## Control/data plane

```text
frozen data/artifact manifest (read-only, hash-pinned)
        ↓
campaign request (stage, symbol, budget, host role, owner)
        ↓
lease/queue (single heavy slot; heartbeat + TTL)
        ↓
worker (Arena game / KTB historical / Kairos paper)
        ↓
immutable result + evidence hash
        ↓
T94/T95 research or owner-review package
```

No research host connects to live accounts or sends orders. Live facts enter
research only through T95.4's redacted, owner-authorized ingress. A research
job cannot request a `CPU_LIVE` lease.

## Lease and idempotency

Every campaign has an immutable ID, stage, host role, resource budget, owner,
TTL and heartbeat. A lease can be claimed once; renewal must bind the same
worker/campaign; completion/failure is idempotent. Expired heartbeats are
fail-closed. Heavy jobs are single-slot per host. No auto-retry storm and no
silent takeover of a job that may still be writing.

## Artifact and data isolation

Frozen manifests pin SHA-256, cutoff, symbol, version, schema and size. The
same environment means the same data/cost/risk manifest across game, historical
and paper arms. A missing or changed hash blocks the run. Read-only exchange of
artifacts is explicit; no live keys, accounts, sealed payloads or writable live
destinations are allowed.

## Failure handling

```text
split-brain / duplicate lease      -> reject, audit
stale heartbeat                    -> fail closed, require owner/lease recovery
missing/corrupt artifact           -> HOLD, no synthetic replacement
clock skew                         -> reject future data, record skew
host/partition failure             -> preserve partial evidence, no live switch
live-job attempt on research host  -> reject and audit
```

Restart must not double-count trades, duplicate evidence or rewrite a prior
decision. The audit ledger is append-only.

## Task map

```text
T96.1 host role and isolation manifest (ready)
T96.2 campaign lease and single heavy task
T96.3 frozen artifact/data manifest
T96.4 Arena CPU game worker
T96.5 KTB heavy-lease adapter
T96.6 Kairos Paper read-only bridge
T96.7 cross-host failure/isolation audit
T96.8 four-host runbook and owner dashboard (blocked)
```

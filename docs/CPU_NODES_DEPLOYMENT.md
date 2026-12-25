# CPU roles — Public research handoff

Historical snapshot: **2026-12-24T20:39Z**. Machine-readable summary:
[`ops/hosts/cpu_nodes.json`](../ops/hosts/cpu_nodes.json).

This handoff helps task authors route bounded offline research. It is not a
live health report, connection guide, or deployable inventory. Host addresses,
network topology, machine-specific aliases, access procedures, operational
filesystem paths, service unit names, credentials, and live operating
parameters belong in restricted operator-managed records, not the public
repository. No research task may access or mutate real trading systems.

## 1. Research role map

| Logical role | Approx. vCPU / RAM | Research readiness at snapshot |
|---|---:|---|
| Owner-controlled control plane | 8 / 32 GB | Excluded from research workloads |
| KTB | 16 / 64 GB | Independent verification scheduler reported active |
| KRA | 16 / 64 GB | Online/idle; deterministic CLI only |
| KIL | 16 / 64 GB | Online/idle; daily worker not installed |
| KHS | 16 / 64 GB | Online/idle; historical worker not installed |
| Paper | 16 / 64 GB | Paper forward worker reported active |

Research roles have approximately 1 TB of research storage per host. These
are planning figures from the snapshot; current availability and capacity
require fresh evidence.

## 2. Role boundaries and readiness

- **KTB:** independent verification on the exact candidate and cumulative
  integration tree. A model-generated receipt is not independent acceptance.
- **KRA:** deterministic offline game simulator; long-running Arena worker
  T96.4 was not installed. Keep seed, input manifest, run configuration, and
  results reproducible.
- **KIL:** daily Improver/Verifier tasks T101.2–T101.7 remain pending at the
  snapshot; queue/state/evidence were empty. ARCH/owner acceptance remains
  separate from implementation.
- **KHS:** historical worker pending T131.2–T131.8 / T132.9–T132.10.
  Available inputs at snapshot: BTC 1h/4h/1d snapshots, BTC and ETH 4h/1d
  State64 cache. Missing: ETH 1h/15m, funding, open interest, trades and
  order-book data. Missing inputs stay UNKNOWN; no fabricated or substituted
  data, no empirical claims until the data gate passes.
- **Paper:** public 1m candles; simulation only. Snapshot parameters: 10
  baseline and 3 system/shadow accounts, five research symbols, 5 basis points
  fee per side and 2 basis points slippage. Current feed errors, last bar and
  forward cycles require a fresh public-safe report.

A host being online does not prove its role worker is running or that a task
has been claimed. Status above is dated, not a current assertion.

## 3. Evidence and operational boundary

The operator's restricted inventory contains actual machine connection and
configuration information. Research task authors must not request or publish
it. For research readiness, use role-level health summaries, data capability
manifests and exact-tree KTB receipts. Report missing/stale evidence as
UNKNOWN. Never expose live parameters, accounts, keys, credentials or state,
and never change deployment or trading state from research tasks.

## 4. Task-authoring interface

The documented intake is the Issue → T900 → auto_claim → GPT-OSS → KTB path.
The distributed P1 orchestrator/lease was not implemented at the snapshot.
The authoritative current pattern is documented in
[Agent workforce handoff](AGENT_WORKFORCE_HANDOFF.md) and
the [GPT-OSS task template](../.github/ISSUE_TEMPLATE/gpt-oss-task.md).

An explicitly authorized executable task uses the `[GPT-OSS]` title prefix
or `gpt-oss` label. Required sections: Objective, Acceptance, Allowed files.
Recommended additional sections: Dependencies, Program, System. Allow only
specific files under `platform/core/`, with `go_runtime` and the applicable
research system (strategy, historical, paper, feature/state64, domain, risk or
ktb). Keep work independently testable, with exact scope and failure cases.
Do not use this handoff to infer new dispatch permissions.

Good examples are a pure Go validator with table-driven tests, a receipt
scope/identity audit, or a KHS capability audit that reports missing inputs.
Do not make live-trading, account, credential, deployment, or arbitrary shell
tasks. Do not bypass acceptance or reset repair limits.

## 5. Outstanding research gaps

KRA/KIL/KHS worker readiness, data completeness, and the distributed intake
contract remain unverified or pending as of the snapshot. Prioritize
existing evidence delivery and independent acceptance before adding workload.
Refer to [Data feedback loop](DATA_FEEDBACK_LOOP.md) for public-safe progress.

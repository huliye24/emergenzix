# KIL Daily Improvement Loop

Status: documented 2026-12-27. This doc outlines the tasks, data flows and safety
requirements for the daily improvement cycle that runs after the core
KSL features are deployed.

## 1. Scope and Objective

The KIL (Kairos Improvement Loop) is the *kaizen* layer that runs **daily** to
detect, evaluate and capture small, reversible improvements. The loop must
operate **without** touching production keys, placing live orders or
automatically deploying changes.

## 2. Target Tasks (T101.2–T101.7)

| ID | Goal | Dependencies | Existing Implementation | Gap / Evidence Needed |
|-----|------|--------------|--------------------------|------------------------|
| **T101.2** | Metric/​Baseline registry | None | `T101_KSL_IMPROVEMENT_LOOP.md` describes metrics | Need a persisted daily registry in a JSON/YAML file, and a routine to push
  it to the repo as a `T101-metrics` issue.
| **T101.3** | Two daily agent roles and queue | T101.1 | Defined in the doc above | Need a concrete queue data‑structure and lock‑free enqueue/dequeue
  logic.
| **T101.4** | Micro‑optimisation executor | T101.3 | Execution template exists | Concrete executor script `ops/kil/executor.sh` must be added.
| **T101.5** | Automated benchmark/regression gate | T101.4 | Benchmark harness referenced | Define the benchmark matrix and gate thresholds.
| **T101.6** | Independent verifier / anti‑self‑approval | T101.5 | Verifier idea exists | Implement verifier service that re‑runs tests against the
  proposed change.
| **T101.7** | Upgrade packet & approval queue | T101.6 | Upgrade packet draft | Define the packet format and notification mechanism.

## 3. Daily Loop Data Flow

```
[System] ->
  ├─ baseline registry (T101.2)
  ├─ CPU‑node stats
  ├─ data‑quality snapshot
  │
  └─ produce *Improvement Task* (micro‑change)

      ├─ automated executor (T101.4)
      ├─ benchmark/regression gate (T101.5)
      └─ verifier (T101.6)

          ├─ evidence (diff, logs, metrics)
          └─ verdict (accept / reject)

      └─ if accept → upgrade packet (T101.7)

```

## 4. Inputs

* **Baseline Registry** – one‑line JSON per metric with timestamp, value, unit.
* **CPU Node State** – snapshot from `os.cpu_count()` and `psutil` stats for
  each node.
* **Data‑Quality Report** – produced by the daily Data Feedback Loop.

## 5. Outputs

* **Improvement Issue** – GitHub issue containing:
  - target metric change and acceptance threshold
  - synthetic diff patch
  - pre‑/post‑run metrics
  - idempotency key (hash of target + timestamp)
* **Upgrade Ticket** – if approved.
* **Public‑Safe Evidence** – archived in the `meta/` directory.

## 6. Failure & Retry

| Scenario | Retry Strategy | Max Retries |
|----------|----------------|--------------|
| Executor crash | Restart executor with same input | 3 |
| Benchmark fail | Back‑off and re‑run with same data | 2 |
| Verifier rejects | Log cause, no further action | 0 |

#### Idempotency
The hash of the target metric name + proposed change + day timestamp is
stored in the issue label `kil‑idempotent`. Re‑processing the same combination
will detect the existing issue and skip.

## 7. Stopping Condition

*No viable improvement* – if the queue is empty and all metrics are within
acceptable thresholds for the day. The loop will sleep until the next calendar
day.

## 8. Safety Rules

* **Improver** cannot approve or merge its own change.
* **Verifier** must run independently, using the same baseline.
* No live keys, orders, or deployment commands are invoked.
* All evidence is public‑safe, see `docs/DATA_FEEDBACK_LOOP.md`.

## 9. Runbook

1. Start the executor at 02:00 UTC.
2. Pull the latest baseline registry and CPU stats.
3. Enqueue a micro‑change (e.g., reduce log level for a specific module).
4. Execute, benchmark, and verify.
5. Post evidence as a GitHub issue.
6. Wait for the verifier to post its verdict.
7. If accepted, create an upgrade ticket and notify the owner.

---

*Author: __[KTB]__ – last updated 2026‑12‑27*


## 10. RHEO pilot (2026-12-28, research-only)

[RHEO theory and experiment ledger](RHEO_THEORY.md) is the working research contract. Reuse existing T101/T102/T89; daily feedback at 00:10 UTC (08:10 UTC+8) is the evidence entry point. This is not a new timer, executor, production deployment, or a claim that the prior 02:00 UTC example is installed. Actual installed schedules remain authoritative.

1. Select the latest mature, authorized complete UTC day and record asset, venue, source, event/availability time, coverage, rights, version and raw digest; preserve zero versus missing, revisions and rejected rows. Missing real data -> HOLD.
2. Refine using KDR, register RDAP, archive KHAP, classify DNE; report real, simulated and synthetic separately. Freeze input and reproduce the baseline in KHS, then compare one preregistered hypothesis against identical time/cost controls. Keep negative results and no-trade cases.
3. At most **one smallest eligible research task per UTC day** in the pilot, reuse an existing issue first; no new development when review/repair backlog, incomplete data, repeated task, or absent new evidence. GPT-OSS only executes ordinary scoped tasks and returns receipts; no self-approval, closure, merge, or promotion. Existing two-attempt task-card repair cap takes precedence over generic retry examples above; after two failed repairs, manual/Codex candidate, never reset.
4. KTB independently tests original Acceptance and exact whitelist on candidate and latest cumulative tree; only authorized reviewer may merge/close after evidence. Separate real-data gate, code gate, and forward readiness. No runtime changes or trading permissions.
5. One logical daily ledger key: (UTC date, instrument/venue, frozen data version, experiment spec version). A repeated identical invocation reads prior receipt and produces no new logical task or result. Record monotonic start/finish, queue and compute time separately. The real one-day BTCUSDT USD-M ingestion→refinement→archive→twice reproducible replay→independent KTB pilot and idempotency counterexamples are still HOLD, not delivered by this documentation.
6. Every week compare same-spec baselines and verify archive restore. Output WAIT when nothing qualifies. Record explicit reason for stopped/failed/abstained. A candidate may not replace a baseline merely because it dominates a reused historical period.

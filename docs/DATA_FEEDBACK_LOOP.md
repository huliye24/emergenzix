# Data Feedback -> Repository Loop

Status: updated 2026-12-27. This is the feedback mechanism for GPT task planning, not an executable task or trading change.

## Principle

Do not keep changing code without evidence. Let the system run, then publish what actually happened into GitHub so GPT can read the evidence and propose the next smallest task.

```text
system runs -> board/repair/timer/KRA data -> daily Data Feedback Issue
          -> GPT reads feedback -> writes a precise gpt-oss task Issue
          -> claim/execute/KTB -> new feedback -> wait for next evidence
```

## Feedback content

The daily public‑safe GitHub issue contains:

- **Board status counts** and delta versus the previous report
- **Active running task IDs** and titles
- **Recent reported task IDs / titles**
- **Recent needs_fix IDs / titles**
- **Bounded repair state counts**
- **GPT‑OSS / proxy / GitHub‑sync / repair timer health**
- **KRA catalog counts** (theories / strategies / papers / methods)
- **Questions / next‑task inputs** derived from the board
- **Template reminder** for writing the next task
- **Node health**: CPU load, memory usage, disk I/O (redacted), node status flags
- **Batch collection stats**: number of data slices processed, sizes, completion percentage
- **Quality gap**: number of items failing validation checks, flags for low‑quality data
- **Refined batch**: results of any data enrichment or cleaning operations
- **Independent validation**: count of external validation jobs triggered and their pass/fail status
- **Archive status**: how many artifacts persisted to S3 / Glacier, deletion policy status
- **GPU experiment summary**: GPU utilization metrics, experiment run counts, error counts
- **Failed tasks**: list of tasks that failed and their failure reasons (public‑safe)
- **Report metadata**: statistical window, generation timestamp, data freshness, unknown items count

### Evidence‑based task suggestions

- Each **automatic task suggestion** is attached to a concrete evidence payload (e.g., a failed validation metric, a newly finished GPU experiment). The suggestion contains:
  - Source evidence reference
  - Expected data asset produced
  - Any dependencies and risk
  - Stop conditions if auto‑tasks would fail again
- If no new evidence is present, the report may contain *“No new tasks; continue data collection / wait”* and must not fabricate progress.
- Automatic suggestions should **not** be added when the system is full of queued tasks; they are only created when data is fresh and actionable.

## Public‑safe boundary

The repository is public. Feedback must not contain:

```text
live balances / equity / positions
account IDs, API keys, tokens, signatures
order IDs/intents, exchange credentials
private logs or secret‑bearing request payloads
```

It contains counts, task IDs, titles and service health only.

## Issue labels

```text
data‑feedback  = information only; not claimed by `auto_claim`
gpt‑oss        = executable task intake
```

Data Feedback Issues do NOT have `gpt‑oss` or `agent:ready`.

## Runtime

```text
script: ops/orchestration/feedback_to_github.py
service: emx‑data‑feedback.service
timer: emx‑data‑feedback.timer
schedule: daily 00:10 UTC
state: /data/kairos‑lab/emx‑work/github/feedback_state.json
token: /home/ubuntu/.config/emx/github.env (mode 600)
```

## Handoff rule

When GPT is unsure what to do next:

1. Read the latest `[DATA‑FEEDBACK]` Issue.
2. Check board deltas, repair state and timer health.
3. Prefer waiting for more data or writing one narrow evidence‑backed task.
4. Do not create a task from a single anecdote; preserve negative results.
5. Never put live account/key/order information into an Issue.


## RHEO research evidence extension (2026-12-28)

Reuse this report, not another scheduler. Link the frozen [RHEO research definition](RHEO_THEORY.md). A daily evidence record is keyed by UTC day, instrument/venue, source dataset+version, and experiment spec hash; repeated input should reference the same record. Publish only sanitized metadata and aggregate research already authorized for the repository; original market/experience data remains in rights-checked archives.

| Field group | Required evidence |
|---|---|
| Source identity | dataset ID/version, rights status, raw and normalized digest, event/available-at/cutoff, scope, units, UTC grid, complete/expected/missing/duplicate/revised counts |
| Data disposition | grade S/A/B/C/D with justification, real vs simulated vs synthetic, archive and restoration receipt or UNKNOWN |
| Research run | hypothesis/version, train/validation/test split & embargo, fixed baseline/cost, code head/tree, seed, exposure/no-trades/unknown, net P&L/drawdown/turnover/calibration and comparison coverage, negative findings |
| Timings | observed monotonic start/end per step, wall duration, queue wait separately, actual exit and execution reference; not estimated task counts as progress |
| Promotion | reported vs PR vs reviewed vs KTB on exact/latest cumulative tree vs merged vs real-data acceptance; distinguish all; HOLD reason and next smallest eligible action/WAIT |

Initial RHEO research E01–E05 method/status only is recorded; restricted-source derivative results are withheld pending documented sharing permission, and are not independent KTB evidence. PR #1141 is code candidate, #1139 has no verified cloud admission, true ETF AUM/L2 and real one-day USD-M pipeline are missing. Do not dispatch repeated cards or silently upgrade data grades. No changes to timers, workers, runtime, account, or trading permissions.

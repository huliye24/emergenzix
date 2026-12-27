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

# Data Feedback -> Repository Loop

Status: implemented 2026-12-24. This is feedback for GPT task planning, not an
executable task and not a trading change.

## Principle

Do not keep changing code without evidence. Let the system run, then publish
what actually happened into GitHub so GPT can read the evidence and propose the
next smallest task.

```text
system runs -> board/repair/timer/KRA data -> daily Data Feedback Issue
          -> GPT reads feedback -> writes a precise gpt-oss task Issue
          -> claim/execute/KTB -> new feedback -> wait for next evidence
```

## Feedback content

The daily public-safe Issue contains:

- board status counts and delta versus the previous report
- active running task IDs
- recent reported task IDs/titles
- recent needs_fix IDs/titles
- bounded repair state counts
- GPT-OSS/proxy/GitHub-sync/repair timer health
- KRA catalog counts (theories/strategies/papers/methods)
- questions/next-task inputs derived from the board
- template reminder for writing the next task

## Public-safe boundary

The repository is public. Feedback must not contain:

```text
live balances / equity / positions
account IDs, API keys, tokens, signatures
order IDs/intents, exchange credentials
private logs or secret-bearing request payloads
```

It contains counts, task IDs, titles and service health only.

## Issue labels

```text
data-feedback  = information only; not claimed by auto_claim
gpt-oss        = executable task intake
```

Data Feedback Issues do NOT have `gpt-oss` or `agent:ready`.

## Runtime

```text
script: ops/orchestration/feedback_to_github.py
service: emx-data-feedback.service
timer: emx-data-feedback.timer
schedule: daily 00:10 UTC
state: /data/kairos-lab/emx-work/github/feedback_state.json
token: /home/ubuntu/.config/emx/github.env (mode 600)
```

## Handoff rule

When GPT is unsure what to do next:

1. Read the latest `[DATA-FEEDBACK]` Issue.
2. Check board deltas, repair state and timer health.
3. Prefer waiting for more data or writing one narrow evidence-backed task.
4. Do not create a task from a single anecdote; preserve negative results.
5. Never put live account/key/order information into an Issue.

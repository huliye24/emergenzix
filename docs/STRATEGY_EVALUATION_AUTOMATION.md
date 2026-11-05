# Strategy evaluation automation

## Boundary

The evaluation worker turns one frozen strategy manifest into a detached,
durable five-experiment job. It automates evidence production; it does not
grant PAPER, TESTNET, LIVE, or automatic strategy-promotion permission.

The first version intentionally keeps a small boundary:

- exactly five registered stages in protocol order;
- one trusted operator-owned command per stage, executed without a shell;
- atomic `status.json` updates before and after every stage;
- fail closed when a command fails or a required artifact is missing;
- SHA-256 inventory for every required artifact;
- deterministic `report-input.json`, `decision.json`, and `report.md`;
- optional DeepSeek evidence narration after all deterministic work finishes.

## Five registered stages

1. `01-six-state`
2. `02-random-stress`
3. `03-path-distribution`
4. `04-overfitting-tribunal`
5. `05-execution-stress`

The manifest must contain all five in this order. This prevents a strategy
author from silently skipping an unfavorable laboratory.

## Detached submission

```bash
PYTHONPATH=backend python -m emergenzix_api.strategy_evaluation_cli submit \
  --manifest /opt/emergenzix/evaluations/manifests/example.json \
  --jobs-root /opt/emergenzix/evaluations/jobs \
  --with-ai-report
```

The command creates the job directory, starts an independent worker process,
prints the job ID, and returns immediately. The worker has no stdin and writes
only to the job directory, so an SSH session, Codex task, or browser does not
need to remain open.

Submission is FIFO and idempotent. A dispatcher holds one cross-process lock
and runs only the oldest queued job. Submitting an identical manifest reuses an
existing queued, running, or completed job. An intentional repeat requires
`--force-new`. Failed jobs remain immutable audit records and do not prevent
the dispatcher from continuing to the next queued strategy.

Status can be read without attaching to the worker:

```bash
PYTHONPATH=backend python -m emergenzix_api.strategy_evaluation_cli status \
  --job-dir /opt/emergenzix/evaluations/jobs/<job-id>
```

## Manifest contract

```json
{
  "schema_version": "emergenzix-strategy-evaluation/v1",
  "strategy_id": "example-strategy",
  "strategy_version": "1.0.0",
  "order_permission": false,
  "stages": [
    {
      "id": "01-six-state",
      "cwd": "/opt/emergenzix/research-runtime",
      "command": ["/usr/bin/python3", "ops/run_six_state.py", "--output", "{output_dir}"],
      "environment": {"PYTHONPATH": "backend"},
      "required_outputs": ["artifacts/result.json"],
      "report_pointers": ["/summary"]
    }
  ]
}
```

The example shows one stage; a valid manifest must contain all five. Supported
placeholders are exact argument values `{job_dir}`, `{stage_dir}`, and
`{output_dir}`. The last points to the not-yet-created `artifacts` child so
experiment runners can retain fail-if-exists behavior. Commands
are argument arrays and never pass through a shell. Only `PYTHONPATH` may be
specified in a manifest environment. Credentials must remain in the worker's
approved secret-file environment and must never appear in a manifest.

`report_pointers` is an optional bounded list of JSON pointers into the stage's
`result.json`. Only those values enter `report-input.json` and the optional
DeepSeek request. Raw paths, trades, logs, and large datasets remain local.

## Job assets

```text
<job-id>/
├── manifest.json
├── status.json
├── worker.log
├── stages/
│   ├── 01-six-state/
│   ├── 02-random-stress/
│   ├── 03-path-distribution/
│   ├── 04-overfitting-tribunal/
│   └── 05-execution-stress/
├── report-input.json
├── decision.json
├── ai-report.json        # only when the reporter succeeds
└── report.md
```

`decision.json` stops at `EVIDENCE_READY`. A separate, documented gate must
decide whether the strategy becomes eligible for additional research or PAPER
observation.

## DeepSeek role

DeepSeek receives only the bounded, hashed `report-input.json` after all five
stages complete. The existing read-only analyzer rejects sensitive fields and
forces every permission to false. If it is unconfigured, unavailable, returns
invalid JSON, or exceeds its time limit, the job still completes and produces
a deterministic template report with `report_status=UNAVAILABLE`.

This makes the workflow decision-de-AI: experiments, metrics, artifact hashes,
failure handling, and permission state do not depend on model output.

## Current limitation

This micro-task implements the durable worker and protocol. Existing research
runners still need thin adapters so every strategy can use the same five stage
commands without strategy-specific orchestration. Until those adapters are
registered, manifests remain trusted operator assets rather than public API
input.

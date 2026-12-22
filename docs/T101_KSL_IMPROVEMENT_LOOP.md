# T101 · KSL Continuous Improvement Loop (KIL)

Status: architecture proposal, 2026-12-22. After KSL features are complete, KIL
is the daily kaizen layer: small, measured, reversible improvements rather than
large rewrites. It never authorizes automatic live changes.

## Name and roles

```text
KIL = Kairos Improvement Loop
```

Two daily agents:

| Agent | Job | Must not do |
|---|---|---|
| **DIA-Improver** | Pick one queued micro-change, edit an isolated worktree, run local checks, submit before/after evidence | self-approve, merge, touch live, bundle refactors |
| **DIA-Verifier** | Independently rerun benchmark/tests, inspect diff and evidence, accept/reject | edit the same task, rely on proposer's run only, approve itself |

The same actor can never occupy both roles for one change. ARCH/owner remains the
acceptor; live changes require the separate T95/T100 owner gate.

## Kaizen contract

Each loop iteration:

```text
observe a baseline
  -> choose one objective and one primary metric
  -> make a bounded micro-change in a worktree
  -> KTB + test/vet + repeat benchmark
  -> independent DIA-Verifier audit
  -> eligible_for_review packet
  -> ARCH/owner accept or reject
  -> if accepted, update baseline and record learning
  -> rejected/failed result stays in the ledger
```

A micro-change must have one objective, a baseline, a target, a rollback plan,
a bounded diff and a locked input/environment. No mixed refactor, API/risk/live
boundary change, manual dataset swap, cherry-picked run or unbounded retry.
Examples of good changes: remove one allocation, tighten one error path, reduce
one benchmark's variance, simplify one redundant check, add one missing test.

## Feedback and baseline

The accepted improvement becomes the new baseline for the next loop. Both
positive and negative results are preserved. The queue has a WIP cap and a
per-module daily cap; the two agents cannot edit the same module concurrently.
Measurements use frozen inputs, same host/limits, repeated runs and guard metrics.

## Automatic upgrade boundary

KIL may automatically create/propose/implement/test/benchmark small research
changes and prepare an upgrade packet. It may not automatically merge, deploy,
read live keys, place orders or modify `emx-state64-live.service`. Research and
live lanes use different acceptance gates; live always needs owner approval.

## Task map

```text
T101.1 micro-change contract (ready)
T101.2 metric/baseline registry
T101.3 two daily agent roles and queue
T101.4 micro-optimization executor
T101.5 automated benchmark/regression gate
T101.6 independent verifier/anti-self-approval
T101.7 upgrade packet and approval queue
T101.8 daily runbook and owner board (blocked)
```

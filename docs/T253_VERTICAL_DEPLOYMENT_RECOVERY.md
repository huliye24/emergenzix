# T253 · Vertical Architecture 2: Host Deployment and Recovery

Status: architecture task chain, 2026-12-23.

## Chain

```text
KHS worker lifecycle
  -> Paper checkpoint/migration from A10 to CPU
  -> A10 model-only guard
  -> cross-host admission (KRA/KTB/KHS/Paper)
  -> Paper incident -> KIL -> KTB closure
  -> daily/weekly operations scorecard
  -> owner promotion package (blocked)
  -> migration/recovery runbook (blocked)
```

## Boundaries

- No host service stop/restart, no live key/account/order, no network from
  library code, no automatic merge or deployment.
- Paper migration requires drain + checkpoint + hash + restore verification;
  live positions/keys are never copied. Current T5.1 campaign must not be cut
  over mid-run.
- A10 model-only is verified read-only; no unrelated research process, Paper or
  history job on the GPU hosts.
- Scheduled/ready cards do not prove an installed timer or running service.
- Owner promotion remains manual and blocked by T252.7/T5.4/T100.8.

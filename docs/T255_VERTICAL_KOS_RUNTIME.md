# T255 · Vertical Architecture 4: KOS Decision Runtime

Status: architecture task chain, 2026-12-23.

## Chain

```text
KOS input envelope
  -> KOS decision envelope (continue/hold/commit/reject)
  -> immutable decision ledger and replay
  -> rule evaluation harness across Secretary/Bandit/SPRT/CUSUM/Multiple/VOI
  -> adapters into KSL/KRA/KIL/Paper
  -> adversarial/anti-gaming pressure
  -> owner read-only report
  -> KOS runbook (blocked)
```

## Boundaries

- Rules and thresholds are pre-registered; failed arms and negative results are
  retained. No rule shopping, post-hoc threshold changes or hidden fallback.
- KOS recommendations stay research-only. KOS cannot bypass tests, risk checks,
  owner approval or authorize live orders.
- Decision ledger is immutable and replayable; stale decisions and live
  capability are rejected.
- KOS runbook/promotion stays blocked by T252.7/T5.4/T100.8.

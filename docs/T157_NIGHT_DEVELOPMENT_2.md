# T157 · Night Development Batch 2

Status: task batch, 2026-12-22. Night-safe, no-dependency micro-development tasks
for GPT-OSS/auto-claim. No real-time long tests, no live authority.

## Cards

```text
T157.1 KSL ledger concurrent append / duplicate receipt
T157.2 KIL Improver/Verifier same-module race
T157.3 KRA game batch checkpoint resume
T157.4 KSL owner approval digest/expiry race
T157.5 KTB cold cache manifest consistency
T157.6 KRA zero-crossing fee/price rounding
T157.7 KSL evidence cutoff and late receipt
T157.8 KIL failure fingerprint duplicate suppression
```

Run window: `22:00-07:00 Asia/Shanghai`. All use fake clocks and synthetic
fixtures; no network/live, no cross-night soak, no automatic merge/deploy.
Board entry is not execution; the scheduler and resource lease still apply.

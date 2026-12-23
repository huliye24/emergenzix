# T244 · KOS Rule Systems

Status: architecture proposal, 2026-12-23. **KOS = Kairos Optimal Stopping
& Selection**, a rule-family umbrella. T243's 37% secretary rule is
`KOS-Secretary`; all similar rules must be registered and audited under KOS.

## Rule families

| Rule | Role | Output |
|---|---|---|
| KOS-Secretary | observe ≈37%, then first robust improvement | commit / hold |
| KOS-Bandit | UCB/Thompson candidate allocation under budget | next candidate |
| KOS-SPRT | sequential likelihood ratio | continue / accept / reject |
| KOS-CUSUM | drift/change-point monitor | monitor / hold / review |
| KOS-Multiple | Bonferroni/Holm/BH correction | significant / not / hold |
| KOS-VOI | marginal information vs cost/risk | continue / commit / stop |

## Common contract

```text
immutable rule kind/version
frozen candidate order, metric, family and alpha/threshold
known budget and sample denominator
explicit continue/hold/commit/reject output
evidence and negative-result retention
KTB audit and owner-visible reasons
```

No rule may silently change its threshold, expand the candidate family, peek
at future data, delete failed arms, skip tests/risk checks, merge/deploy or
authorize live orders. Non-stationary markets and noisy estimates require
HOLD/owner review rather than a guaranteed optimum.

## Task map

```text
T244.1 KOS rule registry and policy envelope (ready)
T244.2 KOS UCB/bandit allocation (ready)
T244.3 KOS SPRT stop/continue
T244.4 KOS CUSUM drift/change-point
T244.5 KOS multiple-comparison correction
T244.6 KOS value-of-information/budget stop
T244.7 KOS anti-gaming audit
T244.8 KOS integration handoff and owner gate (blocked)
```

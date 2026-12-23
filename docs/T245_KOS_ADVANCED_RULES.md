# T245 · KOS Advanced Rules

Status: architecture proposal, 2026-12-23. Advanced offline decision-rule
families under **KOS (Kairos Optimal Stopping & Selection)**. No live authority.

## Families

```text
KOS-Bayes       posterior/credible interval stop
KOS-Contextual  contextual bandit allocation
KOS-Racing      successive halving/racing
KOS-BOCPD       Bayesian online change-point
KOS-EVSI        expected value of sample information vs cost/risk
KOS-Calibration Brier/reliability/ECE
KOS-Pareto      multi-objective Pareto selection
```

Common constraints: frozen priors/candidates/contexts/thresholds; known
denominator; keep failed arms; report uncertainty; HOLD on weak evidence or
small samples. The rules may suggest continue/hold/commit/reject for research
only. They cannot bypass tests, risk checks, owner approval or authorize live.

## Integration

T245 rules are registered in T244's KOS registry; T243 Secretary is one family.
T245.8 audits rule composition/shopping and keeps the owner gate. The advanced
rules are evaluated on synthetic/approved offline fixtures only.

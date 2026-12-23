# T243 · KOS: 37% Optimal Stopping

Status: architecture proposal, 2026-12-23. **KOS = Kairos Optimal Stopping**.

## Classical rule

The secretary problem's 1/e (≈37%) rule assumes known N, random candidate
order, independent comparable scores, no recall, and objective selection. Under
those assumptions, observe the first ceil(0.37N) candidates, then stop at the
first candidate better than the best observed; otherwise fall back to the last
or HOLD. This is a heuristic, not a guarantee in trading research.

## Where KOS may be used

```text
offline KSL candidate/horizon/portfolio shortlist selection
bounded KRA research campaigns
bounded KIL micro-experiment stop/continue decisions
bounded development approach portfolios (exploration then commit)
```

## Where KOS may not be used

```text
skipping tests, reconciliation, risk checks or owner approval
deciding live orders or automatic cutover
using future/sealed data to know candidate quality
reordering or deleting failed candidates after seeing results
replacing holdout/OOS/blind validation
```

Trading markets are non-stationary and candidate scores are noisy/correlated,
so the card implementation must require pre-registration, frozen order/seed,
minimum sample, confidence/robustness and HOLD on weak evidence. Tiny N or
missing baselines must not trigger automatic selection.

## Project-development adaptation

For a bounded development portfolio, allocate roughly the first 37% of the
predeclared exploration budget to survey approaches; only then commit to the
first robust approach that beats incumbent on the same environment. This is a
budget/stop heuristic, not permission to skip engineering gates or merge
without review.

## Task map

```text
T243.1 KOS contract and assumptions
T243.2 candidate ordering and preregistration
T243.3 KSL candidate stop
T243.4 KRA research budget stop
T243.5 project development portfolio stop
T243.6 KIL experiment stop/continue
T243.7 leakage/order/early-stop audit
T243.8 KSL integration handoff (blocked)
```

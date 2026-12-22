# T99 · KSL Multi-Candidate Campaign and Portfolio Rollout

Status: architecture proposal, 2026-12-22. T99 is the next phase after the first
T97 live pilot and T98 production operations: run a bounded multi-candidate
campaign, shortlist per symbol, and prepare an owner-approved staged rollout.
It never places an order automatically.

## Scope

T97 proves one candidate can pass a minimal owner-approved live canary. T99
tests whether KSL can compare a **family** of candidates under one paired,
same-environment campaign and produce a portfolio shortlist for owner review.

```text
T99.1 bounded campaign plan
  -> T99.2 KRA/KTB single-heavy-lease scheduling
  -> T99.3 same-environment historical + Paper evaluation
  -> T99.4 per-symbol shortlist and risk/capacity budget
  -> T99.5 exact owner manifest
  -> T99.6 staged fleet rollout (manual, blocked)
  -> T99.7 KTB audit
  -> T99.8 owner final signoff (blocked)
```

BTC and ETH remain separate. A BTC campaign result cannot approve an ETH
strategy. One strategy family cannot fill the whole shortlist merely because
it has the most trials.

## Selection rules

- identical data/cost/risk/latency manifests and opportunity denominators;
- include abstain, incumbent and failed arms, not only winners;
- report drawdown/tail, worst regime, turnover, coverage, sample sufficiency;
- correct for multiple comparisons and keep the fixed trial budget;
- preserve rejected candidates and negative results;
- diversity, correlation and portfolio risk/capacity constraints;
- missing Game/Historical/Paper evidence yields HOLD;
- per-symbol owner approval binds exact digests and expiry.

## Rollout boundary

The system may prepare a shortlist and an owner manifest. Only the owner may
approve a staged rollout. No task in T99 may read live keys, place orders,
modify `emx-state64-live.service`, or automatically switch from the incumbent.

## Current context

T96.2/T96.3 are the runtime lease/artifact foundations; T98 supplies fleet
registry, owner queue and portfolio budget; T97 supplies the first pilot path.
T99 depends on those instead of creating a second scheduler or approval system.

## Task map

```text
T99.1 multi-candidate campaign plan
T99.2 KRA/KTB campaign runner
T99.3 historical/Paper batch evaluation
T99.4 shortlist and portfolio selection
T99.5 owner portfolio manifest
T99.6 staged fleet rollout runbook (blocked)
T99.7 portfolio rollout KTB audit
T99.8 owner final signoff (blocked)
```

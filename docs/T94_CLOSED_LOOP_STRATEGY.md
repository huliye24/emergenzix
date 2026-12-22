# T94 · Four-System Closed-Loop Strategy Production

Status: architecture proposal, 2026-12-22. Only offline research and owner-reviewed live eligibility.
Related: T61/T62 game feedback, T74 Kairos release feedback, T86 coevolution, T87 strategy library/game
master, T91 BTC/ETH policy, T92 timing, T93 horizon search, T5.4 live readiness, ADR-016/020/025.


Naming: this document is part of **KSL (Kairos Strategy Loop)**; the Arena CPU subsystem is **KRA (Kairos Research Arena)**. See [KSL naming](KSL_NAMING.md).

## The missing loop

The four systems currently produce separate artifacts:

```text
Trading Game Simulator
  candidates, opponent responses, counterexamples, game evidence

Historical Simulator
  replay evidence, costs, no-lookahead, OOS/regime evidence

Kairos Paper
  forward virtual funds, execution drift, observation gaps

Emergenzix Live
  existing owner-authorized production execution
```

The goal is a **bounded positive feedback loop** that turns observed failures into new candidates and
verified candidates into an owner-reviewable live-eligibility package. It does **not** mean automatic
live trading. The loop may produce `eligible_for_owner_review`; only the owner may approve a new live
version.

## Loop

```text
live / paper / game failures and counterexamples
        ↓ (redacted, immutable evidence)
Game Master offline proposal + strategy generation
        ↓
Trading Game Simulator paired coevolution and negative controls
        ↓
Historical Simulator: frozen data, costs, no-lookahead OOS gate
        ↓
Kairos Paper: independent virtual funds, forward shadow, drift
        ↓
Evidence aggregation: game + historical + paper + risks
        ↓
Owner gate (T5.4 / exact version / expiry / rollback)
        ↓
Emergenzix live version (manual, owner-authorized; never automatic)
        ↓
live outcomes, incidents, fills and failures → next loop
```

A rejected candidate remains in the archive. A failed incumbent may be retired, but the loop cannot
silently replace it, reuse a blind window, or feed sealed outcomes back into research.

## Evidence protocol

Every loop turn stores:

```text
candidate ID + version + genome digest
source system and parent/evidence IDs
data manifest/hash, symbol, UTC cutoff
risk/cost/latency versions
game/historical/paper run IDs and results
negative results and rejected arms
strategy-library state, owner approval, expiry and rollback
```

The evidence envelope is immutable. Stale hashes, changed payloads, missing failure arms, future data,
sealed/live/private-rival inputs, cross-symbol reuse and unknown provenance are rejected. Live facts are
read only after they become available; they cannot rewrite earlier decisions.

## Positive feedback without self-deception

The loop must reward **verified improvement**, not activity:

- same paired market environment and opportunity denominator for every arm;
- costs, funding, slippage, latency and drawdown included;
- worst regime, tail, turnover, coverage and sample sufficiency required;
- no winner from one regime, one block, one symbol or a very small trade count;
- holdout cannot be tuned repeatedly;
- multiple-comparison correction and fixed trial budget;
- failures, abstentions and negative results preserved;
- diversity and incumbent-retention checks to avoid one-family collapse;
- replay, restart and duplicate-prevention tests;
- no feedback from unrealized/unverified claims.

The AI Game Master may propose candidates, horizons and research questions. It cannot write code,
read sealed/live/account data, grant live approval or execute. Runtime selection is deterministic and
consumes only a frozen policy hash.

## Four-system handoff

| System | Produces | Accepts | Must never do |
|---|---|---|---|
| Trading Game Simulator | candidate, opponents, counterexamples, game evidence | prior failures, frozen rules | call live, claim market profit |
| Historical Simulator | same-environment OOS evidence, costs, no-trade denominator | frozen candidate/data | look ahead, alter risk |
| Kairos Paper | independent virtual forward evidence, drift, gaps | historical evidence | inherit live position, use live keys |
| Emergenzix Live | owner-approved live facts | exact owner-approved version | be auto-selected or auto-switched |

## Live eligibility

The system may generate a candidate that is suitable for **live review**. The package must state:

```text
strategy/version, symbol, timeframes, regime coverage
game/historical/paper evidence hashes
net result after costs, drawdown/tail, worst regime
sample sizes, no-trade and failure denominators
Kairos observation window and drift
open risks, stop conditions, retirement and rollback plan
owner approval: absent/pending/approved; exact digest and expiry
```

`eligible_for_owner_review` is not `live_eligible`. No task in T94 may modify
`emx-state64-live.service`, read live keys, place orders, or switch production by itself.

## Task map

```text
T94.1 loop contract and provenance
T94.2 cross-system evidence normalization/isolation
T94.3 game-side candidate generation
T94.4 historical OOS gate
T94.5 Kairos Paper forward gate
T94.6 evidence aggregation and owner eligibility package
T94.7 positive-loop anti-gaming audit
T94.8 end-to-end isolated rehearsal with fake adapters
T94.9 owner review handoff (blocked)
```

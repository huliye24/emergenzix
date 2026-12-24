# T321 · Strategy Library 37 and Two Live Active Slots

Status: strategy-library batch, 2026-12-24. The library is 37 entries; live
execution has 2 active slots. A library size is not a live concurrency target.

## Target

```text
Strategy Library: 37 entries (research/paper/live_eligible/active/retired/rejected)
Live Active Slots: 2 (currently the only two executing strategies)
Weekly Batch: 3-5 new candidates, evidence required
```

Current catalog (before this batch): 17 strategy records:

```text
10 Paper baseline controls
3 Paper system/shadow accounts
4 live origins (State64 BTC/ETH, WDC reduce-only, STXX reduce-only, legacy AI entry)
```

Those 10 baseline controls are comparison instruments, not 10 live-ready
strategies. The first audit (T321.8) must reclassify the 17 and report the real
gap to 37. A conservative expansion target is roughly 20 additional validated
candidates, delivered as weekly batches over several weeks.

## Three layers

```text
Library:
  research -> paper -> live_eligible -> active -> retired
                               ^
Challenger batch: 3-5 candidates/week
                               |
Active slots: exactly 2 (risk-budgeted, owner-approved)
```

A candidate does not become active merely because it exists in the library.
The active set changes only through KOS proposal + owner gate + risk/capacity
check; a replacement must preserve version, rollback and audit evidence.

## Weekly flow

```text
Monday: KRA registers 3-5 candidates (manual/AI source, theory/family/version)
  -> KTB code/test/reproducibility receipt
  -> KHS historical OOS + costs + missing-data audit
  -> Paper 7-day forward / shadow
  -> KOS selection + challenger queue
  -> live_eligible library entries
  -> owner gate (manual; no automatic live)
  -> active-slot replacement proposal (max 2)
```

No candidates pass => empty/small batch; do not lower evidence standards to
meet a weekly quota. Failed arms remain visible.

## Library record

```text
strategy_id / family_id / version / generation
source_kind (manual|ai_generated) / origin / paper or owner reference
theory_ids
original_definition (immutable) / evolution[]
status
evidence: KTB receipt, KHS manifest, Paper campaign, costs, negatives
risk_envelope / capacity assumptions
activation_slot (null or 1/2)
previous_version / rollback_digest
```

## Safety boundaries

- Library count 37 does not mean 37 live-active strategies; active is capped at 2.
- No live API key, account credential, order or service mutation in this batch.
- No automatic live switch, auto-approval, auto-merge or promotion.
- Baseline controls and shadow systems are not live candidates.
- Every active slot has an owner-approved version, risk envelope, capacity check,
  rollback plan and audit receipt.
- Preserve failed arms and negative results; do not count rename-only variants.

## Cards

```text
T321.1  library + 2 active slots                         ready
T321.2  weekly candidate batch                           backlog -> T321.1
T321.3  KTB/KHS/Paper evidence packet                    backlog -> T321.2
T321.4  KOS selection + challenger queue                 backlog -> T321.3
T321.5  owner gate + risk/capacity + rollback            backlog -> T321.4
T321.6  diversity, dedupe, retire, evolution             backlog -> T321.1
T321.7  weekly GitHub data feedback                      backlog -> T321.4,T321.6
T321.8  reclassify existing 17 + first expansion audit   backlog -> T321.5,T321.6,T321.7
```

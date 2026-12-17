# 4h Pyramid Add Rule — Single Improvement (Amplify the 4h Edge)

## Why this one improvement

The validated edge is the 4h trend + risk/TP framework. The missing piece was pyramiding into a winner. Previously, when a new 4h short B setup appeared while a position was already open (e.g., 2026-12-12/14), the system recorded it but did not add. That caps the winner at the initial position.

This change only adds an **add-to-winner** rule; no new indicator, no stop widening, no risk-limit bypass.

## Rule

Inputs: existing 4h position, current price, stop, new 4h setup, number of batches, equity, existing hard-stop risk %.

Add is allowed only when all are true:

1. Position exists and direction is long/short.
2. New 4h setup is **same direction**:
   - long position -> `LONG_ENTRY_SETUP`
   - short position -> `SHORT_ENTRY_SETUP`
3. Price has advanced **at least 1R** in favor of the position relative to entry/stop.
4. **Cadence fix:** price must also have advanced **at least +1R from the last add price**
   (for the first add, pass the initial entry price/reference).
5. **Cadence fix:** at least **24 hours** since the last add/entry when timestamps are supplied;
   this blocks same-day/same-leg pyramid stacking.
6. Position is in profit and stop is not breached.
7. Batches < 5.
8. Each add risks **2% of current equity** at the unchanged/tighter stop.
9. Existing hard-stop risk + 2% must be **≤ 15%**.
10. Stop is unchanged or tightened, never widened; no averaging down; no model sizing.

**Not retroactive:** the 2026-11-20/21 restart-day4 two adds (12h apart) were executed under the
old rule and remain in history. The new 24h/+1R-from-last-add constraints apply to future adds.

The function returns a plan; the risk engine/executor computes quantity and places orders only under normal authorization/risk checks.

## Implementation

- `backend/emergenzix_api/pyramid.py` — `evaluate_4h_pyramid_add`
- Tests: `backend/tests/test_pyramid.py` 9/9 (includes 24h cooldown and +1R-from-last-add rejection)
- Status: implemented as v4 research/paper rule; not wired to live orders. The old 29-day paper account is flat; the v4 restart account currently has an open short.

## Next use

On the next 4h setup while a same-direction position is open:
- check the rule;
- if allowed, risk engine adds the 2% batch using current stop/risk;
- log `PYRAMID_ADD`, new total risk and stop;
- if rejected, log reason (no setup, <1R, max batches, risk cap, etc.).

# 4h Exit / Runner Management (Core Improvement to Amplify the Edge)

## Advantage being amplified

The validated 4h swing edge has large trend runs. Before this change, TP1/TP2 were manually applied but the remaining runner stop stayed fixed (e.g. 63,094.90 in the restart account) and the 4R/trailing rules were not implemented in code.

## TP targets

For a 4h position with entry and initial stop, R = |entry - stop|:

- TP1 = 1R
- TP2 = 2R
- TP4 = 4R

Existing v4 partial plan: TP1 closes 1/3 of initial size, TP2 closes 1/3, TP4 closes 50% of the remaining runner, remainder is trailed. (Targets are returned by code; quantity application is handled by the position/risk engine.)

## Trailing runner rule

- Trailing is **active only after TP2**.
- Uses **2.5 × ATR4h** on the favorable extreme since TP2/entry:
  - short: candidate stop = extreme_low + 2.5 × ATR4h;
  - long: candidate stop = extreme_high - 2.5 × ATR4h.
- The stop is **only tightened**:
  - short: new_stop = min(old_stop, candidate);
  - long: new_stop = max(old_stop, candidate).
- If the candidate is looser than the current stop, keep the current stop.
- Model never sets the trail; risk engine/position manager owns it.

## Implementation

- `backend/emergenzix_api/fourh_exit.py`:
  - `tp_targets(side, entry, stop)`
  - `trailing_stop_4h(side, current_stop, extreme_price, atr4h, multiplier=2.5, tp2_done=True)`
- Tests: `backend/tests/test_fourh_exit.py` 6/6
- Status: implemented as research/paper exit plan; **not retroactively applied** to completed day4; not wired to live orders.

## Next use

At each 4h position management:
1. if TP2 not done: check TP1/TP2;
2. after TP2: track the favorable extreme and call `trailing_stop_4h`;
3. if changed, tighten the paper/live stop (only if normal authorization/risk checks pass);
4. log `TRAIL_STOP` with old stop, candidate, ATR and new stop;
5. if 4R is reached, apply the TP4 partial and continue trailing the remaining runner.

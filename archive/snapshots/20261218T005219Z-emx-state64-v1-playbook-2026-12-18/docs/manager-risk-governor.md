# Risk Governor — Equity-Curve Survival Advantage

## Why this is a core advantage

The restart showed that a fixed 8% risk per trade can give back all open profits when
the entry regime turns unfavorable: peak 1,707.21 -> 1,426.56 (16.4% drawdown), two
consecutive stopped entries. The edge must survive long enough to compound.

This governor is not a new indicator. It is a money-management advantage that reduces
risk automatically when the equity curve is under stress.

## Rules (paper/research; applies to new entries/adds only)

| Condition | State | New risk |
|---|---|---|
| drawdown from high-water mark >= 20% | PAUSE_NEW_ENTRIES | 0% (stop working; no new entries) |
| drawdown >= 10% | HALF_RISK | 50% of base (8% -> 4%) |
| 2 consecutive losses | HALF_RISK | 50% of base |
| otherwise | NORMAL | base risk |

- Only risk-reducing; never increases risk.
- Does not alter existing stops; existing stops/exits still execute.
- Invalid equity/high-water -> fail closed (pause).
- Model and leverage permissions unchanged; no live authority.
- Current restart state: equity 1,426.56, high-water 1,707.21, 2 consecutive losses,
  drawdown 16.4% -> **HALF_RISK (next paper risk 4% if the setup passes the entry risk brake)**.

## Integration for future entries

Before sizing a new paper entry:
1. read current equity and high-water mark from the paper account (update HWM on new highs);
2. count consecutive completed losses;
3. call `evaluate_risk_governor(...)`;
4. if PAUSE: log and skip; if HALF: use `effective_risk_pct` instead of 8%;
5. record the governor state in the trade journal/archive.

## Implementation

- `backend/emergenzix_api/risk_governor.py`
- Tests: `backend/tests/test_risk_governor.py` 6/6
- Status: implemented as paper/research rule; not wired to live orders.

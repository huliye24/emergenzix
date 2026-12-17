# 15m Module Status — Owner Override: Paper Enabled

## Decision

**Owner override (2026-12-17): 15m scalping is enabled for paper/research only.**
The out-of-sample promotion gate was NOT met; live remains disabled until it passes:
≥30 OOS signals, OOS 2R hit ≥40%, positive OOS expectancy after costs.
The 4h module remains active.

## Why (single-problem fix)

The 15m module produced three consecutive stop-outs on 2026-12-15 (−125.38 USDT) after short setups in an extreme_cold/high-volatility environment. The obvious filter (block 4h extreme_cold and/or high 15m ATR%) was tested on a time-based split of the 15m feedback dataset:

| Set | n | 1R hit | 2R hit |
|---|---:|---:|---:|
| All short signals (test) | 21 | 52.4% | 33.3% |
| Exclude extreme_cold (test) | 14 | 50.0% | 28.6% |
| Exclude extreme_cold + ATR≤0.8% (test) | 10 | 50.0% | 20.0% |

The filters did **not** improve out-of-sample results; applying them would be noise/overfit. The honest fix is to pause automatic 15m entries, not add an unproven filter.

## Enforced gate

- `backend/emergenzix_api/module_gate.py`:
  - `4h_v3`: enabled;
  - `15m_scalp`: **enabled by owner override for paper/research only**; live disabled;
  - promotion requirements remain: ≥30 OOS signals, OOS 2R hit ≥40%, positive OOS expectancy after costs.
- `v4_signal.simple_15m_setup` is enabled again for paper/research; live promotion still blocked.
- Tests: `test_module_gate.py` 4/4; `test_v4_signal.py` 5/5.
- The new `emx_kernel` currently has a 4h history runner; 15m signal/execution adapter into the new kernel is the next integration step.

## What remains active

- 4h V3 / v4 4h research and paper logic;
- data collection, feedback datasets, model-guarded advisory logs;
- no live orders.

## Re-enable checklist

1. collect more 15m OOS data and 15m OI/top/orderbook context;
2. pre-register a 15m hypothesis (e.g. pullback failure instead of low-breakout);
3. time-split/walk-forward validation with ≥30 OOS signals, 2R hit ≥40%, positive net expectancy after 7 bps/side and funding;
4. paper-only validation before any live promotion.

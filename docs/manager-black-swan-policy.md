# Black-Swan / Tail-Risk Engineering Policy

## Selected policy (decision)

**方案 A 已被 owner 选定为硬性尾部边界。**

- 所有新纸面 entry 必须通过跳空压力上限；超限缩仓，缩到零拒绝；
- BTC/ETH 默认 30% 跳空，WDC/STXX 默认 50% 跳空；
- 最大压力损失 ≤ 25% 权益；
- 该边界不可被 8%/15% 风险目标、模型意见、信号强度或杠杆设置绕过；
- 当前实现为 RiskKernel / tail_risk 的 entry 级约束；下一步需将同一约束扩展到组合总敞口；
- 8% 风险 + 3.5% 止损的 BTC 4h 仓位将被缩到约 0.833× 权益，实际风险约 2.92%；
- 不接受为了维持 8% 而放松 A；若坚持 8%，需改用方案 B/C 并通过验证。

## Principle

> A 90% win rate is **zero safety** in a ruin scenario. The system cannot predict black
> swans; it must ensure that a black swan cannot cause irreversible loss.

Stops are not guaranteed in gaps, exchange halts, liquidity vacuums, or API failures.
Therefore position size must be capped by **worst-case gap stress**, not only by stop
distance or win rate.

## Hard boundaries (non-negotiable)

1. **No single position may lose more than 25% of current equity under an assumed adverse gap.**
   - BTC/ETH assumption: 30% adverse gap.
   - WDC/STXX assumption: 50% adverse gap.
   - Required notional cap: `max_notional = equity * 25% / gap_pct`.
2. **10x is a nominal maximum, not a permission.** Actual notional must still pass
   the gap-stress cap; with 10x leverage, only a very small notional can survive a gap.
3. **Hard stop is a backstop, not a guarantee.** If the stop cannot fill, the gap cap
   must already have limited the damage.
4. **No averaging down, no widening stops, no martingale, no hidden correlated leverage.**
5. **Fail closed** on stale data, unknown execution state, API anomaly, exchange outage,
   margin/position mismatch, or failed risk checks.
6. **Kill switch**: drawdown governor can pause new entries (10% -> half risk, 20% -> pause);
   at 25% account drawdown, require manual re-authorization before any new paper/live risk.
7. **Operator keys**: trade-only API keys, no withdrawal permission, IP allowlist,
   secrets never in prompts/logs/archive.
8. **Live separation**: paper/research code cannot place live orders; live requires
   explicit owner instruction and server-side risk checks.

## Stress scenarios that must be tested before any live expansion

- BTC/ETH -30% gap; WDC/STXX -50% gap;
- 10x leverage with a 10% gap (liquidation risk);
- exchange/API outage during an open position;
- stale or corrupt data;
- funding-rate spike;
- model down / invalid output;
- exchange order rejection / partial fill / duplicate timeout;
- cross-asset correlated drawdown.

## Current violation (must be fixed before more risk)

With 8% risk and a 3.5% stop, notional is about **2.29x equity**.
At BTC -30% gap, stress loss is about **68.6% of equity**, not 8%.
That sizing is **not tail-safe**. Future paper entries must be capped by the gap stress
rule; a 3.5% stop / 8% risk combination is rejected unless the notional is reduced
or a tail hedge is used.

## Implementation

- `backend/emergenzix_api/tail_risk.py`
  - `max_notional_for_gap(equity, gap_pct, max_loss_pct=0.25)`
  - `evaluate_tail_risk(notional, equity, gap_pct)`
  - default gap shocks: BTC/ETH 30%, WDC/STXX 50%
- Tests: `backend/tests/test_tail_risk.py` 5/5
- Status: research/paper hard boundary; no live orders.

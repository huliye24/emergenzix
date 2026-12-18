# Stop & Reflection — Day28 (2026-12-17)

## Frozen state

- Historical new-kernel day28: flat? no — open short 0.019 BTC, avg 45173.4, stop 46754.47,
  equity 1510.83, realized 18.40, unrealized -2.99, events 90,
  ledger hash c1783b6c...;
- Forward ledger: flat, 1550.78, separate timeline;
- Forward watcher PID 1278521 and forward 4h loop PID 1279474: stopped for this reflection;
- Legacy wave/v3 loops and old watcher: stopped;
- GPU vLLM PID 133061: left running;
- No live orders.

## What went wrong (post-mortem)

1. **The model was not placed at the decision point.** The day N deep review was used
   as the risk gate for day N+1. Day28's 0.019 short entry was gated by a report about
   day27; the model never saw the day28 candidate, entry, stop or invalidation.
   The gate was causal, but stale and mis-specified.

2. **A structured answer was mistaken for thinking.** Two passes (Analyst/Critic) added
   format and adversarial wording, but the 7B AWQ model repeatedly produced generic
   evidence, empty fatal flaws and near-constant REDUCE stances. It was not measured
   against outcomes. We never tested whether the review improved decisions vs the
   deterministic baseline.

3. **No candidate-review contract.** The review saw day bars and final state, not the
   actual setup: no explicit entry, stop, R, invalidation, alternative scenario, or
   signal ID. Therefore the model could not genuinely judge the trade.

4. **The portfolio was fragmented.** 4h and 15m had separate ledgers and separate initial
   equities; the portfolio risk kernel was a pure function not wired into execution; the
   historical timeline and forward timeline diverged (1510.83 vs 1550.78). There was no
   single account/equity/exposure truth.

5. **Execution semantics were not validated end-to-end.** The forward 4h loop was started
   but had not yet completed a boundary. It fills pending at the bar close (treated as next
   open) and depends on watcher logs. No restart/recovery/reconciliation test existed.
   Risk was paper-only, but the execution path was not proven.

6. **Strategy evidence was too thin.** New-kernel history is roughly 12 days with very few
   closed trades. The drawdown reached >10% and the governor moved to HALF_RISK. A few
   wins (day18/day19) were followed by a stop-out (day26). This is not evidence of edge;
   model gates cannot repair an unvalidated setup.

7. **Process discipline slipped.** The user said the simulation was too fast and mechanical;
   I kept adding features and running days. I optimized for day count and architecture
   completeness instead of pausing to define acceptance criteria, evaluate the model, and
   prove one causal path. Many micro-changes were bundled into large turns.

8. **Operational clarity was weak.** Old loops were left running for hours; the new watcher
   was initially attached to a flat legacy account; processes were manual PIDs with no
   supervisor/health state. The user had to discover what was actually running.

## What is worth keeping

- append-only hash-chained event ledgers and replay;
- server-side risk kernel, hard stops, tail-gap cap, risk governor;
- asymmetric model authority (advisory, only reduce/block);
- review gate as a *mechanism*, once bound to the correct candidate/time;
- archive discipline;
- 15m module remains paper-only; OOS gate failed (21 signals, 2R 33.3%).

## Next recommendations (do not run more days yet)

1. Freeze daily simulation until a candidate-level, pre-trade model review is defined.
2. Build one portfolio ledger/account (4h + 15m) and one source of truth.
3. Add an evaluation harness: fixed chronological OOS, deterministic baseline vs
   +candidate review, calibration/expectancy/drawdown, no retuning on the test sample.
4. Build supervisor/health/reconciliation; no more relying on manual PIDs.
5. Decide whether the 7B analyst is adequate; if not, use it only as a screener and do not
   market it as deep reasoning.

## Bottom line

The risk boundaries were real; the model loop was not yet real thinking. We should stop
calling the daily ledger a success and start proving the decision quality.

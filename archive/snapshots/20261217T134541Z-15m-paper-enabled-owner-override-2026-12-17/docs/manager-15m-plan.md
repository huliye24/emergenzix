# Manager 15m Intraday Strategy Rules (Confirmed 2026-12-17)

## 1. Role and priority

- Separate 15-minute intraday module, not a smaller-timeframe copy of V3.
- 4h V3 A/B signal active -> 4h swing system has priority.
- 4h V3 no A/B -> 15m module may trade **only if 4h main trend is clearly up or down**.
- 4h trend **range** -> no 15m trades.
- Never counter-trade the 4h main trend; no small-trend bottom/top fishing; only trade in the direction of the major 4h trend.

## 2. Direction

- 4h trend **up** -> 15m **long only**.
- 4h trend **down** -> 15m **short only**.
- 4h trend **range** -> **no trade** (no 15m longs or shorts).
- 4h trend is determined with the same DF-2 4h EMA200 slope over 20 bars: > +0.5% up, < -0.5% down, otherwise range.

## 3. Position and risk

- **5 batches** total, in one direction, one symbol at a time:
  - Batch 1 (initial): 2% of account equity risk at its hard stop.
  - Batch 2-5: pyramid adds, each 2% of account equity risk at its hard stop.
  - **Total hard-stop loss cap across all batches: 10% of equity** (within the owner's 8%-15% total risk framework).
- Initial batch = 2% risk; no pre-reserving.
- Pyramid adds require:
  - position already in profit;
  - price progressed in favor by 1R increments (initial risk R);
  - 4h major trend unchanged and not counter-signal;
  - stop is only moved tighter, never widened;
  - adding keeps total hard-stop loss <= 10%;
  - if the add would exceed 10%, reduce the add size or skip it.
- No averaging down; no adding to losing positions.
- Leverage cap 10x; no withdrawal-capable API keys; no live order without owner instruction and server-side risk checks.
- No arbitrary daily trade quota; frequency is limited by signal quality, 5-batch cap and 10% total risk.

## 4. 15m entry

- 4h main trend strictly aligned (up=long only, down=short only).
- 15m EMA200 alignment:
  - long: price above EMA200 and EMA200 slope > 0;
  - short: price below EMA200 and EMA200 slope < 0.
- 15m Donchian20 breakout in the 4h trend direction.
- 3 completed 5m bars confirmation in the same direction (long: all up; short: all down).
- 4h E/V2/web backdrop should not be opposite; 15m E-line/V2 full history is currently unavailable.
- Entry at the next 15m bar open after the signal bar closes.

## 5. Stops, pyramid and exits

- Initial hard stop: 1.5 x ATR(15m) from entry (or structure stop if tighter/valid).
- Pyramid add levels: +1R, +2R, +3R, +4R from the initial entry (long upward; short downward); each add is a new 2% risk batch.
- Stops only tighten; trailing stop: 2.5 x ATR(15m) ratchet from favorable extreme.
- Profit-taking (initial version; to be validated and may be parameterized):
  - at +4R, close 50% of the total position;
  - remaining 50% trails with 2.5 x ATR(15m);
  - full exit on hard/trailing stop, 4h trend flip, or 96-bar (24h) time stop.
- No averaging down; no adding after a trend flip / exit condition is active.

## 6. Costs and data

- Backtest costs: 7 bps per side (fee + slippage); funding excluded initially and shall be reported separately once implemented.
- 15m K-lines are available for 30-day historical tests.
- 15m OI / top-position / top-account / global-ratio history is currently available only for about 5 days (limit 500 at 15m), so full 15m E-line/V2 history cannot be reconstructed for the test period; use 15m price/EMA/Donchian/ATR/5m confirmation and 4h E/V2 as backdrop.
- From now on collect 15m OI/top-ratio snapshots forward for future E-line/V2 calibration.

## 7. AI model

- Model is advisory only; it cannot set size, stop, leverage or bypass risk limits.
- 4h regime checkpoints: model evaluates major trend/regime.
- 15m candidate entries: model may be asked for HOLD / ENTER_LONG / ENTER_SHORT / HIGH_RISK; invalid/timeout output means no entry.
- Model risk_flag=high blocks new adds; model suggestions can reduce risk but never enlarge beyond deterministic caps.
- Every model opinion, risk-engine decision, and paper trade is logged.

## 8. Daily backtest procedure (continuing from 2026-11-17/18 phase)

1. Read closed 4h V3 state; if A/B -> 4h rules; if NO_TRADE and 4h trend up/down -> 15m module; if 4h range -> no 15m trades.
2. Process the day's 96 closed 15m bars; signals are causal; entries next 15m open.
3. Apply 5-batch pyramid, 2% risk per batch, 10% total cap, 1.5 ATR initial stop, 2.5 ATR trailing stop, +4R 50% partial TP, time stop 96 bars, 7 bps/side costs.
4. Ask GPU model at candidate 15m entries and 4h checkpoints; risk engine has final authority.
5. Mark equity, log every trade/add/reduce/exit, and continue day by day with remaining funds.

Status: **confirmed rules; 15m backtest/day-by-day paper simulation ready to run; no live orders.**

# Emergenzix System v4 — Minimal Decision Path

## Principle

Keep only the components that control survival and have a clear, verifiable job:
**risk/position management, 4h major trend permission, simple setup, exits, execution, and feedback.**
Everything else is research/display only.

## Core (decision path)

### 1. 4h trend / direction permission
- EMA200 on closed 4h bars; slope over 20 bars.
- slope > +0.5% -> LONG_ONLY
- slope < -0.5% -> SHORT_ONLY
- otherwise -> NO_TRADE (no 4h entry and no 15m entries)
- Permission is not a signal.

### 2. Simple setups
**4h swing setup**
- 4h trend permission correct;
- price on the correct side of EMA200;
- Donchian20 breakout in trend direction;
- 3×15m same-direction confirmation;
- no E-line, V2, whale, web, or spectral gate.

**15m setup (when 4h has no A/B and trend is up/down)**
- strict 4h trend direction (up=long only, down=short only, range=no trade);
- 15m EMA200 alignment + Donchian20 breakout + 3×5m confirmation;
- no 15m E/V2/whale/web/spectral gate.

### 3. Risk / position rules
- 4h: normal 8% risk; up to 15% only when trend confirmation allows.
- 4h stop: 1.5×ATR4h, clamped to 3.5%-12%; only tighten; TP 1R/2R/4R partials + trailing.
- 15m: 5 batches, each 2% equity risk, total hard-stop risk cap 10%; initial 2%;
  pyramid adds only after profit/1R progress; stop 1.5×ATR15m; trail 2.5×ATR15m;
  TP at +4R close 50%; time stop 96 bars; 4h trend flip exits.
- No averaging down; no widening stops; risk engine has final authority.
- No live order without owner instruction and server-side risk checks.

### 4. Execution / feedback
- Every 4h/15m decision (including NO_TRADE) is logged with features and forward labels.
- 15m and 4h feedback datasets are retained; ML/meta-labeling is research-only until
  walk-forward validation.
- Canonical grammar: REGIME -> PERMISSION -> MODULE -> SETUP -> SIGNAL -> INTENT -> POSITION.

## Removed from decision path (research/display only)

- DF-3 spectral/FFT/entropy/cycle;
- DF-4 multi-factor E-line;
- V2 factor anchors;
- whale accumulation cost proxy;
- web/swing-node gates;
- 7B model veto/approval (advisory at candidate checkpoints only; cannot set size/stop/leverage);
- manual forced entries and ad-hoc risk overrides in historical/paper evaluation.

These remain available in research datasets/notes for future out-of-sample tests; removal from
the decision path does not delete historical data or code.

## Implementation status

- `v4_signal.py`: simple 4h/15m setup engine.
- `decision_grammar.py`: canonical state vocabulary.
- Tests: `test_v4_signal.py`, `test_decision_grammar.py`.
- Live/paper entry wiring is intentionally not switched in this step; validate v4 on
  feedback datasets and paper before switching execution.

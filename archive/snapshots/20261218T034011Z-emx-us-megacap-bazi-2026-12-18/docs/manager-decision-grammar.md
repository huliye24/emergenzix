# Decision Grammar (Canonical)

The system must not use "signal" loosely. Use these stages in order:

1. **REGIME** — descriptive market state: 4h trend up/down/range, wave, E, V2, web, grades. Not actionable by itself.
2. **PERMISSION** — side allowed by 4h major trend:
   - 4h up -> LONG_ONLY
   - 4h down -> SHORT_ONLY
   - 4h range/unknown -> NO_TRADE (15m module disabled)
3. **MODULE** — `4H_V3` has priority when it has an A/B setup; otherwise, if 4h trend is up/down, the `15M_SCALP` module may be active; no 15m trades in 4h range.
4. **SETUP** — technical conditions of the active module, only in the permitted direction: `LONG_ENTRY_SETUP`, `SHORT_ENTRY_SETUP`, or `NONE`. A setup is **not** a trade signal.
5. **SIGNAL** — setup + risk precheck + model check:
   - `LONG_ENTRY_SIGNAL` / `SHORT_ENTRY_SIGNAL` / `NO_SIGNAL`.
   - setup absent, risk fails, or model invalid/high-risk -> NO_SIGNAL.
6. **INTENT** — after exact size/stop/leverage/risk checks: `ENTER_LONG`, `ENTER_SHORT`, `ADD`, `HOLD`, `REDUCE`, `EXIT`, or `NO_ORDER`.
7. **POSITION** — actual paper/live filled state.

## Day 22 example (correct wording)

- Regime: 4h trend down, V3 NO_TRADE, 15m module active.
- Permission: **SHORT_ONLY**
- Setup: **NONE** (0 15m short setups)
- Signal: **NO_SIGNAL**
- Intent: **NO_ORDER**
- Position: **FLAT**

Do not say "没有做空信号" when the intended meaning is "没有 SHORT_ENTRY_SETUP / 没有交易信号". Do not call `permission` or `regime` a signal.

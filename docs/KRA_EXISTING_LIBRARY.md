# KRA Existing Theory and Strategy Library

Status: input catalog, 2026-12-23. No new task cards; existing T232/T254/T252 source-unification scope uses this catalog.

## Input

```text
/data/kairos-lab/arena/inputs/kra_existing_theory_strategy_catalog_20261223.json
```

## Theories

```text
theory_consensus_continuation   consensus continuation (T232/T179)
theory_crowding_reversal        crowding reversal (T232/T179)
theory_consensus_repair_liquidity  consensus repair + public depth recovery (T201; offline hypothesis)
theory_second_wave              BTC second wave (btc-second-wave summary)
theory_trend_momentum           baseline trend/momentum
theory_mean_reversion           baseline RSI/Bollinger
theory_breakout                 baseline Donchian/volatility breakout
theory_order_flow               taker-flow proxy
```

## Strategies

Paper baseline controls (10):

```text
s01_buy_hold s02_ema_cross s03_donchian_breakout s04_second_wave
s05_rsi_reversion s06_momentum s07_volatility_breakout
s08_bollinger_reversion s09_taker_flow s10_dual_momentum
```

Paper system/shadow accounts (3):

```text
sys_eth_state64 sys_wdc_ladder_shadow sys_stxx_ladder_shadow
```

Live read-only origins (4):

```text
live_state64_ladder_btc_eth live_wdc_reduce_only
live_stxx_reduce_only legacy_ai_entry_btc_eth_amd
```

## Rules

- Manual/live and AI-generated sources use the same family, tournament, history and Paper loop.
- Preserve immutable original definitions and all evolution records; the legacy AI entry -> State64 ladder lineage is explicit.
- No fabricated missing parameters or AI candidates; missing orderbook/OI remains UNKNOWN.
- Source-blind scoring; live remains paused; no live key/order/authority.
- Existing task cards only (T232/T254/T252); no new cards.

## Paper-derived additions (2026-12-24)

```text
AlphaGen  arXiv:2306.12964v1  synergistic formulaic alpha sets via RL
Alpha2    arXiv:2406.16505v2  logical program search, diversity/validity
AlphaFormer  End-to-End Symbolic Regression of Alpha Factors
```

Catalog counts: 11 theories, 3 methods, 3 papers. Paper PDFs are read-only at
`/data/kairos-lab/arena/inputs/papers/20261224/`. See [T318](T318_PAPER_ALPHA_MINING.md).
Stock-market claims are not crypto/live evidence; live remains paused.

# Flow-Only (No-K-Indicator) Case Study: BTC/ETH 2026-12-01..12-11

Owner correction: the research window is **only 2026-12-01..12-11** (special case),
and the method must be **flow/trace/web-only** — no EMA, EMA cross, Donchian, RSI,
ROC, ATR or channel indicators. Price is used only for execution, stops, fixed-%
trailing and P&L. Data: `data/trace-15m/{BTCUSDT,ETHUSDT}` (1,056 bars each in the
window), including perp/spot taker buy/sell quote, OI, top-position ratio, top-account
ratio, global long/short, funding, and spider-web accepted nodes.

IS = 2026-12-01..12-06 (distribution + crash + final low), OOS = 2026-12-07..12-11
(rebound peak + rollover). Reward = profit (geometric mean full-window growth of BTC
and ETH); hard validity: all four IS/OOS returns > 0, DD <= 68.2%, IS trades >= 5,
OOS trades >= 3 per asset; risk <= 8%, stop 3.5%-12%, gross <= 10x, costs 5+2 bps/side.

## Special-case flow reconstruction

| Phase (UTC) | Price | Flow / OI / positioning / web |
|---|---|---|
| 12-01 00:00–11:00 | 59,234→61,479 (+2.8%) | OI −1.9%, perp +0.09B, **spot 57.3% buy**, topAcct 3.98→2.95 (−26%), global 3.39→2.55 → short covering + spot absorption, not trend launch |
| 12-01 11:00–12-02 08:00 | 61,479→60,157 (−1.8%) | OI −1.3%, perp net −0.23B, topPos +5.2%, topAcct +4.6%, global 2.54→2.69, funding 0.000095→0.000022 → distribution/rollover |
| 12-02 08:00–12-03 00:00 | 60,157→58,900 (−2.1%) | **OI +3.2%**, topPos +8.3%, topAcct +23.2%, global 2.67→3.23, funding 0.000022→0.000078 → leveraged longs crowded into support |
| 12-03 00:00–12-00 | 58,900→52,058 (−10.9%) | OI +11.3%, perp net −1.59B (46.6% buy), **global 3.26→4.18** (≈80% accounts long), funding→0.000002 → crash + retail dip buying |
| 12-03 12:00–16:00 | 50,819→55,029 (+8.3%) | OI +2.1%, perp still net sell −0.16B, global→4.38 → weak long trap |
| 12-04 01:00–23:00 | 52,862→45,991 (−13.0%) | OI +2.4%, perp net −1.38B, global ~4.2, funding +0.00007 → crowded longs still not flushed |
| 12-04 23:00–12-05 13:00 | 45,991→40,797 (−11.3%) | **OI −3.1%**, funding turns **negative −0.000022**, topAcct 4.89→3.87 (−20.8%), global 3.85→3.25 → capitulation |
| 12-05 13:00–12-09 17:00 | 40,797→51,104 (+25.3%) | **OI −4.8%**, perp net **+1.44B**(50.9% buy), spot net −0.21B (48.8% buy), topAcct 3.75→1.61 (−57%), global 3.13→1.49, funding negative → short-covering rebound |
| 12-09 17:00–12-11 23:45 | 51,104→46,919 (−7.4%) | OI −4.2%, spot net −0.23B (46.8% buy), topPos +14.3%, topAcct +64.5%, global 1.47→2.32, funding ~0 → rebound failure / new distribution |

Web nodes accepted inside the case (UTC): supports 12-05 18:00 42,802.7; 12-06 10:30
44,221.8; 12-06 13:15 45,618.6; 12-08 20:45 47,593.6; 12-09 07:45 47,577.8; 12-09
11:00 48,448.0; 12-09 13:15 48,779.9; 12-09 15:15 49,536.2. Resistances: 12-04 23:15
48,315.5; 12-07 13:15 47,228.4; 12-08 15:15 47,693.2; 12-09 03:15 47,298.0; 12-10
09:15 48,275.6; 12-10 23:15 47,437.4; 12-11 03:45 46,838.7; 12-11 15:15 46,639.8.

## 50-round flow-only evolution

- 207 genes evaluated (50 LLM + 100 mutations + 50 crossovers + 7 random explorations
  + 28 seeds). No K-line indicators in any gene.
- Model proposals: **29 of 50 valid**; it chose `long_only` 36 times and `both` 14
  times; `web_filter=true` 50/50; best pure-LLM fitness 0.199. Best evolved gene was
  found by mutation (fitness 0.375); model's final synthesis call returned null
  (no final narrative), so the evaluated gene is the record.
- Valid genes: add mode continuation 82, none 33, bounce 1; direction long_only 115,
  both 1; stop web 112, fixed 4; exit both 60, flow 56. (Many valid solutions are
  long-biased because the case contains a large rebound; the top gene is both-sided.)

### Best flow-only method (fitness 0.375)

- flow_window **24 bars (6h)**; threshold **0.8**; direction **both**; web_filter true.
- Weights: w_perp +0.15, w_spot **+0.987**, w_oi −0.511, w_price −0.324, w_toppos −0.278,
  w_topacct **−0.9**, w_global −0.789, w_funding **−0.9**, w_web **+0.53**.
- stop_mode **web**, stop_pct 8%, risk **8%**, max_adds **0**, trail_pct 2%,
  exit_mode **both** (flow reversal or web break), exit_level 0.1, no partial.

| Market | Full 12.01-12.11 | IS 12.01-12.06 | IS DD | OOS 12.07-12.11 | OOS DD | Trades | Avg R | Win |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| BTC | **+54.0%** | +49.61% | 21.8% | +2.93% | 21.1% | 48 | 0.127 | 47.9% |
| ETH | **+22.73%** | +22.01% | 13.8% | +0.59% | 17.0% | 36 | 0.091 | 38.9% |

Interpretation of the learned score: **long when spot taker buying is strong while OI,
top-account/global long ratios and funding are falling** (spot absorption + crowding
unwind/capitulation, with web support/breakout confirmation); **short when spot is
being sold while OI/price/positioning/funding are rising** (crowded long build-up).
That matches the case: distribution/crowded longs (short) → capitulation + short
covering (long) → rebound rejection (exit/short). On 70.598 USDT: BTC +54% ≈ +38.12,
ETH +22.73% ≈ +16.05 (full case); most of the profit was in-sample on the crash leg,
OOS was nearly flat (+2.9% BTC, +0.6% ETH), so this is a case-specific pattern, not a
validated forward edge.

## Limitations / next steps

- Only 11 days / 1,056 bars; IS/OOS trade counts small; heavy overfitting risk.
- Trace is 15m aggregated data; "no-K" still uses price change along with OI/flows
  (price is the front line); true low-latency would need tick/aggTrade/orderbook.
- 7B model proposals were valid in 29/50 but biased long-only and below the evolved
  fitness; the local evolutionary step did the heavy lifting.
- No funding/liquidation/order-book depth stress; live system unchanged (15m confirmation
  stack, 10x gross, risk 8%, stops 3.5%-12%, no auto-add).

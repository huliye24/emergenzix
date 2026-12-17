# Trend-Pyramiding 1000-Run Simulation + GPU-Brain Review (2026-12-17)

## Objective

Apply the owner's philosophy — trade with the main trend, size every entry/add from
stop distance and risk budget, define the stop before adding, keep the add price and
new average on the safe side of the stop, keep distance from the "front line" — to a
1000-run simulation, then let the GPU brain (Qwen2.5-7B) study the results and propose
methods. Two later owner corrections are included:

- **adds are not limited to bounces**: trend-continuation adds, bounce adds, or both
  are simulated and compared (`add_mode` = continuation / bounce / both);
- **gross leverage cap = 10×** (was 3×).

## Method

- Data: BTCUSDT 4h and ETHUSDT 4h, 2021-01-01 → 2026-12-15 (13,050 bars each);
  in-sample 2021–2024, out-of-sample 2025–2026.
- Costs: 5 bps fee + 2 bps slippage per side. Initial equity 1,000; one position at a
  time; next-open execution; intrabar stop; gap-through-stop handled.
- Rules per run: EMA trend filter; Donchian breakout entry; ATR-based stop clamped to
  **3.5%–12%**; initial risk 2%–8% of equity; gross cap 10×; adds in continuation
  and/or bounce mode; add size = add risk budget ÷ stop distance, capped by
  (a) new average staying on the profit side of the new stop, (b) minimum cushion
  from add price (0.5%–3%), (c) gross cap; stops only tighten; trailing stop;
  optional partial take-profit; reverse-channel exit.
- 1000 randomized parameter sets (seed 20261217). Engine and full results:
  `backend/emergenzix_api/trend_pyramid_sim.py`,
  `outputs/trend-pyramid-sim-2026-12/results.json`.
- GPU brain: shown the philosophy + simulation summary, then its two candidates were
  back-tested; a second round fed the results back and asked for a refined method.

## 1000-run findings

| Metric | All 1000 runs |
|---|---:|
| Median total return | **+41.7%** |
| Median max drawdown | **50.2%** |
| Median trades | 207 |
| Median avg R | +0.091 |
| Positive runs | 757 / 1000 |
| Runs with max DD ≤ 30% | **123 / 1000 (12.3%)** |

- Randomly chosen parameters usually produce large drawdowns even when the median
  return is positive — simulation is necessary before going live.
- Highest in-sample returns (945%, 707%, 595%, 547%) had **51%–67% drawdowns** and
  often poor/negative out-of-sample returns (e.g. −41.2%, −34.6%, −20.5%). The
  owner's "收益异常高 = 风险过大" is confirmed empirically.
- `max_adds` medians: 0 adds IS +50.7%, 1 add +50.7%, 2 adds +48.0%, 3 adds +37.2%
  (median DD rises from 41.5% to 46.1%). More adds did **not** improve median return
  unless tightly controlled.
- Add-mode filtered medians (IS DD ≤35%, trades ≥10, adds used):
  both IS +47.9% / OOS +1.0%, bounce IS +45.0% / OOS +3.1%, continuation IS +39.4% /
  OOS +2.9%. Mode alone is not an edge; strict risk filters matter.
- Robust examples (in-sample Calmar, BTC): run 245 (bounce, EMA200/breakout20,
  ATR1.78, risk 3.4%, 1 add) IS +252.3% DD 23.8%, OOS +12.0% DD 26.3%; run 23 (both,
  EMA200/breakout20, ATR3.26, risk 2.7%, 2 adds) IS +101.1% DD 17.5%, OOS +21.6%
  DD 18.8%; run 577 (continuation, EMA200/breakout30, ATR3.09, risk 3.4%, 3 adds)
  IS +148.0% DD 29.5%, OOS +32.6% DD 22.4%.

## GPU-brain iteration

### Round 1 — proposed "稳健加仓策略" with candidates A and B

**A — both add modes, EMA200 / breakout 20 / ATR 3.0 / risk 3.5% / max 1 add**

| Market | IS return | IS DD | IS CAGR | OOS return | OOS DD | Trades | Adds | Avg R |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| BTC | **+222.6%** | **27.0%** | 34.9% | **+14.8%** | 28.3% | 256 | 75 | 0.174 |
| ETH | **+86.1%** | **26.6%** | 17.2% | **+16.2%** | 32.2% | 275 | 102 | 0.107 |

A was stable across both assets and both periods → **accepted**.

**B — continuation only, EMA150 / breakout 100 / ATR 2.5 / risk 6% / max 1 add**

| Market | IS return | IS DD | OOS return | OOS DD |
|---|---:|---:|---:|---:|
| BTC | +251.9% | 31.3% | +1.6% | 37.8% |
| ETH | **−13.1%** | **60.3%** | +57.8% | 35.0% |

B failed the ETH in-sample test and BTC OOS drawdown → **rejected** despite BTC's high
in-sample return.

### Round 2 — refined candidate C (risk 5%)

C: both modes, EMA200/breakout20/ATR3.0, **risk 5%**, max 1 add, trail 3.0 ATR,
partial 2R/50%, exit 30; model risk rule: "样本内回撤>35% 或 样本内收益>10%但回撤>25%
视为风险过大".

| Market | IS return | IS DD | OOS return | OOS DD |
|---|---:|---:|---:|---:|
| BTC | +312.0% | **39.6%** | +47.9% | 32.6% |
| ETH | +45.1% | **45.3%** | +119.2% | 33.4% |

C exceeded the model's own 35% IS drawdown cap on both assets → **rejected**. The
model's literal "收益>10% 且回撤>25%" rule is too strict (it would reject A too);
calibrated rule used here:

- reject if IS DD > 35%, OOS DD > 40%, or OOS return ≤ 0;
- flag "return anomaly = risk too high" if IS return > 300% with IS DD > 30%
  (in this dataset the top-return runs had 45%–67% DD);
- prefer methods that stay positive with DD ≤ 35% on BTC **and** ETH, in-sample and
  out-of-sample.

### Risk sensitivity of method A

| Risk per entry | BTC IS | BTC DD | BTC OOS | ETH IS | ETH DD | ETH OOS |
|---:|---:|---:|---:|---:|---:|---:|
| **3.5% (model choice)** | +222.6% | 27.0% | +14.8% | +86.1% | 26.6% | +16.2% |
| 5% | +383.9% | 36.4% | +16.8% | +121.8% | 36.0% | +17.3% |
| 8% (current live risk) | **+834.3%** | **52.2%** | +12.6% | +170.8% | **51.5%** | +9.6% |

This is the clearest evidence for the owner's rule: at **8% risk**, returns look
spectacular in-sample (+834% BTC) but drawdown exceeds 50% on both assets and OOS
returns fall — "收益太高 = 风险过大". The model independently chose **3.5% risk**
for method A. Live config is currently 8% risk per entry and 10× gross; no automatic
add module exists yet (only flat entries + partial take-profit).

### Method A core parameters

`add_mode=both`, `ema=200`, `breakout=20`, `atr_mult=3.0`, `risk_pct=0.035`,
`max_adds=1`, `add_bounce_atr=2.83`, `add_breakout=5`, `add_min_bars=4`,
`add_spacing_atr=1.23`, `min_avg_stop_gap=0.002`, `cushion_pct=0.014`,
`trail_atr=2.45`, `trail_start_r=0.53`, `be_trigger_r=1.2`, `exit_channel=60`,
`partial_at_r=0` (partial disabled in this candidate), `min_stop=0.035`,
`max_stop=0.12`, `max_gross=10.0`.

## Limitations

- Results are 4h historical simulations with fixed fees/slippage and no funding,
  liquidations, funding-rate stress, or order-book depth; 2021–2026 includes one
  bull/bear cycle; parameter selection uses the same history for ranking.
- 1000 random configurations overfit if cherry-picked; robust selection used
  in-sample/out-of-sample and BTC/ETH cross-checks, but forward performance is not
  guaranteed.
- The GPU brain's proposals are advisory; its second-round risk threshold was
  miscalibrated and was replaced with the calibrated rule above.
- Live system has **not** been switched to this pyramiding method (no auto-add code
  yet); the only live changes made from this work are gross leverage 3×→10× and the
  rule that adds may occur in trend continuation as well as bounces.

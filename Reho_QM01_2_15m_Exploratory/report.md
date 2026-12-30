# QM01.2 — 2026 BTC 15m Exploratory Backtest

**Status: `EXPLORATORY_NOT_PROMOTABLE`**  
**Date:** 2026-12-30 UTC  
**Authorization:** owner explicitly authorized exploratory use of the existing local 2026 15m data; D01-A rights remain HOLD and the license/data-rights question is not cleared.  
**No download, no data mixing, no exchange/account/order, no live service, no production/approval/leverage/risk change.**

## 1. Data and scope

Only the existing local 2026 BTC 15m files were used:

- `outputs/trace-web-2026-12-v1/data/BTCUSDT/bars-2026-11.jsonl`
- `outputs/trace-web-2026-12-v1/data/BTCUSDT/bars-2026-12.jsonl`
- `outputs/decisions_15m_btc.jsonl` (features/signals; joined on `open_ms`)

Joined result: **2733 bars**, **2026-11-17 12:00 UTC → 2026-12-15 23:00 UTC** (about 30 days). This is not full-year 2026 and is not a license-cleared dataset. The earlier `decisions_15m_btc.jsonl` has 2864 rows; the 15m OHLC join leaves 2733 complete bars.

**Important scope limitation:** QM01.1's full State64 Ladder is daily BTC / 4h semantics and requires a long warm-up; 30 days of 15m data cannot compute that history. This run is therefore a **15m exploratory adapter**, not a completed QM01.1 State64 full replay. The baseline action is the local 15m v3 signal (`signals.short`), not a newly fitted State64 daily/4h strategy. A0/A1 therefore share the same 15m actions; the A0/A1 reference-ledger distinction from QM01.1 is not separately tested in this adapter.

## 2. HMM fix actually tested

The HMM was fit on the first 60% of the joined rows (1639 rows); the remaining 1094 rows are post-TRAIN out-of-sample. Transitions were counted only for **adjacent bars, both valid, with `delta = 15m`**, not with a whole-series validity mask.

Observed-state proxy: `features.v_state` (`down=0`, `flat=1`, `up=2`). The corrected transition counts are non-uniform:

```
[[31, 1, 0],
 [1, 1539, 3],
 [0, 3, 45]]
```

and the row-normalized matrix is:

```
[[0.9542, 0.0382, 0.0076],
 [0.0008, 0.9971, 0.0021],
 [0.0051, 0.0667, 0.9282]]
```

So the original whole-mask bug (which produced a uniform matrix) is no longer present. This HMM uses an observable proxy, not hidden ground truth; it is not official Reho/Jiangliu/Chronos inference. The flat state dominates the proxy, so HMM signals are selective.

## 3. Accounts and single-module variants

10 accounts, **1000 USDT each, total 10,000 USDT**. The 10 accounts are 10 controlled variants, not 10 copies of one strategy:

| Account | Module changed vs baseline | Risk | Cost | Time stop | Trail |
|---|---|---:|---:|---:|---:|
| A0 | baseline 15m v3 signal | 2% | 7 bps | 16 bars | 1.5 ATR |
| A1 | same baseline (15m adapter; A1 ledger not separately applied) | 2% | 7 bps | 16 bars | 1.5 ATR |
| B | HMM state | 2% | 7 bps | 16 bars | 1.5 ATR |
| C | HMM + duration/failure veto | 2% | 7 bps | 16 bars | 1.5 ATR |
| F | kNN state baseline | 2% | 7 bps | 16 bars | 1.5 ATR |
| B_loose | HMM signal threshold lowered to 0 | 2% | 7 bps | 16 bars | 1.5 ATR |
| B_time8 | B with time stop 8 bars | 2% | 7 bps | 8 bars | 1.5 ATR |
| B_trail | B with tighter trail 1.0 ATR | 2% | 7 bps | 16 bars | 1.0 ATR |
| B_risk1 | B with 1% risk | 1% | 7 bps | 16 bars | 1.5 ATR |
| B_cost14 | B with 14 bps cost per side | 2% | 14 bps | 16 bars | 1.5 ATR |

Full lifecycle: next-open short entry, 1.5 ATR initial stop, 2R target, trailing stop after 1R, time stop, gap/stop-first handling, 7 bps/side (14 bps stress), minimum notional 50 USDT, 0.001 BTC quantity step. No partial-fill split was applied in this 15m adapter; that remains a gap versus QM01.1's full Ladder engine.

## 4. Full 30-day account result

| Account | Final equity | Return | Trades | Win rate | Max DD |
|---|---:|---:|---:|---:|---:|
| A0 | 734.49 | -26.55% | 52 | 30.8% | 31.59% |
| A1 | 734.49 | -26.55% | 52 | 30.8% | 31.59% |
| B | 1017.26 | +1.73% | 21 | 52.4% | 12.41% |
| C | **1046.52** | **+4.65%** | 22 | 54.5% | 12.82% |
| F | 1025.31 | +2.53% | 41 | 51.2% | 12.56% |
| B_loose | 382.92 | **-61.71%** | 225 | 40.9% | 77.14% |
| B_time8 | 1001.40 | +0.14% | 29 | 51.7% | 13.71% |
| B_trail | 961.72 | -3.83% | 22 | 50.0% | 17.08% |
| B_risk1 | 1012.90 | +1.29% | 21 | 52.4% | 5.93% |
| B_cost14 | 986.72 | -1.33% | 21 | 47.6% | 14.30% |

Sum of the 10 accounts' final equity: **8903.73 USDT** from 10,000 USDT; average **890.37 USDT**. Best full-period account: C +4.65%; worst: B_loose -61.71%.

## 5. Post-TRAIN out-of-sample result

Accounts start flat at the beginning of the 1094-bar test segment; HMM was fit only on the 1639-bar TRAIN segment.

| Account | Final equity | Return | Trades | Win rate | Max DD |
|---|---:|---:|---:|---:|---:|
| A0 | 958.49 | -4.15% | 16 | 37.5% | 11.67% |
| A1 | 958.49 | -4.15% | 16 | 37.5% | 11.67% |
| B | 1075.85 | +7.58% | 2 | 100.0% | 0.95% |
| C | 1075.85 | +7.58% | 2 | 100.0% | 0.95% |
| F | 1084.80 | +8.48% | 18 | 55.6% | 9.69% |
| B_loose | **1256.55** | **+25.66%** | 8 | 87.5% | 2.28% |
| B_time8 | 1049.83 | +4.98% | 2 | 100.0% | 0.95% |
| B_trail | 1075.85 | +7.58% | 2 | 100.0% | 0.95% |
| B_risk1 | 1037.00 | +3.70% | 2 | 100.0% | 0.46% |
| B_cost14 | 1072.64 | +7.26% | 2 | 100.0% | 0.95% |

Sum of OOS final equity: **10645.35 USDT** from 10,000; average **1064.53 USDT**. But B/HMM/C results are only **2 trades** each, and B_loose's OOS +25.66% is the same variant that lost -61.71% over the full 30-day period. This is exactly the instability/overfitting risk; the OOS sample is only 11 days and 10 variants were compared.

## 6. Interpretation

1. **The HMM transition fix is effective computationally**: transitions are counted and non-uniform; the original uniform-matrix bug is gone.
2. **HMM state does not establish a robust edge**: B improves the full-period baseline substantially (+1.73% vs -26.55%), but its OOS has only 2 trades; B_loose illustrates severe instability. C's full-period +4.65% is based on 22 trades and does not change the OOS trade count meaningfully.
3. **Cost/trail/risk variants**: B_cost14 turns +1.73% into -1.33% full-period; tighter trail turns +1.73% into -3.83%; 1% risk reduces drawdown to 5.93% and return to +1.29%. These are single-module sensitivities, not a strategy.
4. **F (kNN)** has more trades (41 full / 18 OOS) and +2.53% / +8.48%, but remains a state-probability baseline, not economic proof.
5. **A0/A1** are identical in this 15m adapter; the QM01.1 A0/A1 full-ledger correction cannot be claimed here. The baseline 15m v3 signal itself is weak over this sample (-26.55% full, -4.15% OOS).
6. **No promotion.** This is an exploratory 30-day, one-regime (down trend) exercise on unlicensed local data. It is not official QM01.2 full State64 validation and not a deployable strategy.

## 7. Required next step for a real QM01.2

To complete the originally requested QM01.2 rather than this 15m adapter, we need:

- a licensed, continuous 2026 (or longer) BTC 15m/4h/1d dataset with availability and event times;
- enough history for State64 daily/4h warm-up and a proper TRAIN/VALID/SEALED split;
- the full QM01.1 State64 Ladder replay engine with A0 original ledger, A1 reference ledger, B HMM, C duration, F kNN, D/E HOLD, partial exits and cost/funding;
- no parameter tuning on SEALED; independent KTB reconciliation;
- explicit rights clearance (D01-A) and no live/exchange/account/order action.

Until then: **QM01.2 full = HOLD**; only this **15m exploratory adapter** has been run and must remain `EXPLORATORY_NOT_PROMOTABLE`.

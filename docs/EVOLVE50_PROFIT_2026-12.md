# Profit-Objective 50-Round Evolution (2026-12-17)

The previous 50-round run used **Calmar (risk-adjusted return)** as fitness and
therefore preferred 3.43% risk / 27% drawdown / no adds. Owner's correction:
reward must be **profit**, with the only hard risk gate being **max drawdown ≤ 68.2%**
(plus stop 3.5%-12%, risk/entry ≤8%, gross ≤10×, IS/OOS returns positive, enough trades).
This run uses:

- **Reward/fitness = profit** = geometric mean of full-period (2021-2026) compounded
  growth on BTC and ETH: `sqrt((1+R_BTC)*(1+R_ETH)) - 1`.
- Hard validity: all four IS/OOS returns (BTC/ETH) > 0; IS DD ≤ 68.2%; OOS DD ≤ 68.2%;
  sufficient trades. No Calmar in the reward.
- Model allowed to reject the owner's approach; risk up to 8%, adds 0-3, gross up to 10×.

## Result: reward change completely changed the winner

Best gene (fitness 37.66 = +3765.6% geometric full-period growth):

- `trend_breakout`, direction **trend**, **add_mode both, max_adds 1**, risk **7.93%**
- EMA fast/slow **37/195**, Donchian **20**, ATR stop **3.0×**, trailing **2.8046 ATR**
  (start 0.573R), breakeven 1.2R, exit **EMA37/195 cross**, partial off, max gross 10×.

| Market | Full 2021-2026 | IS 2021-2024 | IS DD | OOS 2025-2026 | OOS DD | Trades | Adds |
|---|---:|---:|---:|---:|---:|---:|---:|
| BTC | **+4098.0%** | +2377.9% | 51.7% | +69.4% | 45.3% | 223 | 82 |
| ETH | **+3459.4%** | +420.8% | 56.2% | +583.4% | 52.2% | 236 | 113 |

- Valid genes: 123 / 207. **All valid genes were trend_breakout**; add modes among
  valid: both 113, none 5, continuation 4, bounce 1. Max DD among valid = 68.12%.
- Model's 50 proposals: 30 mean_reversion, 9 momentum, 7 trend_pullback, 4 trend_breakout;
  **only 1 was valid** (trend_breakout both/both risk 8%, fitness 1.44). The best gene
  came from local mutation/crossover (fitness 37.66), not from the 7B model.
- The 7B final narrative is again unreliable: it says "多空都做、反弹加仓" and
  "rejects_user_method=否"; the actual best gene is direction `trend`, add_mode `both`.

## Dollar translation (wallet = 70.598 USDT; returns scale linearly with capital)

| Return | Profit on 70.598 USDT | Ending |
|---|---:|---:|
| +152.8% (previous no-add best, IS 4y) | +107.87 | 178.47 |
| +165.1% (same, ETH IS 4y) | +116.56 | 187.16 |
| +222.6% (method A, BTC IS 4y) | +157.15 | 227.75 |
| +834.3% (method A at 8% risk, BTC IS 4y) | +589.00 | 659.60 |
| +53.2% (no-add best, BTC OOS 2y) | +37.56 | 108.16 |
| Profit-run best BTC full 6y | +2893.13 | 2963.73 |
| Profit-run best ETH full 6y | +2442.28 | 2512.88 |
| Profit-run BTC IS 4y | +1678.73 | 1749.33 |
| Profit-run BTC OOS 2y | +49.00 | 119.59 |

For 1,000 USDT capital: +152.8% = +1,528; +834.3% = +8,343; profit-run BTC full period
+4098% = +40,980; ETH +3459% = +34,594. All percentages are **total compounded over
the stated period**, not annual.

## Risk interpretation

- Under profit-first reward, the optimizer pushes to the risk limit: best DD 51.7%/56.2%
  in-sample, 45.3%/52.2% OOS; some valid genes reach 68.12% DD. Raising the risk cap
  to 8% and allowing adds is what produced the much larger returns.
- In-sample returns are much stronger than OOS on BTC (+2377.9% vs +69.4%); the huge
  full-period multiple is driven by in-sample compounding and high risk. Treat 40x/35x
  as simulated/overfit upper bounds, not forward expectations.
- Hard risk rule remains: reject if DD > 68.2% or OOS return ≤0. With profit as reward,
  returns are limited mainly by the 68.2% DD cap; no separate "return too high" cutoff
  is needed, but high returns are associated with near-cap drawdowns.
- Live system still uses the 15m confirmation stack (risk 8%, gross 10×, stop
  3.5%-12%, no auto-add); this 4h profit method is research-only and not deployed.

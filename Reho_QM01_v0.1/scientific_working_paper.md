# Reho: A State-Aware Quantitative Model for Market Dynamics and Risk-Constrained Decision Research

**《江流模型：面向市场动力学与风险约束决策研究的状态感知量化模型》**

**Reho QM01 v0.1 — 2026-12-30 UTC — research candidate, synthetic only**

## Abstract

QM01 joins State64 observed state, a Reho state-probability/duration/failure model, a bounded decision function, independent risk/executability gates, a self-financing event ledger, SN50/SN8 evidence panels and Monte Carlo risk analysis. It is a research contract, not a live strategy. Real BTC data remain HOLD under D01-A; D (Chronos) and E (Reho+Chronos) remain HOLD because no H02/H01 GPU authorization exists. B/C use the contract's auditable HMM/duration implementation, not an E08 checkpoint.

On 256 new QM01 synthetic worlds (8 TRAIN/4 CAL/2 VALID/2 SEALED per class; daily/4h half), MATLAB/Python reference vectors match and KTB recomputes the reference probability/ledger; 1536 synthetic rows and 384 Monte Carlo rows pass structural verification. On SEALED synthetic worlds B improves Brier (0.727 vs 1.195 A1) but has lower final wealth (996.17 vs 999.91); C is near cash (1000.36, 4.16 fills, trend retention 0.001); F has the best Brier/trend score but final wealth 869.39 and max drawdown 0.166. Monte Carlo (64 new synthetic worlds) shows F risk-breach rate 43.75%. No candidate demonstrates a robust post-cost economic improvement without risk/turnover deterioration. Result: **NOT_SUPPORTED / HOLD for real evidence; no promotion.**

## 1. Model

Visible information \(\mathcal I_t\) contains only event and availability times \(\le t\):
\[
\mathcal I_t=\sigma\{y_i:\operatorname{event\_at}_i\le t,\operatorname{available\_at}_i\le t\},\qquad b_t=\phi_{64}(\mathcal I_t).
\]
BTC daily and ETH 4h semantics are separate. Latent state \(z_t\in\{\mathrm{down},\mathrm{range},\mathrm{up}\}\) with posterior \(p_t(k)=\Pr(z_t=k\mid\mathcal I_t)\). Base HMM update:
\[
\tilde p_t(k)=\sum_j p_{t-1}(j)A_{jk},\qquad
p_t(k)=\frac{\ell_k(y_t)\tilde p_t(k)}{\sum_m\ell_m(y_t)\tilde p_t(m)}.
\]
Group C adds a duration hazard \(h_k(d)\):
\[
A_{jk}(d)=\begin{cases}1-h_j(d),&k=j,\\ \frac{A_{jk}}{1-A_{jj}}h_j(d),&k\ne j,\end{cases}\qquad f_t=h_{\hat z_t}(d_t).
\]
B/C/F share decision \(p(\mathrm{up})-p(\mathrm{down})>0.15\) or reverse; C vetoes when \(f_t>0.5\). A0/A1 use frozen State64 side; F is a TRAIN kNN baseline (k=15); C0 is cash. The independent risk gate does not increase leverage, risk budget or exposure.

Self-financing ledger:
\[
B_t=B_{t-1}-\Delta Q_tP^{fill}_t-C_t,\quad Q_t=Q_{t-1}+\Delta Q_t,\quad W_t=B_t+Q_tP^{mark}_t.
\]
Signal at close \(t\), fill at open \(t+1\), mark at close \(t\); no overlapping four-bar prediction is compounded four times. A1 reference ledger:
\[
R_0=|q||P_{entry}-P^{stop}_0|,\quad R^{A1}_{rem}=|q|\max(0,s(P_{entry}-P^{stop})),\quad L^{A1}=|q|\max(0,s(P^{stop}-P_{entry})).
\]
A0 uses \(|q||P_{entry}-P^{stop}|\). Partial reductions, gaps, fill failures and duplicate events are preserved.

## 2. Groups and protocol

A0 original State64; A1 corrected ledger; B HMM; C duration/failure; D Chronos HOLD; E Reho+Chronos HOLD; F kNN; C0 cash. New QM01 worlds: 4 classes (trend/range/switch/noisy) × 16; seeds `1200000 + class*1000 + j*29 + 11`; 8/4/2/2 split; daily/4h half. Train only on TRAIN; H01/H02 sealed results are not reused as independent QM01 tests. Synthetic capital 1000, 5 bps/side, 1% risk, 2.5 ATR; min-notional rejection recorded. SN50/SN8/economic panels remain separate; no single composite score.

## 3. Results

| Group | Brier | ECE | Trend retention | Wrong exit | Final wealth | Max drawdown |
|---|---:|---:|---:|---:|---:|---:|
| A0/A1 | 1.1945 | 0.5973 | 0.1726 | 0.6490 | 999.91 | 0.0524 |
| B | 0.7271 | 0.1956 | 0.0757 | 0.8321 | 996.17 | 0.0203 |
| C | 0.8983 | 0.3984 | 0.0010 | 0.9960 | 1000.36 | 0.0016 |
| F | **0.6137** | **0.1690** | **0.6732** | **0.1501** | 869.39 | 0.1663 |
| C0 | 0.6667 | 0.1019 | 0.0000 | 1.0000 | 1000.00 | 0.0000 |

**Interpretation.** B has probability skill but lower final wealth and higher wrong-exit rate; it is not an economic improvement. C's duration/failure veto is too conservative and is effectively cash; its tiny edge is not trend capture. F has strong probability/trend metrics but very high turnover and drawdown; it loses money. No candidate beats A1 on net wealth without risk/turnover cost. Monte Carlo (256 new worlds): A1 984.92, B 992.08, C 1000.33, F 839.05; F risk-breach 43.75%. D/E untested. **Conclusion: NOT_SUPPORTED / HOLD, no promotion; retain A1 as simpler reference.**

## 4. Verification and limits

- MATLAB/Python reference vectors match: posterior `[0.050591, 0.251298, 0.698111]`; fixed-hold 100→105 final wealth 1.05; A1 remaining risk 0 / locked profit 1.
- KTB PASS: reference vectors, 1536 synthetic rows, groups A0/A1/B/C/F/C0, 384 Monte Carlo rows, historical HOLD.
- H02 preflight Go tests for SN8/SN50 V2 pass; C/D/E and historical BTC HOLD.
- D/E (Chronos) no GPU authorization; official Reho/Jiangliu and Chronos not used; B/C are the QM01 HMM/duration contract implementation.
- Real data, real costs, real execution, real fine-grained SN8 trajectories and real OOS are HOLD; coarse event ledgers are not 180-second SN8 evidence.
- All results synthetic; no profit claim, no live authority, no production change.

## 5. Figures

Ten MATLAB figures are in `figures/` (state probability timeline, 64-state transition, persistence/failure, calibration, counterexample, event-ledger net wealth, drawdown/risk, cost sensitivity, Monte Carlo terminal distribution, paired net utility). The PDF paper is `scientific_working_paper.pdf`.

## Data / Ethics / Funding / Conflicts / AI disclosure

Data Availability: synthetic worlds and audit metadata only; no real BTC data, no source/config secrets. Ethics: no human subjects, no exchange/account/order/live action. Funding: none. Conflicts: none known. AI Disclosure: AI assisted code and writing; computations reproducible from scripts/manifests.

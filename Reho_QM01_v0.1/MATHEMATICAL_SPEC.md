# Reho Quantitative Model 01 (QM01) — Mathematical Specification v0.1

Date: 2026-12-30 UTC. Status: research candidate; not validated; no real BTC data; no live authority.

## 1. Unified object

QM01 is a **state-aware quantitative model**, not a new indicator. It joins, but keeps separate:

- State64 deterministic observed features \(b_t=\phi_{64}(\mathcal I_t)\in\{0,1\}^6\), with BTC daily and ETH 4h semantics versioned separately;
- Reho latent state \(z_t\in\{\text{down},\text{range},\text{up}\}\), posterior \(p_t(k)=P(z_t=k|\mathcal I_t)\), duration and failure probability;
- a bounded candidate decision function;
- an independent risk/executability gate \(G\);
- a self-financing synthetic event ledger;
- SN50 (forecast/feature evidence), SN8 (capital-survival evidence), and net economic evidence, kept as separate panels.

Visible information at decision \(t\) is
\[
\mathcal I_t=\sigma\{y_i:\mathrm{event\_at}_i\le t,\ \mathrm{available\_at}_i\le t\}.
\]
No future event, later availability, or hidden truth may enter features. For synthetic worlds, generator truth is used only to fit/evaluate the synthetic model; it is never an input to the filter. For real markets, hidden states are replaced by preregistered observable proxy events and later outcome evaluation.

## 2. State update

Base transition matrix \(A_{jk}=\Pr(z_t=k|z_{t-1}=j)\); observation likelihood \(\ell_k(y_t|\mathcal I_{t-1};\theta)\). The filter is
\[
\tilde p_t(k)=\sum_j p_{t-1}(j)A_{jk},\qquad
p_t(k)=\frac{\ell_k(y_t)\tilde p_t(k)}{\sum_m\ell_m(y_t)\tilde p_t(m)}.
\]
Group B uses a fixed HMM transition/emission estimated on TRAIN only. Group C adds a duration-aware hazard \(h_k(d)\) estimated from TRAIN state-run lengths:
\[
A_{jk}(d)=\begin{cases}1-h_j(d),&k=j\\ \dfrac{A_{jk}}{1-A_{jj}}h_j(d),&k\ne j,\end{cases}
\qquad f_t=h_{\hat z_t}(d_t),
\]
where \(d_t\) is the observed run length of the posterior argmax and \(f_t\) is the duration/failure signal. C uses the same probability input as B but applies the preregistered failure veto \(f_t>0.5\). No parameter is tuned on SEALED.

F (simple strong baseline) uses a phase-space kNN library built only from TRAIN features/labels; C0 is cash.

## 3. Decision and gate

For B/C/F, a long/short signal is emitted when \(p_t(\text{up})-p_t(\text{down})>0.15\) or the reverse; otherwise flat. C additionally vetoes when \(f_t>0.5\). A0/A1 use the frozen State64 side rule. The decision is bounded to the original holding/waiting/exit direction; it does not increase leverage or the risk envelope.

The event ledger uses signal at close \(t\), fill at open \(t+1\), mark at close \(t\):
\[
B_t=B_{t-1}-\Delta Q_tP^{fill}_t-C_t,\qquad Q_t=Q_{t-1}+\Delta Q_t,\qquad W_t=B_t+Q_tP^{mark}_t.
\]
No overlap of a four-bar prediction is counted as four independent returns: the QM01 reference fixed-hold vector uses one initial fill and terminal marking. Costs are 5 bps per side; synthetic capital is 1000 units; minimum-notional rejection is recorded. Missing/unknown bars abstain; no fill, no forward fill.

## 4. Risk ledger

Initial risk \(R_0=|q|\,|P_{entry}-P^{stop}_0|\); remaining risk
\[
R^{A1}_{rem}=|q|\max(0,s(P_{entry}-P^{stop})),\qquad L^{A1}=|q|\max(0,s(P^{stop}-P_{entry})).
\]
A0 uses \(|q|\,|P_{entry}-P^{stop}|\) with no locked-profit separation. A1 is the primary financial baseline; A0/A1 differences in the reference ledger are reported separately. Partial reductions, gap/fill failure and duplicate events are retained.

## 5. Groups and gates

A0 original State64; A1 corrected reference ledger; B A1+HMM state; C A1+duration/failure; D A1+Chronos; E A1+Reho+Chronos; F A1+kNN; C0 cash. D/E remain HOLD without an authorized frozen Chronos/Reho H02/H01 checkpoint and GPU allocation. Historical BTC remains HOLD under D01-A.

## 6. Evidence separation

SN50: forecast/feature information (Brier, ECE, log loss, direction/state); SN8: capital survival with UTC day-open and ≤180s samples (not faked from coarse bars); economic: self-financing event ledger net wealth, max drawdown, tail loss, turnover. No composite score is used; no prediction gain is automatically economic profit.

## 7. Reference vectors

The Python and MATLAB reference implementations must agree on: posterior normalization, transition, fixed-hold 100→105 final wealth 1.05, cash benchmark 1.0, non-overlapping return accounting, A1 initial/remaining/locked risk, duplicate events and invalid inputs. See `reference_vectors/`.

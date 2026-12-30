# Reho BTC Financial Validation v0.1 — pre-registered protocol (not executed)

**Status:** HOLD at preflight. This protocol is written so that a future rights-cleared run cannot choose thresholds, datasets, metrics or event labels after looking at outcomes. It is **not** evidence that F01–F04 ran. See `audit/preflight_report.json` for the blocking gates.

## Common data and execution contract

- Instrument: BTC spot; only an owner-authorized, rights-clear, hash-frozen dataset may enter. Source rights/license receipt must bind `data_sha256`.
- UTC bars, closed candles only, `available_at` not before interval close. No forming candles, no forward fill, no silent gap repair. Any window intersecting a declared gap is excluded and counted; missing/late/stale evidence is UNKNOWN.
- Development, validation, and sealed test are chronological half-open ranges. Purge and embargo are at least the maximum label/holding window. Sealed labels may not be read for training, model selection, feature/hyperparameter choice or thresholding.
- One common observation opportunity grid, capital, risk budget, execution assumptions, costs and denominators across all arms. Signals use information available at the decision cutoff; execution at the next bar open. Fractional long/flat, no leverage in v0.1.
- Primary financial metric: paired terminal net wealth difference (challenger minus baseline), after fees/slippage, same capital and risk budget. Secondary: compounded growth, max drawdown, time under water, tail loss, turnover, exposure, risk-limit breaches, concentration, UNKNOWN coverage, missed trends and false exits. Accuracy alone is not a success criterion.
- Costs: base scenario and pre-registered stress grid (fees, slippage, failed fills; funding only if a legal, point-in-time funding dataset exists). Costs are never removed to make a result positive.
- All ledgers record every simulated fill, rejected/unknown/missing decision, cost, exposure, mark and reason. The complete denominator is reported; selective reporting is prohibited.
- Independent KHS replay and KTB recomputation must match the exact ledger and key metrics before the next stage. A mismatch is HOLD, not a new threshold.

## F01 — real data and financial baseline

1. Audit references #83, #1140, #955, #1463, PR #1141/#1144 and the existing Go/Python/MATLAB runners; record versions, code hashes and HOLD evidence.
2. Vault the a rights-cleared frozen BTC artifact: source, license/receipt, UTC availability, closed-only, duplicates, continuity/gaps, OHLC coherence, hash and row count. If rights or completeness is unclear → HOLD.
3. Pre-register development/validation/sealed ranges, purge/embargo, feature/label horizon, costs and event definitions. Freeze before inspecting sealed outcomes.
4. Arms: cash, simple hold, and the frozen existing trend baseline (#1140/RHEO-BASE; exact code hash). Any missing baseline contract is HOLD.
5. Produce full ledgers and net wealth for all arms; KHS vs KTB must agree on the same artifact and configuration.
6. **Gate:** KHS raw replay and KTB independent recomputation match; same data/config yields the same ledger. F02 is not allowed until F01 passes.

## F02 — incremental utility of Reho state

- Arms: A frozen trend baseline; B A + validated Reho state estimate; C B + calibrated hypothesis-failure judgment; D same-information/same-budget simple state baseline (strong control).
- B/C modules must have passed the actual #1145/#1143 calibration and independent acceptance. If not, B/C remain HOLD; no improvised parameters.
- Common opportunity grid, risk budget, timeline, execution and costs. Main outcome: paired terminal net wealth difference after costs, not model accuracy. Report negative transfer and all failures.
- **Gate:** pre-registered ≥5% score improvement (or the pre-registered financial utility threshold) with a paired 95% trajectory/block-bootstrap lower bound >0, no material drawdown/tail-loss/coverage violation; otherwise NOT SUPPORTED/HOLD as appropriate.

## F03 — failure attribution and trend persistence

- Event-by-event: unnecessary simulated exits and repeated switches while trend persists; loss from remaining exposed after trend failure; errors prevented by abstention and true trends missed because of it; latency, false positives and net utility of state transitions.
- Stratify by up, down, range and noise layers. Event labels are only for post-hoc evaluation; never used in the decision. All failed events are retained.
- MATLAB timelines and representative positive/negative cases are required.
- **Gate:** failure attribution must be reproducible and consistent across independent blocks; otherwise HOLD. No post-sealed relabeling.

## F04 — real costs, risk and stability

- Pressure-test the frozen F02/F03 candidate; separate fees, slippage, failed fills and (only if legally available) funding.
- Historical independent blocks and walk-forward windows; keep true out-of-sample ranges. Monte Carlo repetitions are not new market samples.
- Match capital and risk budget. Report terminal wealth, max drawdown, tail loss, turnover, exposure, return concentration, risk-limit breaches and UNKNOWN coverage.
- **Gate:** stable gain over the strong baseline; no dependence on a few events; survives cost stress and risk limits. If not → NOT_SUPPORTED; if sample/cost evidence insufficient → HOLD. No live strategy is produced.
- Only after every scientific and independent gate passes may a next-round position-management research proposal (#1479/#1486) be considered.

## Preflight result in this package

`data_rights=HOLD`, `real_market_replay_license=HOLD`, `referenced_gates=HOLD`, `data_integrity=PASS_WITH_DECLARED_GAPS`, `existing_modules=PASS_WITH_HOLD` (#1463 benchmark absent). Therefore F01 is **not executed**; F02–F04 are **not started**. No thresholds were tuned because no outcome was observed.

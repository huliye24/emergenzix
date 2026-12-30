# Reho BTC Financial Validation v0.1: Preflight HOLD and the limits of an unlicensed market test

**Program:** Reho BTC Financial Validation v0.1 (BTC-F01–F04).  
**Date:** 2026-12-30 UTC. **Mode:** offline research; no account, order, deployment or production mutation.  
**Status:** **HOLD at preflight.** No F01 baseline, F02–F04 experiment, financial ledger or return claim exists.

## Abstract

The program asks whether using Reho is better than not using Reho on BTC. Before any real-market replay, the protocol requires a rights-clear, hash-frozen dataset, an accepted real-market replay license, and completion of the existing data-readiness gates. The available candidate artifact is a Binance public-archive BTCUSDT 4h series containing 20,108 closed bars from 2017-08-17 to 2026-10-31; its SHA256 matches its manifest (`7e5c8e…`), it has no duplicate timestamps, no imputed rows and coherent OHLC, but it has 31 declared gaps > 4h and 11 rows with availability after close. More importantly, current repository evidence records that data rights and the real-market replay license are not cleared: #1140's 2026-12-28 review is HOLD, #83's real-data gate remains open, #955 is open, and #1463 has no accepted real-data benchmark on this base. PR #1141 explicitly withholds Binance-derived numerical results/source-derived artifacts pending source-specific rights review. Under the task's own gate, rights/completeness uncertainty forces HOLD. Therefore the scientific answer is **UNKNOWN/HOLD**, not “Reho works” or “Reho fails.” No financial figure was generated, because generating one without F01 would be fabrication. The eight delivered MATLAB figures are explicitly preflight audit figures.

## 1. Question and pre-registered gate

The question is deliberately financial: does using Reho improve net terminal wealth after costs relative to cash, buy-and-hold and a frozen trend baseline, on the same opportunities, capital, risk budget and execution assumptions? Accuracy, a pretty equity curve or a Monte Carlo repetition cannot replace that paired financial comparison.

The protocol requires:

1. a rights-clear, hash-frozen BTC dataset with UTC availability, closed candles and auditable gaps;
2. a valid real-market replay license;
3. pre-registered development/validation/sealed ranges with purge/embargo and no sealed tuning;
4. KHS raw replay matching KTB independent recomputation on the exact ledger;
5. only then F02–F04. A failed gate stops the chain; it is not a parameter to tune.

## 2. Evidence audit

### 2.1 References and existing runners

- **#83 (E0 BTC data readiness): OPEN.** The Go contract (`btc_readiness.go/tests`) exists, but comments leave the issue open pending the original E0 real-data readiness gate and SEALED_TEST audit.
- **#1140 (RHEO-BASE v0): OPEN.** PR #1141 merged the deterministic dual-trend code; the issue remains open. The 2026-12-28 review explicitly records HOLD: real-market replay license, original actual availability, real forward replay and fee/risk gates are unmet.
- **#955 (VI03 KHS independent replay/real frozen-data gate): OPEN.** It depends on the real data freeze and has no accepted empirical replay.
- **#1463 (T324.7 trend-persistence benchmark): OPEN.** The allowed benchmark files are not present on this base; there is no accepted real-data comparison.
- **PR #1141 (RHEO-BASE code): MERGED code-only.** Its body says Binance-derived numerical results and source-derived data artifacts are withheld pending source-specific rights review.
- **PR #1144 (RHEO-BELIEF code): MERGED code-only.** Real likelihoods, transition probabilities, evidence independence, thresholds, rights-cleared point-in-time data and OOS remain HOLD.

The existing Go contracts were not modified. A targeted audit run of `go test -count=1 ./historical -run 'TestRHEO|TestBTCReadiness'` on this base returned `ok` in 4.216 s; this verifies the code contract, not real-market validity. The toolchain audit records Go 1.26.2 and Python 3.11.9.

### 2.2 Candidate data artifact

The only large candidate is `frozen-btcusdt-4h.parquet` (local research artifact, 1,777,434 bytes, SHA256 `7e5c8e94547f2b1c4c74473e3c1fca22ad50846b72ac5d09bfcf9ebcad76632f`, matching its manifest). Table 1 summarizes the preflight audit.

| Check | Result |
|---|---|
| Rows / coverage | 20,108 bars; 2017-08-17 04:00 UTC to 2026-10-31 20:00 UTC |
| Closed / imputed | 20,108 closed; 0 imputed |
| Duplicates / cadence | 0 duplicates; 0 gaps < 4h |
| Declared gaps | **31 gaps > 4h** (8–60 h; max 60 h) |
| OHLC / prices | 0 incoherent; 0 non-positive |
| Availability | 11 rows `available_at > close_time`; `available_at` not invented |
| Hash | Matches manifest |
| Rights | **HOLD_UNRESOLVED** |
| Real replay license | **HOLD** |

The gap and availability facts matter for a future F01: gap-intersecting windows must be excluded and counted; no fill may be synthesized. But the rights/replay gate dominates: the artifact is Binance-derived and no SHA256-bound rights clearance or real-market replay license exists. Public archival availability and a legal-public-data path in documentation are not the same as the current authorization required by this program.

## 3. Why no F01–F04 run

`run_reho_btc_financial.py --stage preflight` returned HOLD with blocking gates: `data_rights`, `real_market_replay_license`, `referenced_gates`, `data_integrity` (`PASS_WITH_DECLARED_GAPS`, counted blocking because continuity is not complete) and `existing_modules` (`PASS_WITH_HOLD`; #1463 benchmark absent). The runner refuses `freeze`, `run` and `verify` on this state. No ledger was created; no model was fit; no threshold was chosen; no financial figure was generated.

This is the correct result under the task's own rules, not an implementation shortcut. A “weaker” answer with a plausible-looking equity curve would be worse: it would turn an unresolved rights/permission gate into an apparent market result.

## 4. Answer to the final question

**We cannot yet say whether using Reho is better than not using Reho.** F01 was not run because the data-rights and real-market replay gates are HOLD. This is not evidence that Reho is ineffective; it is evidence that the financial question is not yet admissible. No failure of Reho has been demonstrated, and no success has been demonstrated.

## 5. Minimal next experiment

1. Obtain a `data_sha256`-bound rights clearance and a real-market replay license for one frozen BTC dataset; record reviewer, license ID, effective interval and exact artifact SHA.
2. Re-run preflight. Only on PASS, freeze F01 protocol/code/input and run F01 with cash, simple hold and the frozen trend baseline; KHS and KTB must reproduce the same complete ledger.
3. If F01 passes, run F02 with the validated Reho modules. B/C without valid #1145/#1143 calibration remain HOLD; no improvised parameters.
4. Only after independent acceptance may one proceed to F03 and F04. F04 produces no live strategy.

## 6. Deliverables and limitations

This HOLD package includes the runner, audit JSON/CSV, data provenance, gate evidence, an Excel audit workbook, eight MATLAB **audit** figures, the paper/report/negative record, KTB preflight receipt and a code/docs evidence ZIP. Raw market data is not copied into the evidence ZIP; the local artifact is referenced by hash and path. The requested eight **financial** figure classes are not produced because F01 did not run. No real order, account, deployment, production service, E08/E09 or JL_CUDA resource was touched. No human peer review is claimed.

## References

1. Reho BTC Financial Validation v0.1 task contract, 2026-12-30.
2. Emergenzix issue #83, E0 BTC data readiness and chronological evaluation contract (OPEN).
3. Emergenzix issue #1140, RHEO-BASE v0 dual-trend baseline (OPEN; 2026-12-28 HOLD review).
4. Emergenzix issue #955, VI03 KHS independent replay and real frozen-data gate (OPEN).
5. Emergenzix issue #1463, T324.7 trend-persistence financial benchmark (OPEN).
6. Emergenzix PR #1141, RHEO-BASE v0 code merge (MERGED; data/rights withheld).
7. Emergenzix PR #1144, RHEO-BELIEF v0 code merge (MERGED; real evidence HOLD).
8. `docs/BTC_DATA_INGESTION.md`, `docs/DATA_LAKE_BTC_2017_CURRENT_ACCEPTANCE.md`, `docs/DATA_LAKE_BTC_V2_ACCEPTANCE.md` (offline research/data-lake acceptance; no LIVE permission).

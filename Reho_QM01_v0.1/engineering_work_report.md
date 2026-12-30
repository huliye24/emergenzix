# Reho QM01 v0.1 — Engineering Work Report

**Date:** 2026-12-30 UTC. **Status:** synthetic only; historical HOLD; D/E HOLD; no promotion.

## Commands and results

```bash
matlab -batch "run_reho_qm01('reference')"
python run_reho_qm01.py --stage preflight
python run_reho_qm01.py --stage freeze
python run_reho_qm01.py --stage synthetic --resume
python run_reho_qm01.py --stage historical --resume
python run_reho_qm01.py --stage monte-carlo --resume
python run_reho_qm01.py --stage verify
matlab -batch "run_reho_qm01('report')"
```

- Reference vectors: MATLAB and Python agree; KTB recomputes probability posterior and A1 ledger; fixed-hold 100→105 returns 1.05, cash 1.0.
- Synthetic: 256 new worlds, 1536 rows (6 groups), groups A0/A1/B/C/F/C0; D/E HOLD.
- Monte Carlo: 256 new worlds, 384 rows; separate synthetic risk panel.
- Historical: `historical/historical_hold.json`; no rights-cleared data; HOLD.
- KTB: `independent_verification/ktb_qm01_receipt.json` PASS (synthetic only).
- MATLAB report: 10 figures in `figures/`; PDF paper 7 pages.

## Main findings

- A0/A1 final wealth 999.91 (5 bps costs); A0/A1 identical in event-replay actions, A1 ledger differ only in reference risk accounting.
- B: Brier 0.7271 vs A1 1.1945; final wealth 996.17; maxDD 0.0203; trend retention 0.0757; wrong exit 0.8321.
- C: Brier 0.8983; final wealth 1000.36; only 4.16 fills; trend retention 0.0010; duration veto too conservative.
- F: Brier 0.6137; trend retention 0.6732; final wealth 869.39; maxDD 0.1663; turnover 289,578; MC risk-breach 43.75%.
- C0 cash 1000.00; no QM01 candidate shows robust net economic improvement over A1; no promotion.
- D/E (Chronos) HOLD; real Reho/Jiangliu official checkpoint not used; B/C are QM01 HMM/duration research implementation.

## Gates and limitations

- D/E HOLD: no H02/H01 GPU authorization; no Chronos/Reho official inference; no抢占 E08/E09/JL_CUDA.
- Historical HOLD: D01-A status HOLD; no real data download/mix; no real OOS.
- SN8 real fine-grained trajectory HOLD; event ledger is coarse decision-frequency, not 180s.
- No live, no exchange/account, no order, no approval/leverage/risk/production change; private source/config not published.
- Next: licensed PIT data; official Reho/Jiangliu and Chronos checkpoints with authorized GPU; real fine-grained risk trajectories; cost execution model; independent OOS; no promotion before evidence.

## Deliverables

`MATHEMATICAL_SPEC.md`, `PREREGISTRATION.md`, `PRE_RUN_MANIFEST.json`, `POST_RUN_MANIFEST.json`, `matlab/run_reho_qm01.m` + `run_reho_qm01.m`, `python/`, `reference_vectors/`, `synthetic/`, `historical/`, `monte_carlo/`, `event_ledgers/`, `experiment_results.xlsx`, `figures/`, `scientific_working_paper.md/.pdf`, this report, `negative_results.md`, `independent_verification/`.

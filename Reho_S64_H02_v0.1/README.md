# Reho S64-H02 v0.1

**Status:** four CPU preflight receipts PASS; H02-0 ledger KTB PASS; SN50 eight-mask learning completed (no robust increment; mask 0 retained); SN8 synthetic survival completed (real fine-grained trajectory HOLD); C/D HOLD (E08/E09 active; no H02 GPU authorization); real BTC HOLD_D01_A; no promotion.

## Commands

```bash
python run_reho_h02.py --stage preflight
python run_reho_h02.py --stage ledger-audit
python run_reho_h02.py --stage pilot
python run_reho_h02.py --stage freeze
python run_reho_h02.py --stage train-sn50 --resume
python run_reho_h02.py --stage validate-sn8 --resume
python run_reho_h02.py --stage sealed-eval
python run_reho_h02.py --stage verify
python run_reho_h02.py --stage report
```

## Results

- Four preflight receipts: version reuse, SN8 decision/risk clock, Chronos marginal-vs-joint paths, SN50 mask=0 / ledger-vs-decision separation — all PASS.
- H02-0: 9-row A0/A1 ledger, KTB 9/9; A0 abs-risk vs A1 separated remaining/locked risk.
- H02-1: 8 masks 0–7; VALID selected mask 3; SEALED did not confirm; controls similar; **mask 0 retained**.
- H02-2: 1024 synthetic SN8 risk rows; missing day-open and 240s gap return incomplete; survival A0/A1 25%, B 26.56%, E 0%; real SN8 HOLD.
- H02-3/H02-4: separate SN50/SN8/economic evidence; H01 final sealed B/E mixed; no joint C/D; **NOT_SUPPORTED / NO_PROMOTION**.

## Files

`PRE_RUN_MANIFEST.json`, `POST_RUN_MANIFEST.json`, `protocol.md`, `training/`, `sn50/`, `sn8/`, `ledgers/`, `experiment_results.xlsx`, `matlab/`, `figures/` (8 MATLAB figures), `scientific_working_paper.md`, `engineering_work_report.md`, `negative_results.md`, `independent_verification/`.

No real BTC, exchange/account, order, live executor, production/approval/leverage/risk change; no private source/config in public evidence.

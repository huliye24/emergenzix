# Reho QM01 v0.1 — State64 + Reho HMM/duration unified research model

Status: synthetic only; historical HOLD_D01_A; D/E HOLD; no promotion. The mathematical contract, MATLAB/Python reference vectors, 256 new synthetic worlds, 64 Monte Carlo worlds, event-ledger sample, Excel, 10 MATLAB figures and PDF paper are included.

## Commands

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

## Results

- MATLAB/Python reference vectors match; KTB PASS (posterior, A1 ledger, 1536 synthetic rows, 384 MC rows).
- QM01 groups A0/A1/B/C/F/C0; D/E HOLD. B improves Brier but final wealth 996.17 < A1 999.91; C near cash (1000.36, 4.16 fills); F best trend/Brier but final wealth 869.39 and MC risk-breach 43.75%. No robust economic improvement; NOT_SUPPORTED / HOLD for real evidence.
- Historical real BTC HOLD; no exchange/account/order/live/approval/leverage/risk/production change; no private source/config; no GPU/Chronos.

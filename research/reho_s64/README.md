# Reho S64-01～S64-05 — State64 scientific audit (synthetic-gated)

**Status:** S64-01 and S64-04 synthetic fixtures completed; S64-02, S64-03, S64-05 are pre-registered and `HOLD_DATA_RIGHTS`. No real-market result, trend-retention claim, or Reho incremental-value claim is made.

**Baseline:** user-provided `Live_Strategy_State64_Export_20261230.zip` SHA256 `e15cc6de2ec0d1e7f89e4d39f28d4a8d62519cb49089f655562e39faa9f0f98a`. Private source/config are loaded from that ZIP at runtime and are not copied into this repository.

## Commands

```bash
python run_state64_research.py --stage preflight
python run_state64_research.py --stage freeze
python run_state64_research.py --experiment S64-01 --resume
python run_state64_research.py --experiment S64-02 --resume
python run_state64_research.py --experiment S64-03 --resume
python run_state64_research.py --experiment S64-04 --resume
python run_state64_research.py --experiment S64-05 --resume
python run_state64_research.py --stage verify
python run_state64_research.py --stage report
```

## Key synthetic findings

- BTC daily and ETH 4h State64 are separate semantics; both matched independent references on the synthetic fixture. `state64` filters future bars; `_daily_state64` requires the caller to enforce the cutoff.
- `plan_exit_required` take-profit R uses the current stop, not the initial stop. After a trailing stop crosses entry, the initial-R threshold changes (long and short synthetic counterexamples).
- `open_risk_usdt` uses `abs(entry-stop)`, overstating open risk when a protective stop is beyond entry; reference remaining risk is `max(0, sign*(entry-stop))`.
- Trailing/scale-out per-unit risk changes after partial qty reduction when `risk/current_qty` is used; flagged for independent risk review, not patched.
- At current equity 9.6991 USDT, 2.5 ATR stop, step 0.001 and minimum notional BTC 50/ETH 20 USDT, neither asset is executable on the 1% ATR synthetic fixture. Risk limits were not increased.
- S64-03 is the priority next experiment, but it is not run until D01-A rights and D01-D KHS/KTB same-hash verification pass. There is no real trend-retention conclusion.

## Public vs private

Public: independent reference runner/code, pre-registration, synthetic audit outputs, workbook, MATLAB figures, scientific/work reports, KTB synthetic receipt.
Private (local only, not in this PR): baseline ZIP, original `state64_live.py` / `position_management.py`, sanitized live config, live state/approval/audit logs, private evidence ZIP.

## Verification

`python -m pytest -q test_s64.py` → 6 passed. KTB synthetic receipt: ledger 6/6, feasibility 48/48, cost 24/24, PASS; `synthetic_only=true`, `no_real_market=true`.

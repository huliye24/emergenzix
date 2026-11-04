# Backend Test Baseline

Status: recorded, with known failures. This document captures the T0.1
baseline for the strategy gate and evolution workbench implementation plan.

## Environment

- Recorded: 2026-11-04 (Asia/Shanghai)
- Git HEAD: `db5f55f` (`codex/trade-decision-456`)
- Specification baseline differs: the plan names `8a96e10`
- Python: 3.11.9
- Command: `backend\.venv\Scripts\python.exe -m pytest -q`
- Existing dependencies were installed from `backend/requirements.txt` without
  changing its version ranges.

## Result

```text
668 passed, 19 failed, 14 warnings in 170.28s (0:02:50)
```

The 19 known failures are the ceiling for subsequent task cards: a later card
must not increase this count, and its focused tests must pass independently.

## Known failing tests

FastAPI route enumeration compatibility (3):

- `tests/test_eami_data_assets.py::test_data_asset_routes_are_read_write_catalog_only`
- `tests/test_eami_registry.py::test_routes_are_registered_without_order_or_auto_promotion_actions`
- `tests/test_learning_loop.py::test_status_answers_five_questions_and_keeps_gate_closed`

Market-fluid Parquet timestamp validation (2):

- `tests/test_eami_market_fluid_train.py::test_prepares_train_valid_test_sequences_without_future_normalization`
- `tests/test_eami_market_fluid_train.py::test_supports_explicit_thirty_day_research_split`

Windows/Bash compose-script behavior (11):

- `tests/test_research_batch_compose.py::test_invalid_ids_never_call_docker`
  (9 parameterized cases)
- `tests/test_research_batch_compose.py::test_explicit_valid_id_invokes_exact_one_job_on_shared_api_service`
- `tests/test_research_batch_compose.py::test_compose_api_and_telegram_share_same_sqlite_volume`

Missing async pytest plugin (3):

- `tests/test_turtle_backtest.py::test_backtest_api_dispatches_turtle_strategy`
- `tests/test_turtle_matrix_api.py::test_fixed_turtle_matrix_persists_ranked_oos_evidence`
- `tests/test_turtle_matrix_api.py::test_turtle_matrix_rejects_incomplete_grid`

## Notes

- The first test attempt stopped during collection because the existing virtual
  environment did not contain the repository's declared `ccxt` dependency.
  Installing `backend/requirements.txt` allowed the full suite to run.
- The Bash-related failures also emitted GBK decode warnings on Windows.
- No LIVE, TESTNET, exchange-order, production database, or cloud mutation was
  performed while recording this baseline.

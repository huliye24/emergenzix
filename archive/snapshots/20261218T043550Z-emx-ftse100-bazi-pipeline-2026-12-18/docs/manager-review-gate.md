# Pre-Day Model Review Gate

## Objective

The two-pass model review must not remain a passive log. This gate maps the review's
`final_risk_stance` into the deterministic entry model-brake input.

## Mapping

| Review stance | Allow new entry/add | Risk fraction | Model action | Confidence |
|---|---:|---:|---|---:|
| NORMAL | yes | 1.0 | none | 0.0 |
| REDUCE | yes | 0.5 | REDUCE | 1.0 |
| BLOCK | no | 0.0 | HIGH_RISK | 1.0 |
| missing / invalid | no | 0.0 | HIGH_RISK | 1.0 |

The model can only reduce risk. It cannot authorize, size up, widen a stop, or place
orders. Hard stops and all RiskKernel checks remain independent.

## Integration

- `backend/emx_kernel/review_gate.py`: pure gate + report loader.
- `scripts/emx_kernel_step.py` and `scripts/emx_kernel_15m_step.py`:
  - optional `--analyst-report PATH`;
  - optional `--require-review` (missing/invalid/absent review blocks new entries);
  - gate action/confidence passed into every `on_bar` call;
  - gate result recorded in the daily summary.
- Tests: `backend/tests/test_review_gate.py` 6/6, including mapping to
  `evaluate_entry_model_brake`.

## Safety

- Invalid or missing report with `--require-review` fails closed.
- Existing hard stops / exits are unaffected.
- The running forward watcher remains advisory-only; no forward execution loop is
  wired yet.
- Historical day24 report (`outputs/emx-analyst-day24.json`) has final stance REDUCE;
  a future gated run using that report would halve new entry/add risk.

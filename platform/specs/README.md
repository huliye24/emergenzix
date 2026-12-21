# RiskKernel TLA+ model

W1b formal model for the `risk.Engine.ApproveTranche` approval conditions.

## Run

```bash
cd platform/specs
tlc -config RiskKernel.cfg RiskKernel.tla
```

The model uses finite boundary sets over the same constants as the Go default
config (`71` capital, `20` total risk, `5` tranche risk, `4` max tranches,
`20` cumulative loss cap, BTC `20x`, ETH `15x`). `RiskKernel.cfg` fixes those
constants for TLC.

## Invariants

| TLA+ invariant | Meaning | Go evidence |
|---|---|---|
| `TypeOK` | finite state/type safety | `platform/core/risk/config_test.go` (`TestConfigValidation`) |
| `RiskBound` | open risk never exceeds total risk | `budget_test.go` shared-budget cases |
| `TrancheBound` | tranche count never exceeds max | `approve_tranche_test.go` max-tranche case |
| `ApprovalSafety` | approved requests respect tranche risk, leverage/notional, equity floor, tranche count and shared risk | `leverage_test.go`, `budget_test.go`, `approve_tranche_test.go` |

The TLA+ model is a bounded abstract model of the approval decision; it is not
an order-execution model and has no order authority. TLC output is archived
under `/data/kairos-testbed/reports/tlc/` on the Kairos Testbed.

## KTB integration

`ktb-scheduler.service` runs the model after each hourly Go race soak and
appends output to `/data/kairos-testbed/logs/tlc.log`.

# RiskKernel traceability matrix

| TLA+ invariant | Meaning | Go test(s) |
|---|---|---|
| `TypeOK` | finite state / type safety | `TestConfigValidation`, `TestApproveShortETHProbe` |
| `RiskBound` | open risk never exceeds total risk | `TestBudgetConditions`, `TestRiskBudgetAndMaxTranches` |
| `TrancheBound` | tranche count never exceeds max | `TestRiskBudgetAndMaxTranches` |
| `ApprovalSafety` | approved requests respect tranche risk, leverage/notional, equity floor, tranche count and shared risk | `TestApproveTrancheRejects`, `TestLeverage`, `TestLeverageCapRejectsTinyStop`, `TestLeverageRejection`, `TestCumulativeLossHalt`, `TestRejectWrongStopSide`, `TestUnsupportedInstrument` |

## Model / specification

- TLA+ model: `platform/specs/RiskKernel.tla`
- TLC config: `platform/specs/RiskKernel.cfg`
- Go risk kernel: `platform/core/risk/risk.go`

## CI command

```bash
bash ops/ci/test.sh
```

The script runs `go test -count=1 ./...` and `go vet ./...` in
`platform/core`, then TLC against the RiskKernel model.

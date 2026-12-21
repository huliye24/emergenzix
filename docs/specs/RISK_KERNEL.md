# RISK_KERNEL Specification

## Overview
The risk kernel implements NO-KNOWLEDGE risk pre-approval for exchange order placement. It operates on risk-only arguments and returns execution-neutral decisions. All calculations use `float64` without decimal support; precision migration is deferred to W2a.

## Definitions

- **Capital** (`Config.CapitalUSDT`): Fixed account capital, in USDT.
- **Equity** (`Request.EquityUSDT`): Requested equity threshold, in USDT. Must be > 0.
- **Risk** (`total`, `TrancheRiskUSDT`, `Request.RiskUSDT`): Maximum acceptable loss in USDT for the open position vs. stop loss, which equals `|Qty| * |Entry - Stop|`.
- **Stop Distance** (`math.Abs(Request.Entry - Request.Stop)`): Distance between entry and stop, in USD.
- **Quantity** (`Response.Qty`): Calculated `RiskUSDT / distance`, truncated to model precision.
- **Notional** (`Response.NotionalUSDT`): Simulated notional value = `Qty * Entry`, for leverage checks.
- **Leverage** (`Response.MaxNotional / Entry`): Max notional based on instrument leverage cap.

## Behavior

### Open Risk Calculation
```
OpenRisk(tranches) = Σ |qty| * |entry - stop|
```
Risk is summed across all open tranches to enforce a shared risk budget.

### Approval Rules

#### 1. Request Validation
- **Side**: Must be `Long` or `Short` (not `Flat`).
- **Entry/Stop**: Must be > 0.
- **Stop Direction**:
  - Long: `Stop < Entry`.
  - Short: `Stop > Entry`.
- **Risk**: `Request.RiskUSDT > 0`.
- **Risk per Tranche**: `Request.RiskUSDT <= TrancheRiskUSDT` (with ε tolerance for floating point).

#### 2. Risk Budgeting
- **Max Tranches**: `len(Request.Existing) < MaxTranches`.
- **Shared Risk**: `OpenRisk(Existing) + Request.RiskUSDT <= TotalRiskUSDT` (with ε tolerance).

#### 3. Leverage and Notional Checks
- **Instrument Support**: Must be `BTCUSDT` or `ETHUSDT` (case-insensitive).
- **Leverage Cap**:
  - BTC: `MaxLeverage = 20x` (from `Config.BTCMaxLeverage`).
  - ETH: `MaxLeverage = 15x` (from `Config.ETHMaxLeverage`).
- **Notional**: `Qty * Entry <= CapitalUSDT * MaxLeverage`.

#### 4. Cumulative Loss Halt
Equity must satisfy:
```
EquityUSDT <= CapitalUSDT - CumulativeLossUSDT
```
If the equity condition is met, the decision returns `Halted=true` (process stops, no new tranches can be added).

### Quantity Logic
`Qty = RiskUSDT / |Entry - Stop|` when:
- `Entry != Stop` and `Entry > 0`, `Stop > 0`.
- No parameter changes or UI validation has occurred.

### Decision Payload
Successful approval returns:
```go
Domain.RiskDecision{
    Approved: true,
    Qty:       // Calculated quantity
    NotionalUSDT: // Simulated notional
    RiskUSDT:    // Required (same as input, unchanged)
    OpenRiskUSDT: // Current + request (tracked for shared budget)
    MaxNotional: // CapitalUsdt * leverage per instrument
}
```
Halt on equity condition returns:
```go
Domain.RiskDecision{
    Approved: false,
    Halted: true,
    Reason: fmt.Sprintf("cumulative loss cap reached: equity %.2f <= %.2f")
}
```

## Parameters (Default)
- `CapitalUSDT = 71.0`
- `TotalRiskUSDT = 20.0`
- `TrancheRiskUSDT = 5.0`
- `MaxTranches = 4`
- `CumulativeLossUSDT = 20.0`
- `BTCMaxLeverage = 20.0`
- `ETHMaxLeverage = 15.0`

## Input/Output Flow
1. **Config Validation** (on `New(Config)`):
   - All parameters > 0.
   - `TrancheRiskUSDT <= TotalRiskUSDT`.
2. **Request** (`ApproveTranche`):
   - Validates parameters against policy.
   - Checks risk budget vs. existing state.
   - Verifies leverage and instrument support.
   - Returns `RiskDecision` (approved or rejected or halted).

## Domain Invariants and Edge Cases

- **Infinite quantity**: Rejected if `|Entry-Stop| <= 0` or division result is NaN/Inf.
- **Fractional style quantity**: Supportless; truncated by modeling precision, may cause tiny over-check.
- **Leverage checks**: Apply to full simulated notional, existing no longer matters.
- **Risk-based approval**: Entry/stop may be wrong (engine does not validate execution conditions).
- **Dynamic accounting**: Not tracked beyond `OpenRisk` sum for the request; loses open-risk details after decision return.

## Notes on Floating Point
- Kernel uses `float64`; verification tolerates ε (1e-9) for equality checks to handle floating-point drift.
- Precision migration to `decimal.Decimal` is deferred to W2a.

## Testing Mismatches to Compare

| Raw Task Expectation | Actual Behavior | Status |
|----------------------|-----------------|--------|
| Requires `Entry` | `Entry` defaults | Enforced by validation | 
| Requires separate `leverage` parameter | Leverage is read from instrument config | Transparent to caller | 
| Requires `Existing` parameter | `Existing` is optional | Same as task | 

Known Differences:
- None; the current kernel implements all expected features.

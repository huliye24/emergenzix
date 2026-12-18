# Portfolio Risk Kernel (EMX next step)

## Objective

4h and 15m paper engines each have their own risk rules and ledgers. That is not enough:
capital, tail exposure and module priority must be enforced at portfolio level.

This step adds the pure `PortfolioRiskKernel`; the next step is to replace the separate
paper sub-accounts with one portfolio ledger/session.

## Enforced rules

- one active module at a time: if a position exists, only that module may add;
- 4h and 15m cannot both be open / no second-module entry;
- 15m priority conflict must be handled by caller: 4h A/B takes priority;
- combined hard-stop risk <= 15% equity;
- 15m hard-stop risk <= 10% equity;
- combined tail-gap loss <= 25% equity (per-symbol gap assumptions);
- combined leverage <= 10x;
- equity governor: 10% drawdown / 2 consecutive losses -> half; 20% -> pause;
- invalid account / unknown symbol / unknown module -> fail closed.

## API

`backend/emx_kernel/portfolio.py`:

- `PositionSnapshot(module, side, qty, avg, stop, notional, risk_pct)`
- `PortfolioRiskConfig(max_total_risk_pct=15, max_scalp_risk_pct=10, max_leverage=10, tail_max_loss_pct=0.25, gap_shocks=...)`
- `PortfolioPermit(...)`
- `evaluate_portfolio_risk(symbol, equity, high_water_equity, consecutive_losses, positions, pending_module)`

## Tests

`backend/tests/test_portfolio_risk.py` 9/9:
flat allows both; one-module-at-a-time; 15m/4h block; 15m 10% cap; total 15% cap; tail 25%;
multiple open modules denied; unknown symbol fail closed; governor pause; config validation.

## Status

- Pure kernel implemented; not yet merged into a single portfolio ledger/session.
- Current 4h and 15m historical engines still have separate accounts; results are not yet
  portfolio-accounting-authoritative.
- No model/live order authority.

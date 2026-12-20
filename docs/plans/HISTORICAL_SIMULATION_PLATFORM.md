# Kairos Historical Simulation Platform

One of four layers of the system:

```text
Trading Game Simulator (Go, synthetic research)
Historical Simulation (Kairos Historical Lab, real-data gate)
  -> Paper (Kairos Paper, forward simulation)
  -> Live (Emergenzix)
```

The Trading Game Simulator is a separate system; see
[TRADING_GAME_SIMULATOR_GO.md](TRADING_GAME_SIMULATOR_GO.md).

Updated 2026-12-20.

## 1. Why a separate historical layer

Paper and live are **forward** systems: they can only see the future one bar at
a time and cannot cheaply test dozens of hypotheses.

Historical simulation is the **offline laboratory** where new strategies,
parameters, consensus models and player assumptions are tested against past
market paths before they consume paper/live time and capital.

Its job is the **historical replay backtest**: replay real historical OHLCV/flow
data using only information available at each event time. The multi-player
consensus game is a separate simulator and is not part of this historical
engine.

## 2. Promotion rule

No new strategy or method may go directly to live. The required path is:

```text
Idea
  -> Historical Simulation run (immutable run_id)
  -> Paper forward run
  -> Live approval
```

A strategy cannot enter paper without a historical result; a strategy cannot
enter live without historical and paper evidence.

## 3. Historical simulation contract

Every historical run records:

```text
run_id
strategy_id / version
parameters
git commit
dataset manifest + SHA-256
date range
execution assumptions (fees, slippage, funding, leverage, margin)
initial capital
risk rules
trades
equity curve
metrics
warnings / limitations
```

Runs are immutable. A changed parameter creates a new run.

## 4. Data integrity

- Only **closed** bars may be used at decision time.
- Daily bars must have closed before the 4h decision timestamp.
- No future data, no centered moving averages, no hindsight labels.
- Costs and slippage are mandatory, never optional.
- Missing bars must be detected and reported.
- Futures data: use public Binance USD-M klines; funding and mark data are
  separate inputs when available.
- Historical datasets are stored with timestamps, symbol, interval, source and
  hash; reruns must be reproducible.
- TradFi perpetuals, equities and crypto are separate datasets and cannot be
  silently mixed.

## 5. Replay engine model

Event order per closed 4h bar:

```text
1. Update stop / reduce-only exits for existing tranches using bar high/low
   (gap handling: fill at the stop or the bar open, whichever is worse).
2. Mark the portfolio and record equity/drawdown.
3. Compute State64 using only bars closed at this timestamp.
4. Evaluate first probe or ladder add on the bar close.
5. Apply fees, slippage and leverage/margin caps.
6. Write the next event.
```

Rules currently encoded for the State64 ladder:

```text
capital: 71 USDT
shared crypto risk: 20 USDT
risk per tranche: 5 USDT
max 4 tranches
BTC 20x / ETH 15x max
independent 2.5 ATR4h stops
first tranche = probe
add only when:
  in profit
  4h/1d State64 same direction
  favorable move >= 0.5 ATR
  shared risk <= 20u
no averaging down
```

## 6. Strategy registry and promotion

A strategy record should include:

```json
{
  "id": "state64_ladder",
  "version": 1,
  "family": "consensus-lifecycle",
  "status": "historical|paper|live|retired",
  "historical_runs": [],
  "paper_runs": [],
  "live_approval": null,
  "known_decay": null
}
```

The runner never promotes automatically. Promotion is an explicit reviewed step
with a linked run and an owner decision.

## 7. Consensus game simulation

The second purpose of the historical lab is to study the **game** behind price:

```text
smart money
trend followers
late entrants
liquidity providers
mean-reversion players
our risk-constrained player
```

Each agent has beliefs, capital, horizon, constraints and local rules. Their
actions aggregate into price and volume. The simulator should expose:

- consensus strength;
- fragility;
- phase transitions;
- who is early/mid/late;
- marginal demand/supply;
- liquidity;
- our strategy's phase-specific expectancy;
- robustness to different player mixes and changes in the game.

The goal is not to predict the future. The goal is to test whether the game
rules survive when the composition of players changes.

## 8. Gate criteria

A strategy may move from historical to paper only when:

- no look-ahead / data leakage found;
- OOS results are positive or at least not structurally negative;
- performance survives multiple regimes and cost stress;
- drawdown and loss streak are acceptable under the risk budget;
- result is reproducible from a clean run;
- the hypothesis is falsifiable and documented.

A strategy may move from paper to live only when:

- paper forward execution matches historical assumptions;
- slippage, fees, latency and stop behavior are measured;
- risk limits, approval, kill switch and state reconciliation are verified;
- owner approves; new live approval action/window is created.

## 9. First MVP

The first historical implementation is a causal State64 ladder replay for
BTC/ETH on Binance public 4h/daily data. It is deliberately small:

- one strategy (`state64_ladder`);
- two symbols (BTC/ETH);
- no look-ahead;
- independent tranche stops;
- 71u capital, 20u shared risk, 5u tranches, 20x/15x caps;
- fees and slippage;
- JSON summary + trade list + dataset manifest.

The first run is observational. It does not promote anything to paper or live.

### First replay result (2022-01-01 → 2026-12-20)

```text
run_id: 20261220T061420Z
events: 10884
trades: 17
wins: 1 / losses: 16
win_rate: 5.88%
final_equity: 0.0
max_open_risk: 19.023u
bankrupt: true
bankrupt_at: 2023-01-31
```

This fails the historical gate. It reveals two structural problems:

1. **Cumulative losses are not capped by a 20u open-risk budget.** The strategy can
   lose the 71u account through repeated 5u stop-outs; 20u open risk is not a
   lifetime loss cap.
2. **No trend-reversal / fragility exit.** Only hard stops existed; winners could
   be held indefinitely and losses accumulated before the surviving long
   positions could pay.

The live State64 entry service was paused after this result; existing exchange
stops remain in place. The strategy must be revised and rerun in historical
simulation before it can be promoted to paper/live again.

### Second replay result (loss cap + State64 invalidation exit)

```text
run_id: 20261220T061613Z
events: 10884
trades: 7
wins: 0 / losses: 7
win_rate: 0.0%
final_equity: 50.60u
net_pnl: -20.40u
max_drawdown_pct: 47.29%
bankrupt: false
halted: true
halted_at: 2022-09-09
```

The 20u cumulative loss cap worked: the account did not go bankrupt. But the
entry/exit logic was still negative and stopped after seven consecutive losses.
This is a strategy failure, not a risk-engine failure. The risk cap must not be
widened to make the strategy look better; the entry and exit logic must be
redesigned and retested in historical simulation first.

### Third replay: consensus phase gate

```text
run_id: 20261220T061929Z
trades: 211
wins: 61 / losses: 150
win_rate: 28.91%
profit_factor: 0.812
final_equity: 50.64u
halted_at: 2024-02-13
```

The phase gate increased trade count but did not produce positive expectancy.
The next step is not parameter tuning; it is the multi-player consensus game
simulator and a redesigned playbook.

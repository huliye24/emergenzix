# Quantitative and AI upstream candidate inventory

- **Status:** official sources inventoried; no runtime integration or source copy
- **Inspection date:** 2026-11-03
- **Product boundary:** research and PAPER evaluation only; this inventory grants
  no exchange, credential, strategy-promotion, TESTNET, or LIVE permission

This catalog records the projects requested for possible Emergenzix reuse. A
catalog entry is not an assertion that the project is production-ready, that
its data is redistributable, or that its strategy results are valid. Each
actual integration must be a separate micro-task with a pinned package or
submodule, isolated dependencies, focused tests, and an adapter owned by
Emergenzix.

## Decision table

| Project | Official source and inspected revision | Observed license | Useful boundary | Repository decision |
| --- | --- | --- | --- | --- |
| Microsoft Qlib | `microsoft/qlib` `54355232463878d2eebb91fe0ee5fa7fa1f5976c` (`main`) | MIT | factor research, model training, experiment recording, offline backtesting | **Approved for isolated evaluation.** Prefer the `pyqlib` package or a pinned submodule in a separate environment. Do not replace Emergenzix data provenance, risk, or execution semantics. |
| TradingAgents | `TauricResearch/TradingAgents` `c4544913a14ed3df5f1ed7b9e8483270ce20682a` (`main`) | Apache-2.0 | compare multi-agent research roles and evidence synthesis | **Approved as a design/reference candidate only.** LLM output must remain advisory; agents cannot approve strategies, change risk limits, hold exchange credentials, or create orders. Provider keys stay outside Git. |
| OpenBB | `OpenBB-finance/OpenBB` `2a392e890f6eb1f0f4e3a71742720af8f056333a` (`develop`) | V5 documentation states Apache-2.0; GitHub metadata for the inspected development head reports no SPDX assertion | normalized research-data access and provider adapters | **Package-level evaluation only.** Do not submodule the multi-gigabyte development tree. Pin a released V5 package and review each provider's data terms before storage or redistribution. |
| FinGPT | `AI4Finance-Foundation/FinGPT` `ac5c5443fbeeafad801e7a3c188e4f24cfaad4d8` (`master`) | MIT for repository code | offline financial-language and sentiment experiments | **Approved for isolated research evaluation.** Model weights, base models, datasets, and APIs have separate terms; none are approved by the repository license alone. Generated sentiment is evidence, never an order signal by itself. |
| FinRL | `AI4Finance-Foundation/FinRL` `7e98df461cbc7772f16a545a2f13b521e5d0b8f4` (`master`) | MIT | offline reinforcement-learning environments and benchmark comparisons | **Approved for isolated research evaluation.** No trained policy can promote itself or reach paper/testnet/live execution. Require leakage controls, deterministic seeds, costs, holdouts, and benchmark evidence. |
| Qbot | `UFund-Me/Qbot` `f0425ae4ae8bd02b79656b8f7039f4cd6874095e` (`main`) | **Conflicting signals:** the root `LICENSE` is MIT while other repository signals and file-level provenance still require review | architecture, independently reimplemented indicator definitions, and model-research references only | **Do not copy, package, or submodule.** Five concepts are recorded as non-executable research definitions and LSTM/RL/Qlib references are confined to the model research layer. Resolve repository-wide licensing before any code reuse. Its real-trading and notification paths remain outside the product boundary. |
| vn.py | `vnpy/vnpy` `c6e231caf32b7fc97e6459817fff66458cf7e7c4` (`master`) | MIT | event-engine, gateway, order-state, and adapter design reference | **Approved as a reference candidate.** The core dependency includes desktop/GUI requirements and gateways can trade; do not install it into the API runtime or enable a gateway. A future TESTNET adapter requires its own ADR and acceptance report. |
| vectorbt | `polakowo/vectorbt` `70da8fe7c2a57948ca065ac362fc416bcf31458c` (`master`) | Apache-2.0 with Commons Clause; not standard Apache-2.0 | high-throughput vectorized research/backtest comparison | **Do not vendor or add as a product dependency.** The Commons Clause restricts selling products or services whose value derives substantially from the software. Obtain legal review or a license exception before integration. Concepts and independently implemented benchmarks may be evaluated without copying code. |
| QuantConnect LEAN | `QuantConnect/Lean` `9ecfed98339c27849a2a708edc03455caf151e91` (`master`) | Apache-2.0 | deterministic event-driven backtesting and multi-asset engine comparison | **Approved for isolated reference evaluation.** It is a large .NET engine with live-trading paths. Use a pinned container and public fixtures only; do not invoke `lean live`, add broker credentials, or replace Emergenzix execution semantics without an ADR and parity tests. |
| Backtrader | `mementum/backtrader` `b853d7c90b6721476eb5a5ea3135224e33db1f14` (`master`) | GPL-3.0-or-later | compact event-driven backtest and analyzer comparison | **Compatible but reference-only for now.** Its declared Python support and packaging are old. Evaluate only in a disposable environment against immutable fixtures before considering an adapter. |
| PyPortfolioOpt | `PyPortfolio/PyPortfolioOpt` `a6638d2e06dae6f444fd022cfd4b3c528902a85b` (`main`) | MIT | covariance estimation, efficient frontier, Black-Litterman, and hierarchical risk parity | **Approved for package-level PAPER research evaluation.** Optimized weights are advisory output, not orders. Require bounded weights, turnover/cost constraints, deterministic inputs, and out-of-sample evaluation. |
| Riskfolio-Lib | `dcajasn/Riskfolio-Lib` `7c5429f486d4b3d76bcee4c43a8864a11cfd9795` (`master`) | BSD-3-Clause | broader portfolio risk measures, risk parity, and constrained allocation | **Approved for isolated package evaluation.** Its solver and scientific dependency graph must remain outside the API runtime. Review optional solver licenses and reject infeasible, non-finite, or unbounded solutions. |
| NautilusTrader | `nautechsystems/nautilus_trader` `5aace07c6e4fa82cc0329ffa69cab32f7a0261ce` (`develop`) | LGPL-3.0 | deterministic event-driven crypto data, order, portfolio, and execution modeling | **Approved as an architecture and isolated backtest candidate.** The default branch is active development and the v2 API is pre-release. Pin a released wheel/container for any experiment; do not enable venue adapters or credentials. Preserve the LGPL dynamic-link boundary and trademark notice. |
| Hummingbot | `hummingbot/hummingbot` `9af100d6822da7d2d0291a906c730ef172284ee2` (`master`) | Apache-2.0 | crypto connector, order-book, market-making, and execution architecture reference | **Reference-only until TESTNET approval.** The product can place live orders and may report usage data. Do not install connectors, enable telemetry, import credentials, or run strategies; first extract a connector contract and paper-only simulator tests. |
| Optuna | `optuna/optuna` `8c615f0404e4cd41dca763c6de235af7e36b75d5` (`master`) | MIT, with third-party notices | reproducible hyperparameter search and pruning for offline research | **Approved for isolated research evaluation.** Optimize training folds only, persist seeds and trial metadata, cap compute, and keep a locked holdout. A winning trial cannot promote a strategy or alter risk limits. |
| MLflow | `mlflow/mlflow` `528eff9cc9d2cf285395414a7a1135640d477963` (`master`) | Apache-2.0 | experiment lineage, parameters, metrics, artifacts, and model evaluation | **Approved for isolated experiment tracking.** Use a pinned release with authenticated private storage. Never log secrets, exchange payloads, private datasets, or production account data; registry state grants no execution permission. |
| Chronos | `amazon-science/chronos-forecasting` `0aba28e9360b6355d5a919596c90b16c25939f02` (`v2.3.2`) | Apache-2.0 for repository code; checkpoint terms must also be reviewed | zero-shot probabilistic time-series forecasting and forecast-baseline comparison | **Approved for isolated GPU research evaluation.** Forecasts are untrusted evidence, not price truth or order signals. Pin package and checkpoint revisions, use chronological origins, compare simple baselines, and record data fingerprints and inference costs. |
| THUML Timer | `thuml/Large-Time-Series-Model` `1ff8d1afc073182e6d46022069ff32470ab47945` (`main`); checkpoint `thuml/timer-base-84m` `70077a71acce1b4c00d98332fcaabc694255d8e5` | MIT repository code; Apache-2.0 checkpoint card | zero-shot univariate point-forecast comparison from Tsinghua University's THUML group | **Approved for an isolated GPU smoke evaluation only.** Pin both revisions, review `trust_remote_code` before execution, use the same immutable OHLCV snapshot and walk-forward protocol, and emit only fail-closed advisory artifacts. Do not install it in the API runtime or grant it order permission. |
| FinBERT | `ProsusAI/finBERT` `3b4bfed383a8bb6b013db2f1ce9c766ff5100d24` (`master`) | Apache-2.0 for repository code; checkpoint and source-data terms remain separate | deterministic three-class financial-language sentiment feature | **Approved for isolated GPU inference evaluation.** It was trained for English financial text rather than crypto-native language. Preserve publication time, deduplicate sources, evaluate calibration and drift, and never convert one text label directly into an order. |

## Integration order

1. Evaluate Qlib in an isolated research environment against one immutable
   Emergenzix dataset; record its exact data transformation and compare metrics
   without changing the current engine.
2. Evaluate a released OpenBB V5 package for one public, redistribution-safe
   data provider. Preserve provider provenance and terms.
3. Evaluate FinRL and FinGPT only on the GPU research node with synthetic or
   approved public data, pinned models, deterministic configuration, and no
   exchange credentials.
4. Use TradingAgents and vn.py as architecture references until explicit
   adapter contracts and safety tests exist.
5. Add portfolio construction through PyPortfolioOpt first, then compare advanced
   constraints with Riskfolio-Lib in a separate solver environment.
6. Use Optuna and MLflow to make research reproducible without allowing either
   system to promote a strategy or authorize execution.
7. Compare LEAN, Backtrader, and NautilusTrader only against immutable fixtures;
   keep Hummingbot connectors disabled until a separate TESTNET decision.
8. Evaluate pinned Chronos checkpoints against naive, SMA, Qlib, and buy-and-hold
   baselines using chronological origins; evaluate FinBERT only after a
   point-in-time news dataset exists.
9. Keep Qbot and vectorbt excluded until their licensing questions are resolved.

## Mandatory acceptance for every future adapter

- Pin the upstream release or commit and preserve its license and notices.
- Use a separate environment/container when dependencies overlap the API.
- Use immutable, provenance-bearing inputs; never silently fetch or substitute
  data in an evaluation.
- Test fees, slippage, look-ahead leakage, incomplete bars, duplicate requests,
  timeouts, and non-finite outputs where relevant.
- Treat all model/agent/strategy results as research evidence only.
- Keep LIVE disabled and fail closed on unknown data, mode, balance, order, or
  risk state.
- Record observed verification; popularity or GitHub stars are not evidence of
  correctness, profitability, security, or license compatibility.

## Sources

- https://github.com/microsoft/qlib
- https://github.com/TauricResearch/TradingAgents
- https://github.com/OpenBB-finance/OpenBB
- https://github.com/AI4Finance-Foundation/FinGPT
- https://github.com/AI4Finance-Foundation/FinRL
- https://github.com/UFund-Me/Qbot
- https://github.com/vnpy/vnpy
- https://github.com/polakowo/vectorbt
- https://github.com/QuantConnect/Lean
- https://github.com/mementum/backtrader
- https://github.com/PyPortfolio/PyPortfolioOpt
- https://github.com/dcajasn/Riskfolio-Lib
- https://github.com/nautechsystems/nautilus_trader
- https://github.com/hummingbot/hummingbot
- https://github.com/optuna/optuna
- https://github.com/mlflow/mlflow
- https://github.com/amazon-science/chronos-forecasting
- https://github.com/ProsusAI/finBERT

# Quant Model First Doctrine
# 量化模型优先原则

> **Build Better Quantitative Models, Not More Trading Software.**
>
> **建设更好的量化模型，而不是制造更多交易软件。**

Status: adopted research direction; this document defines priorities and evidence gates. It does not claim that the Jiangliu mathematical model, market-state estimator, or 24-hour runtime is already complete.

## 1. The decision

Emergenzix exists to research, create, validate and continuously improve quantitative models of financial markets.

The primary research asset is **a model whose definitions, evidence, limitations and performance can be independently inspected**. Software is necessary infrastructure for producing, testing and operating that asset; software volume is not a measure of research progress.

The asset hierarchy is:

1. **Reusable data assets** — point-in-time observations, provenance, rights, quality reports, immutable snapshots and experiment records.
2. **Mathematical and statistical models** — explicit variables, units, assumptions, state definitions, equations or algorithms, and known limits.
3. **Experimental evidence** — reproducible tests, baselines, uncertainty, negative controls, out-of-sample results and failure cases.
4. **Validated quantitative models** — versioned models whose incremental value and limitations are supported by evidence.
5. **Engineering implementations** — reliable, auditable software that preserves the validated model semantics.

A new service, dashboard, indicator, abstraction, worker or code module is not inherently progress. It must either produce a named research/data asset or be the smallest necessary infrastructure for producing, validating or operating one.

## 2. Keep three different things separate

| Thing | Role | What it is not |
|---|---|---|
| Quantitative model | The object being researched and improved: mathematical/statistical representation of market behavior and decision policies | Not an LLM prompt, a collection of indicators, or a codebase |
| AI model | A research assistant for literature review, data inspection, hypothesis generation, bounded coding, experiment execution and result diagnosis | Not the source of truth, not an automatic proof of alpha, and not the final market model by default |
| Software system | Data pipelines, experiment runners, model serving, state storage, risk and execution infrastructure | Not a substitute for a validated model |

AI-generated hypotheses are proposals. AI-generated code is an implementation candidate. Neither becomes accepted research evidence until it passes the same reproducibility and independent validation requirements as human-produced work.

## 3. The research and development lifecycle

The canonical lifecycle is:

\[
\text{Data} \rightarrow \text{Question} \rightarrow \text{Mathematical Model}
\rightarrow \text{Experiment} \rightarrow \text{Validation}
\rightarrow \text{Model Revision} \rightarrow \text{Engineering}
\rightarrow \text{Prospective Monitoring}
\]

### Stage 0 — Define a research question

- State the market phenomenon and why it matters.
- Write a falsifiable hypothesis and a null/benchmark alternative.
- Define the decision-time information set, instruments, horizon and sampling clock.
- Preregister primary outcomes, costs, sample splits, parameter ranges and stopping rules.
- Record what result would falsify the hypothesis.

### Stage 1 — Data research and asset creation

- Collect only data with known source, rights, timestamps and permitted use.
- Preserve raw data and transformations with lineage, hashes and schema versions.
- Distinguish event time, observation time, availability time and decision time.
- Measure coverage, missingness, duplicates, gaps, clock drift, latency and revisions.
- Keep missing, stale, conflicting, unauthorized and unknown values explicit; never silently turn them into zero.
- Reuse RDAP, KIL/KHAP, KRA and KTB capabilities instead of creating parallel catalogues, archives or schedulers.

### Stage 2 — Mathematical modeling

For Jiangliu, MATLAB is the chosen first environment for formalizing mathematical definitions, simulating controlled market paths, checking numerical behavior and producing reference fixtures.

A model specification must define:
- variables, units, domains and sampling clocks;
- assumptions and hypotheses;
- equations, estimators, state definitions and transition rules;
- causal/point-in-time availability;
- boundary, missing-data and failure behavior;
- sensitivity, identifiability and known limitations.

MATLAB simulation verifies mathematical and numerical behavior under stated assumptions. It does **not**, by itself, establish that a model describes real markets or generates profitable decisions.

### Stage 3 — Independent experiments

Python is the primary empirical research environment for:
- independently reproducing MATLAB reference outputs;
- running frozen historical experiments;
- comparing against simple, preregistered baselines;
- matched sampling, ablations and negative controls;
- uncertainty estimation, walk-forward and sealed out-of-sample validation;
- transaction-cost, slippage, capacity and survival analysis.

Keep predictive quality, economic outcomes, capital survival, robustness and research quality as separate evidence dimensions. Preserve null, negative, failed and inconclusive results.

### Stage 4 — Model revision

A model version changes only in response to identifiable evidence:
- a failed assumption or falsified hypothesis;
- a reproducible error or missing state;
- a measured weakness against a frozen baseline;
- a justified new variable, estimator or model family.

Every revision receives a new version and experiment record. Compare old and new versions on the same frozen protocol. Do not call a more complex model an improvement merely because it has more parameters or fits historical data better.

### Stage 5 — Engineering implementation

Go is the target for stable, deterministic core implementation after the mathematical contract and Python evidence have passed their gates.

The Go implementation must preserve model semantics, units, timing, missing-value behavior and version identity. It must be checked against MATLAB reference fixtures and Python frozen outputs. Engineering parity proves implementation consistency, not market validity or profitability.

### Stage 6 — Prospective monitoring

Run a read-only shadow/state-monitoring stage before any strategy integration:
- record model version, input snapshot, as-of time and output;
- expose freshness, uncertainty and reasons for UNKNOWN;
- compare state estimates with subsequently observed outcomes;
- monitor drift and failure modes without retroactively rewriting prior evidence.

Paper use, strategy eligibility and live trading each require separate validation and owner/risk approval. No research document or passing unit test grants live authority.

## 4. Jiangliu's first model target

The first concrete target is **Jiangliu Market State Model v0.1**: a descriptive, continuously updated estimate of market conditions, not a directional trading bot.

It should eventually describe independent dimensions such as:
- direction and trend structure;
- trend strength, persistence and decay;
- log-price velocity and acceleration, with causal estimators;
- volatility and market-time structure;
- liquidity, order-flow pressure and liquidity resiliency;
- pullback/recovery behavior and state transitions;
- data freshness, evidence coverage and model uncertainty.

Bull and Bear dynamics must be studied as potentially asymmetric processes. They are not required to be mirror images, but asymmetry is a falsifiable hypothesis rather than a hard-coded conclusion. Preserve independent Bull and Bear channels; do not force a single signed score to represent both.

The first state report should answer:

1. What state or set of states is supported by currently available evidence?
2. Which observations and model version support that assessment?
3. How long has the observed state persisted?
4. Is the state strengthening, weakening, transitioning or unknown?
5. What data gaps, uncertainty or invalidation evidence limit the conclusion?

The report is descriptive. It must not emit orders, leverage, position sizing, stop/exit instructions or automatic strategy promotion.

## 5. The role of AI

AI should increase research throughput and scrutiny, not replace the research method.

Appropriate uses include:
- finding and summarizing relevant papers, with source and claim traceability;
- inspecting data quality and proposing candidate features;
- translating a written mathematical specification into testable code;
- executing repeatable, bounded experiments;
- comparing outputs, identifying anomalies and explaining failure cases;
- drafting the next smallest task from actual evidence.

AI must not:
- invent unapproved market equations or silently alter model definitions;
- tune repeatedly against sealed out-of-sample data;
- delete negative results or relabel synthetic data as market evidence;
- approve its own implementation or promote its own strategy;
- infer a market state when required inputs are stale, missing or conflicting.

Use local models for high-volume, bounded, repetitive work where appropriate. Reserve stronger coding/review tools for difficult architecture, mathematical review and high-consequence changes. Model choice is an implementation detail; independent evidence remains the acceptance authority.

## 6. Experiment discipline

Every experiment must have:
- a versioned hypothesis and model;
- a frozen data manifest/hash and point-in-time cutoff;
- a clear unit of observation and sampling clock;
- a baseline and preregistered metrics;
- explicit costs and execution assumptions;
- train/validation/sealed OOS boundaries;
- a random seed where randomness is used;
- negative controls and failure criteria;
- immutable outputs, attempt identity and independent review.

A repeated run on identical frozen inputs is a reproducibility check, not a new independent market observation.

### Operating cadence

- **Daily:** data integrity and freshness, state snapshot generation when inputs are valid, mature prediction settlement, lightweight recurring diagnostics. Do not rerun all historical experiments without a reason.
- **Weekly:** the fixed Jiangliu experiment battery, component comparisons and newly matured walk-forward windows.
- **Monthly:** cross-asset, cross-regime, cross-year robustness and model-retirement/revision review.

Reuse T326's experiment battery and T327's position-management laboratory. Do not create a second scheduler, experiment registry or data lake.

## 7. Financial objective and risk constraints

The economic objective is to improve sustainable terminal net wealth after realistic costs, subject to explicit capital-survival, drawdown, tail-loss, liquidity, leverage, margin and operational constraints.

Win rate, Sharpe, smoothness, prediction accuracy and trade count are diagnostics. None is a substitute for net financial outcomes and survival.

Do not optimize headline return by silently increasing leverage, concentration, tail exposure or liquidation probability. A model that breaches its preregistered survival envelope fails regardless of its best-case return.

## 8. Model promotion gates

| Gate | Required evidence | Permitted result |
|---|---|---|
| Mathematical | Reviewed definitions, units, assumptions, synthetic tests, sensitivity and numerical stability | Candidate theory |
| Empirical | Independent Python replication, frozen baselines, negative controls, costs, walk-forward and sealed OOS | Research-validated candidate |
| Engineering | Go parity against MATLAB/Python references, deterministic tests and operational failure handling | Shadow/state-monitoring candidate |
| Paper | Prospective observations, data health, drift and risk review | Paper eligibility by separate approval |
| Live | Independent owner/risk approval, execution and operational controls | Explicitly authorized deployment only |

Failure at a gate returns the model to research or HOLD. No automatic promotion is permitted.

## 9. Task-admission rule: evidence before code

Before opening a new task, answer:
1. Which research question or model limitation does it address?
2. What exact data asset, model artifact, experiment result or necessary infrastructure will it produce?
3. Which existing protocol, package, scheduler or data store can be reused?
4. What is the smallest file and dependency scope?
5. How will success, failure and UNKNOWN be measured?
6. Which independent gate reviews the result?

Reject or defer work that only adds code volume, duplicates existing infrastructure, adds unvalidated indicators, expands dashboards without a research use, or implements market semantics before the mathematical and empirical contracts are ready.

Keep the existing historical engineering and operational assets. This doctrine changes future priorities; it does not imply that previous infrastructure work was worthless or that all existing trading software should be deleted.

## 10. Current research references

- [T326 — Jiangliu Recurring Experiment Battery](T326_JIANGLIU_EXPERIMENT_BATTERY.md)
- [T327 — Jiangliu Position Management Laboratory](T327_JIANGLIU_POSITION_MANAGEMENT_LAB.md)
- [T328 — Jiangliu mathematical laboratory program, Issue #1488](https://github.com/huliye24/emergenzix/issues/1488)
- [T328 documentation and MATLAB → Python → Go pipeline, Draft PR #1498](https://github.com/huliye24/emergenzix/pull/1498)
- [T331 — Jiangliu 24H Market State Runtime Foundation, Issue #1499](https://github.com/huliye24/emergenzix/issues/1499)
- [KIL-DAP Data First Doctrine](KIL_DAP_DATA_FIRST_DOCTRINE.md)
- [RDAP — Research Data Asset Protocol](RDAP_SPEC.md)
- [KTB Feedback Loop](KTB_FEEDBACK_LOOP.md)

These are research programs and documents, not evidence that the model or runtime is already complete. Check each linked issue/PR for its live status.

## 11. Non-goals and safety

- No new live order authority, exchange credentials, wallet operations or account access.
- No automatic strategy promotion, auto-merge, deployment or risk-limit changes.
- No public exposure of private market data, account data, credentials or restricted datasets.
- No claim of alpha, causality, market understanding or profitability without the specified evidence.

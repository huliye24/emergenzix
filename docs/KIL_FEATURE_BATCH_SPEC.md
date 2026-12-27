# KIL Feature Batch Specification

This document defines the daily batch process that transforms normalized raw market data into research‑feature data sets. It establishes versioning, reproducibility, and auditability for the feature engineering pipeline.

## 1. Purpose

The purpose of this specification is to:

* Provide a repeatable definition of how raw data is transformed into features.
* Capture all metadata required for reproducibility (data versions, code versions, parameters).
* Enforce *as‑of* data usage to avoid future‑data leakage.
* Ensure that downstream training/validation/test splits respect time‑ and entity‑lineage isolation.

## 2. Feature Definition Table

| Feature | Definition | Unit | As‑Of Time | Dependencies | Version |
|---------|------------|------|------------|--------------|---------|
| `price_change_5m` | Price change over the past 5 minutes | pct | `minute` | `price` | `v1.0` |
| `mean_volume_15m` | Mean volume over the past 15 minutes | shares | `minute` | `volume` | `v1.0` |
| `volatility_1h` | Standard deviation of price over the past hour | pct | `minute` | `price` | `v1.0` |
+<|vq_clip_2599|>#### (Additional features may be added in future iterations; a "Hybrid/Research" column distinguishes proposed features.)

* All features** have explicit names, definitions, units, the granularity at which they are computed (`As‑Of Time`), the immediate data dependencies, and an immutable `Version` string.*

## 3. Batch Process Overview

1. **Data Ingestion** – Reads the *Market Data Contract* (refer to `KIL_MARKET_DATA_CONTRACT.md`) and validates schemas.
2. **Normalization** – Applies deterministic transformations to raw values (e.g., timezone conversion, rounding). No side‑effects.
3. **Feature Computation** – For each timestamp `t` compute all defined features using *as‑of* values only (i.e., only data with timestamps ≤ `t`). Window sizes are expressed relative to `t`.
4. **Post‑Processing** – Handles missing values according to the `MissingDataPolicy` defined below.
5. **Metadata Harvesting** – Records `InputDataVersion`, `FeatureBatchCodeVersion`, `ParametersHash`, `SampleCount`, `OutputHash`, and `RuntimeEnvironment`.
6. **Quality Assurance** – Computes quality metrics (see §5). Flags any failures or features that were not calculated.
7. **Export** – Stores the feature table as a compressed Parquet file and outputs a manifest JSON.

## 4. Versioning & Pinning

| Artifact | Ref | Pinning Strategy |
|----------|-----|-------------------|
| Input raw data | `InputDataVersion` | sha256 of the raw dataset file or CI artifact identifier |
| Feature batch code | `FeatureBatchCodeVersion` | Git commit SHA of the feature‑batch repository |
| Parameters | `ParametersHash` | sha256 of the UTF‑8 encoded JSON of the parameters file |
| Output table | `OutputHash` | sha256 of the serialized Parquet file |

All hashes are stored in the manifest JSON and are part of the reproducibility metadata.

## 5. Missing Data Handling

| Policy | Description |
|--------|-------------|
| `ignore` | Leave the cell empty (null). |
| `ffill` | Forward‑fill using the most recent non‑null value. |
| `mean` | Replace with the mean of the feature across all available data. |

The default policy for this project is `ffill`. A `MissingDataPolicy` field in the parameters file selects the desired strategy.

## 6. Quality Metrics

For each feature the batch computes:

* **Non‑null rate** – percentage of rows with a non‑null value.
* **Mean & Std** – basic statistics to detect regressions.
* **Duplicate check** – ensure no identical rows exist after feature engineering.

All metrics are written to the `quality_summary.json` in the output manifest.

## 7. Failure & Deprecated Features

* **Failure log** – Each row that fails processing is recorded with a textual error.
* **Deprecated** – Features that were removed from the schema are listed and the reasons documented.

## 8. Training / Validation / Test Slotting

* **Temporal split** – Each sample is assigned to a slot according to the `run_start` and `run_end` defined in the manifest.
* **Entity lineage isolation** – A *shingled* method ensures that entities (e.g., securities) that appear in training do not appear in validation or test.

## 9. Runtime Environment

The manifest contains:

* `PythonVersion`
* `PythonPackages` – list of pip lock hash
* `OS` & `Kernel`
* `RunCommand` – the exact CLI used to invoke the batch.

## 10. Documentation & Status

* `ImplementedFeatures` lists the features present in the current run.
* `ProposedFeatures` enumerates features under research.

---

All content must be stored in a plain Markdown file located at `docs/KIL_FEATURE_BATCH_SPEC.md`. The file should not be changed in ways that break the table format.

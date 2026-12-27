# RDAP Specification Alignment

RDAP in this repository means **Research Data Asset Protocol** (研究数据资产协议). This file aligns the market-data contract to RDAP and records an artifact-production addendum; the addendum does not define a second protocol.


This document describes how the **KIL‑Market Data Contract** integrates with the existing RDAP schema used across the platform.  RDAP (Research Data Asset Protocol) is the canonical representation for historical market data used by analysis tools, back‑testing engines, and the RDAP API.

## 1 Core RDAP entities

| RDAP Entity | Purpose | Mapped from KIL Contract |
|---|---|---|
| `record` | Generic data payload, stored in JSONB. | All KIL data is wrapped in the `record` column.
| `source` | Information about the data provider. | `source_id`, `source_timezone`.
| `channel` | Logical stream of tuples (e.g., *trade*, *book*, *funding*). | Implicit from `type` field in the KIL payload.
| `metadata` | Additional key/value attributes for downstream processing. | Flags such as `out_of_order`, `delayed`, `revision_of`.

## 2 Field mapping table

| KIL Field | RDAP Column | Notes |
|---|---|---|
| `event_time` | `timestamp` | Stored as `timestamptz` UTC.
| `received_at` | `received` | `timestamptz` UTC.
| `processed_at` | `processed` | `timestamptz` UTC.
| `source_timezone` | `timezone` | `text` (IANA string).
| `sequence_id` | `seq` | `bigint`.
| `revision_of` | `revision_of` | `uuid` referencing original `record`.
| Flags (`out_of_order`, `delayed`, `duplicate`) | `flags` (JSONB) | Key/value pairs.
| `source_id` | `source_id` | `uuid`.

## 3 Renaming & de‑identification

RDAP requires that any personally identifying information be removed.  KIL payloads already exclude raw identifiers; if a feed contains user identifiers, apply a reversible hash (`UUIDv5` with knowledge‑base salt) before insertion.

## 4 Compatibility

* **Backward compatibility** – Back‑testing jobs that read RDAP `record` can ingest the new contract without modifications; simply unwrap the JSON to extract the fields.
* **Migration** – Existing RDAP data can be re‑imported by mapping the old schema fields to the new contract fields using a CSV transform or an ETL job.
* **Versioning** – Store a `contract_version` field in the `metadata` JSONB so that consumers can track the schema used.

---

*Future refinement may introduce custom RDAP extensions to carry additional quality flags.*

---

## Artifact Production Addendum

This document defines the structure, quality controls, and split strategy for research data sets that are produced from the feature batch pipeline. RDAP artifacts are the inputs for model training, validation, and testing.

### 1. Artifact Schema

Each RDAP file is a compressed Parquet table with the following columns:

| Column | Type | Description |
|--------|------|-------------|
| `timestamp` | int64 (Unix epoch ms) | Feature timestamp (as‑of time). |
| `symbol` | string | Instrument identifier. |
| Feature columns | float64 | Normalized feature values. |
| `split` | string | One of `train`, `validation`, `test`. |

The dataset contains one row per `(timestamp, symbol)` pair.

### 2. Split Strategy

### Temporal Split

* **Training window** – The most recent 90 days of data.
* **Validation window** – The 30 days immediately preceding the training window.
* **Test window** – The 30 days before the validation window.

The sliding window advances every day, re‑computing the splits.

### Entity Lineage Isolation

An entity (symbol) that appears in the training window **must not** appear in the validation or test windows. To ensure this, the pipeline performs a *shingle* on the last trade time per symbol. If a symbol’s last trade in training occurs after the start of `validation`, the symbol is moved entirely to the training set and excluded from later splits.

### 3. Quality Checks

These checks are performed immediately after split creation:

1. **Duplicate rows** – No duplicate `(timestamp, symbol)` pairs.
2. **Null inactivity** – Features must have a non‑null rate > 95%.
3. **Statistical consistency** – Mean and std dev should be within 5% of historical baselines.

All check results are embedded in the `quality_summary.json` file under the `rdap` key.

### 4. Manifest

The RDAP manifest (`rdap_manifest.json`) records:

* `rdap_version` – Incremented whenever columns change.
* `input_data_version` – Same as feature batch `InputDataVersion`.
* `feature_batch_code_version`
* `split_dates` – Mapping of split names to date ranges.
* `runtime_environment` – Cited from the feature batch manifest.

### 5. Provenance

For reproducibility, the manifest includes:

* `PythonPackages`
* `GitCommit` of the feature batch code repository.
* `ParametersHash`

All provenance fields are necessary for a full audit trail.

---

The RDAP specification is stored at `docs/RDAP_SPEC.md`.

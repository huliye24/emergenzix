# KIL Data SLO / SLA Definitions

## Purpose
This document defines the **Service Level Objectives (SLOs)** and associated **Service Level Agreements (SLAs)** for the data operating pipeline.  The SLOs cover data freshness, time-coverage, field completeness, duplication, anomaly rate, source‑side latency, ingestion success, and recovery time.  Each metric is defined per *data source*, *asset type*, *cycle*, and *data type* to avoid the masking of local gaps by global averages.

## Scope
- Raw feeds that are persisted in the *Data Lake*.
- Normalized tables exposed to downstream analytics.
- Refresh cycles are: *intraday*, *daily*, *weekly*, and *monthly*.
- The following generic categories apply:
  - **Source Not Released (SNR)** – source has not yet emitted a batch.
  - **Ingestion Failure (IF)** – batch processing throws an error.
  - **Parse Failure (PF)** – data cannot be parsed.
  - **Quality Reject (QR)** – data fails post‑acquisition quality checks.
  - **Unknown (UK)** – status cannot be determined.

## Metric Definition Table
| Metric | Numerator | Denominator | Time Window | Null‑Value Policy | Status Mapping | Threshold Source |
|--------|-----------|--------------|-------------|-------------------|----------------|-----------------
| **Data Freshness** |
`count of records with source_timestamp within last 24 h` |
`total number of records ingested in the window` | 24 h | If source_timestamp missing → treat as *IF* | **OK** – > 95 %; **Degraded** – 90–94 %; **Critical** – < 90 % | Provisional until baseline confirmed
| **Time‑Coverage** |
`elapsed time from first to last record per batch` | `maximum permissible time span` | Batch | Missing range → *PF* | OK – 100 %; Degraded – 90–99 %; Critical – < 90 % | Provisional
| **Field Completeness** | `count of non‑null mandatory fields` | `mandatory fields × records` | Batch | Null field → *QR* | OK – > 98 %; Degraded – 95–97 %; Critical – < 95 % | Provisional
| **Duplication Rate** | `duplicates count` | `total records` | Batch |  | OK – < 1 %; Degraded – 1–2 %; Critical – > 2 % | Provisional
| **Anomaly Rate** | `anomalies detected` | `total records` | Batch |  | OK – < 0.5 %; Degraded – 0.5–1 %; Critical – > 1 % | Provisional
| **Source‑Latency** | `current_time – source_timestamp of latest record` | `N/A` | 1 h |  | OK – < 1 min; Degraded – 1–5 min; Critical – > 5 min | Provisional
| **Task Success** | `successful batches processed` | `total batches attempted` | Batch |  | OK – 100 %; Degraded – 95–99 %; Critical – < 95 % | Provisional
| **Recovery Time** | `time to resume ingestion after failure` | `N/A` | Failure event |  | OK – < 15 min; Degraded – 15–30 min; Critical – > 30 min | Provisional

## Status Tiers
- **OK (Green)**: metric meets *critical* threshold or better.
- **Degraded (Yellow)**: metric falls between *degraded* and *critical* thresholds.
- **Critical (Red)**: metric below *critical* threshold.

## Re‑calculation Methodology
The SLO values can be recomputed from:
1. Weekly batch *manifest* files that list batch identifiers, timestamps, and sizes.
2. Daily *Data Quality Reports* that provide field‑completeness and anomaly counts.
The aggregation logic is implemented in the `data_quality/evaluator.go` package – see the ADR `2026-12-27-DataQualityEvaluator` for implementation details.

## Reporting Cadence
| Frequency | Minimum Set of Metrics |
|-----------|------------------------|
| Daily | Freshness, Coverage, Completeness, Duplication, Task Success |
| Weekly | Freshness, Coverage, Completeness, Duplication, Anomaly, Source‑Latency |
| Monthly | All metrics with trend analytics |

> **Note**: All thresholds are provisional.  They must be calibrated against real‑world baselines in a controlled environment before becoming hard SLA limits.

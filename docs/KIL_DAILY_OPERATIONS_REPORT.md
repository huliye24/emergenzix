# Daily Operations Report

This report captures the **minimum** set of key metrics that must be available each business day.  The goal is to surface local gaps early and provide a quick health snapshot for the operations team.

## Core Metrics
| Metric | Description | Source | Frequency |
|--------|-------------|--------|-----------|
| **Data Freshness** | % of records seen within the last 24 h | Data Lake | Daily |
| **Time Coverage** | Span of data within a batch relative to expected window | Data Lake | Daily |
| **Field Completeness** | % of mandatory fields populated | Data Lake | Daily |
| **Duplication** | % of duplicate records detected | Ingestion Service | Daily |
| **Task Success** | % of batches processed successfully | Ingestion Service | Daily |
| **Source‐Latency** | Median latency from source emission to ingestion | Ingestion Service | Daily |

## Status Indication
Columns are color‑coded (Green/Yellow/Red) based on the tiers in `KIL_DATA_SLO.md`.  Values are annotated with the status tier for at least one asset in each qualifying category.

## Quick Action Items
- If **Freshness < 95 %** → investigate missing source releases.
- If **Source‑Latency > 5 min** → check network queues.
- If **Completeness < 98 %** → roll back recent schema changes.

## Historical Trend
A separate archive of daily values is retained in `archive/daily_operations` for trend analysis.  The archive is fed into the monthly reporting system automatically.

---

## Paper Research Daily Report

### Scope

Report only **paper‑only** simulations performed during the day. No live orders or credentials are involved.

### Report Sections

1. **Summary** – high‑level metrics:
   - Total decisions
   - Successful simulations
   - Average fill rate
   - Total simulated volume
2. **Data Quality** – counts of missing/empty fields per record.
3. **Failure Analysis** – list of reasons for simulation failures (rejected,
   denied, out‑of‑sample, etc.).
4. **Anomalies** – logs of any unexpected state or performance issue.
5. **Unmature Samples** – records that were incomplete or cancelled before
   finishing the observation window.
6. **Tag Summary** – counts of `paper‑won`, `paper‑lost`, etc.

### Format Example (Markdown)

```markdown
# Daily Operations Report – 2026‑12‑26

### 1. Summary
- Total decisions: **57**
- Simulations executed: **52**
- Average fill rate: **98.4 %**
- Total simulated volume: **73.2 BTC**

### 2. Data Quality
- Missing snapshots: **0**
- Missing strategy versions: **0**

### 3. Failure Analysis
| Decision ID | Reason | Count |
|-------------|--------|-------|
| 1032 | Rejected | 2 |
| 1047 | Out‑of‑sample | 1 |

### 4. Anomalies
None detected.

### 5. Unmature Samples
- Decision IDs: **1105**, **1123** (cancelled before observation window sluiten).

### 6. Tag Summary
- `paper-won`: **31**
- `paper-lost`: **21**
- `paper-stale`: **0`
```

Report must be produced by the daily data‑feedback system and committed to
`docs/KIL_DAILY_OPERATIONS_REPORT.md` for the next cycle.

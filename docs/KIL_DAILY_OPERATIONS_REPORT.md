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

---

## Operational Report Format and Metadata (OP05)

Status: new 2026-12-27. This document defines the format, metadata, and validation rules for the **KIL Daily Operations Report** GitHub Issue.

### Purpose

To provide a concise, public‑safe summary of operational health, data collection progress, and actionable insights for the Kinase Insight Loop (KIL) platform. The report is generated daily by the `emx-kil-daily-report.service` and posted to GitHub under the label `kil‑daily‑report`.

### Statistically‑Banded Window

Each report covers data from the previous **24‑hour window**, ending at the UTC generation timestamp. The window is **inclusive** of the start timestamp and **exclusive** of the end timestamp, ensuring no duplication.

```
start: Y-m-dT00:00:00Z
end  : Y-m-dT00:00:00Z (next day)
```

### Generation Metadata

- **Generation timestamp**: UTC ISO‑8601 (e.g., `2026-12-27T00:12:45Z`)
- **Data freshness**: time elapsed since the last successful data ingestion event
- **Unknown items**: count of data slices that could not be classified into any known batch
- **Report id**: a deterministic hash of the start/end window and a counter to avoid collision

### Report Sections

1. **Node Health**
   - CPU load (%), memory usage (%), disk I/O metrics (redacted), uptime, and node status flags
2. **Batch Collection**
   - Number of data slices processed, sizes, completion percentage, and any partially processed slices
3. **Quality Gap**
   - Number of data items failing validation checks and their severity categories
4. **Refined Batch**
   - Count of enriched/cleaned data items and the applied transformation pipeline
5. **Independent Validation**
   - External validation jobs triggered, pass/fail counts, and latency statistics
6. **Archive Status**
   - Count of artifacts persisted to S3/Glacier, total bytes archived, and any deletion policy activities
7. **GPU Experiment Summary**
   - GPU utilization metrics, experiment run counts, error counts, and average training time
8. **Failed Tasks**
   - List of task IDs that failed, high‑level failure reasons, and severity (public‑safe)
9. **Automatic Task Suggestions**
   - Evidence‑driven suggestions with source evidence, expected data asset, dependencies, risk, and stop conditions

### Public‑Safe Boundary

The report must **never** include**:
- live balances / equity / positions
- account IDs, API keys, tokens, signatures
- order IDs/intents, exchange credentials
- private logs or secret‑bearing request payloads

Only counts, hashed IDs, titles, and public‑safe metrics are allowed.

### Labels & Tags

```text
kil‑daily‑report   = information only; not claimed by `auto_claim`
```

The issue should have no `gpt‑oss` or `agent:ready` labels.

### Runtime Details

```text
script: ops/orchestration/kil_daily_report.py
service: emx‑kil‑daily‑report.service
timer: emx‑kil‑daily‑report.timer
schedule: daily 00:15 UTC
state: /data/kairos‑lab/emx‑work/kil/report_state.json
```

### Handoff Rule

When the KIL system is unsure what to do next, it:
1. Reads the latest `[KIL‑DAILY‑REPORT]` Issue.
2. Checks node health and batch coverage.
3. Prioritizes waiting for fresh data over generating new tasks.
4. Generates evidence‑based task suggestions only when actionable data exists.
5. Avoids fabricating progress when no new evidence is present.

### Acceptance

A KIL Daily Operations Report is considered valid when:
- All sections are present and populated
- No disallowed data appears
- The report metadata accurately reflects the 24‑hour window
- Any automatic task suggestions are linked to concrete evidence

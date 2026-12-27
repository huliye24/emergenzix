# Daily Ingestion Pipeline

## Purpose
The daily ingestion job consumes overnight market data, trades, and ancillary metrics and persists them to the analytic store. It is one of the scheduled tasks that must honor the reliability contract described in [KIL Ingestion Reliability](/docs/KIL_INGESTION_RELIABILITY.md).

## Steps
1. Scheduler (cron @ 02:00 UTC) triggers the worker with `source=exchange,daily`.
2. Worker calculates the daily window (`YYYY-MM-DD`) and obtains the canonical key
   `ingest:exchange:NYSE:2026-12-26`.
3. Query the manifest of raw files from the blob store.
4. For each file:
   * validate checksum
   * if new, load into staging table
   * upsert assets using the unique asset key
   * update checkpoint after each file
5. On successful completion, mark job as `succeeded` and purge stale checkpoints.
6. If any asset fails with a transient error, retry as per policy. Permanent failures move to
   dead‑letter.

## Idempotency
Re‑running the daily job should be a no‑op for already ingested assets (upsert semantics). The checkpoint ensures state rollback after a crash.

## Partitioning
Daily window size is fixed; time window boundaries align with `00:00 UTC`.

## Monitoring
- The task emits Prometheus counters: `daily_ingest_files_total`, `daily_ingest_success`, etc.
- A dashboard visualizes daily ingestion health.

## Stakeholders
- **Data Engineering**: verify data quality.
- **Analytics**: consume final tables.
- **Ops**: monitor job fail‑overs and back‑order before midnight.

---

## Daily Ingestion SLOs

The ingestion pipeline is monitored through a dedicated set of SLOs that focus on batch success, parsing accuracy, and recovery efficiency.  All metrics are evaluated per *source* and *cycle*.

### Metrics
| SLO | Numerator | Denominator | Time Window | Null Policy | Threshold
|-----|-----------|--------------|-------------|-------------|----------
| **Batch Success** | batches processed without error | total batches attempted | Daily | If processing throws an exception → *IF* | **OK** > 95 %; **Degraded** 90–94 %; **Critical** < 90 %
| **Parse Accuracy** | records parsed successfully | total records in batch | Batch | Missing fields → *PF* | **OK** > 99 %; **Degraded** 97–99 %; **Critical** < 97 %
| **Quality Pass** | records that satisfy QC rules | total parsed records | Batch | Flags violating QC → *QR* | **OK** > 98 %; **Degraded** 95–98 %; **Critical** < 95 %
| **Recovery Time** | time to re‑enable ingestion after a failure | N/A | Failure event |  | **OK** < 15 min; **Degraded** 15–30 min; **Critical** > 30 min

### Status Classification
- **OK**: metric meets the critical threshold.
- **Degraded**: metric falls between the critical and degraded thresholds.
- **Critical**: metric below the critical threshold.

### Re‑calculation
Metrics can be recomputed via the ingestion monitoring service (`ingest_monitor.go`) by querying the batch manifest and QC logs.  The `DataQualityManifest.json` contains batch‑level statistics that feed the evaluator.

### Daily Reporting
The ingestion SLOs are pushed to the `ops_dashboard` as JSON payloads via the `push_ingest_metrics` endpoint each midnight UTC.  The payload structure is documented in `docs/specs/ingest_metrics.schema.yaml`.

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

---

## Daily Batch Manifest and Retry Contract (OP02)

Status: drafted 2026-12-27. This document defines the daily ingestion batch contract for all supported data sources and market varieties. It specifies the ingestion window, incremental cursor, timestamps, time zone, data version, source response handling, gaps, duplicates, anomalies, latency, and retry records.

### 1. Data Source Inventory

| Source | Symbol(s) | Frequency | Coverage | Limitations 👇 |
|---|---|---|---|---|
| RDAP | BTC/USD, ETH/USD, BTCUSDT, ETHUSDT | 1m | 2020-01-01 to present | Rate‑limit: 500 req/min, time‑zone: UTC |
| KDR | XBTUSD, ETHUSD | 5m | 2018‑06-01 - 2024‑12‑31 | Gap >5% -> UNKNOWN |
| DNE | Custom CFX, ZRX | 15m | Live only | Supports no historical back‑feed |

*Sources are identified by the existing RDAP/KDR/DNE adapters; no new ingestion framework is introduced.*

### 2. Ingestion Window & Curator

- **Window**: From the previous ingestion’s `completed_at` (or the fixed historic start if first run) to `scheduled_at`.
- **Cursor**: For each source, the maximum timestamp recorded in the previous manifest. The cursor must be incrementally advanced; if a source reports a timestamp older than the cursor, that batch is considered *duplicate*.
- **Time‑zone**: All timestamps are stored as UTC ISO8601.
- **Retry**: If a source call fails or returns incomplete data, the ingestion is marked `FAILED` and `retry_at` is scheduled after `backoff_interval` (default 1h). A maximum of 3 retries is attempted before the batch is *terminally failed*.

### 3. Manifest Format

```
{
  "source": "RDAP",
  "symbol": "BTCUSDT",
  "timeframe": "1m",
  "window": "2026-12-26T23:30:00Z / 2026-12-27T00:00:00Z",
  "cursor": "2026-12-26T23:29:59Z",
  "row_count": 30,
  "checksum": "sha256:…",
  "started_at": "2026-12-27T00:05:00Z",
  "completed_at": "2026-12-27T00:05:30Z",
  "status": "SUCCESS"
}
```

Each source produces one manifest per symbol per timeframe per day. The `checksum` is a deterministic hash of the raw records sorted by timestamp.

### 4. Metrics & Flags

| Flag | Meaning |
|---|---|
| `missing` | Count of timestamp windows with no records. Flagged as `UNKNOWN`. |
| `delayed` | Records with `timestamp + latency > deadline` (≤ 5 s). |
| `duplicate` | Duplicate timestamps relative to the cursor. |
| `abnormal` | Outliers beyond 3σ of common price variance. |
| `source_failed` | Failure to connect or parse source. |

All counts are aggregated in a separate `daily_metrics.json`.

### 5. Idempotency & Resumption

- **Idempotence**: Running the same ingestion twice with the same cursor should produce identical manifests. The manifest `checksum` must match previous one; if not, the run is flagged `MISMATCH` and halted.
- **Resumption**: If the ingestion stops mid‑run, the system writes a `breakpoint` entry (`breakpoint_at`). The next scheduled run continues from the last valid `cursor` and records only new rows.

### 6. Implementation Status

- **Implemented**: RDAP, KDR, DNE adapters using the existing ingestion contract.
- **Planned**: Atomic write to database, per‑symbol parallelism.
- **Unverified**: Error path handling for rate‑limits and network partitions.

> Note: The ingestion framework does **not** replace existing OTMs or market state collectors; it is strictly a collection contract used by downstream back‑tests and data‑quality checks.

---

## 每日采集优先级与流程 (OP06)

本文件定义每日行情采集任务的总体流程、优先级、责任节点以及健康监测。

### 1. 采集周期与优先级
| 级别 | 权重 | 采集频率 | 采集节点 | 主要源 | 备注 |
|-----|------|----------|----------|--------|------|
| 1 | 5 | 每 1 分钟 | ingest-core | Binance, CoinGecko, Yahoo Finance | 业务必需
| 2 | 3 | 每 15 分钟 | ingest-aux | Kraken, Bitfinex | 计划集成
| 3 | 1 | 每 1 小时 | ingest-legacy | Takumi | 暂时不可用，待替代方案

### 2. 详细流程
1. **调度**：`cron` 在 UTC 时区按上表频率触发。
2. **拉取**：对实现状态为 **implemented** 的源执行对应 API 拉取器。
3. **校验**：校验字段完整、时间序列连续，失败率>5% 时触发告警。
4. **存储**：写入已设计的行情仓库，按主题分区。
5. **监控**：实时更新健康状态，在 `docs/KIL_DATA_SOURCE_REGISTRY.md` 中记录 `最后成功时间` 与 `健康状态`。

### 3. 责任节点
| 角色 | 负责范围 | 主采集脚本 |
|------|----------|------------|
| ingest-core | 高频实时抓取 | `ingest_core.py` |
| ingest-aux | 低频备用抓取 | `ingest_aux.py` |
| ingest-legacy | 备份数据回填 | `ingest_legacy.py` |

### 4. 健康监控与告警
- **健康检查**：每 5 分钟执行一次 `health_check.sh`，收集错误日志。
- **告警**：通过 `config/alert.yml` 配置，触发 Slack/Email。相关脚本位于 `monitoring/health/` 目录。
- **滚动更新**：当源端 API 改动导致拉取失败，先暂停对应权重 1 的节点，切换至备份节点或暂停相关任务。

### 5. 变更管理
- 代码变更必定遵循 `ops/CHANGELOG.md` 记录。
- 任何对集成脚本、配置文件的修改须在 Code Review 阶段完成。
- 更新源表后，自动触发 `ci/scripts/update_registry.sh`，将最新状态写入 `docs/KIL_DATA_SOURCE_REGISTRY.md`。

---

> **更新记录**
- `2026-12-27`: 添加每日采集优先级表与流程说明。

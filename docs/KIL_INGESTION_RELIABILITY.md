# KIL Ingestion Reliability

## Overview
The ingestion worker processes data feeds (ETL, streams). This doc describes the reliability contract
and implementation strategy that ensures idempotence, checkpointing, retry, dead‑letter and
observability. It is targeted for task **T900.1088**.

## 1. Task Uniqueness
- Each ingestion job receives a *canonical key* derived from source, symbol, and time‑window.
- The key is `ingest:{source}:{symbol}:{window}` (`window` = epoch‑second window or date).
- The job runtime uses this key to query the global ledger; duplicate keys are rejected at the
  start.

## 2. Window Partitioning & Checkpoint
- Feeds are divided into fixed‑size windows (e.g., 1‑minute or daily).
- Every job stores its last successful checkpoint in a crash‑resilient store (SQLite WAL or
  leveldb).
- On restart, the worker loads the checkpoint and resumes from the last published offset.

## 3. Idempotent Writes
- Asset insertion uses an `ON CONFLICT DO NOTHING` or similar upsert semantics.
- A “unique asset key” (source, symbol, timestamp, hash) prevents duplicates.

## 4. Retry Policy
| Phase | Attempts | Backoff | Observability |
|-------|----------|---------|---------------|
| Normal ingestion | 5 | exponential + jitter (base 1 s) | metrics: retry_count, last_err, backoff_delay |
| Dead‑letter edge | 1 | N/A | asset is moved to dead‑letter, payload & err are logged |

## 5. Rate Limiting
- Leaky‑bucket per‑source rate limits configured in `ingest.yaml`.
- Global rate limiter enforces throughput caps (max 500 asset/second).

## 6. Dead‑Letter Queue
- Persistent dead‑letter table `deadletter_ingest` stores message, timestamp, and error.
- Manual replay API `/ingest/replay` consumes a dead‑letter entry, clears it, and reruns ingestion.

## 7. State Model
| Task State | Asset State | Notes |
|------------|-------------|-------|
| pending | N/A | Job created, waiting for claim |
| running | in_progress | Worker actively processing |
| checkpointed | partial_success | Worker paused, checkpoint stored |
| succeeded | completed | All assets written, no errors |
| failed | failed | Retries exhausted, dead‑lettered |
| replayed | in_progress/failed | After manual replay, state resets |
| realtime | N/A | Special mode for continuous feeds |

## 8. Failure Classification
- **Transient** (network timeout, HTTP 5xx, rate‑limited) → retry.
- **Permanent** (invalid schema, unsupported source) → dead‑letter.
- **Partial** (some assets succeed, others fail) → partial_success + duplicate suppression.

## 9. Testing Strategy
- Simulate timeout, random HTTP 503, checksum mismatch.
- Verify idempotence by delivering duplicate windows.
- Verify checkpoint restoration after `kill`.
- Verify dead‑letter logging and manual replay.
- Verify rate‑limit counters are respected.

## 10. Observability
- Prometheus metrics: `ingest_jobs_total`, `ingest_asset_success`, `ingest_asset_failed`, `ingest_retry_total`, `ingest_deadletter_total`.
- OpenTelemetry traces per window.
- Alert rules for high dead‑letter rate or retry spikes.

---

Compliance: all sections align with T900.1088 acceptance criteria. Tests to be added in `go_test` folder (not part of docs).

---

## 漂移监测关系（补充）

### 目标
- 保证数据从源端到存储端的完整性、无重复、无丢包。
- 对 **KIL 数据漂移监测** 给出可靠执行上下文。

### 核心要素
- **幂等**：批次标识、版本号保证一次写入两次不产生重复。
- **事务**：批次写入成功才能确认，失败回滚。
- **去重**：字段级去重与全体去重策略。
- **监控**：实时采集失败率、重试次数、延迟。
- **隔离**：异常批次单独存储，禁止上游系统继续消费。

### 监控指标
- 成功率 = 成功批次 / 总批次
- 平均延迟 = 所有实时写入延迟平均
- 重试次数 = 每批次重试总次数
- 失败原因分布

### 处理流程
1. **采集**：生成 batch_id、fingerprint、timestamp。
2. **传输**：使用可靠通道（如 Kafka + 事务）保证消息顺序。
3. **写入**：实现幂等写入逻辑，记录到日志且更新索引。
4. **告警**：阈值触发时发送至监控系统。
5. **恢复**：手工触发重放或自动重试。

### 与漂移监测的关系
- Ingestion Reliability 负责 **捕获异常批次**，Data Drift 负责**判定漂移类型**并**决定隔离**。
- 两者共同提供 **完整的数据治理**。

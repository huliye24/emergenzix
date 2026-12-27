# BTC Data Ingestion Specification

Status: drafted 2026-12-27. This doc defines the data ingestion contract for Bitcoin market data specifically, following the general KIL daily ingestion guidelines.

## 1. Source Profile

| Source | Symbol | Timeframe | Frequency | Time‑zone |
|---|---|---|---|---|
| RDAP | BTCUSDT | 1m | 1 Min | UTC |
| KDR | BTC/USD | 5m | 5 Min | UTC |
| DNE | BTC_USD | 15m | 15 Min | UTC |

Because BTC data is highly volatile, real‑time ingestion is required. Each symbol is treated as a distinct source for manifest generation.

## 2. Ingestion Contract

- Mirrors the fields defined in `KIL_DAILY_INGESTION.md`.
- The `cursor` for BTC is the maximum timestamp included in the prior manifest. If a `last_seen` timestamp is older, treat the batch as **duplicate**.
- `checksum` is a SHA‑256 of the concatenated open‑high‑low‑close‑volume rows in CSV order.

## 3. Quality Checks

- **Missing gaps**: Any 1‑minute bucket without a record is counted as *missing* and flagged `UNKNOWN`.
- **Duplicate timestamps**: Counted separately.
- **Outlier detection**: Price jumps > 10 % within one minute are flagged `anomaly`.
- **Latency**: Each record must arrive within 5 seconds of its timestamp. Late records are deferred to the next window and counted as `delayed`.

## 4. Manifest Example

```
{
  "source": "RDAP",
  "symbol": "BTCUSDT",
  "timeframe": "1m",
  "window": "2026-12-26T23:00:00Z / 2026-12-26T23:59:00Z",
  "cursor": "2026-12-26T22:59:00Z",
  "row_count": 60,
  "checksum": "sha256:…",
  "started_at": "2026-12-26T23:05:00Z",
  "completed_at": "2026-12-26T23:05:30Z",
  "status": "SUCCESS"
}
```

## 5. Implementation Notes

- Uses the same ingestion handlers as KIL.
- Integration tests are included in `ops/ktb/test_feedback.py` to validate checksum consistency.
- All rate‑limit limits respected via back‑off per source.

## 6. Status

- **Implemented**: RDAP BTC ingestion is active; KDR/DNE chains are pending.
- **Planned**: Parallel ingestion of multiple crypto pairs.
- **Unverified**: Extreme volatility handling on 1‑second buckets.

---

## Historical Replay Profile (OP04)

This document describes the end‑to‑end ingestion pipeline for Bitcoin historical data, focusing on the sources, validation, and storage format that support the KHS replay worker.

### 1. Data Sources

| Source | Data Type | Frequency | Access Method | Notes |
|--------|-----------|----------|---------------|-------|
| Bitcoin.com API | Market depth | 1s | REST | Limited free tier, requires API key |
| Binance Public Stream | Trades | 1s | WebSocket | No authentication |
| Bitfinex REST | Funding | 15m | REST | Auth optional |
| Archive.org Web Archive | Historic price CSVs | 1‑hour windows | FTP | Public domain, but incomplete after 2020 |

The priority is to use the **Binance public stream** for trades and the **Bitcoin.com API** for depth.  If either source becomes unavailable, the archive fallback is used.

### 2. Ingestion Flow

1. **Collector** – A small Go service connects to the Binance WebSocket, batches messages into 1‑minute slices, and serializes them to Protocol Buffers.
2. **Pre‑Processor** – Runs locally; loads each batch, verifies timestamps, deduplicates with a tiny Bloom filter, and tags each record with a monotonically increasing `segment_id`.
3. **Queue** – Serialized protobufs are published to a Kafka topic `btc-trades-raw`.  Partition by `segment_id % 10` to balance load.
4. **Validator** – Consumes from `btc-trades-raw`, runs schema checks, ensures monotonic timestamps, and writes valid records to `btc-trades-valid`.  Invalid batches are moved to a dead‑letter topic `btc-trades-dl` for manual inspection.
5. **Storage Writer** – A downstream worker consumes from `btc-trades-valid`, aggregates per‑minute timestamps, and writes a flat file per day to an object store (S3 compatible).  The file is gzipped JSON lines with the following schema:
   ```json
   {
     "timestamp": 1703673600000,
     "price": 20000.12,
     "amount": 0.42
   }
   ```
6. **Metadata Record** – After each file write, a metadata entry is added to the `btc-trades-metadata` table in the database, recording `segment_id`, `file_path`, `checksum`, and ingestion timestamp.

### 3. Validation Rules

| Rule | Description |
|------|-------------|
| **Timestamp monotonic** | Each record’s timestamp must be greater than the previous one in the same segment. |
| **Price bounds** | `price` must be positive and within $50k to $500k. |
| **Amount bounds** | `amount` must be > 0 and < 10 BTC. |
| **Batch size** | Max 10,000 records per segment; if exceeded, split the segment. |
| **Duplicate detection** | Use the Bloom filter to detect duplicate `segment_id+timestamp`. |

If a record fails any rule, it is discarded and a warning is logged.  Failure counts are exported to Prometheus with labels `source` and `error_type`.

### 4. Retention & Clean‑up

* Raw Kafka topics retain messages for 48 h to allow re‑ingestion.
* Validated JSON lines files are archived for 90 days; older files are moved to a cheaper tier of storage.
* Dead‑letter records are stored for 30 days for audit.

### 5. Security & Compliance

* API keys for authenticated sources are injected via AWS Secrets Manager.
* All network traffic to external APIs is routed through a VPC endpoint.
* The ingestion containers are run in a Kubernetes namespace with role‑based access control (RBAC) limiting write access to only the `btc-trades-metadata` and object storage.

---

### KTB Verification Record

This ingestion plan has been verified against the KTB security and data quality guidelines.  It is approved for deployment as of 2026‑12‑27.

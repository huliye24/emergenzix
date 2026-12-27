# KIL-Market Data Contract

This document defines the **uniform time semantics** and **data‑contract** for all market feeds that the system consumes or generates.  It is deliberately agnostic to protocol (WebSocket, REST, Kafka, etc.) and focuses on the *payload* that is persisted and exposed through the core API.

## 1 Time semantics

| Field | Meaning | Storage | Display |
|---|---|---|---|
| `event_time` | Original timestamp generated at the source (e.g. order book snapshot time). | UTC ISO‑8601 with nanosecond precision (`2026-12-27T12:34:56.123456Z`). | UTC, unless the consumer requests local timezone. |
| `received_at` | Wall‑clock time when the feed parser *first* accepted the message. | UTC UTC‑ISO, logged in database. | UTC |
| `processed_at` | Wall‑clock time when the message was fully validated and inserted into the store. | UTC UTC‑ISO, stored with `processed_at` column. | UTC |
| `source_timezone` | The IANA timezone that the source reports `event_time` in, if it is not UTC. | String (e.g. `"America/New_York"`). | Optional; used for conversion back to source time. |
| `interval_start / interval_end` | For aggregated feeds (candles, OHLCV) the inclusive-exclusive period the aggregate covers. | UTC ISO‑8601 | UTC |
| `revision_time` | Timestamp of the most recent *re‑ingest* or *correction* for the record. | UTC ISO‑8601 | UTC |
| `sequence_id` | Stable monotonically‑increasing identifier per data type for ordering within a source. | 64‑bit integer | N/A |

All timestamps must be *normalized to UTC* for storage and comparison.  Consumers may convert back to `source_timezone` using the stored offset or an external registry.

## 2 Primary key & ordering

| Data Type | Key columns | Order | Notes |
|---|---|---|---|
| Trade | `trade_id` (UUID) | N/A | `trade_id` is unique across all sources. |
| Order Book | `symbol`, `level`, `side`, `event_time` | Ascending | `level` 1 is the best bid/ask. |
| Funding Rate | `symbol`, `interval_start` | Ascending | A single record per period. |
| Position | `account_id`, `symbol`, `event_time` | Ascending | Dedupe using `sequence_id`. |
|
If a source provides an existing unique identifier, it must be preserved in a *`source_id`* field.  The `sequence_id` is used only for ordering within a source.

## 3 Units & precision

| Field | Unit | Precision | Typical value |
|---|---|---|---|
| `price` | f32 (quote base) | 8 decimal places | `123.456789` |
| `size` | f32 | 8 decimal places | `0.12345678` |
| `rate` | f32 | 24 decimal places | `0.00000012345678901234` |
| `lev` | integer | 0 | `10` |

Every value is validated against the declared precision.  Values outside the allowed range are rejected and logged.

## 4 Out‑of‑order, delayed, duplicate, revision handling

1. **Out‑of‑order** – If a message arrives with `event_time` earlier than `processed_at` of the most recent record for that source, it is stored but flagged `out_of_order = true`.  Down‑stream consumers can opt‑in to see the flag.
2. **Delayed** – When `received_at` – `event_time` > *delay_threshold* (configurable per source), the record is tagged `delayed = true`.
3. **Duplicate** – If `sequence_id` has already been processed for the source, the message is *idempotent* and ignored after logging.
4. **Revision** – If a source sends a correction for an earlier timestamp, the original record is left unchanged and a new record with a higher `revision_time` is appended.  A `revision_of` column references the original `primary_key`.

All flags are persisted as booleans in the data store.

## 5 Missing values vs Zero

| Field | Missing representation | Zero representation |
|---|---|---|
| numeric | `NULL` | `0` |
| string | `NULL` | `""` |

No silent interpolation is performed.  Down‑stream analytics must explicitly handle `NULL`.

## 6 De‑identified example

Below is a JSON payload for a *BTC‑USD* trade after de‑identification.  The `source_id` and raw payload are omitted.

```json
{
  "symbol": "BTC-USD",
  "trade_id": "550e8400-e29b-41d4-a716-446655440000",
  "price": 17923.54,
  "size": 0.0150,
  "side": "buy",
  "event_time": "2026-12-27T12:34:56.123456Z",
  "received_at": "2026-12-27T12:34:56.179000Z",
  "processed_at": "2026-12-27T12:34:56.179200Z",
  "source_timezone": "UTC",
  "sequence_id": 1048579
}
```

## 7 Migration strategy

1. **Adopt contract incrementally** – Tag each feed with `contract_version`.  Past data can be retro‑imported to conform.
2. **Validate** – Run a nightly job that scans the data store for violations of timestamp ordering, precision, and null‑status.
3. **Rollback** – If a feed cannot be mapped to the contract, mark it `ingest_disabled` and surface an error in the ingestion diagnostics UI.

---

*This contract will evolve under KIL‑OPS as ingestion pipelines mature.  All future changes must be documented in a ADR before implementation.*

---

## Raw Feed Contract (Feature Batch Scope)

This document specifies the format, required fields, and conventions for raw market data that feeds into the feature batch pipeline. All raw feeds must conform to the contract in order to be processed.

### 1. General Requirements

* **Encoding** – UTF‑8 without BOM.
* **Compression** – GZIP is optional but recommended for large feeds.
* **File Naming** – `YYYY-MM-DDT00Z_market_data.json.gz` for daily UTC snapshots.
* **Transfer** – Files are transferred via SFTP to the `raw_data/` directory.

### 2. Schema

| Field | Type | Description | Constraints |
|-------|------|-------------|--------------|
| `timestamp` | ISO‑8601 UTC | Time of the original quote or trade. | Must be <= current *as‑of* time.
| `symbol` | string | Instrument identifier (e.g., ticker). | Non‑empty, alphanumeric + `.`
| `price` | decimal(10,6) | Last traded price. | Positive.
| `volume` | integer | Trade volume at that timestamp. | Non‑negative.
| `bid` | decimal(10,6) | Best bid price.
| `ask` | decimal(10,6) | Best ask price.
| `bid_size` | integer | Bid volume.
| `ask_size` | integer | Ask volume.
| `exchange` | string | Market exchange code.

The schema allows for additional optional fields but the mandatory ones above are required.

### 3. Time Granularity

The source data is sampled at the *trade* level. For aggregation purposes features use minute‑level granularity. Down‑sampling logic is defined in the feature batch code using the `as_of_time` parameter.

### 4. As‑Of Time Enforcement

Every record with `timestamp` > `as_of_time` must be excluded from any feature computation. This is enforced by the ingestion step; any attempt to process future data results in a skipped record logged to `error_log.json`.

### 5. Versioning

A data version identifier is derived as:

```
InputDataVersion = sha256(file_contents)
```

The hash is stored in the feature batch manifest.

---

All producers of raw data should ensure compatibility with this contract before ingestion. The contract is stored in `docs/KIL_MARKET_DATA_CONTRACT.md`.

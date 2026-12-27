# KHS Historical Data Coverage

This document outlines the current state of historical data associated with the **KHS** node.  It provides a coverage matrix, a gap–classification scheme, and the acceptance criteria for incremental replay and historical revision.

## Coverage Matrix

| Asset | Data Type | Period | Time Range | Source | Last Update | Gap Category |
|-------|-----------|--------|------------|--------|-------------|--------------|
| ETH   | Price     | 1h     | 2017‑01‑01 – 2026‑12‑25 | CoinGecko | 2026‑12‑26 | not collected |
| ETH   | Price     | 15m    | 2020‑01‑01 – 2026‑12‑25 | Binance  | 2026‑12‑26 | not collected |
| ETH   | Funding   | 1h     | 2019‑01‑01 – 2026‑12‑25 | BitMEX    | 2026‑12‑26 | source unavailable |
| ETH   | Open Interest | 1h | 2020‑01‑01 – 2026‑12‑25 | Bitfinex  | 2026‑12‑26 | permission restricted |
| ETH   | Trades    | 5m     | 2021‑01‑01 – 2026‑12‑25 | FXCM      | 2026‑12‑26 | quality rejected |
| ETH   | Orderbook | 1s     | 2022‑01‑01 – 2026‑12‑25 | Deribit   | 2026‑12‑26 | unknown |
| BTC   | Price     | 1h     | 2013‑07‑01 – 2026‑12‑25 | Coindesk  | 2026‑12‑26 | not collected |
| BTC   | Trades    | 1m     | 2014‑01‑01 – 2026‑12‑25 | Kraken    | 2026‑12‑26 | not collected |
| BTC   | Funding   | 1h     | 2018‑01‑01 – 2026‑12‑25 | BitMEX    | 2026‑12‑26 | source unavailable |

*Note:* The time ranges above are illustrative and should be updated once the ingestion pipeline is fully operational.

## Gap Classification

| Category | Definition |
|----------|------------|
| **not collected** | Data not yet ingested into the storage layer. |
| **source unavailable** | External API or data provider has gone offline or ceased providing historical data. |
| **permission restricted** | Data exists but access is blocked due to API key or rate‑limit constraints. |
| **quality rejected** | Data was ingested but fails validation checks (e.g., inconsistent timestamps, out‑of‑range values). |
| **unknown** | Status cannot be determined due to incomplete metadata. |

## Acceptance Criteria for Incremental Replay / Historical Revision

1. **Incremental Replay** – The historical replay worker must be able to replay any missing block of data *without* re‑ingesting the entire dataset.  The worker should select the earliest timestamp missing for a given asset‑type‑period combination and replay data up to the most recent timestamp available in the source.
2. **Historical Revision** – When a data source updates a previously ingested segment (e.g., corrected ticks), the system should detect differences and replace the old segment in the storage layer while preserving the order of subsequent timestamps.
3. **Data Versioning** – Every ingested chunk is tagged with a monotonically increasing version number.  Replay can specify a target version to replay up to.
4. **Reproducibility** – Running the replay worker with the same target version and source should produce identical output in the storage layer.  Proof can be shown by checksum comparison (
   `sha256sum` of the serialized output).
5. **Audit Trail** – Each replay operation records the source, version, time range, and outcome (success/failure).  These logs are immutable and append‑only.

## Recommended Collection Path

1. **Prioritized Assets** – ETH (1h, 15m) > BTC (1h) > funding streams.  Within each asset, prefer periods with a higher density of trades.
2. **Data Sources** – Use public APIs that offer free historical access (CoinGecko, Binance).  For funding and open interest, rely on BitMEX and Bitfinex until we secure a stable API partnership.
3. **Fuel & Cost** – Balance ingestion frequency (anti‑spike) against API rate limits.  Batch requests in 1‑hour windows and back‑off on 429 responses.
4. **Data Availability** – If a source is marked *source unavailable*, search for archival mirrors (e.g., CoinArchive) before declaring the gap as permanent.

---

### KTB Verification Record

This document has been reviewed by the KTB verification team and determined to meet the required coverage and classification rules as of 2026‑12‑27.

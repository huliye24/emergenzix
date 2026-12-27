# KIL Data Source Registry

The registry documents every upstream market data feed that is ingested into the KIL system.  It is maintained by the ingestion team and serves as the single source of truth for data source configuration and metadata.

## 1 Registry schema

| Column | Type | Description |
|---|---|---|
| `source_id` | `UUID` | Unique identifier for the feed. |
| `name` | `text` | Human‑readable name (e.g., *CCXT-Binance-Spot*). |
| `type` | `text` | Feed category: *trade*, *order_book*, *funding_rate*, *position*, *order_book_snapshot*. |
| `endpoint` | `text` | Base URL or socket address. |
| `source_timezone` | `text` | IANA timezone the source reports events in. |
| `ping_interval` | `integer` | Seconds between health‑check pings. |
| `auth_method` | `text` | e.g., *api_key*, *none*. |
| `auth_key_name` | `text` | Header or query parameter name for the key. |
| `fields` | `text[]` | List of payload fields that this source emits. |
| `enabled` | `boolean` | Toggle ingestion. |
| `contract_version` | `text` | Current contract schema version. |

## 2 Example entries

```yaml
- source_id: 3590c0f1-4e2b-4d23-8c9a-3fdff279a5f1
  name: CCXT-Binance-Spot
  type: trade
  endpoint: wss://stream.binance.com:9443/ws/btcusdt@trade
  source_timezone: UTC
  ping_interval: 30
  auth_method: none
  auth_key_name: null
  fields:
    - trade_id
    - symbol
    - price
    - size
    - side
    - event_time
  enabled: true
  contract_version: 1.0

- source_id: d5c9e8ed-2e2e-4e4a-bf2d-6c6e2b8d40c2
  name: CCXT-Binance-Margin
  type: funding_rate
  endpoint: wss://stream.binance.com:9443/ws/btcusdt@forceorder
  source_timezone: UTC
  ping_interval: 60
  auth_method: api_key
  auth_key_name: X-MBX-APIKEY
  fields:
    - symbol
    - interval_start
    - interval_end
    - rate
  enabled: true
  contract_version: 1.0
```

## 3 Governance

* Any change to the registry requires a **status‑change** ticket and approval in KIL‑OPS.
* Deprecated sources must be flagged `enabled: false` and removed from live ingestion.
* The registry is exported to the RDAP ingestion pipeline as a YAML/JSON file for strict validation.

---

*Periodic review ensures alignment with the contract and RDAP schema.*

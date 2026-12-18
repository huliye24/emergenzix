# emx-marketdata

Read-only public Binance USD-M kline snapshot service. This is the first Go
runtime slice from [RUNTIME_MIGRATION_PLAN.md](../../docs/RUNTIME_MIGRATION_PLAN.md).

## Scope

- Source: public `GET /fapi/v1/klines` on `https://fapi.binance.com`.
- Default symbols: BTCUSDT, ETHUSDT, WDCUSDT, STXXUSDT.
- Default intervals: 15m, 1h, 4h, 1d.
- Only completed bars (`close_time < now`) enter a snapshot.
- No private key, account, position, leverage, or order endpoint is present.

## Run

```bash
cd runtime/marketdata
go test ./...
go run .

# optional local proxy for cloud network
EMX_MARKETDATA_PROXY=http://127.0.0.1:7890 go run .
```

Environment:

```text
EMX_MARKETDATA_ADDR             default :9080
EMX_MARKETDATA_BASE_URL         default https://fapi.binance.com
EMX_MARKETDATA_PROXY            optional HTTP proxy
EMX_MARKETDATA_DATA_DIR         default ./data/marketdata
EMX_MARKETDATA_SYMBOLS          default BTCUSDT,ETHUSDT,WDCUSDT,STXXUSDT
EMX_MARKETDATA_INTERVALS        default 15m,1h,4h,1d
EMX_MARKETDATA_REFRESH_SECONDS  default 60
```

## Endpoints

```text
GET /healthz
GET /readyz
GET /v1/snapshot?symbol=BTCUSDT&interval=1d
```

`/readyz` returns 503 if any configured snapshot is stale, has a gap, has an
error, or has not been fetched. `/v1/snapshot` returns the versioned
`marketdata.v1` snapshot; it never returns an order or private-account state.

## Not in this slice

- risk/order authority;
- Python scheduler replacement;
- live position or stop management;
- any migration of the existing WDC/STXX partial-stop processes.

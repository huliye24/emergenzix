# Four-symbol Telegram PAPER watch

**Status (2026-11-12):** BTC watcher was already running on the Hong Kong product node. The ETH, BNB, and SOL watchers were started with `ops/docker-compose.four-symbol-watch.yml`; their first completed 4h candle was evaluated and their initial Telegram notifications were recorded as delivered. This is operational delivery verification, not strategy validation.

The base Compose `watch` service monitors BTCUSDT. The additional file extends that service for ETHUSDT, BNBUSDT, and SOLUSDT. Each process has its own watch state, operational alert state, and SQLite notification outbox. All inherit the existing Telegram bot token and destination chat ID from the server environment; credentials are not in this file. The outbound destination is a Telegram group. Telegram command handling remains separately restricted to private chats.

Run with the deployment's existing Compose files and secret environment:

```sh
docker compose -f docker-compose.yml \
  -f ops/docker-compose.follow-telegram.example.yml \
  -f ops/docker-compose.four-symbol-watch.yml \
  up -d --no-deps watch-eth watch-bnb watch-sol
```

The watcher uses public Binance spot OHLCV, excludes the forming candle, rejects stale data, and sends no orders. It polls every 300 seconds by default and evaluates 4h candles. The current heuristic scenarios generate initial snapshot, scenario transition, risk, and PAPER review trigger notifications. Their probability-like scores are **not calibrated forecasts**; a trigger is a review candidate, not evidence of profit or a trade instruction. This deployment does not use the unverified BRLA-G2 model.

Before claiming this is a selective opportunity service, measure false alerts and alert frequency, and add an explicit reviewed opportunity predicate. The current deployment proves four-symbol observation and Telegram delivery only.

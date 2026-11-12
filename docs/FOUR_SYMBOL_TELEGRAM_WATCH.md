# Four-symbol Telegram PAPER watch

**Status (2026-11-12):** BTC, ETH, BNB, and SOL watchers are running on the Hong Kong product node with the selective watcher image. All four had zero restarts at deployment check, and their notification outboxes had no pending messages. This is operational delivery verification, not strategy validation.

The base Compose `watch` service monitors BTCUSDT. The additional file extends that service for ETHUSDT, BNBUSDT, and SOLUSDT. Each process has its own watch state, operational alert state, and SQLite notification outbox. All inherit the existing Telegram bot token and destination chat ID from the server environment; credentials are not in this file. The outbound destination is a Telegram group. Telegram command handling remains separately restricted to private chats.

The selective image starts from `ghcr.io/huliye24/emergenzix-api:0.1.0` and replaces only `watch_agent.py`, using `ops/Dockerfile.watch-selective`. The deployed module SHA-256 was `d6c9a0c8187f4d3380399eda8b16516d4853e1bc6cb14c51409418cc85c45e6f`. The server build context is outside the product checkout; the original API and shadow images were not rebuilt.

Run with the deployment's existing Compose files and secret environment:

```sh
docker compose -f docker-compose.yml \
  -f ops/docker-compose.follow-telegram.example.yml \
  -f ops/docker-compose.four-symbol-watch.yml \
  up -d --no-deps watch watch-eth watch-bnb watch-sol
```

The watcher uses public Binance spot OHLCV, excludes the forming candle, rejects stale data, and sends no orders. It polls every 300 seconds by default and evaluates 4h candles. Selective Telegram delivery requires two consecutive completed closes above the previous 20-bar high plus a volatility buffer, or below the previous 20-bar low minus that buffer. The close before those two must be on the other side of the boundary; a sustained breakout does not alert on every new bar. Only the matching upside-reversal or downside-continuation scenario is eligible. Initial snapshots, ordinary scenario changes, and false-breakdown scenarios stay in logs. Startup, data-quality, and operational safety alerts still reach Telegram.

The heuristic scenario scores are **not calibrated forecasts**. A confirmed breakout is a PAPER review candidate, not evidence of profit or a trade instruction. This deployment does not use the unverified BRLA-G2 model. There is no position sizing, order permission, or claim that these alerts beat fees and slippage.

Next, measure alert frequency, missed opportunities, false alerts, and forward PAPER outcomes before tuning the predicate. The current deployment verifies selective delivery mechanics, not signal quality.

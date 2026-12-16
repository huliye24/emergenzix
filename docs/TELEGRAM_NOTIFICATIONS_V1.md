# Telegram Notifications — v1

Status: **live.** Bot @btcnemtbot is configured with the node secret files and
posts to the owner's Telegram group ("Btc 交易群组", chat id stored in
`secrets/telegram_chat_id`). Test and daily-handoff messages were delivered
(`sent: true`). Telegram API is reached through the node proxy.

## Configuration (secret files on the CPU node, never committed)

```text
/home/ubuntu/iron-horizon/secrets/telegram_bot_token   (chmod 600)
/home/ubuntu/iron-horizon/secrets/telegram_chat_id     (chmod 600)
```

The Telegram Bot API is only reachable through the node proxy
(`http://127.0.0.1:7890`); the direct path is blocked, the proxy returns 302.
The notifier reads the token/chat id from those files or from
`IRON_HORIZON_TELEGRAM_TOKEN_FILE` / `IRON_HORIZON_TELEGRAM_CHAT_ID_FILE`.

How to create the bot:
1. In Telegram open `@BotFather`, send `/newbot`, pick a name, copy the token.
2. Send any message (e.g. `/start`) to the new bot.
3. Give the token to the operator (write it into the secret file); the chat id
   is then discovered from `getUpdates`.

## Format (v1.1)

Messages are sent with Telegram HTML formatting (`parse_mode=HTML`) and are
split so every symbol is its own message (`BTCUSDT`, `AMDUSDT`,
then watch-only `ETHUSDT`) plus a final disclaimer/handoff footer. Per the
owner's request the daily digest contains **no account overview** (wallet,
available margin, gross leverage are omitted; it is market/strategy
information only). Executor alerts are also split (header + one message per moved
stop) and brain alerts are split (regime header, one per symbol, notes/risks
footer). Dynamic text is HTML-escaped.

## What is sent

| Trigger | When | Dedupe |
|---|---|---|
| `--mode executor` | after the 5-minute rule executor, only if it actually moved/resized a stop | signature = action timestamp + new algo ids |
| `--mode brain` | after the 5-minute GPU watch officer, when a stance/action signature changes or the brain fails | last signature stored in `data/ai-monitor/telegram-state.json` |
| `--mode daily` | `iron-horizon-telegram-daily.timer` at **00:00 UTC = 08:00 Beijing**: account, positions, stance, stop coverage, market regime/flow, brain stance, manager-note status, pending manager decisions, last auto action | once per day |
| `--mode test` | manual channel test | — |

Telegram alerts are best-effort: a Telegram/network failure is logged in
`data/ai-monitor/telegram-audit-YYYY-MM.jsonl` and never blocks monitoring or
order execution. `run_ai_monitor.sh` / `run_ai_watch_officer.sh` call the
notifier with `|| true` after their normal work.

## Tests

`backend/tests/test_telegram_notify.py` — 6 tests (config loading, dry-run,
brain alert change-only + error alert, executor alert only-when-executed +
dedupe, daily digest content, state persistence without config). All 12
related tests pass locally and on the node.

## Wiring on the node

- `/home/ubuntu/iron-horizon/scripts/run_ai_monitor.sh` → executor notifier.
- `/home/ubuntu/iron-horizon/scripts/run_ai_watch_officer.sh` → brain notifier.
- `iron-horizon-telegram-daily.service` / `.timer` (enabled, next run
  2026-12-17 00:00 UTC).
- `ops/systemd/iron-horizon-telegram-daily.{service,timer}` and
  `ops/run_ai_*.sh` are the tracked copies.

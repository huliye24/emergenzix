# Trace / web gating on the 4h trend engine — first round

**Research only. Short window (29 days of 15m trace). In-sample mechanism check.**

| symbol | variant | return % | max DD % | Sharpe | campaigns | tranches | win rate | max gross |
|---|---|---|---|---|---|---|---|---|
| BTCUSDT | price_wide | -3.4828 | 6.9217 | -2.6254 | 8 | 10 | 0.2 | 0.4233 |
| BTCUSDT | trace_gate | -2.5085 | 6.9217 | -1.8703 | 7 | 9 | 0.2222 | 0.4233 |
| BTCUSDT | web_gate | -3.4828 | 6.9217 | -2.6254 | 8 | 10 | 0.2 | 0.4233 |
| BTCUSDT | web_gate_no_roll | -2.5741 | 4.9935 | -2.401 | 8 | 8 | 0.125 | 0.3012 |
| BTCUSDT | web_stop | -4.8889 | 5.5818 | -6.6644 | 9 | 10 | 0.2 | 0.3562 |
| BTCUSDT | buy & hold | -30.0932 | — | — | — | — | — | — |
| BTCUSDT | web outcomes: accepted_support=38, accepted_resistance=55, outcomes={'UP_REJECTED': 14, 'ACCEPTED_SUPPORT': 38, 'FALSE_BREAK': 8, 'ACCEPTED_RESISTANCE': 55, 'DOWN_REJECTED': 11} |
| ETHUSDT | price_wide | -5.6317 | 6.5283 | -8.8211 | 8 | 8 | 0.0 | 0.2341 |
| ETHUSDT | trace_gate | -5.6317 | 6.5283 | -8.8211 | 8 | 8 | 0.0 | 0.2341 |
| ETHUSDT | web_gate | -5.6317 | 6.5283 | -8.8211 | 8 | 8 | 0.0 | 0.2341 |
| ETHUSDT | web_gate_no_roll | -5.6317 | 6.5283 | -8.8211 | 8 | 8 | 0.0 | 0.2341 |
| ETHUSDT | web_stop | -4.0189 | 4.5967 | -7.3491 | 8 | 8 | 0.125 | 0.2749 |
| ETHUSDT | buy & hold | -23.1676 | — | — | — | — | — | — |
| ETHUSDT | web outcomes: accepted_support=31, accepted_resistance=53, outcomes={'ACCEPTED_SUPPORT': 31, 'UP_REJECTED': 18, 'FALSE_BREAK': 7, 'ACCEPTED_RESISTANCE': 53, 'DOWN_REJECTED': 15} |

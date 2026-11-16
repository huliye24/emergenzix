# ETH market-trace GPU research — 2026-11-16

**Status: completed research simulation; strategy not validated.** No exchange
credentials, order endpoint, position permission or automatic promotion were
used. The two model checkpoints and full JSON reports are retained on the
Ningxia CPU audit node under
`/home/ubuntu/emergenzix-training-runs/20261116-eth-market-trace-v1/`.

## Question and operational definition

Can a model trained on completed ETHUSDT 15-minute spot taker buy/sell,
perpetual taker buy/sell, price and open interest produce profitable four-hour
long/short signals after costs? Open interest does **not** identify whether a
new position is long or short. The fixed rule comparator shorts when the spot
taker sell imbalance exceeds 4%, OI rises more than 0.1% in one interval, and
the spot close falls. This is one narrow operationalization of the proposed
market-trace method, not a test of every stage or price-zone interpretation.

## Data and causal boundary

| Dataset | Source | Complete 15m bars | SHA-256 |
| --- | --- | ---: | --- |
| Recent | Binance public spot/futures REST, period-end OI REST | 2,816, 2026-10-18 to 2026-11-16 07:45 UTC | `bc3a1a836a1a45d66579ecb52a67002a752db0545556e6670bab128dae727434` |
| Archive | Same spot/futures REST plus checksum-verified Binance UM daily metrics ZIPs | 10,176, 2026-07-01 to 2026-10-14 23:45 UTC | `103adbd68e8a673ebc56687957868666aa04c0739a9cad431808fcbcab4d8514` |

Archive metric labels after 2026-06-25 mark the **start** of a five-minute
interval. The archive assembler assigns the OI observation to its period end.
The REST assembler treats the REST OI timestamp as period end. Both paths delay
OI use by a further 15-minute bar before the next-open simulated entry. All
datasets require consecutive completed spot, perpetual and OI observations;
missing, duplicate, zero or conflicting OI blocks publication. The wider
archive attempt was rejected because it contained a zero OI observation on
2026-10-15. Neither path forward-fills that point.

## Training and simulation

Each candidate is a small GPU neural network consuming the preceding 16 bars.
The label is the return from the next causally available open to the open four
hours later. Chronological 60/20/20 splitting purges the 16-bar target horizon
at the train/validation and validation/test boundaries. Feature normalization
uses training data only. Thirty-six seeds/width combinations were evaluated on
validation; the best validation return minus exit-marked drawdown selected one
model and one validation-selected signal threshold. Each held-out test was
evaluated once. Simulated positions do not overlap. Each round trip deducts
0.30% total fee/slippage (0.075% fee plus 0.075% slippage per side).

| Held-out test, Beijing time | Selected model | Fixed trace rule | Always long | Always short |
| --- | ---: | ---: | ---: | ---: |
| 2026-09-24 00:45–10-15 03:45 | **−17.54%**; 36 trades; 19.47% exit-marked drawdown | −8.44%; 44 trades | −37.98% | −25.76% |
| 2026-11-10 16:45–11-16 11:45 | **−15.74%**; 34 trades; 18.47% exit-marked drawdown | −0.20%; 18 trades | −22.58% | +3.67% |

Validation returns for the selected models were +8.87% and +9.68%,
respectively. Their negative held-out returns are evidence of poor
generalization under these assumptions. The GPU campaigns had a five-hour
maximum runtime but exhausted the predefined 36 candidates much sooner;
the archive campaign finished in about 53 seconds. Artificially repeating this
small dataset to occupy five hours would not add independent evidence.

## Provenance and limits

- Archive model SHA-256:
  `f9a32b2541abdd9200828231810d38a48a7faa231d19a4751fc620d34c32a44c`;
  report SHA-256:
  `63a5f5ba45d7462f129bea382d93adf7f00c06b8cade5576db9ef98d7129159b`.
- Recent model SHA-256:
  `4ba33afaf23a5133a8df5d18a459278faf92c38fe6fa429b07e47aaf4a11d82f`;
  report SHA-256:
  `7301f1553270476ed11fbd0f46cf1457ff02bd0c18b1966885cb703b06f8d207`.
- The simulated short P&L uses the actual price change, not the inverse price
  ratio. This correction is included in the reported v2 results.
- Funding, liquidation, leverage, spread variability and short execution
  constraints are omitted. Drawdown is marked at exits only, so real adverse
  intratrade drawdown can be larger.
- The fixed rule and model are research proxies. They do not infer identities,
  inventory, cost basis, or the long/short direction of individual OI changes.
- The November hypothesis was formed after observing some November price
  action. The November test is therefore not a pristine prospective test of
  the human hypothesis, even though the code withholds its prices during model
  selection. Neither result grants PAPER strategy promotion or live orders.

Implementation: `ops/prepare_market_trace_eth.py`,
`ops/prepare_market_trace_archive_eth.py`, `ops/train_market_trace_eth.py`.
The relevant narrow tests are in `backend/tests/test_prepare_market_trace_eth.py`,
`backend/tests/test_prepare_market_trace_archive_eth.py`, and
`backend/tests/test_train_market_trace_eth.py`.

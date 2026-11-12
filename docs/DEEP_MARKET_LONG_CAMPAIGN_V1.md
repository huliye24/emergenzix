# Long-history deep market campaign v1

**Status:** running on the Ningxia A10G from 2026-11-12. The first seed is
trained by `emergenzix-deep-market-long-v2.service`; the continuation service
waits for its immutable report and then trains additional seeds sequentially.
The local computer is not required while these cloud services run.

The frozen input is 240 BTC/ETH/BNB public 15-minute monthly Parquet files from
2020-01 through 2026-08, collection SHA-256
`75caecf9b47684eb34453a11878e5143f7fb02204835ef84958e224778138146`.
TRAIN ends 2025-12-31 and VALID covers 2026-01 through 2026-08. Each seed uses
the same gap-aware, six-layer Transformer source, with a 16-epoch ceiling and
validation early stopping after five non-improving epochs. The source file hash
is fixed in the service command.

The controller records each model and report SHA-256, seed, epochs, validation
MAE, zero-forecast MAE, and relative validation MAE gain. It trains at least
four seeds. It stops if all four have less than 0.5% relative validation MAE
gain, if the last three seeds cannot improve the earlier best by 0.2 percentage
points after six runs, or after eight seeds. Each stop writes
`UPGRADE_REQUIRED_*` to `campaign-v1/status.json` for the next development
round. A failed hash, missing report, or trainer failure stops the service.

This measures supervised forecast error, **not trading return**. Repeating
seeds on the same VALID span is a stability check, not independent evidence of
generalization. No TEST data, exchange orders, model promotion, or LIVE
execution is authorized. A new training method or data protocol requires a
new version and audit before another campaign.

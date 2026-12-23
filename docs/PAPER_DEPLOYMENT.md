# Kairos Paper deployment

Status: migrated from A10 to the sixth CPU node, 2026-12-23.

## Host

```text
name:     kairos-paper-01 (public 52.83.254.82, private 172.31.0.45)
OS:       Ubuntu 24.04.5 LTS
CPU/RAM:  16 vCPU / 61 GiB
/data:    984G ext4 nvme1n1 (UUID dc66a913-1e33-45a6-b8c6-d09b327807db)
Go:       1.22.2
Python:   3.12.3
```

## Services

```text
mihomo.service             active/enabled  127.0.0.1:7890 proxy
emx-paper-forward.service  active/enabled  Paper engine 127.0.0.1:19100
```

Paper command:

```text
/data/kairos-lab/paper-go-src/paper-go
  --config /data/kairos-lab/emx-dev/config/emx-pools.json
  --state /data/kairos-lab/paper-go/state/paper-state.json
  --trades /data/kairos-lab/paper-go/data/trades.jsonl
  --report /data/kairos-lab/paper-go/reports/paper-latest.json
  --proxy http://127.0.0.1:7890
  --health-addr 127.0.0.1:19100
```

## Migration evidence

- A10 `emx-paper-forward.service` stopped and disabled; old data retained as
  backup under `/data/kairos-lab/paper-go` on A10.
- Final state/data/report copied after source stop; target resumed campaign
  state (`cycles` and `bars_processed` continue).
- Public Binance ping through migrated mihomo returned HTTP 200.
- Campaign file on target records node `kairos-paper-01`, status `running`,
  `live_keys=false`, `live_orders=false`.

## Boundaries

- Paper only: no live key, no live account and no order authority.
- No GPU/model service was moved here; A10 remains GLM/model side.
- Do not start A10 Paper alongside the target; single writer.
- If rollback is needed: stop target Paper, re-enable/start A10 Paper from the
  preserved backup, and verify no dual writer.

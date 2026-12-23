# KHS · Kairos Historical Simulator Node

Status: node provisioned and data-ready, 2026-12-23. Standalone
`emx-history` worker is still pending T131.2-T131.8/T132.9/T132.10; do not
claim the historical service has migrated until those are implemented and
verified.

## Host

```text
name:     kairos-history-01 (public 161.189.226.2, private 172.31.1.177)
OS:       Ubuntu 24.04.5 LTS
CPU/RAM:  16 vCPU / 61 GiB
/data:    984G ext4 nvme1n1 (UUID 6a562007-9732-433f-98ad-be04c680d4fe)
Go:       1.22.2
Python:   3.12.3
```

## Directories

```text
/data/kairos-lab/emx-platform   git clone at main commit 4b5e3d8
/data/kairos-lab/history/       KHS root
  inputs/                       read-only snapshots
  releases/ state/ staging/ results/ receipts/ logs/ worktrees/
```

## Inputs copied

```text
history/inputs/btc-second-wave/   BTCUSDT 1h/4h/1d snapshots
history/inputs/state64-cache.json BTC/ETH 4h/1d cache
```

Hashes are recorded in `/data/kairos-lab/history/state/inputs-sha256.txt`.
These are the only approved inputs currently available; ETH 1h/15m, funding,
OI, trades and orderbook are still missing and must not be fabricated.

## Verification

```text
cd /data/kairos-lab/emx-platform/platform/core
GOTOOLCHAIN=local GOPROXY=off go test -count=1 ./...
GOTOOLCHAIN=local GOPROXY=off go vet ./...
```

Both passed on 2026-12-23.

## Migration boundary

- This node is prepared for KHS work; A10 historical worktrees are not deleted.
- Paper, GLM, Devstral, live and KTB are untouched.
- No long-running KHS service, timer or board worker was installed.
- Moving execution from A10 requires T131.2-T131.8, T132.2/T132.6/T132.8/T132.9/T132.10,
  a single active placement generation, shadow parity and owner approval.

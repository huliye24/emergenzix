# KIL‑OPS Readiness Checklist (Version 0.1)

The following checklist defines the readiness requirements that the eight
production nodes must satisfy before KIL‑OPS can be considered operational.
The list is intentionally minimal; extend it only when new dependencies
emerge.

## Node Status Columns

| Column | Meaning |
|--------|---------|
| `healthy` | Full health probe + evidence confirmation |
| `degraded` | Partial health; at least one critical metric fails |
| `idle` | Host available; no worker active |
| `unknown` | Health data cannot be retrieved |

## Current Snapshot (2026‑12‑24)

- 2 A10 nodes – healthy
- 6 CPU nodes – (`CCPU‑04`) degraded, (`CCPU‑03`) unknown, the rest healthy or idle

## Readiness Priorities

1. Bring `CCPU‑04` back to healthy: enable GPU/CUDA visibility and confirm batch success.
2. Investigate `CCPU‑03`: confirm health capabilities, restore evidence logs.
3. Verify worker installation on all CPU nodes: each node should report a worker
   process in a running state on the latest release.
4. Ensure that the KIL task queue on each node is idempotently persistent and that
   the last successful batch line timestamp is present.
5. Re‑run the live‑only `health-check` test suite on all nodes to rebuild evidence.

If any node remains in the **unknown** column after step 2, consider a full
re‑commission or relocation.

## Evidence Capture

All evidence must be captured via the *restricted* O&M interface:
- `health‑probe.log`
- `worker‑status.json`
- `evidence‑summary.txt`
These files are immutable; changing them requires a new *read‑only* checkpoint.

## Post‑Check Action

After the checklist passes, the team will:
- Trigger the `kili‑ops‑refresh` automation
- Open a KIL‑OPS health report and add it to the `#kilt-ops-latest` channel

KTB must sign off on the final report before any new feature is considered.

# emx-core

Minimal Go runtime core for Phase 3.

## Current slice: append-only event log

`eventlog.go` provides a single-writer JSONL event log:

- `schema_version = runtime.event.v1`;
- monotonically increasing sequence;
- unique event ID;
- SHA-256 hash per event;
- previous-hash chain;
- replay validation on open;
- corrupt, non-contiguous, duplicate-ID, and tampered logs fail closed.

It is a building block, not the risk/order authority.

## Task lease

`lease.go` adds a file-lock-protected, TTL-based single-owner lease:

- per-task lock and lease files;
- `Acquire` rejects a live lease held by another owner;
- `Renew` extends a live lease only for the owning owner;
- `Release` is owner-checked and idempotent for missing leases;
- expired leases may be taken over;
- corrupt lease files fail closed.

The lease is not yet wired to a scheduler; wiring it to market-data/risk tasks
is the next Phase 3 slice.

## Test

```bash
cd runtime/core
go test ./...
```

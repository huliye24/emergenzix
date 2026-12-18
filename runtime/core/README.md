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

It is a building block, not the risk/order authority. Cross-process lease and
order state-machine integration are the next Phase 3 slices.

## Test

```bash
cd runtime/core
go test ./...
```

# Go Runtime Boundary

This document clarifies the separation between the pure‑Go **core** packages and the runtime‑specific layers (CPU, GPU, live‑trading adapters). The goal is to keep the core free from side‑effects such as network I/O, OS interaction, or hardware bindings.

## Core Packages

| Package | Purpose | Import restrictions |
|---------|---------|--------------------|
| `domain` | Fundamental types and domain logic | Import only other core packages or the Go standard library. No `net`, `os/exec`, `runtime`, or any third‑party SDK. |
| `risk` | Risk calculations | Same restriction as `domain`. |
| `ledger` | Ledger state | Same restriction as `domain`. |
| `strategy` | Strategy pipeline | Same restriction as `domain`. |
| `feature/state64` | State‑encoding helpers | Same restriction as `domain`. |
| `strategy/state64ladder` | Ladder implementation | Depends on `strategy` and `feature/state64`; wrapped in runtime‑agnostic logic. |
| `historical` | Replay and back‑testing | Depends on `domain`, `feature`, `risk`, and `ledger`; **no external runtime imports**.

The dependency contract for every core package is enforced by `platform/core/architecture/dependency_test.go`. See ADR‑001 for the full rule set.

## Runtime‑Specific Layers

- **CPU** – Executes core logic on a standard CPU. No GPU kernels are loaded.
- **GPU** – Wraps CPU execution with CUDA/OpenCL kernels for heavy‑weight numeric work. The GPU layer resides outside `platform/core`, implementing a thin adapter that calls into `core` via exposed interfaces.
- **Live** – Adapts the core to real‑time exchange APIs. This layer must not import `platform/core` in a way that would break the boundary; instead it should import exposed public interfaces and keep all connections in a separate package.

## Enforcement

1. **OPA prohibition** – The Go import test in `architecture/dependency_test.go` refuses any forbidden imports.
2. **`go test ./...`** – Running the full test suite on a CPU image guarantees that core packages compile and pass their unit tests. GPU and live adapters are tested separately (see Test Matrix).

---

## Test Matrix

| Environment | Runtime | Test command | Notes |
|-------------|---------|--------------|-------|
| **CPU** | Local / Docker | `go test ./...` | Runs all `*_test.go` files; no GPU, no network. |
| **GPU** | Docker with NVIDIA runtime | `go test ./... -tags=gpu` | Requires the `gpu` build tag to enable GPU‑specific code; test files using this tag are automatically compiled. |
| **Live‑Adapter** | CI pipeline | `go test ./cmd/...` | Ensures adapters compile; no real‑world execution; uses mock exchange backend. |

The CI configuration (not present in this repo) should spin up one container per row above, ensuring isolation and no cross‑environment contamination.

---

### Running Local Tests

```bash
# CPU only
cd platform/core && go test ./...

# GPU (requires build tags)
cd platform/core && go test ./... -tags=gpu
```

The tests are deterministic and do not hit external services. They produce a concise `PASS`/`FAIL` summary.

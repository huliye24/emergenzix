# Core dependency rules

Status: **implemented and enforced** — the contract below is executable code in
`platform/core/architecture` and fails the core test suite on any breach
(verified 2026-12-20). Changes to this contract go through an ADR
(see [ADR-001-boundaries.md](ADR-001-boundaries.md)).

Module: `github.com/huliye24/emergenzix/platform/core` (declared in
`platform/core/go.mod`). "Core import" below means an import of that module
or any of its packages.

## Layering

```text
domain            base types, zero core imports
├── risk          one risk kernel          (domain only)
├── ledger        one ledger               (domain only)
├── feature/*     pure transforms          (domain only)
│   └── state64
├── strategy      contracts                (domain only)
│   └── state64ladder                     (domain + feature/state64)
└── historical    backtest harness         (domain + feature + risk + ledger + strategy)

outside core (denied by segment rule): live, paper, runtime, execution, cmd,
exchange SDKs
```

Direction is strictly inward: each layer may import only the packages listed
for it. Cycles are forbidden outright.

## Allow rules

First matching rule wins. `Allow` entries are core-relative prefixes: an
entry matches the exact package or any subpackage (`feature` matches
`feature/state64`). Allow rules are maxima, not minima — `historical` may
import `strategy` but currently does not.

| Package | Allowed core imports | Rationale |
| --- | --- | --- |
| `domain` | (none) | base layer; everything depends on it, it depends on nothing |
| `risk` | `domain` | one risk kernel with domain-only inputs |
| `ledger` | `domain` | one ledger with domain-only inputs |
| `feature/*` | `domain` | features are pure transforms over domain types |
| `strategy` | `domain` | strategy contracts depend on domain only |
| `strategy/state64ladder` | `domain`, `feature/state64` | the ladder composes domain and the state64 feature |
| `strategy/kilne` | (none) | isolated KIL-NE evolution kernel; stdlib only and no core imports |
| `historical` | `domain`, `feature`, `risk`, `ledger`, `strategy` | backtest harness wires features, risk, ledger and strategies |
| `architecture` | (none) | the enforcer itself may not import core packages |

Every package under `platform/core` must match exactly one rule. A new
package without a rule is a test failure, so packages enter the contract
deliberately.

## Deny rules

Global, for every core package:

- Standard library: `net/http` and `os/exec` (path and subpath).
- Non-stdlib import path segments: `live`, `paper`, `runtime`, `execution`,
  `cmd`. This keeps the planned outer packages — live trading, paper trading,
  the runtime, the execution engine, and any cmd binaries — out of core until
  an ADR explicitly admits them. The standard library package `runtime` is
  not affected.
- Exchange SDK markers (lowercase substring match on the import path):
  `ccxt`, `binance`, `bybit`, `okx`, `coinbase`, `kraken`, `kucoin`, `mexc`,
  `bitmex`, `deribit`, `bitget`, `huobi`, `gateio`, `coinex`, `bitfinex`,
  `poloniex`. Core never talks to an exchange; exchange access belongs in
  adapters outside core. The list is extended with each adapter decision.
- Import cycles: none, over the core package graph.

Explicit exceptions ("unless explicitly added later") go through
`DenyExceptions` in `platform/core/architecture/dependency.go`, keyed by
package and exact import path. Every entry requires an ADR and must carry
the ADR number in a comment. Empty until such an ADR exists.

## Enforcement

Automated import-graph test:
`platform/core/architecture/dependency_test.go`.

Mechanics:

- Parses every `.go` file under `platform/core` with `go/parser` and
  `go/ast` (imports only). No external dependencies, no `go list`, no build
  system, no network — so it runs with `-mod=readonly` and `--network none`
  in the isolated Docker test environment (`platform/docker/Dockerfile`).
- Locates the core tree relative to the test file via `runtime.Caller`, so
  it works from any working directory and any build path.
- Test files (`_test.go`) are included: a package's tests are part of its
  compiled surface and must respect the same boundaries.
- The rule table lives in `architecture.Rules` in
  `platform/core/architecture/dependency.go`; keep this document and that
  table in sync.
- External non-stdlib imports that are not denied are permitted but logged
  by the test for review (no accidental dependencies, per the program
  charter).

Run:

```bash
cd platform/core
go test ./architecture/ -v   # prints the package inventory and all core edges
go test ./...                # full suite
go vet ./...
```

## Changing these rules

1. Write an ADR describing the new boundary or exception.
2. Update `architecture.Rules` (or the deny lists / `DenyExceptions`) in
   `platform/core/architecture/dependency.go`.
3. Update this document.
4. Run `gofmt`, `go test ./...`, `go vet ./...`.

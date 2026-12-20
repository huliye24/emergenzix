# ADR-001: Enforce layered core boundaries with an automated import-graph test

- Status: **Accepted**
- Date: 2026-12-20
- Scope: `platform/core`
- See also: [DEPENDENCY_RULES.md](DEPENDENCY_RULES.md),
  `docs/plans/DEEP_ENGINEERING_PROGRAM.md` (W0)

## Context

The deep engineering program requires, as its first wave (W0), an
architecture and dependency contract with acceptance criteria: no forbidden
imports, no import cycles, one risk kernel, one ledger, and research code
that cannot import live adapters. The program charter (axis 2.1,
"Architecture integrity") demands that architecture rules be "enforced by
automated import/dependency tests, not only by review opinions".

`platform/core` currently holds seven packages (`domain`, `risk`, `ledger`,
`feature/state64`, `strategy`, `strategy/state64ladder`, `historical`) whose
imports already conform to the layering below. The planned outer packages —
`live`, `paper`, `runtime`, `execution`, and `cmd` — do not exist yet, but
the direction of travel is clear: exchange adapters and live trading stay
outer, core stays pure. Without a mechanical tripwire, the boundary would be
eroded silently by any contributor or agent.

## Decision

Adopt the dependency contract documented in `DEPENDENCY_RULES.md` and enforce
it with an automated import-graph test in `platform/core/architecture`:

1. **Allow rules** per package (domain is the base layer; risk and ledger
   depend on domain only; feature packages on domain only; strategy contracts
   on domain only; `strategy/state64ladder` on domain + `feature/state64`;
   `historical` on domain + feature + risk + ledger + strategy). Every core
   package must match exactly one registered rule.
2. **Deny rules** for all core packages: `net/http` and `os/exec` from the
   standard library; the import-path segments `live`, `paper`, `runtime`,
   `execution`, `cmd`; and exchange SDK markers. Explicit exceptions are
   possible only through a new ADR (`DenyExceptions`).
3. **No import cycles** over the core package graph.
4. **Enforcement mechanics**: the test parses imports with `go/parser` and
   `go/ast` — no external dependencies, no `go list`, no build system, no
   network. The core tree is located relative to the test file with
   `runtime.Caller`, so the test runs from any working directory and inside
   the isolated Docker environment (`platform/docker/Dockerfile`, which runs
   `-mod=readonly` and `--network none`). Test files are included in the
   analysis.

## Alternatives considered

- **Review-only enforcement** — rejected: the charter explicitly requires
  automated import tests; review opinions do not scale across parallel agents
  and long-lived branches.
- **`go list -deps` / `golang.org/x/tools/go/packages`** — rejected: couples
  the test to the build system and module resolution, needs an external
  dependency, and is fragile under `-mod=readonly` with no network in Docker.
  Parser-based analysis works identically everywhere.
- **Banning all external imports from core** — rejected as premature: the
  deny lists are tripwires for the dangerous categories (live/paper/runtime/
  execution/cmd, exchange SDKs, `net/http`, `os/exec`); other external
  imports are permitted but logged by the test for review.
- **Enforcing non-test files only** — rejected: tests are part of the
  compiled surface of a package, and letting tests import forbidden layers
  would train contributors on the wrong graph.

## Consequences

Positive:

- Every breach fails the test suite with package, file, import and reason —
  drift is caught at the first `go test`, not in review.
- The contract is self-documenting executable code; the test output prints
  the full core edge inventory.
- Enforcement is identical locally, in CI, and in the network-isolated Docker
  environment.
- W0 acceptance criteria become a mechanical check: no forbidden imports, no
  cycles, and (combined with the existing package inventory) one risk kernel
  and one ledger.

Negative:

- Every new core package must register a rule — deliberate friction by
  design.
- Test-file enforcement is stricter than the Go compiler requires (Go allows
  more in `_test.go`); this is intended.
- Exchange SDK detection is marker-based substring matching; an innocent
  library could match a marker. The `DenyExceptions` escape hatch, gated on a
  new ADR, covers that case.
- The rule table in `architecture/dependency.go` and
  `DEPENDENCY_RULES.md` must be kept in sync manually.

## Enforcement

- Test: `platform/core/architecture/dependency_test.go`
  (`TestCoreImportGraphHonorsDependencyContract`).
- Run: `cd platform/core && go test ./architecture/ -v` or the full
  `go test ./...` / `go vet ./...` suite, locally and in
  `platform/docker/Dockerfile`.

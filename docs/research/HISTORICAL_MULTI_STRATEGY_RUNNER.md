# Historical Multi‑Strategy Runner

This module implements the `T46.2` experimental runner that executes a set of pre‑registered strategies over the frozen dual‑coint causal baseline produced by `T46.1`.

## Key Features

* **Immutable Experiment Manifest** – the manifest contains a hash of the data, time range, symbols, strategy identifier & version, parameters, regime/feature version, risk/cost assumptions, random seed, cutoff and run version. The manifest is validated for required fields and symbol uniqueness.
* **Full State Isolation** – each arm runs with its own ledger, position, random state and performance memory. Different symbols and strategies never share state.
* **Deterministic Evidence** – the runner generates a SHA‑256 hash of the arm results which is used as immutable evidence for audit purposes. The test harness verifies that repeated runs with identical input produce identical evidence regardless of arm order.
* **Light‑weight Testability** – the core logic is packaged under `platform/core/historical`. It can be unit‑tested without external data or services.

Future work includes persisting the audit log, supporting additional constraint checks, and exporting the runner as a CLI tool for your `ktb` harness.

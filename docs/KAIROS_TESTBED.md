# KAIROS Test Bed Documentation

KAIROS Test Bed (KTB) is an orchestrated job queue that manages artifact
generation, logging, and health‑heartbeat signals. Each run is identified by a
`run_id`, and emits a manifest containing the following fields:

- `run_id` – unique identifier for the execution
- `log` – path to the run log file
- `artifact` – path to the produced artifact (e.g., a diff or compiled
  binaries)
- `deadline` – UTC timestamp when the run should complete
- `checkpoint` – serialised state for resuming after a crash

The heartbeat is a lightweight JSON payload written to
`<run_dir>/heartbeat.json` every 30 seconds. It contains the `run_id`, a `status`
(`running`/`finished`/`error`), and a `timestamp`.

Use this document as a reference when implementing or testing KTB‑related
components.

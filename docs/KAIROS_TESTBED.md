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

**Durable Queue Contract**

The KTB queue is backed by a JSON file (`queue.json`) located in the
corresponding run directory. Jobs are persisted in the order they were
enqueued, and each job records:

- `run_id`
- `task_id`
- `payload`
- `deadline`
- `state` (`pending`, `running`, `finished`)
- `artifact_dir`
- `finished` flag

The queue implements a *no‑overlap* rule: a second heavy job cannot be
enqueued while another has state `running`. On dequeue the job state changes
to `running`. When the job completes, it should be marked `finished`.  The
`checkpoint()` method serialises the entire queue to `queue.json` and returns
the JSON string. `load_checkpoint(data)` restores the queue from a string
and `load_from_file()` reads the JSON file during initialisation.

Use this document as a reference when implementing or testing KTB‑related
components.

**Paper Integration**

Long‑running paper simulations can be submitted to the KTB queue using the
``ktb.paper_long_run`` helper.  It forwards the supplied commands to the
existing :mod:`ktb_runner`, ensuring that the resulting log and feedback
files are handled by KTB in the same way as other long‑running jobs.

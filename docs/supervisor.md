# Supervisor CLI

The supervisor binary can be invoked from the command line to launch a set of
worker processes, monitor them via heartbeats and persist a reward ledger.

## Example

```bash
python -m ops.orchestration.supervisor \
    --workers 4 \
    --run-dir /tmp/workdir \
    --cmd "python" "worker_script.py"
```

Each worker will create a `heartbeat.json` file in its dedicated sub‑directory.
The supervisor writes a per‑worker ledger to `<run-dir>/ledger.json`.
```
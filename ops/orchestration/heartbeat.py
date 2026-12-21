"""Simple health‑heartbeat utility for KTB runs.

The :func:`heartbeat` function writes a JSON payload (``run_id``, ``status``
and ``timestamp``) to ``run_dir/heartbeat.json``.

It does **not** block the main worker; it is intended to be called periodically
by the orchestrator.
"""

from __future__ import annotations

import json
import pathlib
import sys
from datetime import datetime, timezone

__all__ = ["heartbeat"]


def heartbeat(run_dir: pathlib.Path, run_id: str, status: str = "running") -> None:
    """Write a heartbeat JSON file.

    Parameters
    ----------
    run_dir:
        Directory where the run artefacts are stored.
    run_id:
        Unique identifier for the run.
    status:
        Current state of the run. One of ``running``, ``finished`` or ``error``.
    """
    payload = {
        "run_id": run_id,
        "status": status,
        "timestamp": datetime.now(timezone.utc).isoformat(),
    }
    try:
        run_dir.mkdir(parents=True, exist_ok=True)
        with (run_dir / "heartbeat.json").open("w", encoding="utf-8") as fh:
            json.dump(payload, fh, indent=2)
    except Exception as exc:  # noqa: BLE001
        # In the orchestration context a heartbeat should never fail the
        # whole run. We log the error to stderr for visibility.
        print(f"heartbeat error: {exc}", file=sys.stderr)

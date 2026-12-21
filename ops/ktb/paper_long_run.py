#!/usr/bin/env python3
"""Submit a Paper task to Kairos TestBed (KTB) and handle long-running jobs.

This entry‑point builds upon :mod:`ktb_runner.py` but adds a small wrapper
that accepts a ``--paper-task`` identifier and forwards the command list to
KTB. It is meant to be invoked by the paper engine when a long‑running
simulation or training job needs to be queued.

Usage example:

```
  python -m ktb.paper_long_run \
      --task T2.4-paper-001 \
      --commit abc123 \
      --command "python run_paper.py" \
      --command "echo done"
```

The wrapper simply forwards the arguments to :command:`ktb_runner.py`.
Since the underlying runner already streams all output into a log file and
produces a JSON feedback file in the ``reports/feedback`` directory, no
additional logic is required for now.
"""

from __future__ import annotations

import argparse
import subprocess
import sys
from pathlib import Path

# The exact location of ktb_runner.py relative to this module.
RUNNER_SCRIPT = str(Path(__file__).with_name("ktb_runner.py"))


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--task", required=True, help="Task identifier for the paper run")
    parser.add_argument("--commit", default="")
    parser.add_argument("--command", action="append", required=True)
    args = parser.parse_args()

    # Forward all args to the underlying ktb_runner.py script.
    cmd = ["python3", RUNNER_SCRIPT, "--task", args.task, "--worktree", ".", "--commit", args.commit]
    for c in args.command:
        cmd.extend(["--command", c])

    result = subprocess.run(cmd, capture_output=True, text=True)
    # Propagate stdout/stderr and exit code.
    sys.stdout.write(result.stdout)
    sys.stderr.write(result.stderr)
    return result.returncode


if __name__ == "__main__":  # pragma: no cover
    raise SystemExit(main())

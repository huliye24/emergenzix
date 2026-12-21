"""Simple multi‑worker supervisor.

This module implements a lightweight supervisor that starts a fixed number of
worker processes, monitors their heartbeats, retries on failure and records
rewards/penalties in a JSON ledger.  It is purely local and has no network
dependencies, making it suitable for the sandboxed environment.

The worker is expected to create a file ``heartbeat.json`` in the worker’s
run directory.  If the heartbeat becomes older than
``heartbeat_timeout`` seconds the worker is considered stale and the
supervisor terminates it.

The ledger is a JSON mapping ``{worker_id: {reward: int, penalty: int}}``
stored at ``ledger_file``.
"""

from __future__ import annotations

import json
import os
import subprocess
import threading
import time
from datetime import datetime, timezone, timedelta
from pathlib import Path
from typing import Dict, List

__all__ = ["Supervisor", "WorkerProcess", "load_worker_config"]

# ---------------------------------------------------------------------


def load_worker_config(worker_dir: Path) -> List[str]:
    """Return the command list for a worker.

    The worker directory may contain a ``config.json`` file with a
    ``command`` key that is a list of arguments.  If the file is missing the
    default command ``["bash", "-c", "echo worker"]`` is returned.
    """
    cfg_file = worker_dir / "config.json"
    if cfg_file.is_file():
        with cfg_file.open("r", encoding="utf-8") as fh:
            cfg = json.load(fh)
        cmd = cfg.get("command")
        if not isinstance(cmd, list):
            raise ValueError("config.json must contain a list under 'command'")
        return cmd
    return ["bash", "-c", "echo worker"]

# ---------------------------------------------------------------------


class WorkerProcess(threading.Thread):
    """Worker wrapper that handles retries and heartbeat verification."""

    def __init__(
        self,
        worker_id: int,
        cmd: List[str],
        run_dir: Path,
        heartbeat_timeout: int,
        reward_callback,
        max_retries: int,
        idle_interval: int,
    ) -> None:
        super().__init__(daemon=True)
        self.worker_id = worker_id
        self.cmd = cmd
        self.run_dir = run_dir
        self.heartbeat_timeout = heartbeat_timeout
        self.reward_callback = reward_callback
        self.max_retries = max_retries
        self.idle_interval = idle_interval
        self._stop_event = threading.Event()
        self.attempt = 0
        self.last_status: str | None = None

    def run(self) -> None:  # noqa: C901
        while not self._stop_event.is_set() and self.attempt < self.max_retries:
            self.attempt += 1
            log_file = self.run_dir / f"worker-{self.worker_id}-attempt-{self.attempt}.log"
            self.run_dir.mkdir(parents=True, exist_ok=True)
            with log_file.open("w", encoding="utf-8") as lf:
                try:
                    process = subprocess.Popen(
                        self.cmd,
                        cwd=str(self.run_dir),
                        stdout=lf,
                        stderr=subprocess.STDOUT,
                        text=True,
                        env=os.environ.copy(),
                    )
                except Exception as exc:
                    lf.write(f"FAIL start: {exc}\n")
                    self.last_status = "fail"
                    self.reward_callback(self.worker_id, "fail")
                    break

                # Monitor heartbeat and exit state
                started = time.monotonic()
                while True:
                    if self._stop_event.is_set():
                        process.terminate()
                        break
                    poll = process.poll()
                    if poll is not None:
                        rc = poll
                        lf.write(f"EXIT={rc}\n")
                        self.last_status = "success" if rc == 0 else "fail"
                        self.reward_callback(self.worker_id, self.last_status)
                        break
                    hb_path = self.run_dir / "heartbeat.json"
                    stale = False
                    if hb_path.is_file():
                        try:
                            data = json.loads(hb_path.read_text())
                            ts = datetime.fromisoformat(data.get("timestamp"))
                            if datetime.now(timezone.utc) - ts > timedelta(seconds=self.heartbeat_timeout):
                                stale = True
                        except Exception:  # pragma: no cover
                            stale = True
                    elif time.monotonic() - started > self.heartbeat_timeout:
                        stale = True
                    if stale:
                        process.terminate()
                        lf.write("STALE HEARTBEAT: terminating\n")
                        self.last_status = "fail"
                        break
                    time.sleep(1)

                if self._stop_event.is_set():
                    break
                if self.last_status == "success":
                    break
                if self.attempt < self.max_retries:
                    lf.write("RETRYING after idle\n")
                    time.sleep(self.idle_interval)

    def stop(self) -> None:  # pragma: no cover
        self._stop_event.set()

# ---------------------------------------------------------------------


class Supervisor:
    """High‑level supervisor orchestration."""

    def __init__(
        self,
        num_workers: int,
        base_run_dir: Path,
        worker_cmd: List[str],
        heartbeat_timeout: int = 30,
        max_retries: int = 3,
        idle_interval: int = 5,
        ledger_file: Path | None = None,
    ) -> None:
        self.num_workers = num_workers
        self.base_run_dir = base_run_dir
        self.worker_cmd = worker_cmd
        self.heartbeat_timeout = heartbeat_timeout
        self.max_retries = max_retries
        self.idle_interval = idle_interval
        self.ledger_file = ledger_file or base_run_dir / "ledger.json"
        self.ledger: Dict[int, Dict[str, int]] = {}
        self.workers: List[WorkerProcess] = []
        self._stop_event = threading.Event()

    def _reward_callback(self, worker_id: int, status: str) -> None:
        entry = self.ledger.setdefault(worker_id, {"reward": 0, "penalty": 0})
        if status == "success":
            entry["reward"] += 1
        else:
            entry["penalty"] += 1

    def start(self) -> None:
        for wid in range(self.num_workers):
            run_dir = self.base_run_dir / f"worker-{wid}"
            wp = WorkerProcess(
                worker_id=wid,
                cmd=self.worker_cmd,
                run_dir=run_dir,
                heartbeat_timeout=self.heartbeat_timeout,
                reward_callback=self._reward_callback,
                max_retries=self.max_retries,
                idle_interval=self.idle_interval,
            )
            wp.start()
            self.workers.append(wp)

    def stop(self) -> None:  # pragma: no cover
        self._stop_event.set()
        for w in self.workers:
            w.stop()
        for w in self.workers:
            w.join()
        with self.ledger_file.open("w", encoding="utf-8") as fh:
            json.dump(self.ledger, fh, indent=2)

    def run(self, timeout: int | None = None) -> None:
        self.start()
        try:
            if timeout is not None:
                time.sleep(timeout)
                self.stop()
            else:
                while any(w.is_alive() for w in self.workers):
                    time.sleep(1)
        finally:
            self.stop()

# ---------------------------------------------------------------------

if __name__ == "__main__":  # pragma: no cover
    import argparse

    ap = argparse.ArgumentParser(description="Run a simple worker supervisor")
    ap.add_argument("--workers", type=int, default=4)
    ap.add_argument("--run-dir", type=Path, required=True)
    ap.add_argument("--cmd", type=str, nargs="+", required=True)
    ap.add_argument("--heartbeat-timeout", type=int, default=30)
    ap.add_argument("--max-retries", type=int, default=3)
    ap.add_argument("--idle-interval", type=int, default=5)
    ap.add_argument("--ledger-file", type=Path)
    args = ap.parse_args()

    sup = Supervisor(
        num_workers=args.workers,
        base_run_dir=args.run_dir,
        worker_cmd=args.cmd,
        heartbeat_timeout=args.heartbeat_timeout,
        max_retries=args.max_retries,
        idle_interval=args.idle_interval,
        ledger_file=args.ledger_file,
    )
    sup.run()

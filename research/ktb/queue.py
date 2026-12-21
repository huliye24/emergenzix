"""A very small in‑memory KTB queue.

The actual Empire product uses a file‑based or distributed queue.  Here we
provide a tiny stub that satisfies unit tests that import and use the queue.
"""

from __future__ import annotations

from dataclasses import dataclass, field
from typing import Any, Dict, List, Optional
import json
import pathlib

__all__ = [
    "Job",
    "KTBQueue",
]


@dataclass
class Job:
    """Represent a single job submitted to the queue.

    Parameters
    ----------
    run_id:
        Unique identifier for the run.
    task_id:
        Unique identifier for the task within the run.
    payload:
        Arbitrary data to be processed.
    deadline:
        Optional UTC ISO‑8601 string indicating when the job should time‑out.
    state:
        Current status of the job. One of ``pending``, ``running``
        or ``finished``.
    artifact_dir:
        Directory where job artifacts should be stored.
    finished:
        Flag whether the job has completed.
    """

    run_id: str
    task_id: str
    payload: Dict[str, Any]
    deadline: Optional[str] = None
    state: str = "pending"
    artifact_dir: Optional[pathlib.Path] = None
    finished: bool = False


class KTBQueue:
    """Minimal queue storing jobs in a list.

    It supports enqueue, dequeue, and checkpointing the state to a JSON
    file.  The class is intentionally very small – real‑world usage would
    require persistent storage and concurrency controls.
    """

    def __init__(self, file_path: Optional[pathlib.Path] = None) -> None:
        self._path = file_path or pathlib.Path(__file__).parent / "queue.json"
        self._queue: List[Job] = []
        if self._path.is_file():
            self.load_from_file()

    def enqueue(self, job: Job) -> None:
        # Reject a new heavy job while one is running.
        if any(j.state == "running" for j in self._queue):
            raise RuntimeError("Heavy job already running; queue is in no‑overlap state")
        self._queue.append(job)

    def dequeue(self) -> Optional[Job]:
        for job in self._queue:
            if job.state == "pending":
                job.state = "running"
                return job
        return None

    def checkpoint(self) -> str:
        data = [
            {
                "run_id": j.run_id,
                "task_id": j.task_id,
                "payload": j.payload,
                "deadline": j.deadline,
                "state": j.state,
                "artifact_dir": str(j.artifact_dir) if j.artifact_dir else None,
                "finished": j.finished,
            }
            for j in self._queue
        ]
        json_text = json.dumps(data, indent=2)
        with self._path.open("w", encoding="utf-8") as fh:
            fh.write(json_text)
        return json_text

    def load_checkpoint(self, data: str) -> None:
        self._queue.clear()
        for j in json.loads(data):
            job = Job(
                run_id=j["run_id"],
                task_id=j["task_id"],
                payload=j["payload"],
                deadline=j.get("deadline"),
                state=j.get("state", "pending"),
                artifact_dir=pathlib.Path(j["artifact_dir"]) if j.get("artifact_dir") else None,
                finished=j.get("finished", False),
            )
            self._queue.append(job)

    def load_from_file(self) -> None:
        if not self._path.is_file():
            return
        with self._path.open("r", encoding="utf-8") as fh:
            data = fh.read()
        self.load_checkpoint(data)

    def __len__(self) -> int:
        return len(self._queue)

    def __iter__(self):
        return iter(self._queue)

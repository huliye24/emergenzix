"""A very small in‑memory KTB queue.

The actual Empire product uses a file‑based or distributed queue.  Here we
provide a tiny stub that satisfies unit tests that import and use the queue.
"""

from __future__ import annotations

from dataclasses import dataclass, field
from typing import Any, Dict, List

__all__ = [
    "Job",
    "KTBQueue",
]


@dataclass
class Job:
    """Represent a single job submitted to the queue.

    Parameters
    ----------
    request_id:
        Unique identifier for the request (often a UUID).
    payload:
        Arbitrary data to be processed.
    deadline:
        Optional UTC ISO‑8601 string indicating when the job should time‑out.
    """

    request_id: str
    payload: Dict[str, Any]
    deadline: str | None = None
    finished: bool = False


class KTBQueue:
    """Minimal queue storing jobs in a list.

    It supports enqueue, dequeue, and checkpointing the state to a JSON
    string.  The class is intentionally very small – real‑world usage would
    require persistent storage and concurrency controls.
    """

    def __init__(self) -> None:
        self._queue: List[Job] = []

    def enqueue(self, job: Job) -> None:
        self._queue.append(job)

    def dequeue(self) -> Job | None:
        while self._queue:
            job = self._queue.pop(0)
            if not job.finished:
                return job
        return None

    def checkpoint(self) -> str:
        import json

        return json.dumps([
            {
                "request_id": j.request_id,
                "payload": j.payload,
                "deadline": j.deadline,
                "finished": j.finished,
            }
            for j in self._queue
        ])

    def load_checkpoint(self, data: str) -> None:
        import json

        for j in json.loads(data):
            self.enqueue(Job(**j))

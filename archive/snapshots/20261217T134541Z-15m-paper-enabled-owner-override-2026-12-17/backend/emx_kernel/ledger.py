"""Append-only, hash-chained event ledger."""
from __future__ import annotations

import hashlib
import json
import os
from dataclasses import dataclass
from pathlib import Path
from typing import Any

GENESIS_HASH = "GENESIS"


class LedgerError(RuntimeError):
    pass


def _canonical(obj: Any) -> str:
    return json.dumps(obj, ensure_ascii=False, sort_keys=True, separators=(",", ":"))


def _hash(seq: int, ts: int, kind: str, payload: dict[str, Any], prev_hash: str) -> str:
    body = {"seq": seq, "ts": ts, "kind": kind, "payload": payload, "prev_hash": prev_hash}
    return hashlib.sha256(_canonical(body).encode("utf-8")).hexdigest()


@dataclass(frozen=True)
class Event:
    seq: int
    ts: int
    kind: str
    payload: dict[str, Any]
    prev_hash: str
    hash: str

    def as_dict(self) -> dict[str, Any]:
        return {"seq": self.seq, "ts": self.ts, "kind": self.kind,
                "payload": self.payload, "prev_hash": self.prev_hash, "hash": self.hash}


class EventLedger:
    """One file = one event stream. Events are never edited or deleted."""

    def __init__(self, path: str | Path) -> None:
        self.path = Path(path)
        self.path.parent.mkdir(parents=True, exist_ok=True)
        self.events: list[Event] = []
        self._load_and_verify()

    def _load_and_verify(self) -> None:
        if not self.path.exists():
            return
        raw = self.path.read_text(encoding="utf-8").splitlines()
        events: list[Event] = []
        prev = GENESIS_HASH
        for i, line in enumerate(raw, start=1):
            if not line.strip():
                continue
            try:
                d = json.loads(line)
                e = Event(int(d["seq"]), int(d["ts"]), str(d["kind"]), dict(d["payload"]),
                          str(d["prev_hash"]), str(d["hash"]))
            except Exception as exc:
                raise LedgerError(f"corrupt event line {i}: {exc}") from exc
            if e.seq != i:
                raise LedgerError(f"non-contiguous seq at line {i}: {e.seq}")
            if e.prev_hash != prev:
                raise LedgerError(f"broken prev_hash at seq {e.seq}")
            expected = _hash(e.seq, e.ts, e.kind, e.payload, e.prev_hash)
            if e.hash != expected:
                raise LedgerError(f"hash mismatch at seq {e.seq}")
            events.append(e)
            prev = e.hash
        self.events = events

    def append(self, *, ts: int, kind: str, payload: dict[str, Any]) -> Event:
        seq = len(self.events) + 1
        prev = self.events[-1].hash if self.events else GENESIS_HASH
        h = _hash(seq, ts, kind, payload, prev)
        e = Event(seq, int(ts), kind, payload, prev, h)
        with self.path.open("a", encoding="utf-8") as f:
            f.write(_canonical(e.as_dict()) + "\n")
            f.flush()
            os.fsync(f.fileno())
        self.events.append(e)
        return e

    def verify(self) -> None:
        prev = GENESIS_HASH
        for i, e in enumerate(self.events, start=1):
            if e.seq != i or e.prev_hash != prev:
                raise LedgerError(f"invalid chain at seq {e.seq}")
            if e.hash != _hash(e.seq, e.ts, e.kind, e.payload, e.prev_hash):
                raise LedgerError(f"hash mismatch at seq {e.seq}")
            prev = e.hash

    @property
    def last_hash(self) -> str:
        return self.events[-1].hash if self.events else GENESIS_HASH

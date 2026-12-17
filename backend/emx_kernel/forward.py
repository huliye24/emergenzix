"""Pure helpers for the forward 4h paper loop (no network, no orders)."""
from __future__ import annotations

import json
from pathlib import Path
from typing import Any

from .review_gate import ReviewGateResult, evaluate_review_gate

FOUR_H_MS = 4 * 3600 * 1000


def next_4h_boundary(now_ms: int) -> int:
    return (int(now_ms) // FOUR_H_MS + 1) * FOUR_H_MS


def latest_review_gate(watch_log: Path) -> ReviewGateResult:
    """Use the latest forward deep review; missing/invalid fails closed."""
    if not watch_log.exists():
        return evaluate_review_gate(None)
    last: dict[str, Any] | None = None
    for line in watch_log.read_text(encoding="utf-8").splitlines():
        try:
            e = json.loads(line)
        except Exception:
            continue
        if e.get("event") != "FORWARD_DEEP_REVIEW":
            continue
        r = e.get("review")
        if isinstance(r, dict):
            last = r
    return evaluate_review_gate(last if last is not None else None)

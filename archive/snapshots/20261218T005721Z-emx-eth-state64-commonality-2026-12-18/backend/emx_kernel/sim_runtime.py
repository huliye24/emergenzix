"""Cloud PAPER simulation environment guard (no live execution)."""
from __future__ import annotations

from typing import Any, Mapping


REQUIRED = {
    "mode": "PAPER",
    "live_enabled": False,
    "exchange_orders": False,
    "withdrawal_enabled": False,
}


def ensure_paper_config(config: Mapping[str, Any]) -> None:
    for key, expected in REQUIRED.items():
        if key not in config:
            raise ValueError(f"missing simulation config key: {key}")
        if config[key] != expected:
            raise ValueError(f"unsafe simulation config: {key}={config[key]!r}; expected {expected!r}")
    if not config.get("symbol"):
        raise ValueError("simulation symbol is required")

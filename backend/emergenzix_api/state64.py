"""6-bit market-state encoding used by the 64-state research."""
from __future__ import annotations

from typing import Iterable

BIT_NAMES = ("1d_trend", "4h_trend", "momentum", "volume", "taker_buy", "volatility")


def encode_state(bits: Iterable[int]) -> dict:
    values = [1 if bool(x) else 0 for x in bits]
    if len(values) != 6:
        raise ValueError("state64 requires exactly 6 bits")
    label = "".join(str(x) for x in values)
    return {"state": int(label, 2), "label": label,
            "bits": dict(zip(BIT_NAMES, values))}


def decode_state(state: int) -> dict:
    label = format(int(state) & 63, "06b")
    return {"state": int(state), "label": label,
            "bits": dict(zip(BIT_NAMES, [int(x) for x in label]))}

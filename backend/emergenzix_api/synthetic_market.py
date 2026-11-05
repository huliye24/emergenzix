"""Deterministic synthetic BTC OHLCV episodes for PAPER-only research."""

from __future__ import annotations

import hashlib
import json
import math
import random
from datetime import datetime, timedelta, timezone
from typing import Any


PROTOCOL = "eami-synthetic-market/v1"
PROFILES = (
    "MIXED", "TREND_UP", "TREND_DOWN", "RANGE", "VOLATILITY_EXPANSION",
    "CRASH", "SQUEEZE", "FALSE_BREAKOUT", "DISORDER",
)


def _canonical(value: Any) -> bytes:
    return json.dumps(value, sort_keys=True, separators=(",", ":"), allow_nan=False).encode()


def _state(profile: str, index: int, total: int, rng: random.Random) -> str:
    progress = index / max(1, total - 1)
    if profile == "TREND_UP":
        return "TREND_UP" if rng.random() < 0.82 else "RANGE"
    if profile == "TREND_DOWN":
        return "TREND_DOWN" if rng.random() < 0.82 else "RANGE"
    if profile == "RANGE":
        return "RANGE"
    if profile == "VOLATILITY_EXPANSION":
        return "LOW_VOLATILITY" if progress < 0.45 else "VOLATILITY_EXPANSION"
    if profile == "CRASH":
        return "CRASH" if 0.48 <= progress <= 0.62 else ("TREND_DOWN" if progress > 0.62 else "RANGE")
    if profile == "SQUEEZE":
        return "SQUEEZE" if 0.48 <= progress <= 0.62 else ("TREND_UP" if progress > 0.62 else "RANGE")
    if profile == "FALSE_BREAKOUT":
        return "FALSE_BREAKOUT" if 0.45 <= progress <= 0.58 else "RANGE"
    if profile == "DISORDER":
        return rng.choice(("DISORDER", "TREND_UP", "TREND_DOWN", "RANGE"))
    return rng.choice(("TREND_UP", "TREND_DOWN", "RANGE", "LOW_VOLATILITY", "DISORDER"))


def generate_episode(
    *, episode_index: int, seed: int, warmup_bars: int = 60,
    evaluation_bars: int = 186, start_at: datetime | None = None,
    profile: str | None = None, evaluation_profile_only: bool = False,
) -> dict[str, Any]:
    """Generate one reproducible month plus indicator warm-up bars."""
    if warmup_bars < 52 or evaluation_bars < 2:
        raise ValueError("synthetic episode requires at least 52 warm-up and 2 evaluation bars")
    selected_profile = profile or PROFILES[episode_index % len(PROFILES)]
    if selected_profile not in PROFILES:
        raise ValueError("unknown synthetic market profile")
    rng = random.Random(seed)
    start = start_at or datetime(2030, 1, 1, tzinfo=timezone.utc)
    if start.tzinfo is None:
        raise ValueError("start_at must include timezone")
    total = warmup_bars + evaluation_bars
    price = 75_000.0 * math.exp(rng.uniform(-0.30, 0.30))
    anchor = price
    previous_return = 0.0
    bars = []
    state_counts: dict[str, int] = {}
    for index in range(total):
        evaluation_index = index - warmup_bars
        if evaluation_profile_only and index < warmup_bars:
            state = _state("MIXED", index, warmup_bars, rng)
        elif evaluation_profile_only:
            state = _state(selected_profile, evaluation_index, evaluation_bars, rng)
        else:
            state = _state(selected_profile, index, total, rng)
        state_counts[state] = state_counts.get(state, 0) + 1
        profile_index = evaluation_index if evaluation_profile_only else index
        profile_total = evaluation_bars if evaluation_profile_only else total
        progress = (
            evaluation_index / max(1, evaluation_bars - 1)
            if evaluation_profile_only and evaluation_index >= 0
            else index / max(1, total - 1)
        )
        mu, sigma, phi, reversion = 0.0, 0.006, 0.10, 0.0
        if state == "TREND_UP":
            mu, sigma, phi = 0.0018, 0.007, 0.28
        elif state == "TREND_DOWN":
            mu, sigma, phi = -0.0018, 0.008, 0.28
        elif state == "RANGE":
            sigma, phi, reversion = 0.005, -0.18, 0.09 * math.log(anchor / price)
        elif state == "LOW_VOLATILITY":
            sigma, phi, reversion = 0.002, 0.05, 0.04 * math.log(anchor / price)
        elif state == "VOLATILITY_EXPANSION":
            sigma, phi = 0.006 + 0.025 * progress, 0.18
        elif state == "CRASH":
            mu, sigma, phi = -0.008, 0.025, 0.22
        elif state == "SQUEEZE":
            mu, sigma, phi = 0.008, 0.023, 0.25
        elif state == "FALSE_BREAKOUT":
            midpoint = 0.515 * profile_total
            mu, sigma = (0.012 if profile_index < midpoint else -0.016), 0.012
        elif state == "DISORDER":
            mu, sigma, phi = rng.uniform(-0.003, 0.003), 0.022, rng.uniform(-0.4, 0.4)

        shock = 0.0
        if selected_profile == "CRASH" and profile_index == int(profile_total * 0.52):
            shock = -rng.uniform(0.12, 0.24)
        elif selected_profile == "SQUEEZE" and profile_index == int(profile_total * 0.52):
            shock = rng.uniform(0.10, 0.20)
        elif (
            selected_profile == "DISORDER"
            and (not evaluation_profile_only or evaluation_index >= 0)
            and rng.random() < 0.035
        ):
            shock = rng.choice((-1.0, 1.0)) * rng.uniform(0.04, 0.12)

        log_return = mu + phi * previous_return + reversion + rng.gauss(0.0, sigma) + shock
        log_return = max(-0.35, min(0.35, log_return))
        open_price = price
        close_price = max(100.0, open_price * math.exp(log_return))
        intrabar = abs(log_return) + abs(rng.gauss(0.0, sigma * 0.8)) + 0.001
        high = max(open_price, close_price) * math.exp(intrabar * rng.uniform(0.15, 0.55))
        low = min(open_price, close_price) * math.exp(-intrabar * rng.uniform(0.15, 0.55))
        volume = 1_000.0 * math.exp(rng.gauss(0.0, 0.35)) * (1.0 + 14.0 * abs(log_return))
        bars.append({
            "timestamp": (start + timedelta(hours=4 * index)).isoformat(),
            "open": round(open_price, 8), "high": round(high, 8),
            "low": round(low, 8), "close": round(close_price, 8),
            "volume": round(volume, 8), "latent_state": state,
        })
        price = close_price
        previous_return = log_return

    episode = {
        "protocol": PROTOCOL, "episode_index": episode_index, "seed": seed,
        "profile": selected_profile, "warmup_bars": warmup_bars,
        "evaluation_bars": evaluation_bars, "state_counts": state_counts,
        "bars": bars,
    }
    if evaluation_profile_only:
        episode["evaluation_profile_only"] = True
    episode["episode_sha256"] = hashlib.sha256(_canonical(episode)).hexdigest()
    return episode

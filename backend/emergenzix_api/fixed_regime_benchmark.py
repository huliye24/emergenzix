"""Six immutable 3,000-bar BTC 4h benchmark regimes for ancestry tests."""

from __future__ import annotations

import hashlib
import json
import math
import random
from datetime import datetime, timedelta, timezone
from typing import Any


PROTOCOL = "eami-fixed-six-regime-3000x4h/v1"
PROFILES = (
    "BULL_TREND", "BEAR_TREND", "RANGE_LOW_VOL",
    "VOLATILITY_EXPANSION", "CRASH_RECOVERY", "SQUEEZE_REVERSAL",
)
TOTAL_BARS = 3000
WARMUP_BARS = 180
EVALUATION_BARS = TOTAL_BARS - WARMUP_BARS


def _canonical(value: Any) -> bytes:
    return json.dumps(value, sort_keys=True, separators=(",", ":"), allow_nan=False).encode()


def _parameters(profile: str, index: int, price: float, anchor: float) -> tuple[float, float, float, str]:
    progress = index / (TOTAL_BARS - 1)
    if profile == "BULL_TREND":
        return 0.00050, 0.007, 0.20, "BULL_TREND"
    if profile == "BEAR_TREND":
        return -0.00038, 0.009, 0.18, "BEAR_TREND"
    if profile == "RANGE_LOW_VOL":
        return 0.045 * math.log(anchor / price), 0.004, -0.16, "RANGE_LOW_VOL"
    if profile == "VOLATILITY_EXPANSION":
        phase = min(1.0, (index % 1000) / 850.0)
        return 0.0, 0.003 + 0.020 * phase, 0.12, "VOLATILITY_EXPANSION"
    if profile == "CRASH_RECOVERY":
        if progress < 0.35:
            return 0.020 * math.log(anchor / price), 0.005, -0.10, "PRE_CRASH_RANGE"
        if progress < 0.53:
            return -0.0018, 0.018, 0.22, "CRASH"
        return 0.00080, 0.010, 0.18, "RECOVERY"
    if progress < 0.33:
        return 0.020 * math.log(anchor / price), 0.004, -0.10, "PRE_SQUEEZE_RANGE"
    if progress < 0.52:
        return 0.0016, 0.016, 0.24, "SQUEEZE"
    if progress < 0.72:
        return -0.0013, 0.015, 0.20, "REVERSAL"
    return 0.025 * math.log(anchor / price), 0.006, -0.12, "POST_REVERSAL_RANGE"


def generate_fixed_regime(profile: str, *, seed: int, episode_index: int) -> dict[str, Any]:
    if profile not in PROFILES:
        raise ValueError(f"unknown fixed regime: {profile}")
    rng = random.Random(seed)
    start = datetime(2040, 1, 1, tzinfo=timezone.utc)
    price = 75_000.0 * math.exp(rng.uniform(-0.08, 0.08))
    anchor, previous_return = price, 0.0
    bars, state_counts = [], {}
    for index in range(TOTAL_BARS):
        mu, sigma, phi, state = _parameters(profile, index, price, anchor)
        state_counts[state] = state_counts.get(state, 0) + 1
        shock = 0.0
        if profile == "BULL_TREND" and index in (850, 1750, 2550):
            shock = -rng.uniform(0.08, 0.15)
        elif profile == "BEAR_TREND" and index in (750, 1650, 2450):
            shock = rng.uniform(0.07, 0.13)
        elif profile == "CRASH_RECOVERY" and index == 1200:
            shock = -rng.uniform(0.20, 0.30)
        elif profile == "SQUEEZE_REVERSAL" and index == 1150:
            shock = rng.uniform(0.16, 0.24)
        elif profile == "SQUEEZE_REVERSAL" and index == 1650:
            shock = -rng.uniform(0.16, 0.24)
        log_return = mu + phi * previous_return + rng.gauss(0.0, sigma) + shock
        log_return = max(-0.35, min(0.35, log_return))
        open_price = price
        close_price = max(100.0, open_price * math.exp(log_return))
        intrabar = abs(log_return) + abs(rng.gauss(0.0, sigma * 0.75)) + 0.001
        high = max(open_price, close_price) * math.exp(intrabar * rng.uniform(0.15, 0.50))
        low = min(open_price, close_price) * math.exp(-intrabar * rng.uniform(0.15, 0.50))
        volume = 1000.0 * math.exp(rng.gauss(0.0, 0.30)) * (1.0 + 16.0 * abs(log_return))
        bars.append({
            "timestamp": (start + timedelta(hours=4 * index)).isoformat(),
            "open": round(open_price, 8), "high": round(high, 8),
            "low": round(low, 8), "close": round(close_price, 8),
            "volume": round(volume, 8), "latent_state": state,
        })
        price, previous_return = close_price, log_return
    episode = {
        "protocol": PROTOCOL, "episode_index": episode_index, "seed": seed,
        "profile": profile, "warmup_bars": WARMUP_BARS,
        "evaluation_bars": EVALUATION_BARS, "state_counts": state_counts,
        "bars": bars,
    }
    episode["episode_sha256"] = hashlib.sha256(_canonical(episode)).hexdigest()
    return episode


def generate_fixed_suite(seed_base: int = 20261120) -> list[dict[str, Any]]:
    return [
        generate_fixed_regime(profile, seed=seed_base + index, episode_index=index)
        for index, profile in enumerate(PROFILES)
    ]

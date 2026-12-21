#!/usr/bin/env python3
"""Observable consensus-phase classifier for the historical lab.

This is a deliberately transparent rule model, not a trained oracle. It
classifies the current 4h State64 snapshot plus its trend/flow context into a
consensus lifecycle phase. It uses only information available at that bar.
"""
from __future__ import annotations

PHASES = (
    "DISAGREEMENT", "SEED", "EARLY", "VALIDATION",
    "REINFORCEMENT", "FRAGILE", "DIVERGENCE", "UNWIND",
)
ACTIVE_PHASES = {"EARLY", "VALIDATION", "REINFORCEMENT", "FRAGILE", "DIVERGENCE"}
ENTRY_PHASES = {"EARLY", "VALIDATION"}
ADD_PHASES = {"VALIDATION", "REINFORCEMENT"}
EXIT_PHASES = {"FRAGILE", "DIVERGENCE", "UNWIND"}


def classify_phase(*, side: int, bits: list[int], prev_phase: str) -> str:
    """Classify a consensus phase from State64 bits and the previous phase."""
    if side == 0:
        if prev_phase in ACTIVE_PHASES:
            return "UNWIND"
        # A 4h momentum/volume sign without trend alignment is only a seed.
        if bits[2] or bits[3] or bits[4]:
            return "SEED"
        return "DISAGREEMENT"

    # Directional interpretation of the six State64 bits.
    momentum = bits[2] if side > 0 else (1 - bits[2])
    volume = bits[3]
    flow = bits[4] if side > 0 else (1 - bits[4])
    volatility = bits[5]

    # Consensus is strong when direction, momentum, volume and flow agree.
    consensus = 0.30 + 0.25 * momentum + 0.20 * flow + 0.15 * volume + 0.10 * (1 - volatility)
    # Fragility rises when momentum/flow fade while volatility is already high.
    fragility = 0.35 * (1 - momentum) + 0.25 * (1 - flow) + 0.20 * volatility + 0.20 * (1 - volume)

    if fragility >= 0.60:
        return "FRAGILE"
    if momentum == 0 or flow == 0:
        return "DIVERGENCE"
    if consensus >= 0.78:
        return "REINFORCEMENT"
    if consensus >= 0.58:
        return "VALIDATION"
    return "EARLY"

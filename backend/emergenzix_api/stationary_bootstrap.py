"""Auditable stationary-bootstrap index generation for research paths.

The generator operates on integer source positions rather than market values.  This
keeps provenance explicit and lets callers prove that a path used only the frozen
source prefix available at its declared cutoff.
"""

from __future__ import annotations

from dataclasses import asdict, dataclass
import hashlib
import json
import random


@dataclass(frozen=True)
class SourceBlock:
    """One contiguous (possibly circularly wrapped) source block."""

    block_id: int
    output_start: int
    output_end: int
    source_start: int
    source_indices: tuple[int, ...]


@dataclass(frozen=True)
class StationaryBootstrapSample:
    seed: int
    mean_block_length: float
    source_length: int
    source_cutoff_index: int
    indices: tuple[int, ...]
    blocks: tuple[SourceBlock, ...]

    def manifest(self) -> dict[str, object]:
        return {
            "algorithm": "stationary-bootstrap-v1",
            "seed": self.seed,
            "mean_block_length": self.mean_block_length,
            "source_length": self.source_length,
            "source_cutoff_index": self.source_cutoff_index,
            "source_length_used": self.source_cutoff_index + 1,
            "output_length": len(self.indices),
            "indices": list(self.indices),
            "blocks": [asdict(block) for block in self.blocks],
        }

    def manifest_sha256(self) -> str:
        encoded = json.dumps(
            self.manifest(), sort_keys=True, separators=(",", ":")
        ).encode("utf-8")
        return hashlib.sha256(encoded).hexdigest()


def stationary_bootstrap_indices(
    *,
    source_length: int,
    output_length: int,
    mean_block_length: float,
    seed: int,
    source_cutoff_index: int | None = None,
) -> StationaryBootstrapSample:
    """Return deterministic bootstrap positions and complete block provenance.

    A new block begins with probability ``1 / mean_block_length``.  Otherwise
    the previous source position advances by one and wraps inside the allowed
    prefix.  The inclusive cutoff is the causal boundary; no generated position
    can exceed it.
    """

    if source_length <= 0:
        raise ValueError("source_length must be positive")
    if output_length <= 0:
        raise ValueError("output_length must be positive")
    if mean_block_length < 1.0:
        raise ValueError("mean_block_length must be at least 1")
    cutoff = source_length - 1 if source_cutoff_index is None else source_cutoff_index
    if cutoff < 0 or cutoff >= source_length:
        raise ValueError("source_cutoff_index must be within the source")

    usable_length = cutoff + 1
    restart_probability = 1.0 / float(mean_block_length)
    generator = random.Random(seed)
    indices: list[int] = []
    raw_blocks: list[dict[str, object]] = []

    for output_index in range(output_length):
        starts_block = output_index == 0 or generator.random() < restart_probability
        if starts_block:
            source_index = generator.randrange(usable_length)
            raw_blocks.append({
                "block_id": len(raw_blocks),
                "output_start": output_index,
                "source_start": source_index,
                "source_indices": [],
            })
        else:
            source_index = (indices[-1] + 1) % usable_length
        indices.append(source_index)
        raw_blocks[-1]["source_indices"].append(source_index)  # type: ignore[union-attr]

    blocks = tuple(
        SourceBlock(
            block_id=int(block["block_id"]),
            output_start=int(block["output_start"]),
            output_end=int(block["output_start"]) + len(block["source_indices"]) - 1,  # type: ignore[arg-type]
            source_start=int(block["source_start"]),
            source_indices=tuple(block["source_indices"]),  # type: ignore[arg-type]
        )
        for block in raw_blocks
    )
    return StationaryBootstrapSample(
        seed=seed,
        mean_block_length=float(mean_block_length),
        source_length=source_length,
        source_cutoff_index=cutoff,
        indices=tuple(indices),
        blocks=blocks,
    )

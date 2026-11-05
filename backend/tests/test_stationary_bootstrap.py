from __future__ import annotations

import pytest

from emergenzix_api.stationary_bootstrap import stationary_bootstrap_indices


def _sample(seed: int = 41003):
    return stationary_bootstrap_indices(
        source_length=200,
        output_length=500,
        mean_block_length=24,
        seed=seed,
        source_cutoff_index=149,
    )


def test_stationary_bootstrap_is_deterministic_and_same_seed_reproducible():
    first = _sample()
    second = _sample()

    assert first == second
    assert first.manifest_sha256() == second.manifest_sha256()
    assert _sample(41004).indices != first.indices


def test_stationary_bootstrap_never_reads_beyond_declared_cutoff():
    sample = _sample()

    assert max(sample.indices) <= 149
    assert sample.manifest()["source_length_used"] == 150
    assert 150 not in sample.indices


def test_stationary_bootstrap_records_complete_contiguous_block_provenance():
    sample = _sample()
    reconstructed: list[int] = []

    for expected_id, block in enumerate(sample.blocks):
        assert block.block_id == expected_id
        assert block.output_end - block.output_start + 1 == len(block.source_indices)
        assert block.source_start == block.source_indices[0]
        for left, right in zip(block.source_indices, block.source_indices[1:]):
            assert right == (left + 1) % 150
        reconstructed.extend(block.source_indices)

    assert tuple(reconstructed) == sample.indices
    assert sample.blocks[0].output_start == 0
    assert sample.blocks[-1].output_end == 499


@pytest.mark.parametrize(
    "overrides",
    [
        {"source_length": 0},
        {"output_length": 0},
        {"mean_block_length": 0.5},
        {"source_cutoff_index": -1},
        {"source_cutoff_index": 200},
    ],
)
def test_stationary_bootstrap_rejects_unsafe_inputs(overrides):
    arguments = {
        "source_length": 200,
        "output_length": 500,
        "mean_block_length": 24,
        "seed": 41003,
        "source_cutoff_index": 149,
    }
    arguments.update(overrides)

    with pytest.raises(ValueError):
        stationary_bootstrap_indices(**arguments)

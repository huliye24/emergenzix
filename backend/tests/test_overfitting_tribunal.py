from __future__ import annotations

import math

import pytest

from emergenzix_api.overfitting_tribunal import (
    cpcv_two_group_splits, judge_candidate_matrix, split_masks,
)


def _returns():
    return {
        "a": [0.001 + 0.004 * math.sin(index / 7) for index in range(240)],
        "b": [0.0005 + 0.005 * math.cos(index / 11) for index in range(240)],
        "c": [-0.0001 + 0.003 * math.sin(index / 5) for index in range(240)],
    }


def test_cpcv_12_2_has_66_disjoint_purged_splits():
    assert len(cpcv_two_group_splits()) == 66
    for groups in cpcv_two_group_splits():
        train, test = split_masks(
            length=240, group_count=12, test_groups=groups,
            purge_observations=2, embargo_fraction=0.01,
        )
        assert set(train).isdisjoint(test)
        assert len(test) == 40


def test_tribunal_is_deterministic_complete_and_orderless():
    first = judge_candidate_matrix(_returns())
    second = judge_candidate_matrix(_returns())

    assert first == second
    assert first["split_count"] == 66
    assert sum(first["selection_counts"].values()) == 66
    assert 0 <= first["pbo"] <= 1
    assert 0 <= first["deflated_sharpe_ratio"] <= 1
    assert first["order_permission"] is False


def test_tribunal_rejects_incomplete_or_misaligned_ledgers():
    with pytest.raises(ValueError):
        judge_candidate_matrix({"only": [0.1] * 240})
    with pytest.raises(ValueError):
        judge_candidate_matrix({"a": [0.1] * 240, "b": [0.1] * 239})
    with pytest.raises(ValueError):
        judge_candidate_matrix({"a": [0.1] * 20, "b": [0.2] * 20})

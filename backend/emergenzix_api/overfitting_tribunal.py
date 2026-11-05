"""Deterministic selection-overfitting diagnostics for research candidates."""

from __future__ import annotations

from itertools import combinations
import math
from statistics import NormalDist, fmean, pstdev
from typing import Mapping, Sequence


ORDER_PERMISSION = False


def cpcv_two_group_splits(group_count: int = 12) -> tuple[tuple[int, int], ...]:
    if group_count < 4:
        raise ValueError("group_count must be at least four")
    return tuple(combinations(range(group_count), 2))


def split_masks(
    *, length: int, group_count: int, test_groups: tuple[int, int],
    purge_observations: int, embargo_fraction: float,
) -> tuple[tuple[int, ...], tuple[int, ...]]:
    """Build disjoint train/test observations with purge and post-test embargo."""
    if length < group_count or purge_observations < 0:
        raise ValueError("invalid split dimensions")
    if not 0 <= embargo_fraction < 1:
        raise ValueError("embargo_fraction must be in [0, 1)")
    if len(set(test_groups)) != 2 or min(test_groups) < 0 or max(test_groups) >= group_count:
        raise ValueError("exactly two valid test groups are required")

    boundaries = [round(index * length / group_count) for index in range(group_count + 1)]
    test: set[int] = set()
    excluded: set[int] = set()
    embargo = max(1, round(length / group_count * embargo_fraction))
    for group in test_groups:
        start, end = boundaries[group], boundaries[group + 1]
        test.update(range(start, end))
        excluded.update(range(max(0, start - purge_observations), min(length, end + embargo)))
    train = tuple(index for index in range(length) if index not in excluded)
    test_indices = tuple(sorted(test))
    if not train or not test_indices or set(train) & set(test_indices):
        raise ValueError("split leaves invalid train/test observations")
    return train, test_indices


def _sharpe(values: Sequence[float]) -> float:
    deviation = pstdev(values)
    return fmean(values) / deviation if deviation > 0 else 0.0


def _moments(values: Sequence[float]) -> tuple[float, float]:
    mean = fmean(values)
    deviation = pstdev(values)
    if deviation == 0:
        return 0.0, 3.0
    standardized = [(value - mean) / deviation for value in values]
    return fmean(value ** 3 for value in standardized), fmean(value ** 4 for value in standardized)


def _probabilistic_sharpe(
    *, sharpe: float, benchmark: float, observations: int,
    skew: float, kurtosis: float,
) -> float:
    denominator = 1.0 - skew * sharpe + ((kurtosis - 1.0) / 4.0) * sharpe * sharpe
    if observations < 2 or denominator <= 0:
        return 0.0
    statistic = (sharpe - benchmark) * math.sqrt(observations - 1) / math.sqrt(denominator)
    return NormalDist().cdf(statistic)


def judge_candidate_matrix(
    candidate_returns: Mapping[str, Sequence[float]], *, group_count: int = 12,
    purge_observations: int = 1, embargo_fraction: float = 0.01,
) -> dict[str, object]:
    """Run 66 CPCV selection trials plus PBO and approximate DSR diagnostics."""
    if len(candidate_returns) < 2:
        raise ValueError("the full ledger needs at least two candidates")
    lengths = {len(values) for values in candidate_returns.values()}
    if len(lengths) != 1:
        raise ValueError("candidate return series must be aligned")
    length = lengths.pop()
    if length < group_count * 10:
        raise ValueError("candidate series are too short for the requested groups")
    if any(not all(math.isfinite(value) for value in values) for values in candidate_returns.values()):
        raise ValueError("candidate returns must be finite")

    candidate_names = tuple(sorted(candidate_returns))
    selection_counts = {name: 0 for name in candidate_names}
    split_records: list[dict[str, object]] = []
    pbo_failures = 0
    for split_id, test_groups in enumerate(cpcv_two_group_splits(group_count)):
        train, test = split_masks(
            length=length, group_count=group_count, test_groups=test_groups,
            purge_observations=purge_observations,
            embargo_fraction=embargo_fraction,
        )
        train_scores = {
            name: _sharpe([candidate_returns[name][index] for index in train])
            for name in candidate_names
        }
        test_scores = {
            name: _sharpe([candidate_returns[name][index] for index in test])
            for name in candidate_names
        }
        selected = max(candidate_names, key=lambda name: (train_scores[name], name))
        selection_counts[selected] += 1
        selected_score = test_scores[selected]
        relative_rank = sum(score <= selected_score for score in test_scores.values()) / len(test_scores)
        below_median = relative_rank <= 0.5
        pbo_failures += int(below_median)
        clipped = min(max(relative_rank, 1e-12), 1 - 1e-12)
        split_records.append({
            "split_id": split_id, "test_groups": list(test_groups),
            "train_observations": len(train), "test_observations": len(test),
            "selected_candidate": selected,
            "selected_train_sharpe_per_bar": train_scores[selected],
            "selected_test_sharpe_per_bar": selected_score,
            "selected_oos_relative_rank": relative_rank,
            "pbo_logit": math.log(clipped / (1 - clipped)),
            "below_oos_median": below_median,
        })

    full_scores = {name: _sharpe(candidate_returns[name]) for name in candidate_names}
    selected_full = max(candidate_names, key=lambda name: (full_scores[name], name))
    sharpe_dispersion = pstdev(full_scores.values())
    trials = len(candidate_names)
    gamma = 0.5772156649015329
    normal = NormalDist()
    expected_maximum = sharpe_dispersion * (
        (1 - gamma) * normal.inv_cdf(1 - 1 / trials)
        + gamma * normal.inv_cdf(1 - 1 / (trials * math.e))
    )
    selected_values = candidate_returns[selected_full]
    skew, kurtosis = _moments(selected_values)
    dsr = _probabilistic_sharpe(
        sharpe=full_scores[selected_full], benchmark=expected_maximum,
        observations=length, skew=skew, kurtosis=kurtosis,
    )
    psr_zero = _probabilistic_sharpe(
        sharpe=full_scores[selected_full], benchmark=0.0,
        observations=length, skew=skew, kurtosis=kurtosis,
    )
    pbo = pbo_failures / len(split_records)
    verdict = "OVERFIT_RISK" if pbo > 0.20 or dsr < 0.95 else "STATISTICALLY_STABLE_CANDIDATE"
    return {
        "method": "CPCV_12_2_PBO_DSR_V1",
        "order_permission": ORDER_PERMISSION,
        "observations": length,
        "candidate_count": trials,
        "split_count": len(split_records),
        "purge_observations": purge_observations,
        "embargo_fraction": embargo_fraction,
        "pbo": pbo,
        "selected_full_sample_candidate": selected_full,
        "selected_sharpe_per_bar": full_scores[selected_full],
        "expected_max_sharpe_benchmark_per_bar": expected_maximum,
        "probabilistic_sharpe_ratio_zero": psr_zero,
        "deflated_sharpe_ratio": dsr,
        "selected_skew": skew,
        "selected_kurtosis": kurtosis,
        "selection_counts": selection_counts,
        "candidate_sharpe_per_bar": full_scores,
        "verdict": verdict,
        "thresholds": {"max_pbo": 0.20, "min_dsr": 0.95},
        "splits": split_records,
    }

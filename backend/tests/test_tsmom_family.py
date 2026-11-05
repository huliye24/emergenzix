from __future__ import annotations

from datetime import datetime, timedelta, timezone
import math
from types import SimpleNamespace

import pytest

from emergenzix_api.tsmom_family import (
    VARIANT_MANIFESTS, build_target_exposures, run_tsmom_family,
)


def _bars(count: int = 800):
    start = datetime(2030, 1, 1, tzinfo=timezone.utc)
    prices = [100 * math.exp(0.001 * index + 0.02 * math.sin(index / 17)) for index in range(count)]
    return [SimpleNamespace(
        timestamp=start + timedelta(hours=4 * index),
        open=prices[index - 1] if index else prices[index],
        high=max(prices[index - 1] if index else prices[index], prices[index]) * 1.002,
        low=min(prices[index - 1] if index else prices[index], prices[index]) * 0.998,
        close=prices[index], volume=1000.0,
    ) for index in range(count)]


def test_family_is_deterministic_bounded_costed_and_orderless():
    for variant in VARIANT_MANIFESTS:
        first = run_tsmom_family(
            _bars(), variant=variant, evaluation_start_index=600,
            include_equity_curve=True,
        )
        second = run_tsmom_family(
            _bars(), variant=variant, evaluation_start_index=600,
            include_equity_curve=True,
        )
        assert first == second
        assert first["assumptions"]["order_permission"] is False
        assert first["assumptions"]["max_absolute_exposure"] == 1.0
        assert first["fees_paid"] >= 0
        assert first["slippage_paid"] >= 0


def test_targets_are_causal_and_ignore_future_mutations():
    original = _bars()
    changed = _bars()
    for index in range(700, len(changed)):
        changed[index].close *= 3
    for variant in VARIANT_MANIFESTS:
        original_targets = build_target_exposures(original, variant=variant)
        changed_targets = build_target_exposures(changed, variant=variant)
        assert original_targets[:700] == changed_targets[:700]


def test_family_manifest_has_auditable_parent_links():
    assert VARIANT_MANIFESTS["tsmom-parent-540-long-cash"]["parent"] is None
    for variant, manifest in VARIANT_MANIFESTS.items():
        parent = manifest["parent"]
        if parent is not None:
            assert parent in VARIANT_MANIFESTS
            assert manifest["generation"] > VARIANT_MANIFESTS[parent]["generation"]


def test_family_rejects_unknown_variant_and_empty_evaluation():
    with pytest.raises(ValueError):
        build_target_exposures(_bars(), variant="unknown")
    with pytest.raises(ValueError):
        run_tsmom_family(_bars(), variant="tsmom-parent-540-long-cash", evaluation_start_index=800)

from __future__ import annotations

from datetime import datetime, timedelta, timezone
from types import SimpleNamespace

from emergenzix_api.nemt_synthetic_v4 import VARIANTS, run_nemt_v4_variant


def _bars(count: int = 220):
    start = datetime(2030, 1, 1, tzinfo=timezone.utc)
    return [SimpleNamespace(
        timestamp=start + timedelta(hours=4 * index),
        open=100 + index * 0.4, high=102 + index * 0.4,
        low=98 + index * 0.4, close=101 + index * 0.4,
        volume=1000 + index,
    ) for index in range(count)]


def test_all_nemt_variants_are_deterministic_and_research_only():
    for variant in VARIANTS:
        kwargs = dict(
            variant=variant, initial_cash=10_000, fee_bps=10,
            slippage_bps=5, evaluation_start_index=180,
        )
        first = run_nemt_v4_variant(_bars(), **kwargs)
        second = run_nemt_v4_variant(_bars(), **kwargs)
        assert first == second
        assert first["initial_cash"] == 10_000
        assert first["assumptions"]["order_permission"] is False
        assert first["assumptions"]["automatic_promotion"] is False


def test_future_bar_change_does_not_change_earlier_decisions():
    original = _bars()
    changed = _bars()
    changed[-1].close *= 2
    kwargs = dict(
        variant="v4a", initial_cash=10_000, fee_bps=10,
        slippage_bps=5, evaluation_start_index=180,
    )
    before = run_nemt_v4_variant(original, **kwargs)["decisions"][:-1]
    after = run_nemt_v4_variant(changed, **kwargs)["decisions"][:-1]
    assert before == after

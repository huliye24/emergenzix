from __future__ import annotations

from datetime import datetime, timedelta, timezone
import math
from types import SimpleNamespace

import pytest

from emergenzix_api.cross_sectional_momentum import run_cross_sectional_momentum


def _universe(count: int = 900):
    start = datetime(2030, 1, 1, tzinfo=timezone.utc)
    result = {}
    for asset, drift in (("A", 0.001), ("B", 0.0002), ("C", -0.0004)):
        prices = [100 * math.exp(drift * index + 0.01 * math.sin(index / 13)) for index in range(count)]
        result[asset] = [SimpleNamespace(
            timestamp=start + timedelta(hours=4 * index),
            open=prices[index - 1] if index else prices[index],
            high=max(prices[index - 1] if index else prices[index], prices[index]),
            low=min(prices[index - 1] if index else prices[index], prices[index]),
            close=prices[index], volume=1000.0,
        ) for index in range(count)]
    return result


def test_baseline_is_deterministic_costed_and_orderless():
    kwargs = dict(formation_bars=360, skip_bars=60, rebalance_bars=60,
                  evaluation_start_index=400, include_equity_curve=True)
    first = run_cross_sectional_momentum(_universe(), **kwargs)
    second = run_cross_sectional_momentum(_universe(), **kwargs)
    assert first == second
    assert first["total_return_pct"] > 0
    assert first["fees_paid"] > 0 and first["slippage_paid"] > 0
    assert first["assumptions"]["order_permission"] is False


def test_future_mutation_does_not_change_earlier_equity():
    original, changed = _universe(), _universe()
    for symbol in changed:
        for index in range(700, len(changed[symbol])):
            changed[symbol][index].close *= 4
    kwargs = dict(formation_bars=360, skip_bars=60, rebalance_bars=60,
                  evaluation_start_index=400, include_equity_curve=True)
    left = run_cross_sectional_momentum(original, **kwargs)["equity_curve"]
    right = run_cross_sectional_momentum(changed, **kwargs)["equity_curve"]
    assert left[:300] == right[:300]


def test_rejects_small_or_unaligned_universe():
    universe = _universe()
    with pytest.raises(ValueError, match="at least three"):
        run_cross_sectional_momentum({"A": universe["A"], "B": universe["B"]})
    universe["C"] = universe["C"][:-1]
    with pytest.raises(ValueError, match="aligned"):
        run_cross_sectional_momentum(universe)

from __future__ import annotations

from datetime import datetime, timedelta, timezone
from types import SimpleNamespace

from emergenzix_api.classic_strategy_baselines import (
    run_bollinger_mean_reversion, run_macd_crossover,
)


def _bars(count=120):
    start = datetime(2030, 1, 1, tzinfo=timezone.utc)
    return [SimpleNamespace(
        timestamp=start + timedelta(hours=4 * index),
        open=100 + (index % 15), high=102 + (index % 15),
        low=98 + (index % 15), close=100 + ((index + 2) % 15),
        volume=1000 + index,
    ) for index in range(count)]


def test_classic_baselines_are_deterministic_and_paper_only():
    for runner in (run_macd_crossover, run_bollinger_mean_reversion):
        first = runner(
            _bars(), initial_cash=10_000, fee_bps=10, slippage_bps=5,
            evaluation_start_index=60,
        )
        second = runner(
            _bars(), initial_cash=10_000, fee_bps=10, slippage_bps=5,
            evaluation_start_index=60,
        )
        assert first == second
        assert first["assumptions"]["order_permission"] is False
        assert first["initial_cash"] == 10_000

"""Tests for the BTC regime-evolution analysis."""

from __future__ import annotations

import math

from emergenzix_api import btc_regime_evolution as evo


def test_zigzag_finds_alternating_legs() -> None:
    closes = [100, 95, 90, 95, 100, 105, 110, 100, 90, 85, 90, 100]
    times = [i * 86_400_000 for i in range(len(closes))]
    legs = evo.zigzag_legs(closes, times, threshold=0.10)
    assert len(legs) >= 3
    assert [leg["direction"] for leg in legs[:3]] == [-1, 1, -1]
    assert abs(legs[0]["change_pct"] - 10.0) < 1e-6


def test_hurst_separates_trend_from_oscillation() -> None:
    trend = [math.log(100 * math.exp(0.002 * i)) for i in range(200)]
    oscillating = [math.log(100 + (1.0 if i % 2 else 0.0)) for i in range(200)]
    h_trend = evo.hurst_exponent(trend)
    h_oscillating = evo.hurst_exponent(oscillating)
    assert h_trend is not None and 0.5 < h_trend < 1.0
    assert h_oscillating is not None and h_oscillating < 0.5


def test_variance_ratio_and_autocorr_detect_persistence() -> None:
    alternating = [0.01, -0.01] * 100
    momentum = ([0.01] * 5 + [-0.01] * 5) * 20
    assert evo.variance_ratio(alternating, 5) < 1.0
    assert evo.variance_ratio(momentum, 5) > 1.0
    assert evo.autocorrelation(alternating, 1) < -0.5
    assert evo.autocorrelation(momentum, 1) > 0.0


def test_efficiency_ratio_straight_line_is_one() -> None:
    closes = [100 + i for i in range(50)]
    assert evo.efficiency_ratio(closes, 10) == 1.0


def _daily_bars(days: int, start_price: float = 100.0, step: float = 0.002):
    bars = []
    price = start_price
    for index in range(days):
        open_price = price
        price = price * (1 + step)
        high = max(open_price, price) * 1.01
        low = min(open_price, price) * 0.99
        bars.append([index * 86_400_000, open_price, high, low, price, 1.0,
                     index * 86_400_000 + 86_399_999])
    return bars


def test_daily_year_metrics_shape() -> None:
    bars = _daily_bars(500)
    metrics = evo.daily_year_metrics(bars)
    assert "1970" in metrics
    row = metrics["1970"]
    for key in ("buy_hold_pct", "hurst_rs", "variance_ratio_5", "efficiency_ratio_10",
                "adx_mean", "zigzag_legs_10pct", "annualized_vol_pct"):
        assert key in row
    assert row["buy_hold_pct"] > 0


def test_breakout_stats_shape_and_rate() -> None:
    bars = []
    price = 100.0
    for index in range(400):
        # steady uptrend with small pullbacks -> Donchian highs should trigger
        open_price = price
        price = price * (1.004 if index % 5 else 0.997)
        high = max(open_price, price) * 1.003
        low = min(open_price, price) * 0.997
        bars.append([index * 4 * 3600 * 1000, open_price, high, low, price, 1.0,
                     (index + 1) * 4 * 3600 * 1000 - 1])
    stats = evo.breakout_stats(bars)
    assert stats["records"] > 0
    year_row = next(iter(stats["by_year"].values()))
    assert 0 <= year_row["hit_48"] <= 100
    assert 0 <= year_row["survive_48"] <= 100
    assert 0 <= year_row["target_before_stop_pct"] <= 100
    assert year_row["mean_mfe_pct"] >= 0

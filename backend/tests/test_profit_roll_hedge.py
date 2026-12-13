"""Invariants for the profit-funded rolling-add ("滚仓") engine."""

from __future__ import annotations

import math
import random
from datetime import UTC, datetime, timedelta
from types import SimpleNamespace

import pytest

from emergenzix_api.profit_roll_hedge import run_profit_roll_hedge

START = datetime(2023, 1, 2, tzinfo=UTC)


def _market_factor(seed: int = 11, bars: int = 520) -> list[float]:
    rng = random.Random(seed)
    return [rng.gauss(0.0004, 0.010) for _ in range(bars)]


def _leg(
    factor: list[float], *, seed: int, drift: float, beta: float, idio: float = 0.005,
    drift_after: float | None = None, switch_at: int | None = None,
) -> list[SimpleNamespace]:
    rng = random.Random(seed)
    bars: list[SimpleNamespace] = []
    price = 100.0
    for index, shock in enumerate(factor):
        step = drift
        if drift_after is not None and switch_at is not None and index >= switch_at:
            step = drift_after
        price *= math.exp(step + beta * shock + rng.gauss(0.0, idio))
        bars.append(SimpleNamespace(
            timestamp=START + timedelta(days=index),
            open=price * (1 + rng.gauss(0.0, 0.001)),
            close=price,
        ))
    return bars


def _trend_pair(bars: int = 520) -> tuple[list, list, list]:
    factor = _market_factor(bars=bars)
    strong = _leg(factor, seed=1, drift=0.0035, beta=1.1)
    weak = _leg(factor, seed=2, drift=0.0002, beta=1.0)
    market = _leg(factor, seed=3, drift=0.0005, beta=1.0)
    return strong, weak, market


def test_engine_is_deterministic_causal_and_never_loosens_a_stop() -> None:
    strong, weak, market = _trend_pair()
    kwargs = dict(strong_symbol="UP", weak_symbol="DOWN", market=market,
                  include_equity_curve=True)
    first = run_profit_roll_hedge(strong, weak, **kwargs)
    second = run_profit_roll_hedge(strong, weak, **kwargs)
    assert first == second
    assert first["tranches_opened"] >= 3

    truncation = first["equity_curve"][:180]
    partial = run_profit_roll_hedge(
        strong[:180], weak[:180], market=market[:180],
        strong_symbol="UP", weak_symbol="DOWN", include_equity_curve=True,
    )
    offsets = {item["timestamp"]: item["equity"] for item in first["equity_curve"]}
    for item in partial["equity_curve"][:-1]:
        assert item["equity"] == pytest.approx(offsets[item["timestamp"]])

    stops: dict[str, list[float]] = {}
    for event in first["events"]:
        if event["action"] == "OPEN":
            stops["A"] = [event["stop"]]
        elif event["action"] == "ADD":
            stops[event["tranche"]] = [event["stop"]]
        elif event["action"] == "ADVANCE_STOP":
            stops[event["tranche"]].append(event["stop"])
    for values in stops.values():
        assert values == sorted(values), "a stop may never move backwards"
    assert truncation


def test_first_advance_reduces_risk_and_never_locks_profit() -> None:
    strong, weak, market = _trend_pair()
    result = run_profit_roll_hedge(strong, weak, market=market)
    advances = [event for event in result["events"] if event["action"] == "ADVANCE_STOP"]
    assert advances, "fixture must review and advance stops"
    for event in advances:
        if event["advances"] == 1:
            assert event["locks_profit"] is False
    assert any(event["locks_profit"] for event in advances if event["advances"] >= 2)


def test_adds_are_funded_only_by_net_locked_profit() -> None:
    strong, weak, market = _trend_pair()
    result = run_profit_roll_hedge(strong, weak, market=market)
    adds = [event for event in result["events"] if event["action"] == "ADD"]
    assert adds, "fixture must roll profit into later tranches"
    for event in adds:
        assert event["locked"] > event["open_risk"]
        assert event["budget"] == pytest.approx(event["locked"] - event["open_risk"], abs=1e-9)
        assert event["budget"] > 0
    assert result["first_add_locked_pct"] == pytest.approx(100 * adds[0]["budget"], abs=1e-6)


def test_zero_profit_budget_never_adds_and_gross_stays_capped() -> None:
    strong, weak, market = _trend_pair()
    frozen = run_profit_roll_hedge(
        strong, weak, market=market, profit_budget_fraction=0.0,
    )
    assert frozen["profit_funded_adds"] == 0
    for cap in (1.0, 2.0, 3.0):
        result = run_profit_roll_hedge(strong, weak, market=market, gross_cap=cap)
        assert result["max_gross_reached"] <= cap + 1e-9
        assert result["max_tranches_held"] <= result["parameters"]["max_tranches"]


def test_partial_exits_close_only_the_stopped_tranche() -> None:
    factor = _market_factor(seed=21, bars=620)
    strong = _leg(factor, seed=1, drift=0.0040, beta=1.1, drift_after=-0.0030, switch_at=430)
    weak = _leg(factor, seed=2, drift=0.0002, beta=1.0, drift_after=0.0020, switch_at=430)
    market = _leg(factor, seed=3, drift=0.0005, beta=1.0)
    result = run_profit_roll_hedge(strong, weak, market=market, review_bars=3)
    assert result["exit_counts"]["TRANCHE_STOP"] >= 1
    assert result["partial_exits"] >= 1
    closes = [event for event in result["events"] if event["action"] == "CLOSE_TRANCHE"]
    assert closes
    for event in closes:
        assert event["reason"] == "TRANCHE_STOP"


def test_campaign_drawdown_closes_everything() -> None:
    factor = _market_factor(seed=31, bars=620)
    strong = _leg(factor, seed=1, drift=0.0045, beta=1.1, drift_after=-0.0060, switch_at=380)
    weak = _leg(factor, seed=2, drift=-0.0010, beta=1.0, drift_after=0.0040, switch_at=380)
    market = _leg(factor, seed=3, drift=0.0004, beta=1.0)
    result = run_profit_roll_hedge(
        strong, weak, market=market, stop_unit=0.10,
        campaign_drawdown=0.03, review_bars=3,
    )
    exits = [event for event in result["events"] if event["action"] == "CLOSE_ALL"]
    assert any(event["reason"] == "CAMPAIGN_DRAWDOWN" for event in exits)
    assert result["total_return_pct"] > -30


def test_misaligned_inputs_and_bad_parameters_fail_closed() -> None:
    strong, weak, market = _trend_pair(bars=400)
    shifted = [SimpleNamespace(**vars(bar)) for bar in weak]
    shifted[4].timestamp += timedelta(hours=1)
    with pytest.raises(ValueError, match="timestamps must be identical"):
        run_profit_roll_hedge(strong, shifted)
    with pytest.raises(ValueError, match="aligned"):
        run_profit_roll_hedge(strong, weak[:-1])
    with pytest.raises(ValueError, match="warm-up"):
        run_profit_roll_hedge(strong[:60], weak[:60])
    for override, message in (
        ({"gross_cap": 0.5}, "gross_cap"),
        ({"gross_cap": 6.0}, "gross_cap"),
        ({"initial_weight": 0.0}, "initial_weight"),
        ({"stop_unit": 0.0}, "stop_unit"),
        ({"trail_ratio": 1.0}, "trail_ratio"),
        ({"review_bars": 0}, "review_bars"),
        ({"max_tranches": 21}, "max_tranches"),
        ({"campaign_drawdown": 0.0}, "campaign_drawdown"),
        ({"profit_budget_fraction": 1.5}, "profit_budget_fraction"),
        ({"financing_bps_per_bar": -1.0}, "financing"),
        ({"beta_min": 2.0, "beta_max": 1.0}, "beta bounds"),
    ):
        with pytest.raises(ValueError, match=message):
            run_profit_roll_hedge(strong, weak, **override)

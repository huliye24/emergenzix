"""Fail-closed and invariant tests for the relative-strength hedge model."""

from __future__ import annotations

import math
import random
from datetime import UTC, datetime, timedelta
from types import SimpleNamespace

import pytest

from emergenzix_api.relative_strength_hedge import (
    run_relative_strength_hedge,
    select_relative_strength_pair,
)

START = datetime(2023, 1, 2, tzinfo=UTC)


def _market_factor(seed: int = 7, bars: int = 520) -> list[float]:
    rng = random.Random(seed)
    return [rng.gauss(0.0003, 0.011) for _ in range(bars)]


def _leg(
    factor: list[float],
    *,
    seed: int,
    drift: float,
    beta: float,
    idio: float = 0.006,
    drift_after: float | None = None,
    switch_at: int | None = None,
) -> list[SimpleNamespace]:
    rng = random.Random(seed)
    bars: list[SimpleNamespace] = []
    price = 100.0
    for index, shock in enumerate(factor):
        step_drift = drift
        if drift_after is not None and switch_at is not None and index >= switch_at:
            step_drift = drift_after
        price *= math.exp(step_drift + beta * shock + rng.gauss(0.0, idio))
        bars.append(SimpleNamespace(
            timestamp=START + timedelta(days=index),
            open=price * (1 + rng.gauss(0.0, 0.001)),
            close=price,
        ))
    return bars


def _pair(bars: int = 520) -> tuple[list, list, list]:
    factor = _market_factor(bars=bars)
    strong = _leg(factor, seed=1, drift=0.0022, beta=1.15)
    weak = _leg(factor, seed=2, drift=0.0001, beta=1.0)
    market = _leg(factor, seed=3, drift=0.0004, beta=1.0)
    return strong, weak, market


def test_engine_is_deterministic_and_causal() -> None:
    strong, weak, market = _pair()
    kwargs = dict(strong_symbol="STRONG", weak_symbol="WEAK", include_equity_curve=True)
    first = run_relative_strength_hedge(strong, weak, market=market, **kwargs)
    second = run_relative_strength_hedge(strong, weak, market=market, **kwargs)
    assert first == second
    assert first["events"], "fixture must trade so causality is actually exercised"

    truncation = 140
    partial = run_relative_strength_hedge(
        strong[:truncation], weak[:truncation], market=market[:truncation], **kwargs,
    )
    full_offsets = {
        item["timestamp"]: item["equity"] for item in first["equity_curve"]
    }
    compared = 0
    for item in partial["equity_curve"][:-1]:  # terminal flattening differs by design
        assert item["equity"] == pytest.approx(full_offsets[item["timestamp"]])
        compared += 1
    assert compared > 20
    assert partial["events"][0]["timestamp"] == first["events"][0]["timestamp"]


def test_hedge_reduces_common_market_exposure_and_drawdown() -> None:
    strong, weak, market = _pair()
    hedged = run_relative_strength_hedge(strong, weak, market=market, hedge_mode="beta")
    equal = run_relative_strength_hedge(strong, weak, market=market, hedge_mode="equal")
    long_only = run_relative_strength_hedge(strong, weak, market=market, hedge_mode="long_only")
    hedge_beta = hedged["hedge_diagnostics"]["pair_beta_to_market"]
    long_beta = long_only["hedge_diagnostics"]["pair_beta_to_market"]
    assert hedge_beta < 0.25 < long_beta
    assert hedged["max_drawdown_pct"] < long_only["max_drawdown_pct"]
    assert equal["hedge_diagnostics"]["pair_beta_to_market"] < long_beta
    assert hedged["hedge_diagnostics"]["common_returns"] > 100
    for result in (hedged, equal, long_only):
        assert result["assumptions"]["order_permission"] is False
        assert result["assumptions"]["automatic_strategy_promotion"] is False


def test_pyramiding_adds_only_in_profit_with_falling_risk() -> None:
    strong, weak, market = _pair()
    results = [
        run_relative_strength_hedge(strong, weak, market=market, hedge_mode=mode)
        for mode in ("beta", "long_only")
    ]
    adds = [event for result in results for event in result["events"] if event["action"] == "ADD"]
    assert len(adds) >= 3, "fixture must pyramid so the invariant is exercised"
    for event in adds:
        assert event["cum_edge"] > 0, "a loss may never be added to"
        assert event["adds"] >= 1
    for result in results:
        increments: list[float] = []
        current: float | None = None
        for event in result["events"]:
            if event["action"] == "ENTER":
                current = event["stop_decline"]
                increments = [current]
            elif event["action"] == "ADD":
                assert current is not None
                assert event["stop_decline"] < current, "risk must fall before add"
                assert event["stop_decline"] == pytest.approx(
                    current * result["parameters"]["risk_decay"]
                )
                current = event["stop_decline"]
                increments.append(current)
        assert result["adds_executed"] == sum(
            1 for event in result["events"] if event["action"] == "ADD"
        )
        assert result["max_gross_reached"] <= result["parameters"]["max_gross"] + 1e-9


def test_long_only_mode_never_holds_the_short_leg() -> None:
    strong, weak, market = _pair()
    result = run_relative_strength_hedge(strong, weak, market=market, hedge_mode="long_only")
    assert result["events"]
    for event in result["events"]:
        assert event["weights"][1] == 0.0
        assert event["weights"][0] >= 0.0


def test_weak_leg_outrunning_the_long_leg_is_bounded_and_exited() -> None:
    factor = _market_factor(seed=11, bars=520)
    strong = _leg(factor, seed=1, drift=0.0035, beta=1.1, drift_after=-0.0045, switch_at=220)
    weak = _leg(factor, seed=2, drift=-0.0015, beta=1.0, drift_after=0.0050, switch_at=220)
    market = _leg(factor, seed=3, drift=0.0004, beta=1.0)
    result = run_relative_strength_hedge(strong, weak, market=market, hedge_mode="beta")
    assert result["double_kill_bars"] > 0
    assert sum(result["exit_counts"].values()) >= 1
    assert any(event["action"] == "EXIT" for event in result["events"])
    assert result["total_return_pct"] > -6.0


def test_misaligned_or_invalid_inputs_fail_closed() -> None:
    strong, weak, market = _pair(bars=400)
    weak_shifted = [SimpleNamespace(**vars(bar)) for bar in weak]
    weak_shifted[3].timestamp += timedelta(hours=1)
    with pytest.raises(ValueError, match="timestamps must be identical"):
        run_relative_strength_hedge(strong, weak_shifted, market=market)
    with pytest.raises(ValueError, match="aligned"):
        run_relative_strength_hedge(strong, weak[:-1], market=market)
    with pytest.raises(ValueError, match="market proxy must be aligned"):
        run_relative_strength_hedge(strong, weak, market=market[:-2])
    off_grid = [SimpleNamespace(**vars(bar)) for bar in strong]
    off_grid[5].timestamp += timedelta(hours=1)
    with pytest.raises(ValueError, match="market proxy timestamps"):
        run_relative_strength_hedge(strong, weak, market=off_grid)
    with pytest.raises(ValueError, match="hedge mode"):
        run_relative_strength_hedge(strong, weak, hedge_mode="market_neutral")
    broken = [SimpleNamespace(**vars(bar)) for bar in weak]
    broken[10].close = 0.0
    with pytest.raises(ValueError, match="finite and positive"):
        run_relative_strength_hedge(strong, broken)
    with pytest.raises(ValueError, match="warm-up"):
        run_relative_strength_hedge(strong[:60], weak[:60])
    with pytest.raises(ValueError, match="evaluation window is empty"):
        run_relative_strength_hedge(strong, weak, evaluation_start_index=len(strong) + 1)


@pytest.mark.parametrize(
    "override, message",
    [
        ({"base_gross": 0.0}, "base_gross"),
        ({"base_gross": 1.4, "max_gross": 1.0}, "base_gross"),
        ({"max_loss_fraction": 0.0}, "max_loss_fraction"),
        ({"risk_decay": 1.5}, "risk_decay"),
        ({"trail_giveback": 1.0}, "trail_giveback"),
        ({"beta_min": 2.0, "beta_max": 1.0}, "beta bounds"),
        ({"add_trigger_r": 0.0}, "add_trigger_r"),
        ({"max_adds": 11}, "max_adds"),
        ({"rs_window": 0}, "rs_window"),
        ({"fee_bps": -1.0}, "costs"),
    ],
)
def test_parameter_contract_rejects_out_of_range_values(override, message) -> None:
    strong, weak, _ = _pair(bars=400)
    with pytest.raises(ValueError, match=message):
        run_relative_strength_hedge(strong, weak, **override)


def test_zero_cost_run_beats_a_costed_run() -> None:
    strong, weak, market = _pair()
    free = run_relative_strength_hedge(strong, weak, market=market, fee_bps=0, slippage_bps=0)
    costed = run_relative_strength_hedge(strong, weak, market=market, fee_bps=25, slippage_bps=15)
    assert costed["fees_paid"] > 0
    assert free["fees_paid"] == 0
    assert free["total_return_pct"] > costed["total_return_pct"]


def test_tilt_allocator_shifts_weight_to_the_winner_within_caps() -> None:
    from emergenzix_api.relative_strength_hedge import _tilted_weights

    long_win = _tilted_weights(
        "beta", 0.5, 1.0, tilt_strength=1.0, divergence=0.05, scale=0.02,
        max_gross=1.0, max_net_exposure=0.35,
    )
    short_win = _tilted_weights(
        "beta", 0.5, 1.0, tilt_strength=1.0, divergence=-0.05, scale=0.02,
        max_gross=1.0, max_net_exposure=0.35,
    )
    flat = _tilted_weights(
        "beta", 0.5, 1.0, tilt_strength=0.0, divergence=0.05, scale=0.02,
        max_gross=1.0, max_net_exposure=0.35,
    )
    assert flat == pytest.approx((0.25, -0.25, 0.0))
    assert long_win[0] > 0.25 and long_win[1] > -0.25
    assert long_win[0] + long_win[1] == pytest.approx(0.35)
    assert abs(short_win[0]) + abs(short_win[1]) <= 0.5 + 1e-12
    assert short_win[0] < 0.25 and short_win[1] < -0.25
    assert short_win[0] + short_win[1] == pytest.approx(-0.35)
    rng = random.Random(3)
    for _ in range(200):
        gross = rng.uniform(0.1, 1.0)
        beta = rng.uniform(0.2, 3.0)
        strength = rng.uniform(0.0, 1.0)
        divergence = rng.uniform(-0.2, 0.2)
        weight_long, weight_short, _ = _tilted_weights(
            "beta", gross, beta, tilt_strength=strength, divergence=divergence,
            scale=0.02, max_gross=1.0, max_net_exposure=0.35,
        )
        assert abs(weight_long) + abs(weight_short) <= 1.0 + 1e-12
        assert abs(weight_long + weight_short) <= 0.35 + 1e-12


def test_tilt_zero_matches_the_untilted_engine() -> None:
    strong, weak, market = _pair()
    default = run_relative_strength_hedge(strong, weak, market=market)
    explicit = run_relative_strength_hedge(strong, weak, market=market, tilt_strength=0.0)
    assert default == explicit


def test_tilt_run_respects_caps_and_increases_the_leg_imbalance() -> None:
    strong, weak, market = _pair()
    static = run_relative_strength_hedge(strong, weak, market=market)
    tilted = run_relative_strength_hedge(
        strong, weak, market=market, tilt_strength=1.0, max_net_exposure=0.25,
    )
    assert tilted["max_net_exposure_reached"] <= 0.25 + 1e-9
    assert tilted["max_gross_reached"] <= tilted["parameters"]["max_gross"] + 1e-9
    assert tilted["max_leg_imbalance"] > static["max_leg_imbalance"]
    assert tilted["tilt_rebalances"] > 0
    assert tilted["strategy"].endswith("+tilt1.00")


def test_invalid_tilt_and_regime_parameters_fail_closed() -> None:
    strong, weak, _ = _pair(bars=400)
    with pytest.raises(ValueError, match="tilt_strength"):
        run_relative_strength_hedge(strong, weak, tilt_strength=1.5)
    with pytest.raises(ValueError, match="tilt_full_scale_r"):
        run_relative_strength_hedge(strong, weak, tilt_full_scale_r=0.0)
    with pytest.raises(ValueError, match="max_net_exposure"):
        run_relative_strength_hedge(strong, weak, max_net_exposure=2.0)
    with pytest.raises(ValueError, match="must be a boolean"):
        run_relative_strength_hedge(strong, weak, require_leg_trends="yes")
    with pytest.raises(ValueError, match="must be a boolean"):
        run_relative_strength_hedge(strong, weak, exit_on_regime=None)


def test_beta_override_replaces_the_estimated_hedge() -> None:
    strong, weak, market = _pair()
    equal = run_relative_strength_hedge(strong, weak, market=market, hedge_mode="equal")
    forced = run_relative_strength_hedge(strong, weak, market=market, beta_override=1.0)
    assert [event["action"] for event in equal["events"]] == [
        event["action"] for event in forced["events"]
    ]
    for left, right in zip(equal["events"], forced["events"]):
        assert left["weights"] == pytest.approx(right["weights"])
        assert left["timestamp"] == right["timestamp"]
    with pytest.raises(ValueError, match="beta_override"):
        run_relative_strength_hedge(strong, weak, beta_override=0.0)
    with pytest.raises(ValueError, match="beta_override"):
        run_relative_strength_hedge(strong, weak, beta_override=True)


def test_selection_picks_the_strongest_and_weakest_aligned_name() -> None:
    factor = _market_factor(bars=200)
    strong = _leg(factor, seed=1, drift=0.0030, beta=1.1)
    middle = _leg(factor, seed=2, drift=0.0005, beta=1.0)
    weak = _leg(factor, seed=3, drift=-0.0020, beta=1.0)
    result = select_relative_strength_pair(
        {"STRONG": strong, "MIDDLE": middle, "WEAK": weak}, formation_bars=126,
    )
    assert (result["strong"], result["weak"]) == ("STRONG", "WEAK")
    assert result["ordered"] == ["WEAK", "MIDDLE", "STRONG"]
    assert result["spread_score"] > 0
    assert result["selection_only"] is True
    with pytest.raises(ValueError, match="identical timestamps"):
        select_relative_strength_pair({"A": strong, "B": strong, "C": weak[:-3]})
    with pytest.raises(ValueError, match="at least three"):
        select_relative_strength_pair({"A": strong, "B": weak})
    with pytest.raises(ValueError, match="shorter than the formation"):
        select_relative_strength_pair(
            {"A": strong[:40], "B": middle[:40], "C": weak[:40]}, formation_bars=126,
        )

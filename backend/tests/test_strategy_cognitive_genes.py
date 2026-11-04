import pytest

from emergenzix_api.strategy_cognitive_genes import (
    PATH_FOLLOWING,
    PROBE_THEN_CONFIRM,
    STATE_RESPONSE,
    cognitive_profile,
    combine_cognitive_modes,
    infer_cognitive_mode,
)


def test_classic_state_path_and_eami_hybrid_inference():
    assert infer_cognitive_mode({"strategy_id": "base-turtle-trend"}) == (
        PATH_FOLLOWING, "PROVISIONAL_INFERENCE"
    )
    assert infer_cognitive_mode({"strategy_id": "base-rsi-reversion"})[0] == STATE_RESPONSE
    assert infer_cognitive_mode({"strategy_id": "eami-market-fluid-adaptive-g1"})[0] == (
        PROBE_THEN_CONFIRM
    )


def test_explicit_mode_wins_and_invalid_mode_fails_closed():
    assert infer_cognitive_mode({"cognitive_mode": STATE_RESPONSE}) == (
        STATE_RESPONSE, "EXPLICIT"
    )
    with pytest.raises(ValueError, match="invalid cognitive_mode"):
        infer_cognitive_mode({"cognitive_mode": "GUESS"})


def test_mixed_parent_modes_become_probe_then_confirm():
    assert combine_cognitive_modes([
        {"cognitive_mode": STATE_RESPONSE},
        {"cognitive_mode": PATH_FOLLOWING},
    ]) == PROBE_THEN_CONFIRM
    profile = cognitive_profile(
        strategy_id="hybrid",
        payloads=[{"cognitive_mode": PROBE_THEN_CONFIRM}],
        evidence_inputs=["ORDER_BOOK", "OHLCV"],
    )
    assert profile["early_probe_allowed"] is True
    assert "扩大仓位必须等待" in profile["price_confirmation"]

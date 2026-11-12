import pytest

from emergenzix_api.human_direction_plan import HumanDirectionRequest, plan_human_direction


def request(**changes):
    values = dict(
        symbol="ETHUSDT", side="SHORT", account_equity=300.0,
        margin_allocation=3.0, leverage=15.0, entry_price=2025.51,
        protective_stop=2126.7855, liquidation_price=2153.0,
        margin_mode="CROSS", fee_bps=4.0, slippage_bps=10.0,
    )
    values.update(changes)
    return HumanDirectionRequest(**values)


def test_user_short_plan_is_paper_only_and_shows_margin_liquidation_and_r_targets():
    plan = plan_human_direction(request())
    assert plan.status == "PAPER_REVIEW_ONLY"
    assert plan.requested_notional == pytest.approx(45.0)
    assert plan.planned_notional == pytest.approx(45.0)
    assert plan.estimated_margin == pytest.approx(3.0)
    assert 2.25 < plan.modeled_loss_at_stop < plan.risk_budget == 6.0
    assert plan.liquidation_gap == pytest.approx(26.2145)
    assert plan.first_reduction_2r == pytest.approx(1822.959)
    assert plan.second_reduction_3r == pytest.approx(1721.6835)
    assert "CROSS_MARGIN_CAN_EXPOSE_OTHER_ACCOUNT_COLLATERAL" in plan.warnings
    assert not plan.signal_verified and not plan.order_permission and not plan.creates_order


def test_risk_budget_reduces_size_instead_of_expanding_stop():
    plan = plan_human_direction(request(account_equity=30.0))
    assert plan.status == "PAPER_REVIEW_ONLY"
    assert plan.planned_notional < plan.requested_notional
    assert plan.modeled_loss_at_stop == pytest.approx(plan.risk_budget)
    assert plan.protective_stop == pytest.approx(2126.7855)
    assert "REQUESTED_SIZE_REDUCED_BY_STOP_RISK_BUDGET" in plan.warnings


def test_long_and_short_are_direction_mirrors_without_costs():
    short = plan_human_direction(request(
        entry_price=100, protective_stop=105, liquidation_price=110,
        fee_bps=0, slippage_bps=0, margin_mode="ISOLATED"))
    long = plan_human_direction(request(
        side="LONG", entry_price=100, protective_stop=95,
        liquidation_price=90, fee_bps=0, slippage_bps=0,
        margin_mode="ISOLATED"))
    assert long.status == short.status == "PAPER_REVIEW_ONLY"
    assert long.quantity == pytest.approx(short.quantity)
    assert long.modeled_loss_at_stop == pytest.approx(short.modeled_loss_at_stop)
    assert long.first_reduction_2r - 100 == pytest.approx(100 - short.first_reduction_2r)


@pytest.mark.parametrize("changes,reason", [
    ({"protective_stop": 2020}, "STOP_ON_WRONG_SIDE"),
    ({"liquidation_price": 2100}, "STOP_NOT_BEFORE_LIQUIDATION"),
    ({"liquidation_price": None}, "MISSING_OR_NONFINITE_INPUT"),
    ({"protective_stop": None}, "MISSING_OR_NONFINITE_INPUT"),
    ({"margin_mode": "UNKNOWN"}, "UNKNOWN_MARGIN_MODE"),
    ({"account_equity": 0}, "INVALID_CAPITAL_PRICE_OR_COST"),
    ({"fee_bps": float("nan")}, "MISSING_OR_NONFINITE_INPUT"),
    ({"leverage": float("inf")}, "MISSING_OR_NONFINITE_INPUT"),
])
def test_missing_or_unsafe_inputs_block(changes, reason):
    plan = plan_human_direction(request(**changes))
    assert plan.status == "BLOCKED"
    assert plan.reason == reason
    assert plan.order_permission is False
    assert plan.planned_notional == 0


def test_liquidation_must_follow_stop_for_long():
    plan = plan_human_direction(request(
        side="LONG", entry_price=100, protective_stop=95,
        liquidation_price=96))
    assert plan.status == "BLOCKED"
    assert plan.reason == "STOP_NOT_BEFORE_LIQUIDATION"

from emergenzix_api.eami_evolution_gate import assess_candidate


def _summary(child_return, parent_return, child_dd=2.0, parent_dd=2.5):
    def metrics(value, drawdown):
        return {
            "mean_return_pct": value, "mean_max_drawdown_pct": drawdown,
            "worst_return_pct": value - 3, "worst_max_drawdown_pct": drawdown + 2,
        }
    return {"strategies": {"child": metrics(child_return, child_dd), "parent": metrics(parent_return, parent_dd)}}


def test_gate_fails_closed_before_ten_plus_five_rounds():
    result = assess_candidate(
        candidate="child", parent="parent",
        synthetic_summaries=[_summary(2, 1)] * 9,
        real_summaries=[_summary(2, 1)] * 5,
    )
    assert result["recommendation"] == "INSUFFICIENT_EVIDENCE"
    assert result["automatic_promotion"] is False


def test_gate_marks_strong_candidate_parent_eligible_without_auto_promotion():
    result = assess_candidate(
        candidate="child", parent="parent",
        synthetic_summaries=[_summary(2, 1)] * 10,
        real_summaries=[_summary(1.5, 1)] * 5,
    )
    assert result["recommendation"] == "PARENT_ELIGIBLE"
    assert result["order_permission"] is False


def test_gate_uses_probation_before_retirement():
    result = assess_candidate(
        candidate="child", parent="parent",
        synthetic_summaries=[_summary(-2, 1, 5, 2)] * 10,
        real_summaries=[_summary(-4, 1, 8, 2)] * 5,
    )
    assert result["recommendation"] == "PROBATION"
    assert "two consecutive" in result["rationale"]

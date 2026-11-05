from emergenzix_api.cointegration_blind_validation import assess_against_parent


def test_cpu_blind_support_never_promotes_or_orders():
    parent = {"median_return": .01, "p05_return": -.1, "max_drawdown": .2,
              "profitable_window_rate": .5}
    candidate = {"median_return": .02, "p05_return": -.08, "max_drawdown": .15,
                 "profitable_window_rate": .75}
    result = assess_against_parent(candidate, parent)
    assert result["status"] == "CPU_BLIND_SUPPORTED"
    assert result["automatic_promotion"] is False
    assert result["order_permission"] is False


def test_cpu_blind_rejects_tail_regression():
    parent = {"median_return": .01, "p05_return": -.1, "max_drawdown": .2,
              "profitable_window_rate": .5}
    candidate = {"median_return": .03, "p05_return": -.2, "max_drawdown": .1,
                 "profitable_window_rate": 1.0}
    assert assess_against_parent(candidate, parent)["status"] == "CPU_BLIND_REJECTED"

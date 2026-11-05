from emergenzix_api.market_making_blind_validation import assess_market_maker


def metrics(**updates):
    base = {"median_return": .03, "p05_return": -.04, "max_drawdown": .12,
            "profitable_window_rate": .6, "active_path_rate": .9,
            "inventory_breach_count": 0}
    return {**base, **updates}


def test_support_requires_every_safety_and_evidence_check():
    result = assess_market_maker(metrics(), metrics(median_return=.02, p05_return=-.05,
                                                    max_drawdown=.14))
    assert result["status"] == "CPU_BLIND_SUPPORTED"
    assert result["automatic_promotion"] is False
    assert result["order_permission"] is False


def test_inventory_breach_rejects_even_profitable_candidate():
    result = assess_market_maker(metrics(median_return=.5, inventory_breach_count=1),
                                 metrics(median_return=.01, p05_return=-.1,
                                         max_drawdown=.2))
    assert result["status"] == "CPU_BLIND_REJECTED"
    assert result["checks"]["inventory_hard_limit"] is False

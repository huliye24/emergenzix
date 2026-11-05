import math

import pytest

from emergenzix_api.market_making_simulation import (
    MarketMakingParameters, run_avellaneda_stoikov_path,
)


def price_path(length=240):
    return [100 * math.exp(.0003 * index + .004 * math.sin(index / 8))
            for index in range(length)]


def parameters():
    return MarketMakingParameters(
        risk_aversion_gamma=.35, fill_decay_kappa=180,
        base_intensity=.55, max_inventory=4,
    )


def test_same_seed_is_exactly_reproducible_and_creates_no_orders():
    first = run_avellaneda_stoikov_path(price_path(), parameters=parameters(), seed=19)
    second = run_avellaneda_stoikov_path(price_path(), parameters=parameters(), seed=19)
    assert first == second
    assert first["fills"] > 0
    assert first["order_permission"] is False
    assert first["live_order_permission"] is False


def test_inventory_cap_is_hard_even_under_one_sided_flow():
    prices = price_path()
    result = run_avellaneda_stoikov_path(
        prices, parameters=parameters(), seed=7,
        flow_imbalance=[-1.0] * len(prices),
    )
    assert result["max_absolute_inventory"] <= parameters().max_inventory
    assert all(abs(value) <= parameters().max_inventory
               for value in result["inventory_path"])


def test_fill_randomness_changes_with_seed_but_quotes_do_not_look_ahead():
    original = price_path()
    changed_future = list(original)
    changed_future[-1] *= 4
    first = run_avellaneda_stoikov_path(original, parameters=parameters(), seed=5)
    other_seed = run_avellaneda_stoikov_path(original, parameters=parameters(), seed=6)
    changed = run_avellaneda_stoikov_path(changed_future, parameters=parameters(), seed=5)
    assert first["inventory_path"] != other_seed["inventory_path"]
    assert first["quotes"][:-1] == changed["quotes"][:-1]


@pytest.mark.parametrize("field,value", [
    ("risk_aversion_gamma", 0), ("fill_decay_kappa", 0),
    ("base_intensity", 2), ("max_inventory", 0),
])
def test_invalid_parameters_fail_closed(field, value):
    values = parameters().__dict__.copy(); values[field] = value
    with pytest.raises(ValueError):
        run_avellaneda_stoikov_path(
            price_path(), parameters=MarketMakingParameters(**values), seed=1,
        )

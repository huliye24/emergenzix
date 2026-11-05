from datetime import datetime, timedelta, timezone
import math
from types import SimpleNamespace

from emergenzix_api.cointegration_pairs import run_cointegration_pair


def _pair(count=900):
    start = datetime(2030, 1, 1, tzinfo=timezone.utc); left=[]; right=[]
    for index in range(count):
        base = 100 * math.exp(.0004 * index + .02 * math.sin(index / 31))
        spread = .04 * math.sin(index / 11)
        values = (base, base * math.exp(spread))
        for target, value in ((left, values[0]), (right, values[1])):
            previous = target[-1].close if target else value
            target.append(SimpleNamespace(timestamp=start + timedelta(hours=4 * index),
                open=previous, close=value, high=max(previous, value), low=min(previous, value)))
    return left,right


def test_pair_strategy_is_deterministic_causal_and_orderless():
    left,right=_pair(); kwargs=dict(left_symbol="A",right_symbol="B",regression_bars=180,
        evaluation_start_index=220,include_equity_curve=True)
    first=run_cointegration_pair(left,right,**kwargs); second=run_cointegration_pair(left,right,**kwargs)
    assert first==second
    assert first["assumptions"]["order_permission"] is False
    changed_left,changed_right=_pair()
    for index in range(700,len(changed_right)): changed_right[index].close*=3
    changed=run_cointegration_pair(changed_left,changed_right,**kwargs)
    assert first["equity_curve"][:480]==changed["equity_curve"][:480]

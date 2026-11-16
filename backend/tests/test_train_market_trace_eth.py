import importlib.util
from pathlib import Path

import numpy as np
import pytest


PATH = Path(__file__).resolve().parents[2] / "ops" / "train_market_trace_eth.py"
SPEC = importlib.util.spec_from_file_location("train_market_trace_eth", PATH)
MODULE = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(MODULE)


def test_chronological_split_purges_future_label():
    train, valid, test = MODULE.chronological_split(1000)
    assert train[-1] + MODULE.HOLD < valid[0]
    assert valid[-1] + MODULE.HOLD < test[0]


def test_simulation_cost_and_no_overlap():
    predictions = np.ones(2 * MODULE.HOLD + 1)
    realized = np.zeros(len(predictions))
    result = MODULE.simulate(predictions, realized, np.zeros(len(predictions)))
    assert result["trades"] == 3
    assert result["net_return"] < 0


def test_short_dataset_blocks_training():
    with pytest.raises(ValueError, match="insufficient"):
        MODULE.chronological_split(100)


def test_short_profit_uses_price_change_not_inverse_return():
    realized = np.full(1, np.log(1.1))
    result = MODULE.simulate(np.array([-1.0]), realized, np.array([0.0]), cost=0)
    assert result["net_return"] == pytest.approx(-0.1)

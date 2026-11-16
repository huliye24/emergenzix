import importlib.util
from pathlib import Path

import pytest


PATH = Path(__file__).resolve().parents[2] / "ops" / "prepare_market_trace_eth.py"
SPEC = importlib.util.spec_from_file_location("prepare_market_trace_eth", PATH)
MODULE = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(MODULE)


def candle(t):
    return [t, "100", "102", "99", "101", "1", t + MODULE.STEP - 1,
            "1000", 3, "0.4", "400"]


def test_period_end_oi_and_availability_lag():
    spot = [candle(t) for t in (0, MODULE.STEP)]
    oi = [{"timestamp": MODULE.STEP, "sumOpenInterest": "100"},
          {"timestamp": 2 * MODULE.STEP, "sumOpenInterest": "105"}]
    rows = MODULE.combine(spot, spot, oi, 0, 2 * MODULE.STEP)
    assert rows[0]["oi_eth"] == 100
    assert rows[0]["available_ms"] == 2 * MODULE.STEP
    assert rows[1]["oi_eth"] == 105


def test_missing_oi_blocks_dataset():
    spot = [candle(t) for t in (0, MODULE.STEP)]
    with pytest.raises(ValueError, match="missing period-end OI"):
        MODULE.combine(spot, spot, [], 0, 2 * MODULE.STEP)


def test_oi_pagination_bounds_each_request(monkeypatch):
    requested = []

    def fake_request(_opener, _base, _path, params):
        requested.append(params)
        return [{"timestamp": t} for t in range(params["startTime"],
                                               params["endTime"] + 1, MODULE.STEP)]

    monkeypatch.setattr(MODULE, "request_json", fake_request)
    monkeypatch.setattr(MODULE.time, "sleep", lambda _: None)
    rows = MODULE.pages(None, "", "", MODULE.STEP, 1002 * MODULE.STEP, oi=True)
    assert len(rows) == 1001
    assert all(p["endTime"] - p["startTime"] <= 499 * MODULE.STEP
               for p in requested)

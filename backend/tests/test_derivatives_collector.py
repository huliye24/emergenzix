import json
import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from emx_kernel.longterm.derivatives import (  # noqa: E402
    append_snapshot, build_snapshot, fetch_snapshot,
)
from emx_kernel.ledger import EventLedger  # noqa: E402


class FakeResp:
    def __init__(self, data):
        self.data = data

    def raise_for_status(self):
        pass

    def json(self):
        return self.data


class FakeClient:
    def __init__(self, fail_paths=()):
        self.fail_paths = set(fail_paths)

    def get(self, url, params=None, timeout=15.0):
        path = url.split("fapi.binance.com")[-1]
        if path in self.fail_paths:
            raise RuntimeError("endpoint down")
        data = {
            "/fapi/v1/premiumIndex": {"markPrice": "101", "indexPrice": "100",
                                      "lastFundingRate": "0.0001", "time": 1000},
            "/fapi/v1/openInterest": {"openInterest": "1234", "time": 1000},
            "/fapi/v1/depth": {"bids": [["99", "2"]], "asks": [["101", "1"]],
                               "lastUpdateId": 1},
            "/fapi/v1/klines": [[1, "100", "101", "99", "100.5", "10", 2, "1000", 3, "6", "600"]],
        }
        if path.endswith("openInterestHist") or "LongShort" in path or "takerlongshort" in path:
            data = [{"timestamp": 1000, "ratio": "1.2"}]
        return FakeResp(data[path] if path in data else None)


class DerivativesCollectorTests(unittest.TestCase):
    def test_build_snapshot_derives_basis_oi_value_and_depth(self):
        snap = build_snapshot(
            symbol="BTCUSDT", ts=1000,
            premium={"markPrice": "101", "indexPrice": "100", "lastFundingRate": "0.0001"},
            open_interest={"openInterest": "1234", "time": 1000},
            ratios={"globalLongShortAccountRatio": [{"ratio": "1.2"}]},
            taker_ratio=[{"buySellRatio": "1.1"}],
            depth={"bids": [["99", "2"]], "asks": [["101", "1"]]},
            kline_5m=[[1, "100", "101", "99", "100.5", "10", 2, "1000", 3, "6", "600"]],
        )
        self.assertEqual(snap["basis"], 1.0)
        self.assertAlmostEqual(snap["basis_pct"], 1.0)
        self.assertAlmostEqual(snap["open_interest"]["notional_estimate"], 1234 * 101)
        self.assertEqual(snap["depth_metrics"]["bid_notional"], 198.0)
        self.assertEqual(snap["depth_metrics"]["ask_notional"], 101.0)
        self.assertAlmostEqual(snap["depth_metrics"]["spread"], 2.0)
        self.assertAlmostEqual(snap["depth_metrics"]["imbalance"], (198 - 101) / 299)
        self.assertEqual(snap["kline_5m"]["taker_buy_quote"], 600.0)

    def test_endpoint_failure_is_recorded_not_invented(self):
        client = FakeClient(fail_paths={"/fapi/v1/premiumIndex"})
        snap = fetch_snapshot(client, "BTCUSDT", ts=1000)
        self.assertTrue(any("premiumIndex" in e for e in snap["errors"]))
        self.assertIsNone(snap["premium"]["markPrice"])

    def test_snapshot_is_append_only_hash_ledger(self):
        with __import__("tempfile").TemporaryDirectory() as d:
            ledger = EventLedger(Path(d) / "d.jsonl")
            snap = build_snapshot(symbol="BTCUSDT", ts=1000, premium=None,
                                  open_interest=None, ratios={}, taker_ratio=None,
                                  depth=None, kline_5m=None)
            append_snapshot(ledger, snap)
            self.assertEqual(len(ledger.events), 1)
            self.assertEqual(ledger.events[0].kind, "DERIVATIVE_SNAPSHOT")
            ledger.verify()


if __name__ == "__main__":
    unittest.main()

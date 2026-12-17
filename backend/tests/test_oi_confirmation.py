import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from emx_kernel.longterm.oi_confirmation import (  # noqa: E402
    OIConfirmationConfig, confirmed_oi, oi_change_pct,
)

MIN = 60 * 1000


def snap(ts, oi, symbol="BTCUSDT"):
    return {"symbol": symbol, "ts": ts, "open_interest": {"openInterest": oi}}


class OIConfirmationTests(unittest.TestCase):
    def test_oi_change(self):
        self.assertAlmostEqual(oi_change_pct(snap(0, 101), snap(0, 100)), 1.0)

    def test_requires_enough_history_and_uses_fixed_lookback(self):
        cand = {"symbol": "BTCUSDT", "signal_ts": 10 * MIN, "side": "LONG"}
        seq = [snap(i * MIN, 100 + i) for i in range(4)]
        self.assertTrue(confirmed_oi(cand, seq))

    def test_threshold_is_single_parameter(self):
        cand = {"symbol": "BTCUSDT", "signal_ts": 10 * MIN, "side": "LONG"}
        seq = [snap(i * MIN, 100.0) for i in range(3)] + [snap(3 * MIN, 100.4)]
        self.assertFalse(confirmed_oi(cand, seq))
        self.assertTrue(confirmed_oi(cand, seq, OIConfirmationConfig(threshold_pct=0.4)))

    def test_short_needs_the_same_positive_oi_threshold(self):
        cand_s = {"symbol": "BTCUSDT", "signal_ts": 10 * MIN, "side": "SHORT"}
        seq_flat = [snap(i * MIN, 100.0) for i in range(4)]
        self.assertFalse(confirmed_oi(cand_s, seq_flat))
        seq_rising = [snap(i * MIN, 100 + i) for i in range(4)]
        self.assertTrue(confirmed_oi(cand_s, seq_rising))

    def test_future_snapshot_is_ignored_and_missing_is_false(self):
        cand = {"symbol": "BTCUSDT", "signal_ts": 2 * MIN, "side": "LONG"}
        seq = [snap(i * MIN, 100 + i) for i in range(5)]
        # at signal_ts there are only three snapshots -> not enough; future ignored
        self.assertFalse(confirmed_oi(cand, seq))
        self.assertFalse(confirmed_oi({"symbol": "BTCUSDT", "signal_ts": 0,
                                       "side": "LONG"}, []))


if __name__ == "__main__":
    unittest.main()

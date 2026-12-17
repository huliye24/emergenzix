import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from emergenzix_api.feedback import forward_labels, summarize  # noqa: E402


BARS = [
    {"t": 0, "open": 100, "high": 101, "low": 99, "close": 100},
    {"t": 1, "open": 100, "high": 106, "low": 98, "close": 105},
    {"t": 2, "open": 105, "high": 112, "low": 104, "close": 110},
]


class FeedbackTests(unittest.TestCase):
    def test_long_labels(self):
        out = forward_labels(BARS, 1, "long", 100, 96, horizon_bars=2, fee_bps=0)
        self.assertEqual(out["mfe_r"], 3.0)
        self.assertEqual(out["mae_r"], 0.5)
        self.assertTrue(out["hit_1R"])
        self.assertTrue(out["hit_2R"])
        self.assertAlmostEqual(out["return_pct"], 10.0)

    def test_short_labels(self):
        out = forward_labels(BARS, 1, "short", 100, 104, horizon_bars=2, fee_bps=0)
        self.assertEqual(out["mfe_r"], 0.5)
        self.assertEqual(out["mae_r"], 3.0)
        self.assertTrue(out["stop_hit"])
        self.assertAlmostEqual(out["return_pct"], -10.0)

    def test_fee_and_validation(self):
        out = forward_labels(BARS, 1, "long", 100, 96, horizon_bars=2, fee_bps=7)
        self.assertLess(out["net_return_pct"], out["return_pct"])
        with self.assertRaises(ValueError):
            forward_labels(BARS, 1, "long", 100, 100)
        with self.assertRaises(ValueError):
            forward_labels(BARS, 1, "sideways", 100, 96)

    def test_summary(self):
        rows = [{"symbol": "BTCUSDT", "long_grade": "A", "short_grade": "NO_TRADE",
                 "long_labels": {"hit_1R": True, "hit_2R": False, "hit_4R": False,
                                 "mfe_r": 1.2, "mae_r": 0.2}}]
        s = summarize(rows)
        self.assertEqual(s["n"], 1)
        self.assertEqual(s["BTCUSDT"]["long_A"], 1)
        self.assertEqual(s["long_labels"]["hit_1R_rate"], 1.0)


if __name__ == "__main__":
    unittest.main()

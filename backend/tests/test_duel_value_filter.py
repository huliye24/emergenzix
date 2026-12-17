import math
import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from emergenzix_api.duel_value_filter import analyze_dvl, web_context  # noqa: E402


def make_rows(n=500, slope=0.005):
    out = []
    for i in range(n):
        close = math.exp(3.0 + slope * i + 0.01 * math.sin(i / 8.0))
        out.append({"t": i * 4 * 3600 * 1000, "open": close, "high": close * 1.01,
                    "low": close * 0.99, "close": close, "volume": 100.0,
                    "quote_volume": 1000.0, "taker_buy_quote": 800.0 if slope > 0 else 200.0})
    return out


def hist(rows=3):
    return [{"timestamp": i, "sumOpenInterest": 1000 + i * 10, "longAccount": 0.7, "longShortRatio": 2.3}
            for i in range(rows)]


class DuelValueTests(unittest.TestCase):
    def test_bullish_confirmed(self):
        rows = make_rows(500, slope=0.005)
        factor = {"low": 250, "mid": 300, "high": 350, "confidence": 0.8, "weight": 0.6, "method": "test"}
        out = analyze_dvl(rows, oi_hist=hist(), top_pos_hist=hist(), top_acct_hist=hist(),
                          global_hist=hist(), funding_rate=0.0004,
                          depth={"bids": [["100", "10"]] * 5, "asks": [["100", "1"]] * 5},
                          factor_anchor=factor, previous_v_mid=250.0)
        self.assertGreater(out["e_line"], 0.35)
        self.assertEqual(out["v2"]["v_state"], "up")
        self.assertIn("V2", out["v2"]["note"])
        self.assertIn("nearest_support", out["web"])

    def test_bearish_breakdown(self):
        rows = make_rows(500, slope=-0.005)
        bear = [{"timestamp": i, "sumOpenInterest": 1000 - i * 10, "longAccount": 0.3, "longShortRatio": 0.43}
                for i in range(3)]
        factor = {"low": 1200, "mid": 1300, "high": 1400, "confidence": 0.8, "weight": 0.6, "method": "test"}
        out = analyze_dvl(rows, oi_hist=bear, top_pos_hist=bear, top_acct_hist=bear, global_hist=bear,
                          funding_rate=-0.0004,
                          depth={"bids": [["100", "1"]] * 5, "asks": [["100", "10"]] * 5},
                          factor_anchor=factor, previous_v_mid=1500.0)
        self.assertLess(out["e_line"], -0.35)
        self.assertEqual(out["v2"]["v_state"], "down")
        self.assertEqual(out["state"], "bearish_breakdown")
        self.assertIn("减仓", out["prompt"])

    def test_web_context_has_nodes(self):
        rows = make_rows(80, slope=0.0)
        w = web_context(rows, look=3)
        self.assertIn("web_state", w)
        self.assertIsInstance(w["nodes"], list)


if __name__ == "__main__":
    unittest.main()

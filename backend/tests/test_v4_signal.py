import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from emergenzix_api.v4_signal import (  # noqa: E402
    confirmation, donchian_breakout, simple_15m_setup, simple_4h_setup, stop_distance, trend_state,
)


def up_rows(n=260, step=1.0, breakout=True):
    rows = []
    p = 100.0
    for i in range(n):
        p += step
        rows.append({"open": p - 1, "high": p + 0.5, "low": p - 1.5, "close": p})
    if breakout:
        rows[-1] = {"open": p, "high": p + 2, "low": p - 1, "close": p + 2}
    return rows


class V4SignalTests(unittest.TestCase):
    def test_trend_state_up_and_range(self):
        rows = up_rows()
        st = trend_state(rows)
        self.assertEqual(st["trend"], "up")
        self.assertEqual(st["permission"], "LONG_ONLY")
        flat = [{"open": 100, "high": 101, "low": 99, "close": 100} for _ in range(260)]
        self.assertEqual(trend_state(flat)["permission"], "NO_TRADE")

    def test_confirmation_and_donchian(self):
        self.assertTrue(confirmation([100, 101, 102, 103], "long"))
        self.assertFalse(confirmation([100, 103, 102, 101], "long"))
        self.assertTrue(donchian_breakout([100, 101, 102, 103], "long", lookback=3))
        self.assertFalse(donchian_breakout([100, 101, 102, 101], "long", lookback=3))

    def test_stop_clamp(self):
        self.assertEqual(stop_distance(100, 0.1, "long", atr_mult=1.5, min_pct=0.035, max_pct=0.12), 3.5)
        self.assertEqual(stop_distance(100, 100, "long", atr_mult=1.5, min_pct=0.035, max_pct=0.12), 12.0)

    def test_4h_long_setup(self):
        rows = up_rows()
        closes15 = [100, 101, 102, 103]
        out = simple_4h_setup(rows, closes15)
        self.assertEqual(out["permission"], "LONG_ONLY")
        self.assertEqual(out["setup"], "LONG_ENTRY_SETUP")
        self.assertGreater(out["risk_pct"], 0)

    def test_15m_respects_range_permission(self):
        rows = up_rows(260, step=0.1)
        closes5 = [100, 101, 102, 103]
        out = simple_15m_setup(rows, closes5, trend_4h="range")
        self.assertEqual(out["permission"], "NO_TRADE")
        self.assertEqual(out["setup"], "NONE")


if __name__ == "__main__":
    unittest.main()

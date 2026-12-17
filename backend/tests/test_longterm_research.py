import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from emx_kernel.longterm.research import LongTermConfig, run_h1  # noqa: E402

H4 = 4 * 3600 * 1000
D1 = 24 * 3600 * 1000


def data(n_h4=160, n_d1=60, slope=0.5):
    h4 = []
    for i in range(n_h4):
        c = 100.0 + i * slope
        h4.append({"t": i * H4, "open": c - 0.05, "high": c + 0.2,
                   "low": c - 0.2, "close": c})
    d1 = []
    for i in range(n_d1):
        c = 100.0 + i * slope * 6
        d1.append({"t": i * D1, "open": c - 0.5, "high": c + 0.6,
                   "low": c - 0.6, "close": c})
    return h4, d1


CFG = LongTermConfig(ema_period=20, slope_bars=5, threshold=0.1, donchian=20,
                     atr_period=14, stop_atr=2.0, trail_atr=2.5, risk_pct=2.0,
                     fee_bps=7.0, initial_equity=1000.0, dev_fraction=0.7)


class LongTermResearchTests(unittest.TestCase):
    def test_long_and_short_are_both_supported(self):
        up_h4, up_d1 = data(slope=0.5)
        up = run_h1(up_h4, up_d1, config=CFG)
        self.assertIsNotNone(up["open_position"])
        self.assertEqual(up["open_position"]["side"], "LONG")
        down_h4, down_d1 = data(slope=-0.5)
        down = run_h1(down_h4, down_d1, config=CFG)
        self.assertIsNotNone(down["open_position"])
        self.assertEqual(down["open_position"]["side"], "SHORT")

    def test_daily_conflict_blocks_entry(self):
        up_h4, _ = data(slope=0.5)
        _, down_d1 = data(slope=-0.5)
        r = run_h1(up_h4, down_d1, config=CFG)
        self.assertIsNone(r["open_position"])

    def test_entry_is_next_bar_and_has_signal_metadata(self):
        h4, d1 = data(slope=0.5)
        r = run_h1(h4, d1, config=CFG)
        p = r["open_position"]
        self.assertIsNotNone(p)
        self.assertEqual(p["entry_ts"], p["signal_ts"])
        self.assertEqual(p["setup"], "4H_DONCHIAN_BREAKOUT")
        self.assertEqual(p["trend_1d"], "up")
        self.assertEqual(p["trend_4h"], "up")
        self.assertGreater(p["entry_fee"], 0.0)

    def test_funding_and_cost_are_included(self):
        h4, d1 = data(slope=0.5)
        funding = [{"t": h4[120]["t"] + 1000, "rate": 0.001}]
        r = run_h1(h4, d1, funding=funding, config=CFG)
        p = r["open_position"]
        self.assertIsNotNone(p)
        self.assertGreater(p["funding"], 0.0)
        self.assertGreater(p["entry_fee"], 0.0)

    def test_metrics_are_split_by_time(self):
        h4, d1 = data(slope=0.5)
        r = run_h1(h4, d1, config=CFG)
        self.assertIn("development", r)
        self.assertIn("test", r)
        self.assertIn("expectancy_r", r["test"])
        self.assertEqual(r["data"]["h4_bars"], len(h4))
        self.assertEqual(r["data"]["d1_bars"], len(d1))
        self.assertGreaterEqual(r["test"]["max_drawdown"], 0.0)
        self.assertLessEqual(r["test"]["max_drawdown"], 1.0)


if __name__ == "__main__":
    unittest.main()

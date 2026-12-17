import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from emx_kernel.longterm.research import LongTermConfig  # noqa: E402
from emx_kernel.longterm.scanner import scan_radar, scan_radar_multi  # noqa: E402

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
                     atr_period=14, stop_atr=2.0, trail_atr=2.5)


class RadarTests(unittest.TestCase):
    def test_radar_is_sparse_not_a_trade_every_bar(self):
        h4, d1 = data()
        r = scan_radar(h4, d1, config=CFG)
        self.assertEqual(len(r.candidates), 1)
        self.assertEqual(r.candidates[0]["side"], "LONG")
        self.assertTrue(r.stats["analysis_only"])
        self.assertLess(r.stats["candidates"], r.stats["bars"])

    def test_radar_supports_short(self):
        h4, d1 = data(slope=-0.5)
        r = scan_radar(h4, d1, config=CFG)
        self.assertEqual(r.candidates[0]["side"], "SHORT")

    def test_multi_frame_zoom_uses_15m_and_5m_but_never_risks(self):
        d1 = [{"t": i * D1, "open": 100 + i * 3, "high": 101 + i * 3,
               "low": 99 + i * 3, "close": 100 + i * 3} for i in range(60)]
        h4 = [{"t": i * H4, "open": 100 + i * 0.5, "high": 100.2 + i * 0.5,
               "low": 99.8 + i * 0.5, "close": 100 + i * 0.5} for i in range(200)]
        m15 = [{"t": i * 900000, "open": 100 + i * 0.125, "high": 100.05 + i * 0.125,
                "low": 99.95 + i * 0.125, "close": 100 + i * 0.125} for i in range(3000)]
        m5 = [{"t": i * 300000, "open": 100 + i * 0.04, "high": 100.02 + i * 0.04,
               "low": 99.98 + i * 0.04, "close": 100 + i * 0.04} for i in range(9000)]
        r = scan_radar_multi(d1, h4, m15, m5, config=CFG)
        self.assertGreater(list(r.targets).__len__(), 0)
        self.assertGreater(len(r.micro), 0)
        self.assertTrue(all(m["risk_bearing"] is False for m in r.micro))
        self.assertTrue(any("5M" in m["frames_used"] for m in r.micro))
        self.assertIn("CLOSE", r.stats["view_counts"])

    def test_radar_no_target_in_conflict(self):
        up_h4, _ = data()
        _, down_d1 = data(slope=-0.5)
        r = scan_radar(up_h4, down_d1, config=CFG)
        self.assertEqual(len(r.candidates), 0)
        self.assertEqual(r.stats["candidates"], 0)


if __name__ == "__main__":
    unittest.main()

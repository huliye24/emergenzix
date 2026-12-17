import math
import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from emergenzix_api.wave_filter import (  # noqa: E402
    analyze, bollinger_series, compute_series, ema, hampel_trailing, spectral_analysis,
)


def make_rows(n=300, outlier_at=200):
    rows = []
    for i in range(n):
        # slow trend + 32-bar wave residual + tiny noise
        trend = 3.0 + 0.002 * i
        wave = 0.02 * math.sin(2.0 * math.pi * i / 32.0) + 0.002 * math.sin(2.0 * math.pi * i / 7.0)
        close = math.exp(trend + wave)
        if i == outlier_at:
            close *= 1.35  # bad print / shock
        rows.append({"t": i * 4 * 3600 * 1000, "open": close, "high": close * 1.01,
                     "low": close * 0.99, "close": close, "volume": 100.0})
    return rows


class WaveFilterTests(unittest.TestCase):
    def test_hampel_flags_outlier_and_is_trailing(self):
        vals = [0.01 * math.sin(i / 3.0) for i in range(60)]
        vals[40] = 0.8
        clean, flags = hampel_trailing(vals, window=20, n_mads=3.0)
        self.assertTrue(flags[40])
        self.assertAlmostEqual(clean[40], 0.0, delta=0.1)
        # no lookahead: prefix flag/value at index 40 unchanged when future values change
        vals2 = list(vals) + [0.02, 0.03, 0.04]
        clean2, flags2 = hampel_trailing(vals2, window=20, n_mads=3.0)
        self.assertEqual(clean[:41], clean2[:41])
        self.assertEqual(flags[:41], flags2[:41])

    def test_prefix_causality_of_series(self):
        rows = make_rows()
        full = compute_series(rows, trend_period=50, bb_window=20)
        for k in (80, 150, 250):
            part = compute_series(rows[:k], trend_period=50, bb_window=20)
            for key in ("clean_log", "trend", "wave", "pct_b", "wave_z"):
                a, b = part[key][-1], full[key][k - 1]
                if a is None or b is None:
                    self.assertEqual(a, b)
                else:
                    self.assertAlmostEqual(a, b, places=12)
            self.assertAlmostEqual(part["closes"][-1], full["closes"][k - 1], places=12)

    def test_spectral_detects_32_bar_cycle(self):
        vals = [math.sin(2.0 * math.pi * i / 32.0) for i in range(256)]
        spec = spectral_analysis(vals, window=256)
        self.assertFalse(spec["warmup"])
        self.assertAlmostEqual(spec["dominant_period"], 32.0, delta=1.0)
        self.assertGreater(spec["peak_ratio"], 0.5)
        self.assertLess(spec["entropy"], 0.6)

    def test_bollinger_and_analyze(self):
        rows = make_rows()
        s = compute_series(rows, trend_period=50, bb_window=20)
        bb = bollinger_series(s["wave"], window=20, k=2.0)
        self.assertIsNotNone(bb["mid"][-1])
        out = analyze(rows, trend_period=50, bb_window=20, spectral_window=256,
                      intraday_15m_closes=[100, 101, 102, 103])
        self.assertIn("trend", out)
        self.assertIn("spectral", out)
        self.assertTrue(out["data_quality"]["outlier_count"] >= 1)
        self.assertEqual(out["intraday_15m"]["direction"], "up")
        self.assertIn("state_summary", out)

    def test_warmup_flag(self):
        rows = make_rows(n=30)
        out = analyze(rows, trend_period=50, bb_window=20, spectral_window=256)
        self.assertTrue(out["warmup"])


if __name__ == "__main__":
    unittest.main()

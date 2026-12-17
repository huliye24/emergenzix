import json
import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from emx_kernel.mtf_context import analyze_frame, build_mtf_context  # noqa: E402


def series(n, step):
    return [{"t": i, "open": 100.0 + i * step, "high": 101.0 + i * step,
             "low": 99.0 + i * step, "close": 100.0 + i * step} for i in range(n)]


class MTFContextTests(unittest.TestCase):
    def test_up_and_down_frames_are_not_short_biased(self):
        up = analyze_frame("1D", series(260, 0.5))
        dn = analyze_frame("1D", series(260, -0.5))
        self.assertEqual(up.trend, "up")
        self.assertEqual(dn.trend, "down")
        self.assertTrue(up.as_dict()["long_analysis"])
        self.assertTrue(dn.as_dict()["short_analysis"])

    def test_insufficient_history_is_unknown(self):
        r = analyze_frame("4H", series(50, 1.0))
        self.assertEqual(r.trend, "unknown")
        self.assertFalse(r.valid)

    def test_context_daily_4h_agreement(self):
        ctx = build_mtf_context(daily=series(260, 0.5), four_h=series(260, 0.5),
                                fifteen_m=series(260, 0.5), five_m=series(260, 0.5))
        self.assertEqual(ctx["macro_bias"], "LONG")
        self.assertEqual(ctx["daily_4h_agreement"], "AGREE")
        self.assertTrue(ctx["analysis_only"])
        self.assertEqual(ctx["execution_priority"], ["4H_V3", "15M_SCALP", "5M_SCALP"])

    def test_context_conflict_is_neutral(self):
        ctx = build_mtf_context(daily=series(260, 0.5), four_h=series(260, -0.5))
        self.assertEqual(ctx["daily_4h_agreement"], "CONFLICT")
        self.assertEqual(ctx["macro_bias"], "NEUTRAL")


if __name__ == "__main__":
    unittest.main()

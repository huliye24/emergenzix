import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from emergenzix_api.tail_risk import (  # noqa: E402
    DEFAULT_GAP_SHOCKS, evaluate_tail_risk, max_notional_for_gap,
)


class TailRiskTests(unittest.TestCase):
    def test_btc_gap_cap(self):
        self.assertEqual(max_notional_for_gap(1000.0, 0.30), 833.33)

    def test_current_8pct_risk_size_fails_btc_gap(self):
        # 8% risk at 3.5% stop => notional ~2.2857x equity
        out = evaluate_tail_risk(notional=2285.71, equity=1000.0, gap_pct=0.30)
        self.assertFalse(out["allowed"])
        self.assertGreater(out["stress_loss_pct"], 25.0)

    def test_safe_notional_passes(self):
        out = evaluate_tail_risk(notional=500.0, equity=1000.0, gap_pct=0.30)
        self.assertTrue(out["allowed"])
        self.assertEqual(out["stress_loss_pct"], 15.0)

    def test_wdc_stxx_gap_assumptions_stricter(self):
        self.assertEqual(DEFAULT_GAP_SHOCKS["WDCUSDT"], 0.50)
        self.assertEqual(DEFAULT_GAP_SHOCKS["STXXUSDT"], 0.50)
        out = evaluate_tail_risk(notional=600.0, equity=1000.0, gap_pct=0.50)
        self.assertFalse(out["allowed"])

    def test_invalid_fails_closed(self):
        out = evaluate_tail_risk(notional=100.0, equity=0.0, gap_pct=0.30)
        self.assertFalse(out["allowed"])
        self.assertIn("fail closed", out["reason"])


if __name__ == "__main__":
    unittest.main()

import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from emergenzix_api.risk_governor import evaluate_risk_governor  # noqa: E402


class RiskGovernorTests(unittest.TestCase):
    def test_normal(self):
        out = evaluate_risk_governor(equity=1000, high_water_equity=1000)
        self.assertEqual(out["state"], "NORMAL")
        self.assertEqual(out["risk_multiplier"], 1.0)
        self.assertEqual(out["effective_risk_pct"], 8.0)

    def test_drawdown_10pct_halves(self):
        out = evaluate_risk_governor(equity=900, high_water_equity=1000)
        self.assertEqual(out["state"], "HALF_RISK")
        self.assertEqual(out["risk_multiplier"], 0.5)
        self.assertEqual(out["effective_risk_pct"], 4.0)

    def test_drawdown_20pct_pauses(self):
        out = evaluate_risk_governor(equity=800, high_water_equity=1000)
        self.assertEqual(out["state"], "PAUSE_NEW_ENTRIES")
        self.assertEqual(out["risk_multiplier"], 0.0)
        self.assertEqual(out["effective_risk_pct"], 0.0)

    def test_two_losses_half(self):
        out = evaluate_risk_governor(equity=1000, high_water_equity=1000, consecutive_losses=2)
        self.assertEqual(out["state"], "HALF_RISK")
        self.assertEqual(out["effective_risk_pct"], 4.0)

    def test_current_restart_state_halves(self):
        out = evaluate_risk_governor(equity=1426.56, high_water_equity=1707.21, consecutive_losses=2)
        self.assertEqual(out["state"], "HALF_RISK")
        self.assertEqual(out["effective_risk_pct"], 4.0)
        self.assertAlmostEqual(out["drawdown_pct"], 16.44, places=2)

    def test_invalid_inputs_fail_closed(self):
        out = evaluate_risk_governor(equity=0, high_water_equity=1000)
        self.assertEqual(out["state"], "PAUSE_NEW_ENTRIES")
        self.assertEqual(out["risk_multiplier"], 0.0)


if __name__ == "__main__":
    unittest.main()

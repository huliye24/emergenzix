import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from emergenzix_api.module_gate import (  # noqa: E402
    evaluate_15m_promotion, module_enabled, module_status,
)


class ModuleGateTests(unittest.TestCase):
    def test_4h_enabled_15m_owner_override(self):
        self.assertTrue(module_enabled("4h_v3"))
        self.assertTrue(module_enabled("15m_scalp"))
        self.assertIn("Owner override", module_status("15m_scalp")["reason"])
        self.assertIn("Live remains disabled", module_status("15m_scalp")["reason"])

    def test_15m_current_oos_fails(self):
        ok, fails = evaluate_15m_promotion({"signals": 21, "hit_2R": 0.333, "expectancy_positive": False})
        self.assertFalse(ok)
        self.assertGreaterEqual(len(fails), 2)

    def test_15m_pass_metrics(self):
        ok, fails = evaluate_15m_promotion({"signals": 40, "hit_2R": 0.45, "expectancy_positive": True})
        self.assertTrue(ok)
        self.assertEqual(fails, [])

    def test_unknown_disabled(self):
        self.assertFalse(module_enabled("unknown"))
        self.assertFalse(module_status("unknown")["enabled"])


if __name__ == "__main__":
    unittest.main()

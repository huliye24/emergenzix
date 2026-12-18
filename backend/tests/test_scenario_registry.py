import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from emergenzix_api.scenario_registry import classify  # noqa: E402


class ScenarioTests(unittest.TestCase):
    def test_wdc_current_and_breakout(self):
        self.assertEqual(classify("WDCUSDT", 369.0, 0.05)["scenario"], "SHALLOW_PULLBACK")
        self.assertEqual(classify("WDCUSDT", 385.0, 0.05)["scenario"], "BREAKOUT")
        self.assertIn("ADD", classify("WDCUSDT", 385.0, 0.05)["allowed_actions"])

    def test_wdc_downside_ladder(self):
        expected = [(360, "PULLBACK_0382"), (350, "PULLBACK_050"),
                    (340, "PULLBACK_0618"), (332, "PULLBACK_070"),
                    (329, "DEEP_PULLBACK"), (300, "DEEP_PULLBACK"),
                    (295, "HARD_STOP")]
        for price, sid in expected:
            self.assertEqual(classify("WDCUSDT", price, 0.05)["scenario"], sid)

    def test_stxx_levels(self):
        self.assertEqual(classify("STXXUSDT", 610.0, 0.02)["scenario"], "SHALLOW_PULLBACK")
        self.assertEqual(classify("STXXUSDT", 550.0, 0.02)["scenario"], "PULLBACK_050")
        self.assertEqual(classify("STXXUSDT", 480.0, 0.02)["scenario"], "HARD_STOP")


if __name__ == "__main__":
    unittest.main()

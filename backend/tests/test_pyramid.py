import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from emergenzix_api.pyramid import evaluate_4h_pyramid_add  # noqa: E402


BASE = dict(side="short", entry=100.0, current_price=95.0, stop=104.0,
            setup="SHORT_ENTRY_SETUP", batches=1, equity=1000.0,
            existing_risk_at_stop_pct=0.0)


class PyramidTests(unittest.TestCase):
    def test_add_allowed_after_1r(self):
        out = evaluate_4h_pyramid_add(**BASE)
        self.assertTrue(out["allowed"])
        self.assertEqual(out["add_index"], 2)
        self.assertEqual(out["batch_risk_usdt"], 20.0)
        self.assertEqual(out["new_total_risk_pct"], 2.0)

    def test_no_same_direction_setup(self):
        out = evaluate_4h_pyramid_add(**{**BASE, "setup": "NONE"})
        self.assertFalse(out["allowed"])

    def test_no_add_before_1r(self):
        out = evaluate_4h_pyramid_add(**{**BASE, "current_price": 99.0})
        self.assertFalse(out["allowed"])
        self.assertIn("+1R", out["reason"])

    def test_max_batches_and_risk_cap(self):
        out = evaluate_4h_pyramid_add(**{**BASE, "batches": 5})
        self.assertFalse(out["allowed"])
        out2 = evaluate_4h_pyramid_add(**{**BASE, "current_price": 95.0, "existing_risk_at_stop_pct": 14.0})
        self.assertFalse(out2["allowed"])
        self.assertIn("15%", out2["reason"])

    def test_no_averaging_down(self):
        out = evaluate_4h_pyramid_add(**{**BASE, "current_price": 101.0})
        self.assertFalse(out["allowed"])

    def test_long_requires_long_setup(self):
        out = evaluate_4h_pyramid_add(side="long", entry=100, current_price=102, stop=96,
                                      setup="SHORT_ENTRY_SETUP", batches=1, equity=1000,
                                      existing_risk_at_stop_pct=0)
        self.assertFalse(out["allowed"])

    def test_second_add_blocked_by_24h_cooldown(self):
        out = evaluate_4h_pyramid_add(**{**BASE, "batches": 2, "current_price": 90.0},
                                      last_add_price=95.0, last_add_time="2026-11-20T16:00:00+00:00",
                                      now="2026-11-21T04:00:00+00:00")
        self.assertFalse(out["allowed"])
        self.assertIn("cooldown", out["reason"])

    def test_second_add_allowed_after_cooldown_and_1r(self):
        out = evaluate_4h_pyramid_add(**{**BASE, "batches": 2, "current_price": 90.0},
                                      last_add_price=95.0, last_add_time="2026-11-20T16:00:00+00:00",
                                      now="2026-11-21T17:00:00+00:00")
        self.assertTrue(out["allowed"])

    def test_second_add_blocked_without_new_1r(self):
        out = evaluate_4h_pyramid_add(**{**BASE, "batches": 2, "current_price": 92.0},
                                      last_add_price=95.0, last_add_time="2026-11-20T16:00:00+00:00",
                                      now="2026-11-21T17:00:00+00:00")
        self.assertFalse(out["allowed"])
        self.assertIn("last add", out["reason"])


if __name__ == "__main__":
    unittest.main()

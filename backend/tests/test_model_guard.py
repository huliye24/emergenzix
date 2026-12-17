import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from emergenzix_api.model_guard import (  # noqa: E402
    build_prompt, can_call, compact_state, validate_advisory,
)


class ModelGuardTests(unittest.TestCase):
    def test_compact_and_prompt_limit(self):
        state = {"time": "t", "price": 1, "trend": "down", "huge": [1] * 10000, "position": {"side": "short"}}
        c = compact_state(state)
        self.assertNotIn("huge", c)
        self.assertLessEqual(len(build_prompt(state)), 1200)

    def test_stop_override(self):
        out = validate_advisory({"action": "HOLD", "confidence": 0.9, "risk_flag": "normal"},
                                position_side="short", price=48628.0, stop=48454.0)
        self.assertTrue(out["overridden"])
        self.assertEqual(out["effective_action"], "RISK_EXIT_STOP")

    def test_no_setup_entry_rejected(self):
        out = validate_advisory({"action": "ENTER_SHORT", "confidence": 0.9, "risk_flag": "normal"},
                                setup=False)
        self.assertEqual(out["effective_action"], "HOLD_REJECTED_NO_SETUP")

    def test_high_risk_add_rejected(self):
        out = validate_advisory({"action": "ADD", "confidence": 0.9, "risk_flag": "high"},
                                setup=True, risk_allows_add=True)
        self.assertEqual(out["effective_action"], "HOLD_REJECTED_RISK")

    def test_budget_no_call_flat_no_setup(self):
        ok, why = can_call(kind="4h", setup=False, has_position=False)
        self.assertFalse(ok)
        ok2, _ = can_call(kind="15m", setup=True, symbol_calls_today=2)
        self.assertTrue(ok2)
        ok3, _ = can_call(kind="15m", setup=True, symbol_calls_today=3)
        self.assertFalse(ok3)

    def test_watch_requires_position_and_has_budget(self):
        ok, why = can_call(kind="watch", has_position=False)
        self.assertFalse(ok)
        self.assertIn("position", why)
        ok2, _ = can_call(kind="watch", has_position=True, symbol_calls_today=95)
        self.assertTrue(ok2)
        ok3, _ = can_call(kind="watch", has_position=True, symbol_calls_today=96)
        self.assertFalse(ok3)


if __name__ == "__main__":
    unittest.main()

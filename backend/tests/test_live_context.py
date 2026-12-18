import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from emergenzix_api.live_model_context import build_v3_live_context, WDC_FIB  # noqa: E402


class LiveContextTests(unittest.TestCase):
    def test_same_context_fields_for_watcher_and_bridge(self):
        snap = {"symbols": {"WDCUSDT": {
            "last_close": 366.5,
            "trend": {"state": "range"}, "wave": {"state": "hot"},
            "v3_action": {"action": "HOLD_NO_ADD"},
            "dvl": {"e_line": 1.2, "e_state": "neutral", "entry_grade": "NO_TRADE",
                    "short_entry_grade": "NO_TRADE", "v2": {"v_state": "flat"}},
        }}}
        ctx = build_v3_live_context(snap, "WDCUSDT", position_amt=0.05,
                                    stop=295.5, wallet=70.0)
        self.assertEqual(ctx["v3_action"], "HOLD_NO_ADD")
        self.assertEqual(ctx["position"]["side"], "LONG")
        self.assertEqual(ctx["position"]["fib_levels"], WDC_FIB)
        self.assertFalse(ctx["setup"])
        self.assertEqual(ctx["price"], 366.5)
        self.assertEqual(ctx["upside_plan"]["first_breakout"], 384.02)
        self.assertEqual(ctx["upside_plan"]["extensions"], [404.31, 430.12, 458.62])
        self.assertEqual(ctx["scenario"]["scenario"], "SHALLOW_PULLBACK")

    def test_entry_setup_is_derived_from_v3_action(self):
        snap = {"symbols": {"WDCUSDT": {"last_close": 360.0,
                                        "v3_action": {"action": "ENTRY_A_CANDIDATE"},
                                        "dvl": {}, "trend": {}, "wave": {}}}}
        ctx = build_v3_live_context(snap, "WDCUSDT", position_amt=0.0,
                                    stop=None, wallet=70.0)
        self.assertTrue(ctx["setup"])
        self.assertEqual(ctx["position"]["side"], "FLAT")


if __name__ == "__main__":
    unittest.main()

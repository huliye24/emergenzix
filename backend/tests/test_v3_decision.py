import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from emergenzix_api.v3_decision import plan_symbol  # noqa: E402


def row(**over):
    base = {"trend": {"state": "up"}, "wave": {"state": "normal"},
            "spectral": {"state": "cycle_visible"}, "data_quality": {"last_outlier": False},
            "dvl": {"e_line": 0.4, "e_state": "bullish", "e_slope": 0.1, "e_direction": "rising",
                    "entry_grade": "A", "state": "bullish_confirmed", "prompt": "x",
                    "v2": {"mid": 100, "price_position": "inside_value_range", "v_state": "up"},
                    "web": {"web_state": "above_support"}}}
    for k, v in over.items():
        if isinstance(v, dict) and isinstance(base.get(k), dict):
            base[k] = {**base[k], **v}
        else:
            base[k] = v
    return base


class V3DecisionTests(unittest.TestCase):
    def test_a_grade_ent_candidate(self):
        out = plan_symbol("WDCUSDT", row())
        self.assertEqual(out["action"], "ENTRY_A_CANDIDATE")

    def test_b_grade_watch(self):
        out = plan_symbol("WDCUSDT", row(dvl={"entry_grade": "B"}))
        self.assertEqual(out["action"], "WATCH_B_CANDIDATE")

    def test_held_bearish_reduce(self):
        out = plan_symbol("WDCUSDT", row(dvl={"entry_grade": "NO_TRADE", "e_state": "bearish",
                                              "v2": {"v_state": "down", "price_position": "inside_value_range"}}), held=True)
        self.assertEqual(out["action"], "REDUCE_OR_EXIT_REVIEW")

    def test_held_hot_harvest(self):
        out = plan_symbol("WDCUSDT", row(dvl={"entry_grade": "NO_TRADE", "e_state": "extreme_bull",
                                              "v2": {"v_state": "flat", "price_position": "above_value_range"}}), held=True)
        self.assertEqual(out["action"], "HARVEST_FLOATING_REVIEW")

    def test_outlier_risk(self):
        out = plan_symbol("WDCUSDT", row(data_quality={"last_outlier": True}), held=True)
        self.assertEqual(out["action"], "RISK_REDUCE_IMMEDIATE")


if __name__ == "__main__":
    unittest.main()

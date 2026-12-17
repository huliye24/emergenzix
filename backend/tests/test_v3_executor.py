import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from emergenzix_api.v3_executor import plan_symbol, verify_stop  # noqa: E402


def row(action="HOLD_NO_ADD", support=300.0, price=350.0):
    return {"last_close": price,
            "dvl": {"entry_grade": "NO_TRADE", "web": {"nearest_support": support},
                    "v2": {"mid": 340, "price_position": "inside_value_range", "v_state": "flat"}},
            "v3_action": {"action": action}}


class V3ExecutorTests(unittest.TestCase):
    def test_stop_ok(self):
        out = verify_stop([{"orderType": "STOP_MARKET", "side": "SELL", "triggerPrice": "295.5",
                            "quantity": "0.05", "algoStatus": "NEW"}], expected_stop=295.5, position_amt=0.05)
        self.assertTrue(out["ok"])

    def test_stop_missing(self):
        out = verify_stop([], expected_stop=295.5, position_amt=0.05)
        self.assertFalse(out["ok"])

    def test_held_hold_verified(self):
        orders = [{"orderType": "STOP_MARKET", "side": "SELL", "triggerPrice": "295.5",
                   "quantity": "0.05", "algoStatus": "NEW"}]
        out = plan_symbol("WDCUSDT", row(), position_amt=0.05, open_algo_orders=orders, wallet=1000)
        self.assertEqual(out["suggested_action"], "HOLD_VERIFIED_STOP")

    def test_flat_no_trade(self):
        out = plan_symbol("WDCUSDT", row("NO_TRADE_WAIT"), position_amt=0.0, wallet=1000)
        self.assertEqual(out["suggested_action"], "NO_TRADE_WAIT")

    def test_a_grade_plan(self):
        r = row("ENTRY_A_CANDIDATE", support=300.0, price=350.0)
        r["dvl"]["entry_grade"] = "A"
        out = plan_symbol("WDCUSDT", r, position_amt=0.0, wallet=1000, risk_frac=0.08)
        self.assertEqual(out["suggested_action"], "ENTRY_A_SHADOW_PLAN")
        self.assertAlmostEqual(out["order"]["stop"], 297.0)
        self.assertGreater(out["order"]["qty"], 0)
        self.assertLessEqual(out["order"]["risk_amount"], 80.01)


if __name__ == "__main__":
    unittest.main()

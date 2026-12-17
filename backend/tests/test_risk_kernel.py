import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from emergenzix_api.decision_grammar import Module, Permission  # noqa: E402
from emergenzix_api.risk_governor import evaluate_risk_governor  # noqa: E402
from emergenzix_api.risk_kernel import (  # noqa: E402
    RiskConfig, RiskContext, RiskKernel, Side, TradeSignal,
)
from emergenzix_api.tail_risk import evaluate_tail_risk  # noqa: E402


def _signal(**kw):
    base = dict(symbol="BTCUSDT", module=Module.SWING_4H, permission=Permission.SHORT_ONLY,
                side=Side.SHORT, reference_price=100.0, stop_distance=3.5)
    base.update(kw)
    return TradeSignal(**base)


class RiskKernelTests(unittest.TestCase):
    def setUp(self):
        self.kernel = RiskKernel()

    def test_valid_signal_yields_risk_decision_tail_capped(self):
        # 8% risk at 3.5% stop wants 2.2857x equity; BTC 30% gap cap reduces it
        d = self.kernel.evaluate(_signal(), RiskContext(equity=1000, high_water_equity=1000))
        self.assertTrue(d.allowed)
        self.assertEqual(d.governor_state, "NORMAL")
        self.assertLessEqual(d.notional, 833.33 + 0.01)
        self.assertLessEqual(d.stress_loss_pct, 25.0)
        self.assertTrue(d.tail_capped)
        self.assertAlmostEqual(d.risk_pct, 2.92, places=2)
        self.assertLessEqual(d.leverage, 10)

    def test_stop_contract_and_permission_orientation(self):
        with self.assertRaises(ValueError):
            _signal(permission=Permission.LONG_ONLY, side=Side.SHORT)
        with self.assertRaises(ValueError):
            _signal(stop_distance=0)
        d = self.kernel.evaluate(_signal(stop_distance=30), RiskContext(equity=1000, high_water_equity=1000))
        self.assertFalse(d.allowed)
        self.assertEqual(d.governor_state, "BLOCKED_STOP_BOUNDS")

    def test_stop_boundary_precision_is_not_a_strategy_veto(self):
        # 2208.32 / 63094.9 = 3.4999976% (floating-point value just below 3.5%)
        d = self.kernel.evaluate(
            _signal(reference_price=63094.9, stop_distance=2208.32),
            RiskContext(equity=1510.83, high_water_equity=1510.83),
        )
        self.assertTrue(d.allowed, d.reason)
        self.assertNotEqual(d.governor_state, "BLOCKED_STOP_BOUNDS")

    def test_existing_position_blocks_new_entry(self):
        d = self.kernel.evaluate(_signal(), RiskContext(equity=1000, high_water_equity=1000, has_position=True))
        self.assertFalse(d.allowed)
        self.assertEqual(d.governor_state, "BLOCKED_EXISTING_POSITION")

    def test_model_exit_blocks_entry(self):
        d = self.kernel.evaluate(_signal(), RiskContext(equity=1000, high_water_equity=1000,
                                                         model_action="EXIT", model_confidence=0.8))
        self.assertFalse(d.allowed)
        self.assertEqual(d.governor_state, "BLOCKED_MODEL_ENTRY")

    def test_model_reduce_halves_risk(self):
        d = self.kernel.evaluate(_signal(), RiskContext(equity=1000, high_water_equity=1000,
                                                         model_action="REDUCE", model_confidence=0.8))
        self.assertTrue(d.allowed)
        self.assertLess(d.risk_pct, 8.0)

    def test_drawdown_governor_half_and_pause(self):
        half = self.kernel.evaluate(_signal(), RiskContext(equity=900, high_water_equity=1000))
        self.assertTrue(half.allowed)
        self.assertEqual(half.governor_state, "HALF_RISK")
        pause = self.kernel.evaluate(_signal(), RiskContext(equity=800, high_water_equity=1000))
        self.assertFalse(pause.allowed)
        self.assertEqual(pause.governor_state, "PAUSE_NEW_ENTRIES")

    def test_unknown_symbol_fails_closed(self):
        d = self.kernel.evaluate(_signal(symbol="UNKNOWN"), RiskContext(equity=1000, high_water_equity=1000))
        self.assertFalse(d.allowed)
        self.assertEqual(d.governor_state, "BLOCKED_NO_GAP_ASSUMPTION")

    def test_leverage_cap_limits_notional(self):
        cfg = RiskConfig(max_leverage=1.0, gap_shocks={"BTCUSDT": 0.10}, tail_max_loss_pct=0.50)
        d = RiskKernel(cfg).evaluate(_signal(), RiskContext(equity=1000, high_water_equity=1000))
        self.assertTrue(d.allowed)
        self.assertLessEqual(d.notional, 1000.0 + 0.01)
        self.assertLessEqual(d.leverage, 1.0 + 1e-9)

    def test_governor_tail_and_model_are_independent(self):
        gov = evaluate_risk_governor(equity=900, high_water_equity=1000)
        tail = evaluate_tail_risk(notional=800, equity=1000, gap_pct=0.30)
        self.assertEqual(gov["state"], "HALF_RISK")
        self.assertTrue(tail["allowed"])
        d = self.kernel.evaluate(_signal(), RiskContext(equity=900, high_water_equity=1000,
                                                         model_action="HOLD", model_confidence=0.9))
        self.assertTrue(d.allowed)
        # HOLD cannot authorize/increase risk; deterministic kernel still applies.
        self.assertEqual(d.governor_state, "HALF_RISK")


if __name__ == "__main__":
    unittest.main()

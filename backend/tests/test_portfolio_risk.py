import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from emx_kernel.portfolio import (  # noqa: E402
    PortfolioRiskConfig, PositionSnapshot, evaluate_portfolio_risk,
)


def _pos(module="4H_V3", notional=800.0, risk=4.0):
    return PositionSnapshot(module=module, side="SHORT", qty=0.01, avg=100, stop=103,
                            notional=notional, risk_pct=risk)


class PortfolioRiskTests(unittest.TestCase):
    def test_flat_allows_both_modules(self):
        r = evaluate_portfolio_risk(symbol="BTCUSDT", equity=1000, high_water_equity=1000)
        self.assertTrue(r.allowed)
        self.assertEqual(set(r.allowed_modules), {"4H_V3", "15M_SCALP", "5M_SCALP"})

    def test_one_active_module_blocks_other(self):
        r = evaluate_portfolio_risk(symbol="BTCUSDT", equity=1000, high_water_equity=1000,
                                    positions=(_pos("4H_V3"),), pending_module="15M_SCALP")
        self.assertFalse(r.allowed)
        self.assertIn("blocks", r.reason)

    def test_15m_position_blocks_4h(self):
        r = evaluate_portfolio_risk(symbol="BTCUSDT", equity=1000, high_water_equity=1000,
                                    positions=(_pos("15M_SCALP", risk=4.0),), pending_module="4H_V3")
        self.assertFalse(r.allowed)

    def test_total_risk_cap_15_and_15m_cap(self):
        p = PositionSnapshot("15M_SCALP", "SHORT", 0.01, 100, 103, 500, 10.1)
        r = evaluate_portfolio_risk(symbol="BTCUSDT", equity=1000, high_water_equity=1000, positions=(p,))
        self.assertFalse(r.allowed)
        self.assertIn("15m", r.reason.lower())

    def test_combined_tail_stress_25pct(self):
        p = PositionSnapshot("4H_V3", "SHORT", 0.01, 100, 103, 1000.0, 4.0)
        r = evaluate_portfolio_risk(symbol="BTCUSDT", equity=1000, high_water_equity=1000, positions=(p,))
        self.assertFalse(r.allowed)
        self.assertIn("tail-gap", r.reason)

    def test_multi_module_positions_denied(self):
        r = evaluate_portfolio_risk(symbol="BTCUSDT", equity=1000, high_water_equity=1000,
                                    positions=(_pos("4H_V3"), _pos("15M_SCALP", risk=2.0)))
        self.assertFalse(r.allowed)

    def test_unknown_symbol_fail_closed(self):
        r = evaluate_portfolio_risk(symbol="UNKNOWN", equity=1000, high_water_equity=1000)
        self.assertFalse(r.allowed)
        self.assertIn("fail closed", r.reason)

    def test_governor_pause_blocks_pending(self):
        # 20% drawdown -> governor PAUSE
        r = evaluate_portfolio_risk(symbol="BTCUSDT", equity=800, high_water_equity=1000,
                                    pending_module="4H_V3")
        self.assertFalse(r.allowed)
        self.assertIn("governor", r.reason.lower())

    def test_custom_config_validation(self):
        with self.assertRaises(ValueError):
            PortfolioRiskConfig(max_scalp_risk_pct=11, max_total_risk_pct=10)


if __name__ == "__main__":
    unittest.main()

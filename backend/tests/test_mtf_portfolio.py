import sys
import tempfile
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from emx_kernel.ledger import EventLedger  # noqa: E402
from emx_kernel.mtf import (  # noqa: E402
    PRIORITY, PortfolioLedger, SignalIntent, route_entry,
)


def _intent(module, side="SHORT", risk=1.0):
    return SignalIntent(module=module, side=side, reference_price=100.0,
                        stop_distance=1.0, planned_risk_pct=risk)


class MTFPortfolioTests(unittest.TestCase):
    def test_portfolio_ledger_replay_and_equity(self):
        with tempfile.TemporaryDirectory() as d:
            p = Path(d) / "pf.jsonl"
            ledger = PortfolioLedger(EventLedger(p), initial_equity=1000.0, start_ts=0)
            ledger.open_position(0, module="4H_V3", side="SHORT", qty=1.0,
                                 price=100.0, stop=105.0, fee=1.0)
            ledger.mark(1, 95.0)
            self.assertAlmostEqual(ledger.state.unrealized, 5.0, places=8)
            ledger.reduce_position(2, qty=0.4, price=95.0, fee=0.1,
                                   new_stop=100.0, reason="TP1")
            self.assertAlmostEqual(ledger.state.qty, 0.6, places=8)
            ledger.close_position(3, price=100.0, fee=0.1, reason="stop")
            self.assertEqual(ledger.state.qty, 0.0)
            self.assertIsNone(ledger.state.active_module)
            h = ledger.ledger.last_hash
            replay = PortfolioLedger(EventLedger(p), initial_equity=1.0)
            self.assertEqual(replay.state.equity, ledger.state.equity)
            self.assertEqual(replay.ledger.last_hash, h)

    def test_stop_only_tightens(self):
        with tempfile.TemporaryDirectory() as d:
            ledger = PortfolioLedger(EventLedger(Path(d) / "pf.jsonl"), initial_equity=1000.0)
            ledger.open_position(0, module="4H_V3", side="SHORT", qty=1.0,
                                 price=100.0, stop=105.0)
            with self.assertRaises(Exception):
                ledger.move_stop(1, 106.0)
            ledger.move_stop(1, 102.0)
            self.assertEqual(ledger.state.stop, 102.0)

    def test_priority_flat_4h_then_15m_then_5m(self):
        with tempfile.TemporaryDirectory() as d:
            ledger = PortfolioLedger(EventLedger(Path(d) / "pf.jsonl"), initial_equity=1000.0)
            intents = {m: _intent(m) for m in PRIORITY}
            r = route_entry(ledger.state, intents, symbol="BTCUSDT")
            self.assertTrue(r.allowed)
            self.assertEqual(r.module, "4H_V3")
            r = route_entry(ledger.state, {"15M_SCALP": _intent("15M_SCALP"),
                                           "5M_SCALP": _intent("5M_SCALP")}, symbol="BTCUSDT")
            self.assertEqual(r.module, "15M_SCALP")
            r = route_entry(ledger.state, {"5M_SCALP": _intent("5M_SCALP", risk=1.0)}, symbol="BTCUSDT")
            self.assertEqual(r.module, "5M_SCALP")

    def test_active_module_blocks_lower_and_higher_waits_flat(self):
        with tempfile.TemporaryDirectory() as d:
            ledger = PortfolioLedger(EventLedger(Path(d) / "pf.jsonl"), initial_equity=1000.0)
            ledger.open_position(0, module="4H_V3", side="SHORT", qty=1.0,
                                 price=100.0, stop=102.0)
            r = route_entry(ledger.state, {"15M_SCALP": _intent("15M_SCALP")}, symbol="BTCUSDT")
            self.assertFalse(r.allowed)
            r = route_entry(ledger.state, {"4H_V3": _intent("4H_V3")}, symbol="BTCUSDT")
            self.assertTrue(r.allowed)
            self.assertEqual(r.action, "ADD")
        with tempfile.TemporaryDirectory() as d:
            ledger = PortfolioLedger(EventLedger(Path(d) / "pf.jsonl"), initial_equity=1000.0)
            ledger.open_position(0, module="15M_SCALP", side="SHORT", qty=1.0,
                                 price=100.0, stop=102.0)
            r = route_entry(ledger.state, {"4H_V3": _intent("4H_V3")}, symbol="BTCUSDT")
            self.assertFalse(r.allowed)
            self.assertIn("higher-priority", r.reason)

    def test_module_and_total_risk_caps(self):
        with tempfile.TemporaryDirectory() as d:
            ledger = PortfolioLedger(EventLedger(Path(d) / "pf.jsonl"), initial_equity=1000.0)
            # 4h planned risk above 8% module cap
            r = route_entry(ledger.state, {"4H_V3": _intent("4H_V3", risk=9.0)}, symbol="BTCUSDT")
            self.assertFalse(r.allowed)
            self.assertIn("module risk", r.reason)
            # 5m planned risk above 5% module cap
            r = route_entry(ledger.state, {"5M_SCALP": _intent("5M_SCALP", risk=6.0)}, symbol="BTCUSDT")
            self.assertFalse(r.allowed)
            # both directions are valid inputs; side does not hardcode a short bias
            r = route_entry(ledger.state, {"15M_SCALP": _intent("15M_SCALP", side="LONG")}, symbol="BTCUSDT")
            self.assertTrue(r.allowed)


if __name__ == "__main__":
    unittest.main()

import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from emergenzix_api.decision_grammar import (  # noqa: E402
    Intent, Module, Permission, Setup, Signal, grammar_state, permission_for_trend, setup_state, signal_state,
)


class DecisionGrammarTests(unittest.TestCase):
    def test_permission(self):
        self.assertEqual(permission_for_trend("up"), Permission.LONG_ONLY)
        self.assertEqual(permission_for_trend("down"), Permission.SHORT_ONLY)
        self.assertEqual(permission_for_trend("range"), Permission.NO_TRADE)
        self.assertEqual(permission_for_trend(None), Permission.NO_TRADE)

    def test_setup_respects_permission(self):
        self.assertEqual(setup_state(Permission.SHORT_ONLY, short_setup=True), Setup.SHORT_ENTRY_SETUP)
        self.assertEqual(setup_state(Permission.SHORT_ONLY, long_setup=True), Setup.NONE)
        self.assertEqual(setup_state(Permission.NO_TRADE, short_setup=True), Setup.NONE)

    def test_signal_requires_gates(self):
        self.assertEqual(signal_state(Setup.SHORT_ENTRY_SETUP, risk_ok=False, model_ok=True), Signal.NO_SIGNAL)
        self.assertEqual(signal_state(Setup.SHORT_ENTRY_SETUP, risk_ok=True, model_ok=False), Signal.NO_SIGNAL)
        self.assertEqual(signal_state(Setup.SHORT_ENTRY_SETUP, risk_ok=True, model_ok=True), Signal.SHORT_ENTRY_SIGNAL)
        self.assertEqual(signal_state(Setup.NONE, risk_ok=True, model_ok=True), Signal.NO_SIGNAL)

    def test_day22_canonical_state(self):
        s = grammar_state(trend_4h="down", module=Module.SCALP_15M,
                          long_setup=False, short_setup=False, risk_ok=False, model_ok=False, position="FLAT")
        self.assertEqual(s["permission"], "SHORT_ONLY")
        self.assertEqual(s["setup"], "NONE")
        self.assertEqual(s["signal"], "NO_SIGNAL")
        self.assertEqual(s["intent"], "NO_ORDER")

    def test_hold_existing(self):
        s = grammar_state(trend_4h="down", module=Module.SWING_4H, position="SHORT",
                          short_setup=False)
        self.assertEqual(s["intent"], "HOLD")


if __name__ == "__main__":
    unittest.main()

import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from emergenzix_api.model_brake import evaluate_entry_model_brake, evaluate_model_brake  # noqa: E402


class ModelBrakeTests(unittest.TestCase):
    def test_exit_closes(self):
        out = evaluate_model_brake("EXIT", 0.8)
        self.assertTrue(out["applied"])
        self.assertEqual(out["reduce_fraction"], 1.0)

    def test_reduce_half_once(self):
        out = evaluate_model_brake("REDUCE", 0.8)
        self.assertEqual(out["reduce_fraction"], 0.5)
        again = evaluate_model_brake("REDUCE", 0.8, already_reduced=True)
        self.assertFalse(again["applied"])
        self.assertEqual(again["reduce_fraction"], 0.0)

    def test_low_confidence_no_action(self):
        out = evaluate_model_brake("EXIT", 0.5)
        self.assertFalse(out["applied"])
        self.assertEqual(out["reduce_fraction"], 0.0)

    def test_hold_enter_add_cannot_reduce(self):
        for a in ("HOLD", "ENTER_SHORT", "ENTER_LONG", "ADD"):
            out = evaluate_model_brake(a, 1.0)
            self.assertFalse(out["applied"])
            self.assertEqual(out["reduce_fraction"], 0.0)

    def test_high_risk_blocks_adds_without_close(self):
        out = evaluate_model_brake("HIGH_RISK", 0.8)
        self.assertTrue(out["block_adds"])
        self.assertEqual(out["reduce_fraction"], 0.0)

    def test_entry_exit_blocks_entry(self):
        out = evaluate_entry_model_brake("EXIT", 0.8)
        self.assertFalse(out["allow_entry"])
        self.assertEqual(out["risk_fraction"], 0.0)
        self.assertTrue(out["applied"])

    def test_entry_high_risk_blocks_entry(self):
        out = evaluate_entry_model_brake("HIGH_RISK", 0.8)
        self.assertFalse(out["allow_entry"])

    def test_entry_reduce_halves_risk(self):
        out = evaluate_entry_model_brake("REDUCE", 0.8)
        self.assertTrue(out["allow_entry"])
        self.assertEqual(out["risk_fraction"], 0.5)

    def test_entry_hold_or_enter_cannot_authorize(self):
        for a in ("HOLD", "ENTER_SHORT", "ENTER_LONG", "ADD"):
            out = evaluate_entry_model_brake(a, 1.0)
            self.assertTrue(out["allow_entry"])
            self.assertEqual(out["risk_fraction"], 1.0)
            self.assertFalse(out["applied"])

    def test_entry_low_confidence_no_brake(self):
        out = evaluate_entry_model_brake("EXIT", 0.5)
        self.assertTrue(out["allow_entry"])
        self.assertEqual(out["risk_fraction"], 1.0)
        self.assertFalse(out["applied"])


if __name__ == "__main__":
    unittest.main()

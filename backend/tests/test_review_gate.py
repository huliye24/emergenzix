import json
import sys
import tempfile
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from emx_kernel.review_gate import (  # noqa: E402
    evaluate_review_file, evaluate_review_gate,
)
from emergenzix_api.model_brake import evaluate_entry_model_brake  # noqa: E402


def report(stance):
    return {"valid": True, "advisory_only": True, "final_risk_stance": stance}


class ReviewGateTests(unittest.TestCase):
    def test_normal_no_brake(self):
        r = evaluate_review_gate(report("NORMAL"))
        self.assertTrue(r.allow_new_entries)
        self.assertEqual(r.risk_fraction, 1.0)
        self.assertIsNone(r.model_action)

    def test_reduce_halves(self):
        r = evaluate_review_gate(report("REDUCE"))
        self.assertTrue(r.allow_new_entries)
        self.assertEqual(r.risk_fraction, 0.5)
        self.assertEqual(r.model_action, "REDUCE")

    def test_block_denies(self):
        r = evaluate_review_gate(report("BLOCK"))
        self.assertFalse(r.allow_new_entries)
        self.assertEqual(r.model_action, "HIGH_RISK")

    def test_missing_invalid_fail_closed(self):
        for rep in (None, {"valid": False, "final_risk_stance": "NORMAL"},
                    {"valid": True, "advisory_only": False, "final_risk_stance": "NORMAL"},
                    {"valid": True, "advisory_only": True, "final_risk_stance": "???"}):
            r = evaluate_review_gate(rep)
            self.assertFalse(r.allow_new_entries)
            self.assertEqual(r.risk_fraction, 0.0)
            self.assertEqual(r.model_action, "HIGH_RISK")

    def test_gate_maps_to_entry_model_brake(self):
        for stance, allow, frac in (("NORMAL", True, 1.0), ("REDUCE", True, 0.5), ("BLOCK", False, 0.0)):
            g = evaluate_review_gate(report(stance))
            b = evaluate_entry_model_brake(g.model_action, g.model_confidence)
            self.assertEqual(b["allow_entry"], allow, stance)
            self.assertEqual(b["risk_fraction"], frac, stance)

    def test_file_roundtrip(self):
        with tempfile.TemporaryDirectory() as d:
            p = Path(d) / "review.json"
            p.write_text(json.dumps(report("REDUCE")), encoding="utf-8")
            r = evaluate_review_file(p)
            self.assertEqual(r.stance, "REDUCE")
            self.assertEqual(r.risk_fraction, 0.5)
        self.assertFalse(evaluate_review_file(None).allow_new_entries)


if __name__ == "__main__":
    unittest.main()

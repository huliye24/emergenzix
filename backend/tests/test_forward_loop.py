import json
import sys
import tempfile
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from emx_kernel.forward import latest_review_gate, next_4h_boundary  # noqa: E402


class ForwardLoopTests(unittest.TestCase):
    def test_boundary(self):
        h4 = 4 * 3600 * 1000
        self.assertEqual(next_4h_boundary(0), h4)
        self.assertEqual(next_4h_boundary(h4 - 1), h4)
        self.assertEqual(next_4h_boundary(h4), 2 * h4)

    def test_latest_valid_review_used(self):
        with tempfile.TemporaryDirectory() as d:
            p = Path(d) / "watch.jsonl"
            p.write_text("\n".join([
                json.dumps({"event": "FORWARD_DEEP_REVIEW", "review": {
                    "valid": True, "advisory_only": True, "final_risk_stance": "NORMAL"}}),
                json.dumps({"event": "WATCH_ERROR"}),
                json.dumps({"event": "FORWARD_DEEP_REVIEW", "review": {
                    "valid": True, "advisory_only": True, "final_risk_stance": "REDUCE"}}),
            ]) + "\n", encoding="utf-8")
            g = latest_review_gate(p)
            self.assertTrue(g.valid)
            self.assertEqual(g.stance, "REDUCE")
            self.assertEqual(g.risk_fraction, 0.5)

    def test_missing_or_invalid_review_fails_closed(self):
        with tempfile.TemporaryDirectory() as d:
            p = Path(d) / "watch.jsonl"
            p.write_text(json.dumps({"event": "FORWARD_DEEP_REVIEW", "review": {"valid": False}}) + "\n",
                         encoding="utf-8")
            g = latest_review_gate(p)
            self.assertFalse(g.allow_new_entries)
            self.assertEqual(g.model_action, "HIGH_RISK")


if __name__ == "__main__":
    unittest.main()

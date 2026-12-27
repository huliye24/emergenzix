import json
import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
import publish_gate as pg


def asset(**overrides):
    base = {
        "asset_id": "a1", "rights_status": "verified", "license": "open",
        "contains_pii": False, "synthetic": False, "derivative_allowed": True,
        "public_sample_allowed": True,
    }
    base.update(overrides)
    return base


class TestPublishGate(unittest.TestCase):
    def test_public_requires_approval_and_rights(self):
        self.assertEqual(pg.evaluate_publish(asset(), "public_sample").status, "HOLD")
        self.assertEqual(pg.evaluate_publish(asset(), "public_sample", approval_id="owner-1").status, "ALLOW")
        d = pg.evaluate_publish(asset(rights_status="unknown"), "public_sample", approval_id="owner-1")
        self.assertEqual(d.status, "HOLD")
        self.assertIn("rights_unknown", d.reasons)

    def test_private_internal_and_derivative_boundaries(self):
        self.assertEqual(pg.evaluate_publish(asset(rights_status="verified"), "private_master").status, "ALLOW")
        self.assertEqual(pg.evaluate_publish(asset(rights_status="unknown"), "internal_research").status, "HOLD")
        d = pg.evaluate_publish(asset(derivative_allowed=False), "licensable_derivative", approval_id="owner-1")
        self.assertEqual(d.status, "HOLD")
        self.assertIn("derivative_not_allowed", d.reasons)

    def test_pii_denied_and_unknown_scope(self):
        self.assertEqual(pg.evaluate_publish(asset(contains_pii=True), "internal_research").status, "DENY")
        self.assertEqual(pg.evaluate_publish(asset(), "world").status, "DENY")

    def test_rights_template_is_json_serializable(self):
        template = pg.rights_template("a1")
        self.assertEqual(template["contains_pii"], "UNKNOWN")
        json.dumps(template)


if __name__ == "__main__":
    unittest.main()

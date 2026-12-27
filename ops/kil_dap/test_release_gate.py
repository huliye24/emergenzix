import copy
import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
import release_gate as rg


def record(rid="r1", **overrides):
    base = {
        "id": rid, "content_hash": "a" * 64, "grade": "A",
        "point_in_time_verified": True, "leakage_flag": False,
        "evaluation_isolated": True, "rights_verified": True,
        "claimed_independent": True, "independent_receipt": "receipt-1",
    }
    base.update(overrides)
    return base


def batch(**overrides):
    base = {"batch_id": "b1", "version": "v1", "rights": {"status": "permitted"},
            "records": [record("r1"), record("r2")]}
    base.update(overrides)
    return base


class TestReleaseGate(unittest.TestCase):
    def test_pass_and_deterministic_manifest(self):
        b = batch()
        before = copy.deepcopy(b)
        d = rg.evaluate_release(b)
        self.assertEqual(d.status, "PASS")
        self.assertEqual(d.accepted_ids, ("r1", "r2"))
        self.assertEqual(b, before)
        m = rg.build_manifest(b, d)
        self.assertEqual(m["version"], "v1")
        self.assertEqual(m["decision"]["accepted_ids"], ["r1", "r2"])
        self.assertEqual(m["batch_hash"], rg.build_manifest(b, d)["batch_hash"])

    def test_forged_evidence_and_leakage_rejected(self):
        forged = batch(records=[record("r1", independent_receipt="")])
        self.assertEqual(rg.evaluate_release(forged).status, "REJECT")
        leak = batch(records=[record("r1", leakage_flag=True)])
        d = rg.evaluate_release(leak)
        self.assertEqual(d.status, "REJECT")
        self.assertIn("leakage_detected:r1", d.reasons)

    def test_rights_hold_and_duplicate_reject(self):
        held = batch(rights={"status": "unknown"})
        self.assertEqual(rg.evaluate_release(held).status, "HOLD")
        dup = batch(records=[record("r1"), record("r1")])
        self.assertEqual(rg.evaluate_release(dup).status, "REJECT")

    def test_rollback_and_unknown_target(self):
        m1 = rg.build_manifest(batch(version="v1"), rg.evaluate_release(batch(version="v1")))
        m2 = rg.build_manifest(batch(version="v2"), rg.evaluate_release(batch(version="v2")))
        self.assertEqual(rg.rollback([m1, m2], "v2")["version"], "v1")
        with self.assertRaises(ValueError):
            rg.rollback([m1], "v1")
        with self.assertRaises(ValueError):
            rg.rollback([m1, m2], "v9")


if __name__ == "__main__":
    unittest.main()

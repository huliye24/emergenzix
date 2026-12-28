import copy
import sys
import tempfile
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
import release_gate as rg


def record(rid="r1", **overrides):
    second = rid == "r2"
    base = {
        "id": rid, "content_hash": ("b" if second else "a") * 64, "grade": "S",
        "point_in_time_verified": True, "leakage_flag": False,
        "evaluation_isolated": True, "rights_verified": True,
        "claimed_independent": True, "independent_receipt": ("d" if second else "c") * 64,
    }
    base.update(overrides)
    return base


def batch(**overrides):
    base = {"batch_id": "b1", "version": "v1", "rights": {"status": "permitted"},
            "records": [record("r1"), record("r2")]}
    base.update(overrides)
    return base


def index(b):
    # Synthetic fixture for a distinct independently verified external index.
    return {r["independent_receipt"]: rg.receipt_binding(b, r) for r in b["records"]}


def evaluate(b):
    return rg.evaluate_release(b, index(b))


def manifest(b):
    return rg.build_manifest(b, evaluate(b), index(b))


class TestReleaseGate(unittest.TestCase):
    def test_pass_and_deterministic_manifest(self):
        b = batch()
        before = copy.deepcopy(b)
        d = evaluate(b)
        self.assertEqual(d.status, "PASS")
        self.assertEqual(d.accepted_ids, ("r1", "r2"))
        self.assertEqual(b, before)
        m = manifest(b)
        self.assertEqual(m["version"], "v1")
        self.assertEqual(m["decision"]["accepted_ids"], ["r1", "r2"])
        self.assertEqual(m, manifest(b))
        self.assertEqual(m["batch_hash"], d.batch_hash)

    def test_forged_evidence_and_leakage_rejected(self):
        b = batch()
        self.assertEqual(rg.evaluate_release(b).status, "REJECT")
        self.assertEqual(rg.evaluate_release(b, {"c"*64: {"status": "VERIFIED"}}).status, "REJECT")
        forged = batch(records=[record("r1", independent_receipt="")])
        self.assertEqual(evaluate(forged).status, "REJECT")
        leak = batch(records=[record("r1", leakage_flag=True)])
        d = evaluate(leak)
        self.assertEqual(d.status, "REJECT")
        self.assertIn("leakage_detected:record[0]", d.reasons)
        original = index(b)
        for k, v in (("version", "v2"), ("batch_id", "different")):
            amended = dict(b, **{k: v})
            self.assertEqual(rg.evaluate_release(amended, original).status, "REJECT")
        amended = copy.deepcopy(b)
        amended["records"][0]["content_hash"] = "f" * 64
        self.assertEqual(rg.evaluate_release(amended, original).status, "REJECT")

    def test_rights_hold_and_duplicate_reject(self):
        held = batch(rights={"status": "unknown"})
        self.assertEqual(evaluate(held).status, "HOLD")
        self.assertEqual(evaluate(batch(rights={"status": "denied"})).status,"REJECT")
        dup = batch(records=[record("r1"), record("r1")])
        self.assertEqual(evaluate(dup).status, "REJECT")
        for r in (record("r2", content_hash="a"*64),
                  record("r2", independent_receipt="c"*64)):
            d = evaluate(batch(records=[record(), r]))
            self.assertEqual(d.status, "REJECT")
            self.assertTrue(any(x.startswith("duplicate_") for x in d.reasons))
        self.assertEqual(evaluate(batch(rights={"status":"unknown"},records=[record(leakage_flag=True)])).status,"REJECT")

    def test_empty_and_non_golden_reject(self):
        self.assertEqual(evaluate(batch(records=[])).status,"REJECT")
        for grade in ("A","B","C","D","UNKNOWN",None,{},[]):
            with self.subTest(grade=grade):
                self.assertEqual(evaluate(batch(records=[record(grade=grade)])).status,"REJECT")

    def test_strict_boolean_flags(self):
        for flag in ("point_in_time_verified", "evaluation_isolated", "rights_verified",
                     "claimed_independent", "leakage_flag"):
            for val in (1, 0, "true", "false", None, {}):
                with self.subTest(flag=flag,val=val):
                    self.assertEqual(evaluate(batch(records=[record(**{flag:val})])).status,"REJECT")

    def test_manifest_binds_exact_decision(self):
        b = batch()
        d = evaluate(b)
        for other in (batch(batch_id="b2"), batch(version="v2")):
            with self.assertRaises(ValueError):
                rg.build_manifest(other, d, index(other))
        with self.assertRaises(ValueError):
            rg.build_manifest(b, rg.GateDecision("PASS","v1",(),("r999",)), index(b))
        with self.assertRaises(ValueError):
            rg.build_manifest(b,d)

    def test_rollback_and_unknown_target(self):
        m1 = manifest(batch(version="v1"))
        m2 = manifest(batch(version="v2", previous_version="v1",
                            previous_manifest_hash=m1["manifest_hash"]))
        m3 = manifest(batch(version="v3", previous_version="v2",
                            previous_manifest_hash=m2["manifest_hash"]))
        self.assertEqual(rg.rollback([m1,m2,m3],"v3"),m2)
        invalid = ([m1], [m1,m3], [m2,m1], [m1,m2,m2], [m1,dict(m2,status="REJECT")])
        for chain in invalid:
            with self.assertRaises(ValueError):
                rg.rollback(chain,"v2")
        with self.assertRaises(ValueError):
            rg.rollback([m1,m2],"v9")
        with self.assertRaises(ValueError):
            rg.rollback([m1,m2],"v1")
        wrong = manifest(batch(version="v2", previous_version="v1",previous_manifest_hash="f"*64))
        with self.assertRaises(ValueError):
            rg.rollback([m1,wrong],"v2")
        returned = rg.rollback([m1,m2],"v2")
        returned["decision"]["reasons"].append("changed")
        self.assertEqual(m1["decision"]["reasons"],[])

    def test_archive_schema_and_opaque_ids(self):
        b = batch(records=[record("private arbitrary text",leakage_flag=True)])
        d = evaluate(b)
        self.assertEqual(d.status,"REJECT")
        self.assertFalse(any("private arbitrary text" in x for x in d.reasons))
        for bad in ("x"*129, "a/b", "a\n", " leading", ""):
            self.assertEqual(evaluate(batch(records=[record(bad)])).status,"REJECT")
        m = manifest(batch())
        variants = [
            {"decision": {}},
            {"decision": {"accepted_ids": [], "reasons": []}},
            {"decision": {"accepted_ids": ["r1","r1"], "reasons": []}},
            {"decision": {"accepted_ids": ["r1"], "reasons": ["rights_not_verified"]}},
            {"decision": {"accepted_ids": ["a\n"], "reasons": []}},
            {"decision": {"accepted_ids": ["r1"], "reasons": [], "private": "unknown"}},
            {"extra": "unknown"},
            {"rollback": {"previous_version": "NONE", "previous_manifest_hash": None, "extra": "unknown"}},
        ]
        for patch in variants:
            forged = dict(m, **patch)
            forged["manifest_hash"] = rg._sha({k:v for k,v in forged.items() if k!="manifest_hash"})
            child = manifest(batch(version="v2",previous_version="v1",previous_manifest_hash=forged["manifest_hash"]))
            with self.subTest(patch=patch), self.assertRaises(ValueError):
                rg.rollback([forged,child],"v2")
        malformed = dict(m,status="HOLD")
        malformed["manifest_hash"] = rg._sha({k:v for k,v in malformed.items() if k!="manifest_hash"})
        with tempfile.TemporaryDirectory() as folder:
            with self.assertRaises(ValueError):
                rg.write_manifest(Path(folder)/"bad.json", malformed)

    def test_immutable_write(self):
        with tempfile.TemporaryDirectory() as d:
            path=Path(d)/"manifest.json"
            m = manifest(batch())
            rg.write_manifest(path,m)
            saved = path.read_bytes()
            with self.assertRaises(FileExistsError):
                rg.write_manifest(path,m)
            self.assertEqual(path.read_bytes(),saved)


if __name__ == "__main__":
    unittest.main()

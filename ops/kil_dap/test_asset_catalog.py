import copy
import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
import asset_catalog as ac


class TestAssetCatalog(unittest.TestCase):
    def test_unknown_fields_and_determinism(self):
        rows = [
            {"asset_id": "b", "source": "public", "content_hash": "0" * 64},
            {"asset_id": "a", "source": "", "dependencies": ["z", "a"], "unknown_extra": "x"},
        ]
        before = copy.deepcopy(rows)
        cat = ac.build_catalog(rows)
        self.assertEqual(rows, before)
        self.assertEqual([a["asset_id"] for a in cat["assets"]], ["a", "b"])
        a = cat["assets"][0]
        self.assertEqual(a["rights"], ac.UNKNOWN)
        self.assertEqual(a["dependencies"], ["a", "z"])
        self.assertEqual(cat["privacy"], "sanitized_metadata_only")

    def test_duplicate_and_invalid_hash_rejected(self):
        with self.assertRaises(ValueError):
            ac.build_catalog([{"asset_id": "a"}, {"asset_id": "a"}])
        with self.assertRaises(ValueError):
            ac.build_catalog([{"asset_id": "a", "content_hash": "bad"}])
        with self.assertRaises(ValueError):
            ac.build_catalog([{"asset_id": "a", "api_key": "x"}])

    def test_cross_version_read_and_unknown_version(self):
        cat = ac.build_catalog([{"asset_id": "a", "substitutability": "replaceable"}])
        loaded = ac.load_catalog(cat)
        self.assertEqual(loaded, cat)
        old = ac.load_catalog(cat, supported_versions={"kil-dap-asset-catalog.v0"})
        self.assertEqual(old["assets"][0]["asset_id"], "a")
        with self.assertRaises(ValueError):
            ac.load_catalog({**cat, "schema_version": "v99"})
        audit = ac.audit_substitutability(cat)
        self.assertEqual(audit["replaceable"], ["a"])
        self.assertEqual(audit["unknown"], [])

    def test_unknown_substitutability_preserved(self):
        cat = ac.build_catalog([{"asset_id": "u"}])
        self.assertEqual(ac.audit_substitutability(cat)["unknown"], ["u"])


if __name__ == "__main__":
    unittest.main()

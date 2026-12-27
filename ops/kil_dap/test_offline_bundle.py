import json
import shutil
import sys
import tempfile
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
import offline_bundle as ob


class TestOfflineBundle(unittest.TestCase):
    def test_deterministic_bundle_split_and_restore(self):
        files = {"a.txt": b"alpha", "dir/b.bin": bytes(range(32))}
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            m1 = ob.build_bundle(files, root / "one", volume_bytes=40)
            m2 = ob.build_bundle(files, root / "two", volume_bytes=40)
            self.assertEqual(m1["content_sha256"], m2["content_sha256"])
            self.assertGreater(len(m1["volumes"]), 1)
            restored = ob.restore_bundle(root / "one/asset-bundle.manifest.json", root / "restored")
            self.assertEqual(restored, files)
            self.assertEqual((root / "restored/a.txt").read_bytes(), b"alpha")

    def test_tampered_volume_rejected(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            manifest = ob.build_bundle({"a": b"x"}, root / "bundle")
            part = root / "bundle" / manifest["volumes"][0]["name"]
            part.write_bytes(b"tampered")
            with self.assertRaises(ValueError):
                ob.restore_bundle(root / "bundle/asset-bundle.manifest.json", root / "out")

    def test_tampered_manifest_rejected(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            ob.build_bundle({"a": b"x"}, root / "bundle")
            mp = root / "bundle/asset-bundle.manifest.json"
            m = json.loads(mp.read_text())
            m["size"] = 1
            mp.write_text(json.dumps(m))
            with self.assertRaises(ValueError):
                ob.restore_bundle(mp, root / "out")

    @unittest.skipUnless(shutil.which("openssl"), "openssl not available")
    def test_encrypted_roundtrip_and_wrong_passphrase(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            ob.build_bundle({"secret.txt": b"payload"}, root / "bundle", passphrase="correct")
            manifest = root / "bundle/asset-bundle.manifest.json"
            m = json.loads(manifest.read_text())
            self.assertTrue(m["encrypted"])
            self.assertNotIn("correct", manifest.read_text())
            restored = ob.restore_bundle(manifest, root / "out", passphrase="correct")
            self.assertEqual(restored["secret.txt"], b"payload")
            with self.assertRaises(ValueError):
                ob.restore_bundle(manifest, root / "bad", passphrase="wrong")


if __name__ == "__main__":
    unittest.main()

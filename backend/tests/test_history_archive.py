import json
import sys
import tempfile
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from emergenzix_api.history_archive import archive_event, sha256_file  # noqa: E402


class HistoryArchiveTests(unittest.TestCase):
    def test_snapshot_and_event(self):
        with tempfile.TemporaryDirectory() as d:
            root = Path(d)
            (root / "outputs").mkdir()
            (root / "docs").mkdir()
            (root / "outputs" / "paper-account-btc-1117.json").write_text('{"paper_equity":1000}', encoding="utf-8")
            (root / "outputs" / "day-30.json").write_text('{"ok":true}', encoding="utf-8")
            (root / "docs" / "manager-test.md").write_text("# test", encoding="utf-8")
            m = archive_event(root, label="test", summary="unit test", patterns=["outputs/*.json", "docs/*.md"])
            self.assertEqual(len(m["files"]), 3)
            self.assertTrue((root / m["snapshot"]).exists())
            self.assertEqual(json.loads((root / m["snapshot"] / "outputs" / "paper-account-btc-1117.json").read_text())["paper_equity"], 1000)
            lines = (root / "archive" / "events.jsonl").read_text(encoding="utf-8").strip().splitlines()
            self.assertEqual(len(lines), 1)
            self.assertEqual(json.loads(lines[0])["event"], "test")
            self.assertEqual(sha256_file(root / "outputs" / "day-30.json"), m["files"][1]["sha256"] if m["files"][1]["path"].endswith("day-30.json") else m["files"][0]["sha256"])


if __name__ == "__main__":
    unittest.main()

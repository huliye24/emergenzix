import json
import tempfile
import unittest
from pathlib import Path

from feedback import ingest_feedback

PASS = {"task_id": "T1", "run_id": "r1", "commit": "abc", "status": "passed", "commands": []}
FAIL = {
    "task_id": "T2",
    "run_id": "r2",
    "commit": "def",
    "status": "failed",
    "commands": [{"command": "go test ./...", "exit_code": 1, "stderr": "failure"}],
}


class FeedbackTests(unittest.TestCase):
    def test_passed_marks_accepted(self) -> None:
        with tempfile.TemporaryDirectory() as td:
            rec = ingest_feedback(PASS, td)
            self.assertEqual(rec["state"], "accepted")
            self.assertTrue((Path(td) / "T1-accepted.json").is_file())

    def test_failed_creates_fix_task(self) -> None:
        with tempfile.TemporaryDirectory() as td:
            rec = ingest_feedback(FAIL, td)
            self.assertEqual(rec["state"], "fix_required")
            path = Path(rec["fix_task"])
            self.assertTrue(path.is_file())
            self.assertIn("go test ./...", path.read_text(encoding="utf-8"))

    def test_attempt_cap_blocks(self) -> None:
        with tempfile.TemporaryDirectory() as td:
            first = ingest_feedback(FAIL, td, max_attempts=2)
            second = ingest_feedback({**FAIL, "fix_attempts": 1}, td, max_attempts=2)
            third = ingest_feedback({**FAIL, "fix_attempts": 2}, td, max_attempts=2)
            self.assertEqual(first["state"], "fix_required")
            self.assertEqual(second["state"], "fix_required")
            self.assertEqual(third["state"], "blocked")

    def test_missing_task_id_rejected(self) -> None:
        with tempfile.TemporaryDirectory() as td:
            with self.assertRaises(ValueError):
                ingest_feedback({"status": "passed"}, td)


if __name__ == "__main__":
    unittest.main()

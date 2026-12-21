import json
import tempfile
import unittest
from datetime import UTC, datetime, timedelta
from pathlib import Path

from incident_drill import (
    check_cpu,
    check_disk,
    check_heartbeat,
    check_process_crash,
    check_stale_task,
)


class DrillTests(unittest.TestCase):
    def test_heartbeat_missing_and_stale(self) -> None:
        with tempfile.TemporaryDirectory() as td:
            p = Path(td) / "heartbeat.json"
            now = datetime(2026, 1, 1, tzinfo=UTC)
            self.assertFalse(check_heartbeat(p, now, 30)["ok"])
            p.write_text(json.dumps({"timestamp": (now - timedelta(seconds=60)).isoformat()}))
            self.assertEqual(check_heartbeat(p, now, 30)["reason"], "heartbeat_stale")
            p.write_text(json.dumps({"timestamp": now.isoformat()}))
            self.assertTrue(check_heartbeat(p, now, 30)["ok"])

    def test_disk_and_cpu_thresholds(self) -> None:
        self.assertFalse(check_disk("/", 10**30)["ok"])
        self.assertFalse(check_cpu(20.0, 16.0)["ok"])
        self.assertTrue(check_cpu(1.0, 16.0)["ok"])

    def test_stale_task(self) -> None:
        with tempfile.TemporaryDirectory() as td:
            p = Path(td) / "task-state.json"
            now = datetime(2026, 1, 1, tzinfo=UTC)
            p.write_text(json.dumps({"state": "running", "timestamp": (now - timedelta(seconds=60)).isoformat()}))
            self.assertEqual(check_stale_task(p, now, 30)["reason"], "stale_running_task")
            p.write_text(json.dumps({"state": "finished", "timestamp": (now - timedelta(seconds=60)).isoformat()}))
            self.assertTrue(check_stale_task(p, now, 30)["ok"])

    def test_process_crash_detection(self) -> None:
        self.assertTrue(check_process_crash(["python3", "-c", "pass"])["ok"])
        self.assertFalse(check_process_crash(["python3", "-c", "raise SystemExit(2)"])["ok"])


if __name__ == "__main__":
    unittest.main()

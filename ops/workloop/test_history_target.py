"""Offline synthetic contract tests. No service invocation or credentials."""
import json
from pathlib import Path
import subprocess
import tempfile
import unittest

import workloop as w


class HistoryTarget(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.root = Path(tmp.name)
        self.module = self.root / "platform/history-worker"
        self.module.mkdir(parents=True)
        (self.module / "go.mod").write_text("module example.org/history\n\ngo 1.22\n")
        (self.module / "main.go").write_text("package main\nfunc main() {}\n")
        self.test = self.module / "main_test.go"
        self.test.write_text('package main\nimport "testing"\nfunc TestFixture(t *testing.T){ main() }\n')
        self.ref = dict(task_id="T131.2", run_id="T131.2-20261225T000000Z-abcdef12",
                        claim_id="claim-123456789abc", status="passed", commit="a"*40,
                        tested_tree="b"*40, archive_sha256="c"*64)
        self.receipt = self.root / (self.ref["run_id"] + ".json")

    def run_plan(self):
        rows = [{"command": c, "stdout": "", "exit_code": 0} for c in w.CORE_PLAN]
        for cmd in w.HISTORY_PLAN:
            result = subprocess.run(["sh", "-c", cmd], cwd=self.root, capture_output=True,
                                    text=True, timeout=90)
            rows.append(dict(command=cmd, exit_code=result.returncode, stdout=result.stdout))
        return rows

    def check(self, rows):
        self.receipt.write_text(json.dumps(dict(self.ref, commands=rows)))
        return w.history_receipt(self.root, "T131.2", self.ref)

    def test_fixed_plan(self):
        self.assertEqual(w.ktb_plan("T900.7", ["platform/core/x.go"]), w.CORE_PLAN)
        self.assertEqual(w.ktb_plan("T131.2", []), w.CORE_PLAN + w.HISTORY_PLAN)
        self.assertEqual(w.ktb_plan("T132.1", ["platform/history-worker/x.go"]),
                         w.CORE_PLAN + w.HISTORY_PLAN)

    def test_build_and_receipt(self):
        self.assertFalse(w.history_receipt(self.root, "T131.2", self.ref))
        rows = self.run_plan()
        self.assertTrue(self.check(rows), rows)
        self.assertFalse(w.history_receipt(self.root, "T131.2", dict(self.ref, tested_tree="d"*40)))
        self.assertFalse(self.check(rows[:-1]))
        self.assertFalse(self.check(rows[:2]))
        self.assertFalse(self.check(rows[:-1] + [dict(rows[-1], stdout="")]))
        self.assertFalse(self.check(rows[:-2] + [dict(rows[-2], exit_code=1), rows[-1]]))

    def test_missing_module(self):
        self.module.rename(self.root / "absent")
        rows = self.run_plan()
        self.assertTrue(all(row["exit_code"] != 0 for row in rows[-3:]))
        self.assertFalse(self.check(rows))

    def test_skipped_is_not_a_pass(self):
        self.test.write_text('package main\nimport "testing"\nfunc TestFixture(t *testing.T){ t.Skip() }\n')
        rows = self.run_plan()
        self.assertEqual(rows[2]["exit_code"], 0)
        self.assertFalse(self.check(rows))

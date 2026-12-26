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

    def test_non_executable_and_empty_tests(self):
        self.test.unlink()
        self.assertFalse(self.check(self.run_plan()))
        (self.module / "main.go").write_text("package library\nfunc F() {}\n")
        self.test.write_text('package library\nimport "testing"\nfunc TestF(t *testing.T){ F() }\n')
        rows = self.run_plan()
        self.assertNotEqual(rows[-1]["exit_code"], 0)
        self.assertFalse(self.check(rows))

    def test_corrupt_receipts(self):
        rows = self.run_plan()
        self.assertTrue(self.check(rows))
        for field in ("claim_id", "commit", "archive_sha256", "tested_tree", "status"):
            with self.subTest(field=field):
                changed = {**self.ref, field: "invalid"}
                self.assertFalse(w.history_receipt(self.root, "T131.2", changed))
                self.receipt.write_text(json.dumps(dict(changed, commands=rows)))
                self.assertFalse(w.history_receipt(self.root, "T131.2", changed))
                self.receipt.write_text(json.dumps(dict(self.ref, commands=rows)))
        for bad in ("[]", "{", "null", "{}", " " * 300001):
            self.receipt.write_text(bad)
            self.assertFalse(w.history_receipt(self.root, "T131.2", self.ref))
        for i, replacements in [(2, {"truncated": True}), (2, {"exit_code": False}),
                                (2, {"stdout": rows[2]["stdout"] + "{"}),
                                (2, {"stdout": rows[2]["stdout"] * 2}),
                                (4, {"stdout": "0"*64 + "  /tmp/emx-history"}),
                                (4, {"command": "go build ."})]:
            bad = rows.copy()
            bad[i] = dict(rows[i], **replacements)
            self.assertFalse(self.check(bad))

    def test_unfinished_or_unordered_tests(self):
        def stream(*actions):
            return "\n".join(json.dumps(dict(Package="p", Action=a, Test=t))
                             for a, t in actions)
        start, end = ("start", None), ("pass", None)
        run, passed = ("run", "TestA"), ("pass", "TestA")
        valid = stream(start, run, passed, end)
        self.assertTrue(w.history_events(valid))
        for events in [(start, end), (start, passed, run, end), (run, passed, end),
                       (start, run, passed), (start, run, run, passed, end),
                       (start, run, ("skip", "TestA"), end), (start, run, passed, passed, end)]:
            self.assertFalse(w.history_events(stream(*events)))
        empty = stream(start, end).replace('"p"', '"other"')
        self.assertFalse(w.history_events(valid + "\n" + empty))

    def test_task_boundaries(self):
        for task in ("T131.1", "T131.11", "T131.21", "T900.1"):
            self.assertEqual(w.ktb_plan(task, ["platform/history-worker-old/x.go"]), w.CORE_PLAN)
        for i in range(2, 11):
            self.assertEqual(w.ktb_plan("T131." + str(i), []), w.CORE_PLAN + w.HISTORY_PLAN)

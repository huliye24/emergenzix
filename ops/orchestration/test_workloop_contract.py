"""Unit regression tests for the auto_claim -> workloop -> KTB contract.

No subprocess, network, model, KTB SSH, or credential access is used.
The fake artifacts below exercise only the pure contract/evidence paths.
"""
from __future__ import annotations

import json
import os
import sys
import tempfile
import unittest
from datetime import UTC, datetime, timedelta
from pathlib import Path
from unittest.mock import patch

sys.path.insert(0, str(Path(__file__).resolve().parent))
sys.path.insert(0, str(Path(__file__).resolve().parent.parent / "workloop"))

import auto_claim
import github_issue_sync as sync
import issue_evidence
import workloop


class WorkloopCLITest(unittest.TestCase):
    def test_auto_claim_command_is_supported(self):
        cmd = auto_claim.workloop_command(Path('/tmp/T900.123.md'), Path('/tmp/v1-t900.123'),
            'claim-012345abcdef', 'c'*40, ['platform/core/strategy/a.go'])
        self.assertIn('--ktb-tests', cmd)
        args = workloop.build_parser().parse_args(cmd[2:])
        self.assertTrue(args.ktb_tests)
        self.assertEqual(args.ktb_file, ['platform/core/strategy/a.go'])
        self.assertEqual(args.ktb_base, 'c'*40)
        self.assertEqual(args.ktb_claim, 'claim-012345abcdef')
        self.assertEqual(args.mode, 'direct')
        self.assertEqual(args.max_attempts, 1)

    def test_parser_mismatch_is_rejected(self):
        with self.assertRaises(SystemExit):
            workloop.build_parser().parse_args(['--task', '/tmp/a', '--worktree', '/tmp/w', '--unknown'])


class EvidenceContractTest(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory()
        self.addCleanup(self.temp.cleanup)
        self.work = Path(self.temp.name)
        self.run_id = '20261224T050000Z-deadbeef'
        self.rid = 'T900.123-20261224T050001Z-cafebabe'
        self.worktree = self.work / 'v1-t900.123'
        self.worktree.mkdir()
        self.claim_id = 'claim-012345abcdef'
        self.claimed_at = '2026-12-24T05:00:00+00:00'
        self.allowed = ['platform/core/strategy/a.go', 'platform/core/strategy/a_test.go']
        self.task = {
            'id': 'T900.123', 'claim_id': self.claim_id, 'claimed_at': self.claimed_at,
            'allowed_files': self.allowed, 'worktree': str(self.worktree),
        }
        self.run = self.work / 'runs' / self.run_id
        self.run.mkdir(parents=True)
        (self.work / 'reports' / 'ktb-issue').mkdir(parents=True)

    def art(self, *, changed=None, tested_tree='a' * 40, archive='b' * 64,
            commit='c' * 40, test_exit=0, vet_exit=0, ktb_status='passed',
            package_ok=1, test_stdout='ok github.com/huliye24/emergenzix/platform/core/strategy'):
        changed = self.allowed if changed is None else changed
        test_cmd = 'cd platform/core && go test -count=1 ./...'
        vet_cmd = 'cd platform/core && go vet ./...'
        ktb = {
            'task_id': 'T900.123', 'run_id': self.rid, 'commit': commit, 'claim_id': self.claim_id,
            'status': ktb_status, 'archive_sha256': archive, 'tested_tree': tested_tree,
            'changed_files': changed,
            'commands': [
                {'command': test_cmd, 'exit_code': test_exit, 'stdout': test_stdout, 'stderr': ''},
                {'command': vet_cmd, 'exit_code': vet_exit, 'stdout': '', 'stderr': ''},
            ],
            'created_at': '2026-12-24T05:00:20+00:00',
        }
        ref = {k: ktb[k] for k in ('run_id', 'commit', 'status', 'archive_sha256', 'tested_tree', 'claim_id')}
        tests = '$ KTB T900.123\nexit=%d\n%s\n' % (0 if ktb_status == 'passed' else 1, json.dumps(ref))
        result = {
            'status': 'ACCEPTED', 'run_id': self.run_id, 'worktree': str(self.worktree), 'last_tests': tests,
            'attempts': [{'attempt': 1, 'builder_exit': 0, 'changed': True, 'review_pass': True}],
        }
        (self.run / 'result.json').write_text(json.dumps(result))
        (self.run / 'attempt-1.tests.log').write_text(tests)
        (self.work / 'reports' / 'ktb-issue' / (self.rid + '.json')).write_text(json.dumps(ktb))
        return ktb

    def report(self, accepted=True):
        return {
            'task_id': 'T900.123',
            'claim': {'task_id': 'T900.123', 'claim_id': self.claim_id,
                      'claimed_at': self.claimed_at, 'worktree': str(self.worktree)},
            'started_at': '2026-12-24T05:00:00+00:00',
            'finished_at': '2026-12-24T05:00:30+00:00',
            'accepted': accepted, 'strict_claim': True,
            'output_tail': f'[x] done status=ACCEPTED artifacts=/data/kairos-lab/workloop/runs/{self.run_id} telegram=skipped\n',
        }

    def call(self, **kwargs):
        self.art(**kwargs)
        with patch.object(issue_evidence, 'Path', side_effect=lambda p: Path(str(p).replace('/data/kairos-lab/workloop/runs', str(self.work / 'runs')))):
            return issue_evidence.evidence(self.work, self.task, self.report())

    def test_clean_pass_binds_tree_and_scope(self):
        fields, _ = self.call()
        self.assertEqual(fields['tested_tree'], 'a' * 40)
        self.assertEqual(fields['changed_files'], sorted(self.allowed))
        self.assertEqual(fields['ktb_go_test_exit'], 0)
        self.assertEqual(fields['ktb_go_vet_exit'], 0)
        self.assertEqual(fields['ktb_package_counts']['ok'], 1)

    def test_missing_ktb_receipt_fails_closed(self):
        fields, _ = self.call()
        (self.work / 'reports' / 'ktb-issue' / (self.rid + '.json')).unlink()
        with patch.object(issue_evidence, 'Path', side_effect=lambda p: Path(str(p).replace('/data/kairos-lab/workloop/runs', str(self.work / 'runs')))):
            fields2, _ = issue_evidence.evidence(self.work, self.task, self.report())
        self.assertEqual(fields2, {})

    def test_wrong_tree_or_scope_violation_is_not_publishable(self):
        fields, _ = self.call(tested_tree='d' * 40)
        self.assertNotEqual(fields.get('tested_tree'), 'a' * 40)
        fields2, _ = self.call(changed=self.allowed + ['platform/core/strategy/outside.go'])
        self.assertEqual(fields2.get('changed_files'), None)

    def test_failed_test_or_vet_has_exit_codes(self):
        fields, _ = self.call(test_exit=1, vet_exit=1, ktb_status='failed')
        self.assertEqual(fields['ktb_go_test_exit'], 1)
        self.assertEqual(fields['ktb_go_vet_exit'], 1)


    def test_current_tree_is_authoritative(self):
        sys.path.insert(0, str(Path(__file__).resolve().parents[1] / "ktb"))
        self.addCleanup(sys.path.pop, 0)
        import ktb_runner
        good, _ = self.call()
        with patch.object(ktb_runner, "candidate", return_value={
                "tested_tree": "a"*40, "changed_files": sorted(self.allowed)}):
            def check(fields):
                return auto_claim.exact_candidate(fields, self.worktree, 'c'*40, self.allowed)
            self.assertTrue(check(good))
            wrong, _ = self.call(tested_tree="d"*40)
            self.assertFalse(check(wrong))  # Both receipts agree with each other.
            self.assertFalse(check(dict(good, tested_commit="e"*40)))
            self.assertFalse(check(dict(good, ktb_go_test_exit=1)))
            self.assertFalse(check(dict(good, ktb_go_vet_exit=1)))
            self.assertFalse(check(dict(good, changed_files=[])))
            self.assertFalse(check(dict(good, changed_files=["platform/core/other.go"])))
            self.assertFalse(check({}))

    def test_stale_mixed_and_wrong_command_receipts(self):
        self.art()
        path = self.work / 'reports' / 'ktb-issue' / (self.rid + '.json')
        initial = json.loads(path.read_bytes())
        with patch.object(issue_evidence, 'Path', side_effect=lambda p: Path(
                str(p).replace('/data/kairos-lab/workloop/runs', str(self.work / 'runs')))):
            for changes in (dict(claim_id="claim-ffffffffffff"),
                            dict(created_at="2026-12-24T04:58:00+00:00"),
                            dict(commands=list(reversed(initial["commands"]))),
                            dict(task_id="T900.111"), dict(commit="e"*40)):
                path.write_text(json.dumps(dict(initial, **changes)))
                self.assertEqual(issue_evidence.evidence(self.work,self.task,self.report()), ({}, []))

    def test_unsupported_plan_stops_before_upload(self):
        sys.path.insert(0, str(Path(__file__).resolve().parents[1] / "ktb"))
        self.addCleanup(sys.path.pop, 0)
        import ktb_runner
        with patch.object(sys,"argv",["ktb_runner.py","--task","T900.123",
                "--worktree",str(self.worktree),"--claim-id",self.claim_id,
                "--commit","c"*40,"--allowed-file",self.allowed[0],
                "--command","go test ./..."]), patch.object(ktb_runner,"run") as runner:
            with self.assertRaises(SystemExit):
                ktb_runner.main()
            runner.assert_not_called()

    def test_scope_failure_before_ssh(self):
        sys.path.insert(0, str(Path(__file__).resolve().parents[1] / "ktb"))
        self.addCleanup(sys.path.pop, 0)
        import ktb_runner
        argv=["ktb_runner.py","--task","T900.123","--worktree",str(self.worktree),
              "--claim-id",self.claim_id,"--commit","c"*40,"--allowed-file",self.allowed[0]]
        for cmd in ktb_runner.COMMANDS:
            argv.extend(["--command",cmd])
        with patch.object(sys,"argv",argv), patch.object(ktb_runner,"run") as runner, \
                patch.object(ktb_runner,"ssh") as ssh, patch.object(ktb_runner,"archive_source"), \
                patch.object(ktb_runner,"issue_snapshot",return_value={"changed_files":["outside"]}):
            runner.return_value.stdout="c"*40
            with self.assertRaises(ValueError):
                ktb_runner.main()
            ssh.assert_not_called()

    def test_history_requires_exact_claim_plan_before_ssh(self):
        sys.path.insert(0, str(Path(__file__).resolve().parents[1] / "ktb"))
        self.addCleanup(sys.path.pop, 0)
        import ktb_runner
        for task, commands in [
            ("T131.2", workloop.CORE_PLAN),
            ("T131.2", workloop.CORE_PLAN + workloop.HISTORY_PLAN[:-1]),
            ("T131.2", workloop.CORE_PLAN + workloop.HISTORY_PLAN + ("extra",)),
            ("T900.123", workloop.CORE_PLAN + workloop.HISTORY_PLAN),
        ]:
            argv = ["ktb_runner.py", "--task", task, "--worktree", str(self.worktree),
                    "--claim-id", self.claim_id, "--commit", "c"*40, "--allowed-file", self.allowed[0]]
            for cmd in commands:
                argv.extend(["--command", cmd])
            with self.subTest(task=task, commands=commands), patch.object(sys, "argv", argv), \
                    patch.object(ktb_runner, "run") as run, patch.object(ktb_runner, "ssh") as ssh:
                with self.assertRaises(SystemExit):
                    ktb_runner.main()
                run.assert_not_called()
                ssh.assert_not_called()

    def test_history_downstream_rebinds_receipt(self):
        self.allowed[:] = ["platform/history-worker/main.go"]
        r = self.art()
        path = self.work / "reports/ktb-issue" / (self.rid + ".json")
        events = [dict(Package="p", Action=a, Test=t) for a, t in
                  [("start", None), ("run", "TestX"), ("pass", "TestX"), ("pass", None)]]
        stream = "\n".join(map(json.dumps, events))
        build = "/tmp/tmp123/emx-history: go1.22.2\n\tpath\tfixture\n" + "a"*64 + "  /tmp/tmp123/emx-history\n"
        def read():
            path.write_text(json.dumps(r))
            with patch.object(issue_evidence, "Path", side_effect=lambda p: Path(str(p).replace(
                    "/data/kairos-lab/workloop/runs", str(self.work / "runs")))):
                return issue_evidence.evidence(self.work, self.task, self.report())[0]
        self.assertFalse(read())
        for cmd, out in zip(workloop.HISTORY_PLAN, (stream, "", build)):
            r["commands"].append(dict(command=cmd, stdout=out, stderr="", exit_code=0))
        self.assertTrue(read()["ktb_history_verified"])
        for index, field, invalid in [(2, "stdout", stream.replace('"pass"', '"skip"')),
                                      (3, "exit_code", 1), (4, "stdout", ""), (2, "truncated", True)]:
            original = r["commands"][index].copy()
            r["commands"][index][field] = invalid
            self.assertFalse(read())
            r["commands"][index] = original
        r["tested_tree"] = "f"*40
        self.assertFalse(read())

    def test_wrapper_text_alone_is_insufficient(self):
        with patch.object(auto_claim, "REPORTS",self.work / "reports"), \
                patch.object(auto_claim, "WORK",self.work), patch.object(auto_claim,"update_task") as update, \
                patch.object(auto_claim.subprocess,"run") as run:
            run.return_value.stdout="status=ACCEPTED"
            run.return_value.returncode=0
            result=auto_claim.run_one(self.task,self.report()["claim"],self.worktree,
                                      self.work / "T900.123.md", 10)
            self.assertFalse(result["accepted"])
            self.assertEqual(update.call_args.kwargs["status"],"needs_fix")


if __name__ == '__main__':
    unittest.main()

"""Offline, mocked public receipt bridge regression tests."""
import copy
import json
import tempfile
import unittest
from pathlib import Path
from unittest.mock import patch

import github_issue_sync as sync


class PublicReceiptTest(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory()
        self.work = Path(self.temp.name)
        self.addCleanup(self.temp.cleanup)
        self.issue = {
            "number": 113,
            "body": "## Allowed files\n- platform/core/historical/example.go\n- platform/core/historical/example_test.go",
            "labels": [{"name": "emx:needs_fix"}],
        }
        self.task = {
            "id": "T900.113", "status": "needs_fix", "claim_id": "claim-012345abcdef",
            "claimed_at": "2026-12-24T00:00:00+00:00",
            "reported_at": "2026-12-24T00:02:00+00:00", "auto_claim_result": 2,
            "allowed_files": ["platform/core/historical/example.go", "platform/core/historical/example_test.go"],
        }
        self.report = {
            "task_id": self.task["id"],
            "claim": {"task_id": self.task["id"], "claim_id": self.task["claim_id"],
                      "claimed_at": self.task["claimed_at"]},
            "started_at": "2026-12-24T00:01:00+00:00",
            "finished_at": "2026-12-24T00:01:59+00:00",
            "returncode": 2, "accepted": False,
            "output_tail": "workloop.py: error: unrecognized arguments: --ktb-tests\nAPI_TOKEN=NEVER_PUBLISH",
            "worktree": "/private/path", "log": "/private/log", "secret": "NEVER_PUBLISH",
        }
        self.comments = []
        self.addCleanup(patch.stopall)
        patch.object(sync, "WORK", self.work).start()
        patch.object(sync, "now", return_value="2026-12-24T00:05:00+00:00").start()
        # Any unexpected GitHub write or credential lookup fails the test.
        def mock_api(method, path, body=None, expect=(200, 201, 204)):
            if method == "GET" and "/comments?" in path:
                return 200, [{"body": c, "user": {"login": sync.REPO.split("/")[0]}} for c in self.comments]
            if method == "POST" and path.endswith("/comments"):
                self.comments.append(body["body"])
                return 201, {"id": len(self.comments)}
            raise AssertionError((method, path))
        patch.object(sync, "api", side_effect=mock_api).start()
        patch.object(sync, "token", side_effect=AssertionError("no credential access")).start()
        patch.object(sync, "save_state").start()

    def put(self, path, data):
        p = self.work / path
        p.parent.mkdir(parents=True, exist_ok=True)
        p.write_text(json.dumps(data), encoding="utf-8")

    def receipt(self):
        return sync.public_receipt(self.issue, self.task)

    def publish(self, state):
        return sync.sync(self.issue, {"tasks": [self.task]}, state, False)

    def test_load_state_missing(self):
        with patch.object(sync, 'STATE_FILE', self.work / 'state.json'):
            state = sync.load_state()
            self.assertEqual(state, {"schema_version": "emx.github-issues.v1", "issues": {}})

    def test_load_state_valid(self):
        valid = {"schema_version": "emx.github-issues.v1", "issues": {"1": {"id": 1}}}
        with patch.object(sync, 'STATE_FILE', self.work / 'state.json'):
            sync.STATE_FILE.write_text(json.dumps(valid), encoding='utf8')
            state = sync.load_state()
            self.assertEqual(state, valid)

    def test_load_state_invalid_json(self):
        with patch.object(sync, 'STATE_FILE', self.work / 'state.json'):
            sync.STATE_FILE.write_text("{invalid", encoding='utf8')
            with self.assertRaises(RuntimeError):
                sync.load_state()

    def test_load_state_invalid_schema(self):
        bad = {"schema_version": "wrong", "issues": {}}
        with patch.object(sync, 'STATE_FILE', self.work / 'state.json'):
            sync.STATE_FILE.write_text(json.dumps(bad), encoding='utf8')
            with self.assertRaises(RuntimeError):
                sync.load_state()

    def test_load_state_invalid_issues(self):
        bad = {"schema_version": "emx.github-issues.v1", "issues": [1,2]}
        with patch.object(sync, 'STATE_FILE', self.work / 'state.json'):
            sync.STATE_FILE.write_text(json.dumps(bad), encoding='utf8')
            with self.assertRaises(RuntimeError):
                sync.load_state()

    def test_receipt_comment_exists_impostor(self):
        comments = [{"body": "full body", "user": {"login": "other"}}]
        with patch.object(sync, 'api', return_value=(200, comments)):
            self.assertFalse(sync.receipt_comment_exists(113, "full body"))

    def test_receipt_comment_exists_partial_body(self):
        comments = [{"body": "partial", "user": {"login": sync.REPO.split("/")[0]}}]
        with patch.object(sync, 'api', return_value=(200, comments)):
            self.assertFalse(sync.receipt_comment_exists(113, "full body"))

    def test_receipt_comment_exists_real(self):
        comments = [{"body": "full body", "user": {"login": sync.REPO.split("/")[0]}}]
        with patch.object(sync, 'api', return_value=(200, comments)):
            self.assertTrue(sync.receipt_comment_exists(113, "full body"))

    def test_load_state_raises_runtime_error(self):
        with patch.object(sync, 'STATE_FILE', self.work/'state.json'):
            for value in ([], {"schema_version":"emx.github-issues.v1","issues":{"2":[]}}):
                sync.STATE_FILE.write_text(json.dumps(value))
                with self.assertRaises(RuntimeError):
                    sync.load_state()

    def test_receipt_comment_exists(self):
        owner = sync.REPO.split("/")[0]
        comments = [{'id': 1, 'body': 'prefix full body', 'user': {'login': owner}}]
        comments.append({"body": "full body", "user": None})
        comments.extend([{"body": "full body", "user": {"login": "another"}}] * 98)
        for secondpage, expected in (([], False), ([{"body": "full body", "user": {"login": owner}}], True)):
            with patch.object(sync, "api", side_effect=[(200, comments), (200, secondpage)]) as api:
                self.assertEqual(sync.receipt_comment_exists(113, "full body"), expected)
                self.assertEqual(api.call_count, 2)

    def prepare_repair(self, attempt=1):
        self.put("reports/repair/T900.113.json", {
            "task_id": "T900.113", "triage": "syntax/escape", "repair_attempt": attempt,
            "accepted": False, "status": "retry", "at": "2026-12-24T00:02:02+00:00"})
        self.put("repairs/state.json", {"tasks": {"T900.113": {
            "attempts": attempt, "last_triage": "syntax/escape", "last_accepted": False,
            "last_started_at": "2026-12-24T00:00:01+00:00",
            "last_finished_at": "2026-12-24T00:02:01+00:00"}}})

    def test_failure_class_and_privacy(self):
        self.put("reports/auto_claim/T900.113.json", self.report)
        self.prepare_repair()
        r = self.receipt()
        self.assertEqual(r["wrapper_exit_code"], 2)
        self.assertEqual(r["failure_detail_code"], "workloop_cli_contract")
        self.assertEqual(r["failure_class"], "environment")
        self.assertEqual(r["repair_attempt"], 1)
        self.assertEqual(r["repair_class"], "compile")
        self.assertEqual(r["tested_tree"], "UNKNOWN")
        self.assertEqual(r["ktb_go_test_exit"], "UNKNOWN")
        state = {"issues": {"113": {"last_status": "needs_fix"}}}
        self.publish(state)
        self.assertEqual(len(self.comments), 1)
        for value in ("NEVER_PUBLISH", "/private/path", "/private/log", "output_tail"):
            self.assertNotIn(value, self.comments[0])

    def test_reported_without_independent_evidence_remains_unknown(self):
        self.task.update(status="reported", auto_claim_result=0)
        self.report.update(returncode=0, accepted=True)
        self.report["tested_tree"] = "a" * 40  # unrecognized worker-provided data
        self.report["ktb_go_test_exit"] = 0
        self.put("reports/auto_claim/T900.113.json", self.report)
        r = self.receipt()
        self.assertEqual(r["wrapper_exit_code"], 0)
        self.assertEqual(r["tested_tree"], "UNKNOWN")
        self.assertEqual(r["ktb_go_test_exit"], "UNKNOWN")
        (self.work / "reports/auto_claim/T900.113.json").unlink()
        self.assertEqual(self.receipt()["wrapper_exit_code"], "UNKNOWN")

    def test_stale_wrong_claim_or_task_fail_closed(self):
        for field, value in (("task_id", "T900.999"), ("returncode", 1),
                             ("finished_at", "2026-12-24T00:03:00+00:00")):
            r = copy.deepcopy(self.report)
            r[field] = value
            self.put("reports/auto_claim/T900.113.json", r)
            self.assertEqual(self.receipt()["wrapper_exit_code"], "UNKNOWN")
        r = copy.deepcopy(self.report)
        r["claim"]["claim_id"] = "claim-aaaaaaaaaaaa"
        self.put("reports/auto_claim/T900.113.json", r)
        self.assertEqual(self.receipt()["wrapper_exit_code"], "UNKNOWN")

    def test_duplicate_poll_restart_and_new_claim(self):
        self.put("reports/auto_claim/T900.113.json", self.report)
        state = {"issues": {"113": {"last_status": "needs_fix"}}}
        self.publish(state)
        self.publish(state)
        self.publish({"issues": {"113": {"last_status": "needs_fix"}}})  # lost receipt state
        self.assertEqual(len(self.comments), 1)
        self.task["claim_id"] = "claim-112345abcdef"
        self.report["claim"]["claim_id"] = self.task["claim_id"]
        self.put("reports/auto_claim/T900.113.json", self.report)
        self.prepare_repair(2)
        self.publish(state)
        self.assertEqual(len(self.comments), 2)
        self.assertIn('"repair_attempt": 2', self.comments[-1])

    def test_late_evidence_refreshes_without_status_change(self):
        state = {"issues": {"113": {"last_status": "needs_fix"}}}
        self.publish(state)
        self.assertIn('"wrapper_exit_code": "UNKNOWN"', self.comments[0])
        self.put("reports/auto_claim/T900.113.json", self.report)
        self.publish(state)
        self.assertEqual(len(self.comments), 2)
        self.assertIn('"wrapper_exit_code": 2', self.comments[1])

    def test_stale_repair_not_counted_and_unpublished_allowed_path_omitted(self):
        self.put("reports/auto_claim/T900.113.json", self.report)
        self.prepare_repair()
        self.put("repairs/state.json", {"tasks": {"T900.113": {
            "attempts": 1, "last_started_at": "2026-12-23T23:00:00+00:00",
            "last_finished_at": "2026-12-23T23:01:00+00:00", "last_triage": "syntax/escape", "last_accepted": False}}})
        self.task["allowed_files"].append("platform/core/PRIVATE_PAYLOAD.go")
        r = self.receipt()
        self.assertEqual(r["repair_attempt"], "UNKNOWN")
        self.assertEqual(r["allowed_files"], "UNKNOWN")

    def test_dry_run_no_github_or_save(self):
        self.assertIn("exists status=needs_fix", sync.sync(self.issue, {"tasks": [self.task]}, {}, True))
        sync.api.assert_not_called()
        sync.save_state.assert_not_called()

class IssueFairnessTest(unittest.TestCase):
    def test_two_polls_cover_all_and_new_arrival_does_not_extend_round(self):
        issues = [{"number": n} for n in range(40, 100)]
        state = {}
        traversed = []
        for poll in range(3):
            selected, cursor, ceiling = sync.select_issue_batch(list(reversed(issues)), state, 20)
            traversed.extend(i["number"] for i in selected)
            state = {"scan_cursor": cursor, "scan_ceiling": ceiling}
            issues.append({"number": 100 + poll})
        self.assertEqual(traversed, list(range(40, 100)))
        self.assertEqual(state, {"scan_cursor": 0, "scan_ceiling": 0})
        selected, cursor, ceiling = sync.select_issue_batch(issues, state, 20)
        self.assertEqual(selected[0]["number"], 40)
        self.assertEqual(ceiling, 102)

    def test_missing_cursor_deleted_and_no_remaining(self):
        issues = [{"number": n} for n in [1, 2, 6, 7]]
        selected, cursor, ceiling = sync.select_issue_batch(issues, {"scan_cursor": 5, "scan_ceiling": 8}, 2)
        self.assertEqual([i["number"] for i in selected], [6,7])
        self.assertEqual((cursor, ceiling), (0,0))
        selected, *_ = sync.select_issue_batch(issues, {"scan_cursor": 8, "scan_ceiling": 9}, 2)
        self.assertEqual([i["number"] for i in selected], [1,2])
        selected, *_ = sync.select_issue_batch(issues, {"scan_cursor": "oops"}, 1)
        self.assertEqual(selected[0]["number"], 1)
        with self.assertRaises(ValueError):
            sync.select_issue_batch(issues, {}, 0)

    def test_pagination_and_incomplete_page(self):
        first = [{"number": n} for n in range(1, 101)]
        second = [{"number": 101}]
        with patch.object(sync, "api", side_effect=[(200, first), (200, second)]) as api:
            self.assertEqual(len(sync.fetch_open_issues()), 101)
            self.assertIn("page=2", api.call_args.args[1])
        with patch.object(sync, "api", side_effect=[(200, first), (200, None)]):
            with self.assertRaises(RuntimeError):
                sync.fetch_open_issues()
        with patch.object(sync, "api", side_effect=[(200, first), (200, [{"number": 100}])]):
            with self.assertRaises(RuntimeError):
                sync.fetch_open_issues()

    def test_main_advances_past_failure_and_dry_run_is_read_only(self):
        tmp=tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        isolated=patch.object(sync,"WORK",Path(tmp.name))
        isolated.start()
        self.addCleanup(isolated.stop)
        import sys
        issues = [{"number": n, "title": "[GPT-OSS] test", "labels": []} for n in range(1, 25)]
        state = {}
        def run(dry):
            with patch.object(sys, "argv", ["github_issue_sync.py", "--max-issues", "20"] + (["--dry-run"] if dry else [])), \
                 patch.object(sync, "fetch_open_issues", return_value=issues), \
                 patch.object(sync.BOARD.__class__, "read_text", return_value='{"tasks": []}'), \
                 patch.object(sync.director, "publish", return_value={"admit":[i["number"] for i in issues]}), patch.object(sync, "load_state", return_value=state), \
                 patch.object(sync, "sync", side_effect=RuntimeError("one failure")) as process, \
                 patch.object(sync, "save_state") as save, patch("builtins.print"):
                self.assertEqual(sync.main(), 0)
                self.assertEqual(process.call_count, 20)
                if dry:
                    save.assert_not_called()
                else:
                    save.assert_called_once()
        run(True)
        self.assertEqual(state, {})
        run(False)
        self.assertEqual(state["scan_cursor"], 20)
        self.assertEqual(state["scan_ceiling"], 24)



if __name__ == "__main__":
    unittest.main()

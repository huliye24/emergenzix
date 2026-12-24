"""Offline dispatch regression tests. No real board, model, GitHub or KTB access."""
import json
import multiprocessing
import os
from pathlib import Path
import sys
import tempfile
import unittest
from unittest.mock import patch

sys.path.insert(0, str(Path(__file__).resolve().parent))
import claim_slot as slots


def fixture(index, status="needs_fix"):
    return dict(id=f"T50.{index}", status=status, priority="P1", role="WORKER-CORE",
                program="go_runtime", kind="micro", system="strategy", dependencies=[],
                allowed_files=[f"platform/core/strategy/fixture_{index}.go"], title="fixture")


def board(cards):
    return dict(tasks=cards, limits=dict(execution_workers=8, max_concurrent_workers=8, max_active_workers=8,
                max_attempts_per_task=2, max_heavy_ktb_jobs=1, live_dispatch=False),
                v1_stabilization=dict(auto_merge=False, live_dispatch=False))


def isolated(root, index, barrier):
    ac, r = slots.ac, slots.repair
    slots.ROOT = root / "dispatch"
    ac.WORK = r.WORK = root
    ac.CLAIMS, ac.TASKS, ac.BOARD = root / "claims", root / "cards", root / "board.json"
    ac.REPORTS = root / "claims-reports"
    r.REPAIR_DIR, r.STATE, r.REPORTS = root / "repairs", root / "state.json", root / "reports"
    r.classify = lambda tid: "fixture"
    def work(t, claim, wt, taskfile, timeout):
        barrier.wait(timeout=20)
        ac.update_task(t["id"], status="reported")
        return dict(task_id=t["id"], accepted=True, claim=claim)
    ac.run_one = work
    slots.dispatch(index)


class TestSlots(unittest.TestCase):
    def test_parallel_repairs(self):
        if "fork" not in multiprocessing.get_all_start_methods():
            self.skipTest("Linux dispatch")
        ctx = multiprocessing.get_context("fork")
        with tempfile.TemporaryDirectory() as td:
            root = Path(td)
            (root / "cards").mkdir()
            cards = [fixture(i) for i in range(1, 10)]
            cards[1]["allowed_files"] = cards[0]["allowed_files"]
            for card in cards:
                (root / ("v1-" + card["id"].lower())).mkdir()
                (root / "cards" / (card["id"] + "-fixture.md")).write_text("isolated")
            (root / "board.json").write_text(json.dumps(board(cards)))
            (root / "state.json").write_text(json.dumps({"tasks": {"T50.1": {"attempts": 1}}}))
            barrier = ctx.Barrier(8)
            procs = [ctx.Process(target=isolated, args=(root, i, barrier)) for i in range(1, 9)]
            for p in procs:
                p.start()
            for p in procs:
                p.join(30)
            self.assertEqual([p.exitcode for p in procs], [0] * 8)
            rows = [json.loads(f.read_bytes()) for f in (root / "dispatch").glob("slot-*.json")]
            for k in ("task", "claim", "worktree", "paths"):
                self.assertEqual(len({str(row[k]) for row in rows}), 8)
            self.assertTrue(all(row["phase"] == "finished" for row in rows))
            db = json.loads((root / "state.json").read_bytes())
            self.assertEqual(sum(t["attempts"] for t in db["tasks"].values()), 9)
            self.assertEqual(sum(t.get("status") == "reported" for t in db["tasks"].values()), 8)
            self.assertEqual(db["repair_streak"], 8)

    def test_overlapping_and_blocked(self):
        for pattern in ["platform/core/strategy/fixture_1.go", "platform/core/strategy/*"]:
            running = dict(fixture(3, "running"), allowed_files=[pattern])
            self.assertIsNone(slots.choose(board([running, fixture(1, "ready")]), {}, {}, set()))
        for values in [dict(v1_hold=True), dict(dependencies=["missing"]), dict(live_dispatch=True),
                       dict(allowed_files=["platform/core/../x.go"]), dict(owner_one_time=True),
                       dict(allowed_files=["platform/core/live/x.go"]), dict(auto_merge=True)]:
            self.assertIsNone(slots.choose(board([dict(fixture(1, "ready"), **values)]), {}, {}, set()))

    def test_limits_and_leases(self):
        b = board([fixture(1)])
        with patch.object(slots.ac, "WORK", Path("/nonexistent")):
            self.assertIsNone(slots.choose(b, {"tasks": {"T50.1": {"attempts": 2}}}, {}, set()))
            self.assertIsNone(slots.choose(b, {}, {}, {"T50.1"}))
            b["limits"]["max_heavy_ktb_jobs"] = 2
            with self.assertRaises(ValueError):
                slots.limit(b)

    def test_distinct_and_duplicate_slot_lock(self):
        with tempfile.TemporaryDirectory() as td:
            p = Path(td)
            with slots.exclusive(p/"one"):
                with slots.exclusive(p/"one", True) as second:
                    self.assertFalse(second)
                with slots.exclusive(p/"two", True) as other:
                    self.assertTrue(other)


    def test_inherited_collision_is_not_debited(self):
        with tempfile.TemporaryDirectory() as td, patch.object(slots.ac, "WORK", Path(td)):
            root = Path(td) / "v1-t50.1/platform/core/ktb"
            root.mkdir(parents=True)
            (root/"kil_backpressure.go").write_text("package ktb\ntype State int\n")
            old = root/"kil_publish_journal.go"
            old.write_text("package ktb\ntype State int\n")
            state = {"tasks": {"T50.1": {"attempts": 1}}}
            b = board([fixture(1), fixture(2, "ready")])
            self.assertEqual(slots.choose(b, state, {}, set())["id"], "T50.2")
            self.assertEqual(state["tasks"]["T50.1"]["attempts"], 1)
            old.write_text("package ktb\ntype KILJournalState int\n")
            self.assertEqual(slots.choose(b, state, {}, set())["id"], "T50.1")

    def test_await_prior_receipt_before_repair(self):
        task = dict(fixture(1), id="T900.1", github_task=True, github_issue=1, claim_id="claim-000000000001")
        state = {"1": dict(task_id=task["id"], last_status="needs_fix",
                           last_receipt_digest="9" * 64, receipt_claim=task["claim_id"])}
        self.assertTrue(slots.acknowledged(task, state))
        for patch_ in (dict(receipt_claim="old"), dict(last_status="running"), dict(last_receipt_digest=None)):
            self.assertFalse(slots.acknowledged(task, {"1": {**state["1"], **patch_}}))
        self.assertFalse(slots.acknowledged(task, {}))
        self.assertTrue(slots.acknowledged(dict(task, status="ready"), {}))
        self.assertTrue(slots.acknowledged(fixture(2), {}))

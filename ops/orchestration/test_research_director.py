import json, tempfile, unittest
from pathlib import Path
from unittest.mock import patch
import research_director as d
import auto_repair as ar

class Tests(unittest.TestCase):
    def setUp(self):
        tmp=tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.root=Path(tmp.name)
        self.repo='alice/engine'
        self.card=dict(id="T900.1",github_task=True,github_issue=1,status="needs_fix",
                       allowed_files=["platform/core/foo.go"],kind="micro",program="go_runtime")
        self.issues=[dict(number=i,labels=[{"name":"emx:priority"}],user=dict(login="alice")) for i in range(1,7)]
        self.pr=dict(number=9,head=dict(sha="1"*40,repo=dict(full_name=self.repo)),
                     base=dict(sha="2"*40),title="Fix (#1)",user=dict(login="alice"))
    def pick(self,prs=None,prev=None,stamp=10000,cards=None):
        return d.plan({"tasks":cards if cards is not None else [self.card]},self.issues,prs or [],
                      self.repo,self.root,prev or {},stamp)
    def test_no_admissions_on_failure(self):
        p=self.pick()
        self.assertEqual(p["priority"],["T900.1"])
        self.assertEqual(p["admit"],[])
        self.assertFalse(p["allow_live"] or p["auto_merge"])
    def test_throttle_and_cooldown(self):
        self.card.update(status="done",created_at="1970-01-01T02:30:00+00:00")
        self.assertEqual(self.pick()["admit"],[])
        self.assertEqual(self.pick(stamp=13000)["admit"],[2])
        self.assertEqual(self.pick([self.pr],stamp=13000)["admit"],[])
    def test_receipt_exact_revision(self):
        data=dict(id="T900.1",pr=9,head="1"*40,base="2"*40,paths=self.card["allowed_files"],
                  returncode=0,ktb_passed=True,independent_acceptance=False,tree="b"*40,archive_sha256="c"*64)
        d.save(self.root/'full-pr9.json',data)
        p=self.pick([self.pr])
        self.assertEqual(p['prs']['9']['state'],'ktb_passed_review_required')
        self.assertFalse(d.permitted(self.card,p))
        self.pr["head"]["sha"]="3"*40
        self.assertEqual(self.pick([self.pr])["prs"]["9"]["state"],"ktb_required")
        self.assertTrue(d.permitted(self.card,self.pick()))
    def test_no_excess_priority(self):
        cards=[dict(self.card,id="T900."+str(i),github_issue=i) for i in range(1,6)]
        p=self.pick(cards=cards)
        self.assertEqual(len(p['priority']),3)
        self.assertFalse(d.permitted(dict(self.card,v1_hold=True),p))
        self.assertFalse(d.permitted(dict(self.card,system="live"),p))
        self.assertFalse(d.permitted(self.card,{}))
        self.assertFalse(d.permitted(dict(self.card,owner_one_time=True),p))
    def test_repair_first(self):
        self.assertTrue(d.prefer_repairs({},self.pick(),self.card))
        self.assertFalse(d.prefer_repairs(dict(repair_streak=3),{},self.card))
        self.assertFalse(d.prefer_repairs({},self.pick(),None))
    def test_stale_and_missed_heartbeat(self):
        self.assertEqual(self.pick(prev=dict(since=5000,at=9800))["observed_seconds"],5000)
        self.assertEqual(self.pick(prev=dict(since=5000,at=9000))["observed_seconds"],0)
        self.issues[0].update(user=dict(login='outsider'))
        self.assertFalse(d.permitted(self.card,self.pick()))
    def test_missing_or_broken_budget(self):
        with patch.object(ar,"STATE",self.root/"budget.json"):
            with self.assertRaises(RuntimeError):ar.load_state()
            ar.STATE.write_text('bad')
            with self.assertRaises(ValueError):ar.load_state()
    def test_pages_disagree(self):
        with self.assertRaises(ValueError):
            d.publish(self.root,{"tasks":[]},[],[dict(number=9,pull_request=True)],
                      lambda *a:(200,[]),self.repo)
        self.assertFalse((self.root/"github/director.json").exists())

    def test_ops_head_invalidation(self):
        self.pr.update(number=137,title="operations")
        d.save(self.root/"full-pr137.json",dict(pr=137,head="1"*40,base="2"*40,
                ktb_passed=True,independent_acceptance=False,returncode=0,tests=11,
                tree="f"*40,archive_sha256="b"*64,paths=["ops/orchestration/github_issue_sync.py","ops/orchestration/test_github_issue_sync.py"]))
        self.assertEqual(self.pick([self.pr])["prs"]["137"]["state"],"offline_tests_passed_review_required")
        self.pr["base"]["sha"]="5"*40
        self.assertEqual(self.pick([self.pr])["prs"]["137"]["state"],"review_required")
    def test_review_flag_is_not_intake(self):
        rows=self.issues+[dict(number=99,user=dict(login="alice"),labels=[{"name":"emx:priority"}]),dict(number=9,pull_request=True)]
        p=d.publish(self.root,{"tasks":[self.card]},self.issues,rows,lambda *a:(200,[self.pr]),self.repo)
        self.assertIn(99,p["priority_review_only"])
        self.assertNotIn(99,p["pending"])
        self.assertFalse(p["admit"])
        self.assertFalse(p["priority"])
    def test_only_exact_repair_returns(self):
        task=dict(self.card,claim_id="claim-0123456789ab")
        r=dict(task_id=task["id"],provenance="matched_ktb_commands",repair_attempt=2,
               claim_attempt_id=task["claim_id"],tested_tree="1"*40)
        dest=self.root/"github"/"returned-repairs"
        d.note_return(self.root,dict(r,tested_tree="UNKNOWN"),"f"*64,task)
        d.note_return(self.root,dict(r,claim_attempt_id="stale"),"f"*64,task)
        self.assertFalse(dest.exists())
        for _ in range(2):d.note_return(self.root,r,"f"*64,task)
        self.assertEqual(len(list(dest.glob("*.json"))),1)
        self.assertFalse(d.read(next(dest.glob("*.json")))["independent_acceptance"])

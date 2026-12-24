import json, unittest, tempfile, subprocess, os, http.client
from pathlib import Path
from unittest.mock import patch
import sys
sys.path.insert(0,str(Path(__file__).resolve().parent.parent/"ktb"))
import auto_claim as ac,auto_repair as ar,github_issue_sync as g,issue_evidence as ev,ktb_runner as ktb
class TestDot(unittest.TestCase):
 def test_repair(self):
  a={'id':'T900.83','kind':'micro','status':'needs_fix','github_task':True,'program':'go_runtime'}
  b=dict(a,id='T100.2',github_task=False)
  board={'tasks':[b,a]}
  with tempfile.TemporaryDirectory() as td,patch.object(ar,'WORK',Path(td)):
   def pick(state):return ar.pick_candidate(board,state,set(),2)
   self.assertEqual(pick({}),a)
   self.assertEqual(pick({'last_lane':'github'}),b)
   self.assertEqual(pick({'tasks':{'T900.83':{'attempts':2}}}),b)
   a['v1_hold']=True;self.assertEqual(pick({}),b)
   b['owner_retry_authorizations']=[{}];self.assertIsNone(pick({}))
 def test_reads(self):
  with patch.object(g,'_request',side_effect=[http.client.IncompleteRead(b''),(200,[])]),patch.object(g.time,'sleep'):
   self.assertEqual(g.api('GET','/test'),(200,[]))
  with patch.object(g,'_request',side_effect=http.client.IncompleteRead(b'')) as call:
   self.assertRaises(http.client.IncompleteRead,g.api,'POST','/test');self.assertEqual(call.call_count,1)
 def test_auth(self):
  with patch.object(g,'api',side_effect=AssertionError):
   self.assertIn('untrusted',g.sync({'number':7,'user':{'login':'unknown'}},{'tasks':[]},{},False))
 def test_claim(self):
  old={'id':'T900.1','status':'ready'}
  with tempfile.TemporaryDirectory() as td,patch.object(ac,'WORK',Path(td)),patch.object(ac,'load_board',return_value={'tasks':[dict(old,status='running')]}):
   self.assertFalse(ac.claim_task(old)[0])
 def test_tree(self):
  with tempfile.TemporaryDirectory() as td:
   root=Path(td);wt=root/'repo';wt.mkdir()
   def git(*args):return subprocess.check_output(['git','-C',str(wt),*args],text=True).strip()
   git('init','-q');(wt/'base').write_text('x');git('add','.');git('-c','user.email=fixture@example.test','-c','user.name=fixture','commit','-qm','test')
   (wt/'added').write_text('y')
   tar=root/'code.tar.gz'
   subprocess.run(['tar','--exclude=.git','-czf',tar,'-C',wt,'.'],check=True)
   info=ktb.issue_snapshot(tar,wt,'HEAD')
   self.assertEqual(info['changed_files'],['added']);git('add','added');self.assertEqual(info['tested_tree'],git('write-tree'))
 def test_incorrect_receipt(self):
  self.assertEqual(ev.evidence(Path('/tmp'),{'id':'T900.1','claim_id':'claim-1'},{'claim':{'claim_id':'stale'}}),({},[]))
 def test_feedback_fair_and_bounded(self):
  rows=[dict(number=i) for i in range(1,51)]
  cards=[dict(id=f"T900.{i}",github_issue=i,github_task=True,status="needs_fix",claim_id="new") for i in [1,46,47,48,49,50]]
  state={"issues":{str(c["github_issue"]):dict(task_id=c["id"],last_status="needs_fix",receipt_claim="old") for c in cards}}
  seen=set()
  for _ in range(4):
   batch,cursor,ceiling=g.feedback_batch(rows,state,{"tasks":cards},20)
   numbers=[i["number"] for i in batch]
   self.assertLessEqual(len(numbers),20)
   self.assertEqual(len(numbers),len(set(numbers)))
   self.assertIn(46,numbers)
   seen.update(numbers)
   if not cursor:break
   state.update(scan_cursor=cursor,scan_ceiling=ceiling)
  self.assertEqual(len(seen),50)
  self.assertEqual(len(g.feedback_batch(rows,state,{"tasks":cards},1)[0]),1)

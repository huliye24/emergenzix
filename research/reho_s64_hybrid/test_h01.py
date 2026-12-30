import json, pathlib
ROOT=pathlib.Path(__file__).resolve().parent; H=ROOT/'h01'

def test_preflight_hold_cd():
 r=json.loads((H/'preflight.json').read_text()); assert r['groups']['C'].startswith('HOLD') and r['groups']['D'].startswith('HOLD'); assert r['real_btc_allowed'] is False

def test_ledger_diff_and_ktb():
 r=json.loads((H/'h01_0_ledger_fixtures.json').read_text()); assert r['rows']==9 and r['max_A0_minus_A1']==1.0
 k=json.loads((H/'ktb_h01_receipt.json').read_text()); assert k['status']=='PASS' and k['ledger_ok']==9

def test_pilot_final_shape():
 import pandas as pd
 for n in ['pilot_results','final_results']:
  d=pd.read_csv(H/(n+'.csv')); assert len(d)==256 and d.world_id.nunique()==64 and sorted(d.group.unique())==['A0','A1','B','E']

def test_report_joint_not_claimed():
 r=json.loads((H/'report_state.json').read_text()); assert r['joint_claim']=='NOT_SUPPORTED_WITHOUT_C_D'; assert r['C'].startswith('HOLD') and r['D'].startswith('HOLD')

def test_verify_synthetic_only():
 r=json.loads((H/'verification.json').read_text()); assert r['status']=='PASS_SYNTHETIC_ONLY'; assert r['real_btc_started'] is False and r['gpu_launched'] is False

def test_ledger_signed_short():
 import pandas as pd
 d=pd.read_csv(H/'h01_0_ledger_fixtures.csv'); assert (d[d.side<0].qty<0).all()

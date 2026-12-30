import json,pathlib,pandas as pd
ROOT=pathlib.Path(__file__).resolve().parent; IV=ROOT/'independent_verification'

def test_four_preflight_pass():
 for n in ['01_version_reuse.json','02_sn8_clocks.json','03_chronos_marginal_vs_joint.json','04_sn50_mask0_decision.json']:
  assert json.loads((IV/'preflight_receipts'/n).read_text())['status']=='PASS'

def test_ledger_rows():
 d=pd.read_csv(ROOT/'ledgers/h02_0_ledger.csv'); assert len(d)==9 and d.A0_minus_A1.abs().max()==1.0

def test_sn50_masks():
 d=pd.read_csv(ROOT/'sn50/sn50_mask_results.csv'); assert len(d)==64 and sorted(d['mask'].unique())==list(range(8)); assert (d[d['mask']==0].state64_reads==0).all(); assert (d[d['mask']==1].state64_reads==1).all()

def test_sn8_clock_incomplete():
 d=json.loads((ROOT/'sn8/sn8_clock_diagnostics.json').read_text()); assert all(x['status']=='incomplete' for x in d)

def test_ktb_pass():
 k=json.loads((IV/'ktb_h02_receipt.json').read_text()); assert k['status']=='PASS' and k['ledger_ok']==9 and k['sn50_mask0_reads']==['0']

def test_hold_and_no_promotion():
 s=json.loads((ROOT/'training/selection.json').read_text()); assert 'NO_PROMOTION' in s['decision']; r=json.loads((ROOT/'report_state.json').read_text()); assert r['C'].startswith('HOLD') and r['D'].startswith('HOLD')

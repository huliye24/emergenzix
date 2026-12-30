import json,pathlib,pandas as pd,math
ROOT=pathlib.Path(__file__).resolve().parent

def test_reference_vectors_match():
 p=json.load(open(ROOT/'reference_vectors/python_reference_vectors.json',encoding='utf-8')); m=json.load(open(ROOT/'reference_vectors/matlab_reference_vectors.json',encoding='utf-8')); assert all(abs(a-b)<1e-9 for a,b in zip(p['probability']['posterior'],m['probability']['posterior'])); assert abs(p['ledger']['final_wealth']-1.05)<1e-9 and p['ledger']['remaining_risk']==0
def test_synthetic_shape():
 d=pd.read_csv(ROOT/'synthetic/qm01_synthetic_results.csv'); assert len(d)==1536 and d.world_id.nunique()==256 and sorted(d.group.unique())==['A0','A1','B','C','C0','F']
def test_mc_shape():
 d=pd.read_csv(ROOT/'monte_carlo/mc_results.csv'); assert len(d)==384 and d.world_id.nunique()==64
def test_historical_hold():
 r=json.load(open(ROOT/'historical/historical_hold.json')); assert r['status']=='HOLD'
def test_ktb_and_verify():
 k=json.load(open(ROOT/'independent_verification/ktb_qm01_receipt.json')); v=json.load(open(ROOT/'independent_verification/verification.json')); assert k['status']=='PASS' and v['status']=='PASS_SYNTHETIC_ONLY'
def test_no_promotion():
 s=json.load(open(ROOT/'synthetic/qm01_synthetic_summary.json')); assert s['D'].startswith('HOLD') and s['E'].startswith('HOLD')

import json,pandas as pd,pathlib
s=json.load(open('out/summary.json')); f=pd.read_csv('out/accounts_10x1000_results.csv'); o=pd.read_csv('out/accounts_10x1000_oos_results.csv'); h=json.load(open('EXPLORATORY_AUTHORIZATION.json'))
assert len(f)==10 and len(o)==10 and (f.initial_equity==1000).all() and (o.initial_equity==1000).all(); assert s['status']=='EXPLORATORY_NOT_PROMOTABLE'; assert h['d01_a_rights']=='HOLD' and h['license_cleared'] is False; assert s['total_capital_usdt']==10000; assert sum(sum(r) for r in s['hmm_transition_counts'])>0
print('QM01.2 exploratory checks PASS: 10 accounts x 1000, HOLD/EXPLORATORY, HMM counts nonzero')

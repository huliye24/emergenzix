import json,pathlib,math,csv
base=pathlib.Path('.')
py=json.load(open(base/'reference_vectors/python_reference_vectors.json',encoding='utf-8')); mt=json.load(open(base/'reference_vectors/matlab_reference_vectors.json',encoding='utf-8'))
A=[[.9,.07,.03],[.08,.84,.08],[.03,.07,.9]]; p=[.2,.5,.3]; pred=[sum(p[j]*A[j][k] for j in range(3)) for k in range(3)]; post=[pred[k]*[.2,.5,2.0][k] for k in range(3)]; s=sum(post); post=[x/s for x in post]
ok=all(abs(a-b)<1e-9 for a,b in zip(post,py['probability']['posterior'])) and all(abs(a-b)<1e-9 for a,b in zip(post,mt['probability']['posterior']))
# A1 ledger
ips=abs(1* (100-90)); rem=abs(1)*max(0,(100-101)); lock=abs(1)*max(0,(101-100)); a0=abs(1)*abs(100-101)
ok=ok and abs(py['ledger']['final_wealth']-1.05)<1e-9 and abs(mt['ledger']['final_wealth']-1.05)<1e-9 and py['ledger']['remaining_risk']==0 and mt['ledger']['remaining_risk']==0
syn=base/'synthetic/qm01_synthetic_results.csv'; mc=base/'monte_carlo/mc_results.csv'
synrows=list(csv.DictReader(open(syn))) if syn.exists() else []; mcrows=list(csv.DictReader(open(mc))) if mc.exists() else []
res={'schema':'REHO-QM01-KTB-VERIFY-v1','probability_python_matlab_match':ok,'posterior':post,'ledger':{'initial_risk':ips,'remaining_risk':rem,'locked_profit':lock,'A0_remaining_risk':a0},'synthetic_rows':len(synrows),'synthetic_groups':sorted(set(r['group'] for r in synrows)),'mc_rows':len(mcrows),'historical_hold':(base/'historical/historical_hold.json').exists(),'status':'PASS' if ok and len(synrows)==1536 and len(mcrows)==384 and (base/'historical/historical_hold.json').exists() else 'FAIL','synthetic_only':True,'no_real_market':True}
(base/'independent_verification/ktb_qm01_receipt.json').write_text(json.dumps(res,indent=2),encoding='utf-8'); print(json.dumps(res,indent=2))

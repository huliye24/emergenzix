import csv, json, pathlib, math
base=pathlib.Path('h01')
led=list(csv.DictReader(open(base/'h01_0_ledger_fixtures.csv')))
ok=bad=0
for r in led:
 q=float(r['qty']); e=float(r['entry']); init=float(r['initial_stop']); cur=float(r['current_stop']); sign=1 if q>0 else -1
 a1=abs(q)*max(0.0,sign*(e-cur)); lock=abs(q)*max(0.0,sign*(cur-e)); a0=abs(q)*abs(e-cur); ir=abs(q)*abs(e-init)
 good=abs(a1-float(r['A1_remaining_risk']))<1e-9 and abs(lock-float(r['A1_locked_profit']))<1e-9 and abs(a0-float(r['A0_remaining_risk']))<1e-9 and abs(ir-float(r['initial_risk']))<1e-9
 if good: ok+=1
 else: bad+=1
res={'schema':'REHO-S64-H01-KTB-VERIFY-v1','ledger_rows':len(led),'ledger_ok':ok,'ledger_bad':bad}
for name in ['pilot_results','final_results']:
 p=base/(name+'.csv'); rows=list(csv.DictReader(open(p))) if p.exists() else []
 groups=sorted(set(r['group'] for r in rows)); worlds=sorted(set(r['world_id'] for r in rows)); finite=sum(1 for r in rows if all(math.isfinite(float(r[k])) for k in ['brier','net_wealth','max_drawdown','tail_loss']))
 res[name]={'rows':len(rows),'groups':groups,'worlds':len(worlds),'finite':finite}
res['status']='PASS' if bad==0 and res.get('pilot_results',{}).get('rows')==256 and res.get('final_results',{}).get('rows')==256 else 'FAIL'
res['synthetic_only']=True; res['no_real_market']=True
pathlib.Path(base/'ktb_h01_receipt.json').write_text(json.dumps(res,indent=2),encoding='utf-8'); print(json.dumps(res,indent=2))

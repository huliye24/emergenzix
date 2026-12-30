import csv, json, pathlib
base=pathlib.Path('.')
ledger=list(csv.DictReader(open(base/'s64/s64_01_reference_ledger.csv')))
rows_ok=rows_bad=0
for r in ledger:
 q=float(r['position_qty']); e=float(r['entry']); s=float(r['current_stop']); sign=1 if q>0 else -1
 ref=abs(q)*max(0.0,sign*(e-s)) if q else 0.0
 if abs(ref-float(r['reference_remaining_risk']))<1e-9: rows_ok+=1
 else: rows_bad+=1
feas=list(csv.DictReader(open(base/'s64/s64_04_feasibility.csv'))); f_ok=f_bad=0; current=[]
for r in feas:
 q=float(r['qty_rounded']); n=float(r['notional_usdt']); ex=r['executable'].strip().lower() in ('true','1'); ok=(q>0 and n>=float(r['min_notional_usdt']))
 if ex==ok: f_ok+=1
 else: f_bad+=1
 if abs(float(r['equity_usdt'])-9.69909972)<1e-6 and ex: current.append(r['symbol'])
cost=list(csv.DictReader(open(base/'s64/s64_04_cost_sensitivity.csv'))); c_ok=c_bad=0
for r in cost:
 af=float(r['atr_fraction']); price=45000.0 if r['symbol']=='BTCUSDT' else 1500.0; stop=price*af*2.5; bps=float(r['cost_bps_per_side']); ref=2*bps/10000*price/stop
 if abs(ref-float(r['round_trip_cost_R']))<1e-9: c_ok+=1
 else: c_bad+=1
res={'schema':'REHO-S64-KTB-VERIFY-v1','status':'PASS' if rows_bad==0 and f_bad==0 and c_bad==0 and not current else 'FAIL','ledger_rows':len(ledger),'ledger_ok':rows_ok,'ledger_bad':rows_bad,'feasibility_rows':len(feas),'feasibility_ok':f_ok,'feasibility_bad':f_bad,'cost_rows':len(cost),'cost_ok':c_ok,'cost_bad':c_bad,'current_equity_executable_assets':current,'synthetic_only':True,'no_real_market':True}
pathlib.Path('s64/ktb_s64_receipt.json').write_text(json.dumps(res,indent=2),encoding='utf-8'); print(json.dumps(res,indent=2))

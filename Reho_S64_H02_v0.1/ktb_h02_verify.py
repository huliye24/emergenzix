import csv,json,pathlib,math
base=pathlib.Path('.'); led=list(csv.DictReader(open(base/'ledgers/h02_0_ledger.csv'))); ok=bad=0
for r in led:
 q=float(r['qty']); e=float(r['entry']); s=float(r['current_stop']); init=float(r['initial_stop']); sign=1 if q>0 else -1
 a1=abs(q)*max(0.0,sign*(e-s)); lock=abs(q)*max(0.0,sign*(s-e)); a0=abs(q)*abs(e-s); ir=abs(q)*abs(e-init)
 if abs(a1-float(r['A1_remaining_risk']))<1e-9 and abs(lock-float(r['A1_locked_profit']))<1e-9 and abs(a0-float(r['A0_remaining_risk']))<1e-9 and abs(ir-float(r['initial_risk']))<1e-9: ok+=1
 else: bad+=1
s50=list(csv.DictReader(open(base/'sn50/sn50_mask_results.csv'))); sn=list(csv.DictReader(open(base/'sn8/sn8_summary.csv'))); s8=list(csv.DictReader(open(base/'sn8/sn8_survival.csv')))
mask0=[r for r in s50 if r['mask']=='0']; masks=sorted(set(int(r['mask']) for r in s50))
diag=json.load(open(base/'sn8/sn8_clock_diagnostics.json'))
res={'schema':'REHO-S64-H02-KTB-VERIFY-v1','ledger_rows':len(led),'ledger_ok':ok,'ledger_bad':bad,'sn50_rows':len(s50),'sn50_masks':masks,'sn50_mask0_reads':sorted(set(r['state64_reads'] for r in mask0)),'sn50_splits':sorted(set(r['split'] for r in s50)),'sn8_survival_rows':len(s8),'sn8_summary_rows':len(sn),'sn8_diagnostics':diag,'status':'PASS' if bad==0 and masks==list(range(8)) and all(r['state64_reads']=='0' for r in mask0) and len(s8)==1024 and all(x['status']=='incomplete' for x in diag) else 'FAIL','synthetic_only':True,'no_real_market':True}
pathlib.Path('independent_verification/ktb_h02_receipt.json').write_text(json.dumps(res,indent=2),encoding='utf-8'); print(json.dumps(res,indent=2))

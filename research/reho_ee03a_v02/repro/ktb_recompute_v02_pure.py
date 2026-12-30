import csv, json, pathlib, math
ROOT=pathlib.Path(__file__).resolve().parent; IN=ROOT/'ktb_inputs'
def brier(y,p): return sum((a-b)**2 for a,b in zip(y,p))/len(y)
def ll(y,p):
 p=[min(max(x,1e-12),1-1e-12) for x in p]; return -sum(a*math.log(b)+(1-a)*math.log(1-b) for a,b in zip(y,p))/len(y)
def ap(y,p):
 o=sorted(range(len(y)),key=lambda i:-p[i]); total=sum(y); tp=fp=0; out=0; i=0
 while i<len(y):
  j=i
  while j+1<len(y) and p[o[j+1]]==p[o[i]]: j+=1
  t=sum(y[o[k]] for k in range(i,j+1)); n=j-i+1; tp+=t; fp+=n-t; out+=(tp/(tp+fp))*(t/total); i=j+1
 return out
def main():
 th=json.load(open(IN/'thresholds.json')); metrics=[]; mism={};
 for s in ['S01','S02']:
  rows=list(csv.DictReader(open(IN/f'selection_{s}.csv'))); y=[int(r['label']) for r in rows]; mism[s]=sum(int(float(r['future_max'])>th[s]) != int(r['label']) for r in rows)
  sm={(r['system'],r['mode']):r for r in csv.DictReader(open(IN/'selection_metrics.csv')) if r['split']=='sealed'}
  for mode in ['V1','V2','V3','V4','V5']:
   p=[float(r[mode+'_p']) for r in rows]; row=sm[(s,mode)]; thr=float(row['threshold']); a=[x>=thr for x in p]; pos=max(sum(y),1); neg=max(len(y)-sum(y),1)
   val={'brier':brier(y,p),'log_loss':ll(y,p),'missed':sum((not aa) and yy for aa,yy in zip(a,y))/pos,'recall':sum(aa and yy for aa,yy in zip(a,y))/pos,'fpr':sum(aa and not yy for aa,yy in zip(a,y))/neg}
   errs={k:abs(val[k]-float(row[k])) for k in val}; metrics.append((s,mode,max(errs.values()),val['brier'],val['missed']))
 calr=list(csv.DictReader(open(IN/'calibration_predictions.csv'))); h2={}
 for src in ['S01','S02']:
  c1=[r for r in calr if r['source']==src and r['group']=='C1']; c4=[r for r in calr if r['source']==src and r['group']=='C4']; y=[int(r['label']) for r in c1]
  p1=[float(r['p_calibrated']) for r in c1]; p4=[float(r['p_calibrated']) for r in c4]
  h2[src]={'brier_skill':1-brier(y,p4)/brier(y,p1),'logloss_skill':1-ll(y,p4)/ll(y,p1),'brier_C1':brier(y,p1),'brier_C4':brier(y,p4),'ap_C1':ap(y,p1),'ap_C4':ap(y,p4)}
 out={'schema':'REHO-EE03A-V02-KTB-RECEIPT-v1','host':'kairos-ktb-01','implementation':'pure Python 3; no numpy/pandas','status':'PASS' if all(v==0 for v in mism.values()) and max(x[2] for x in metrics)<1e-6 else 'FAIL','label_mismatches':mism,'selection_metric_checks':metrics,'h2_calibration':h2,'note':'Independent KTB recomputation from compact frozen CSVs; no GPU.'}
 (ROOT/'ktb_receipt.json').write_text(json.dumps(out,indent=2)); print(json.dumps({'status':out['status'],'mismatches':mism,'h1_max_error':max(x[2] for x in metrics),'h2':h2},indent=2))
if __name__=='__main__': main()

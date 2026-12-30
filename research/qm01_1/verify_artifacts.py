"""Post-run release check. Never calls a trading or data endpoint."""
import json
import math
from openpyxl import load_workbook
from contract import OUT,ROOT,H,sha,require,save,frozen
from run_qm01_1 import bundles,read,validate
from engine import ARMS


def verify():
    plan=validate(frozen())
    count=0
    serial=set()
    events=0
    for d in bundles():
        spec=d['spec']
        require(spec['seed'] not in serial)
        serial.add(spec['seed'])
        a,b=d['rows'][:2]
        for x,y in zip(a['path'],b['path']):
            for name in ('actions','lots','fills','flags','schedule','price'):
                require(x[name]==y[name],name)
            require(math.isclose(x['equity'],y['equity'],abs_tol=1e-8))
        for record in d['rows']:
            previous=None
            seen=set()
            entries=set()
            for r in record['path']:
                t=r['event_ms']
                require(r['available_ms']==t+1 and r['open_ms']==t-H+1)
                require(previous is None or t-previous==H)
                previous=t
                for s,label,side,act in r['actions']:
                    require((s,t) not in seen and len(label)==6)
                    require((t+1)%(6*H if s=='BTCUSDT' else H)==0)
                    seen.add((s,t))
                for s,origin,due,kind in r['schedule']:
                    require(origin==t and due>=r['available_ms'])
                    entries.add((s,due,kind))
                require(len(r['fill_ms'])==len(r['fills']))
                grouped=set()
                for moment,fill in zip(r['fill_ms'],r['fills']):
                    s,q,ref,price,fee,reason=fill
                    require(abs(q*1000-round(q*1000))<1.e-6)
                    if reason in ('probe','add','partial','plan_exit'):
                        code='tranche_exit' if reason=='partial' else reason
                        intent=(s,moment,code)
                        if intent in grouped:
                            require(code=='plan_exit','unexpected duplicate fill')
                        else:
                            entries.remove(intent)
                            grouped.add(intent)
                    require(moment is None or r['open_ms']<=moment<=t)
                    require(reason=='stop' or moment is not None)
                require(abs(r['risk'][2]-r['risk'][1]-r['risk'][3])<1e-9)
                events+=1
            require(not record['path'][-1]['lots'])
            count+=1
    k=read(OUT/'ktb_receipt.json')
    require(count==len(ARMS)*len(plan['jobs'])==k['jobs'] and events==k['events'])
    book=load_workbook(OUT/'QM01_1.xlsx',read_only=True,data_only=True)
    require(book['Worlds'].max_row==count+1 and book['E01'].max_row==16)
    require(not read(OUT/'historical.json')['history_executed'])
    for i in range(1,7):
        for ext in ('fig','pdf','png'):
            require((OUT/'figures'/f'Fig{i:02d}.{ext}').stat().st_size>1000)
    for name in ('QM01_1_paper.pdf','QM01_1_engineering_CN.pdf'):
        require((OUT/name).read_bytes().startswith(b'%PDF'))
    result=dict(worlds=len(serial),paths=count,events=events,receipt=sha(OUT/'ktb_receipt.json'),
                paired_tape='PASS',utc='PASS',risk_identity='PASS',historical='HOLD',
                gate=read(OUT/'summary.json')['status'])
    save(OUT/'verification.json',result)
    print(result)


if __name__=='__main__':
    verify()

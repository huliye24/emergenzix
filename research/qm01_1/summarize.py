import csv
from collections import Counter
import json
from openpyxl import Workbook
from openpyxl.styles import Font, PatternFill
from openpyxl.utils import get_column_letter
from contract import OUT, require, save, sha
from summary_stats import block
from engine import ARMS


def report(stream,receipt):
    rows=[];events=0;actions=Counter();fills=Counter()
    with (OUT/'curve.csv').open('w',newline='') as f:
        writer=csv.writer(f)
        writer.writerow(['arm','step','net','dd','remaining','locked','distance','gross'])
        for d in stream:
            spec=d['spec']
            for j,r in enumerate(d['rows']):
                path=r['path']
                events+=len(path)
                rows.append(dict(world=spec['id'],kind=spec['kind'],split=spec['split'],phase=spec['phase'],
                                 stress=spec['stress'],arm=r['arm'],**r['metrics']))
                if r['arm']=='A0':
                    for e in path:
                        fills.update(v[-1] for v in e['fills'])
                        actions.update(v[-1] for v in e['actions'])
                        actions.update(x for x in e['flags'] if x.startswith(('REJECT','MISSING','EXIT_')))
                if spec['id']=='synthetic-trend-004':
                    peak=d['capital']
                    for i,e in enumerate(path):
                        peak=max(peak,e['equity'])
                        writer.writerow([j+1,i,e['equity'],1-e['equity']/peak,e['risk'][1],e['risk'][3],
                                         e['risk'][2],e['equity']+e['fees']+e['slip']])
    require(len(rows)==receipt['jobs'] and events==receipt['events'])
    phases={p:block(rows,p) for p in ['synthetic','monte-carlo']}
    decision='SUPPORTED_SYNTHETIC_ONLY' if all(p['supported'] for p in phases.values()) else 'NOT_SUPPORTED'
    result=dict(status=decision,phases=phases,events=events,paths=len(rows),counts=dict(fills),actions=dict(actions),
                history='HOLD_D01',SN8='INCOMPLETE_4H_EQUITY',promotion=False,freeze_sha256=sha(OUT/'frozen.json'))
    save(OUT/'summary.json',result)
    with (OUT/'metrics.csv').open('w',newline='') as f:
        w=csv.DictWriter(f,fieldnames=rows[0].keys())
        w.writeheader();w.writerows(rows)
    wb=Workbook()
    wb.remove(wb.active)
    def sheet(name,values):
        ws=wb.create_sheet(name)
        ws.append(list(values[0]))
        for r in values:
            ws.append(list(r.values()))
        for cell in ws[1]:
            cell.font=Font(bold=True,color='FFFFFF')
            cell.fill=PatternFill('solid',fgColor='153F55')
        for i,key in enumerate(values[0],1):
            ws.column_dimensions[get_column_letter(i)].width=max(16,len(key)+4,33 if key=='world' else 0)
        ws.freeze_panes='B2';ws.auto_filter.ref=ws.dimensions
    sheet('Sealed',[dict(phase=p,arm=a,worlds=v['n'],**v['means'][a]) for p,v in phases.items() for a in ARMS])
    sheet('Paired',[dict(phase=p,contrast=a,**val) for p,v in phases.items() for a,val in v['paired'].items()])
    sheet('Worlds',rows)
    sheet('KTB',[{k:str(v) if isinstance(v,list) else v for k,v in receipt.items()}])
    sheet('E01',[dict(zip(['event','request','fill','mark','barrier','status','executed','qty','balance','wealth',
                           'fee','cumulativeFees','initial','remaining','distance','locked','protection','usedMark'],
                          map(float,r))) for r in csv.reader((OUT/'reference.csv').read_text().splitlines())])
    sheet('A0 events',[dict(event=k,count=v) for k,v in (fills+actions).items()])
    sheet('Limits',[dict(gate=k,status=v) for k,v in [('Synthetic',decision),('SN8','INCOMPLETE 4h'),
          ('Historical','HOLD D01'),('Promotion','DISABLED')]])
    wb.save(OUT/'QM01_1.xlsx')
    print(decision,events,len(rows))

from pathlib import Path
import json,hashlib
P=json.loads(Path(__file__).with_name('protocol.json').read_text())
TEST=tuple(P['unseen'])
TASKS=[f'm{m}d{d}s{s}' for m in range(4) for d in range(5) for s in range(4)]

def coords(t):
    if t not in TASKS:raise ValueError(t)
    return tuple(int(t[i]) for i in (1,3,5))

def size(w):
    return 9*(12*w*w+13*w)+(9+16+2+194)*w+194

def queue(slot):
    # Block on seed pair. Every slot receives exactly half of each cell.
    return [f'm{m}d{d}s{2*b+((slot+m+d+b)%2)}'
            for b in range(2) for d in (4,0,1,3,2) for m in (3,1,2,0)]

def handoff(d,ready):
    if d.get('status')!='SCORED' or not ready:return False
    if d.get('job')!='e8000000' or d.get('manifest')!='b37dcc9130d149b23153866df9701f9e1b6f4ca2e943bb32f7f51d024287018c':return False
    expected={f'{g}{i}':800 if g=='A' else 24800 for g in 'ABCD' for i in range(4)}
    return sorted(d.get('done',[]))==sorted(expected) and d.get('steps')==expected

def sha(p):
    with open(p,'rb') as f:return hashlib.file_digest(f,'sha256').hexdigest()

def freeze(pilots,manifest):
    if len(pilots)!=8:raise ValueError('missing pilot')
    details={}
    for slot in (0,1):
        costs=0.
        for i,w in enumerate(P['width']):
            p=pilots[f'{slot}:p{i}']
            assert p['parameters']==size(w) and p['step']==P['probe_steps']
            assert 0<p['reserved_mib']<P['reserved_mib'] and p['samples_s']>0
            costs+=(8*P['pre']+10*P['adapt'])*P['batch']/p['samples_s']
        details[str(slot)]=costs
    return dict(protocol=P,manifest=manifest,pilots=pilots,projected_active_s=details)

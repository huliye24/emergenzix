"""Fixed E08.1 research action for the existing J3 relay. No remote paths or commands."""
import base64,hashlib,json,math,re,struct
from pathlib import Path as P
R=P.home()/'reho-e08-v1'
CHUNK=96*1026*4
COUNT=96
def need(x):
    if not x:raise ValueError('E08 invalid receipt')
def sha(b):return hashlib.sha256(b).hexdigest()
def read(n):return json.loads((R/n).read_bytes())
def publish(n,b):
    f=R/n
    if f.exists():need(f.read_bytes()==b)
    else:
        tmp=R/(n+'.tmp')
        tmp.write_bytes(b)
        tmp.replace(f)
def valid(h):
    need(type(h)==list and len(h)==2 and all(type(x)==str and re.fullmatch('[0-9a-f]{64}',x) for x in h))
    return h
def check_report(r):
    def matrix(z,width,limit):
        need(type(z)==list and 0<len(z)<=limit)
        for row in z:
            need(type(row)==list and len(row)==width and all(type(x) in (int,float) and abs(x)<1e6 for x in row))
    need(set(r)==set('summary effects noise cal paths truth curves'.split()))
    need(len(r['summary'])==18)
    for x in r['summary']:matrix(x,13,2);need(len(x)==2)
    for key,w,n in [('effects',7,30),('noise',5,32),('cal',6,80),('paths',129,6),('curves',5,2048)]:
        matrix(r[key],w,n)
    matrix([r['truth']],32,1)
def channel(role,doc):
    need(doc[0]=='E08' and len(doc)>=2 and role in (0,4,6))
    action=doc[1]
    if doc==['E08','ping']:return [8,role]
    if role in (0,6):
        if not (R/'ready.json').exists():return []
        h=valid(read('ready.json'))
        if role==6:
            need(doc==['E08','verified'] or (action=='archive' and len(doc)==3))
            if not (R/'ktb.json').exists():return []
            need(read('ktb.json')==h)
            r=read('report.json')
            check_report(r)
            need(sha((R/'report.json').read_bytes())==h[1])
            if action=='verified':return [h,base64.b64encode((R/'report.json').read_bytes()).decode()]
            i=doc[2]
            need(type(i)==int and 0<=i<COUNT)
            with (R/'paths.bin').open('rb') as f:
                f.seek(i*CHUNK)
                b=f.read(CHUNK)
            need(len(b)==CHUNK)
            return [i,base64.b64encode(b).decode()]
        if doc==['E08','ready']:return h
        if action=='get' and len(doc)==3:
            i=doc[2]
            need(type(i)==int and 0<=i<COUNT)
            with (R/'paths.bin').open('rb') as f:
                f.seek(i*CHUNK)
                b=f.read(CHUNK)
            need(len(b)==CHUNK)
            return [i,base64.b64encode(b).decode()]
        if doc==['E08','stats']:
            r=read('report.json')
            check_report(r)
            return [h,base64.b64encode((R/'report.json').read_bytes()).decode()]
        if doc==['E08','accept',h]:
            publish('ktb.json',json.dumps(h).encode())
            return [1]
    if role==4:
        if action=='put' and len(doc)==4:
            i,b=doc[2:]
            need(type(i)==int and 0<=i<COUNT)
            arr=base64.b64decode(b,validate=True)
            need(len(arr)==CHUNK and all(abs(x)<1e5 for x, in struct.iter_unpack('<f',arr)))
            publish('part-%02d'%i,arr)
            return [i]
        if action=='commit' and len(doc)==4:
            h=valid(doc[2])
            raw=base64.b64decode(doc[3],validate=True)
            need(sha(raw)==h[1])
            check_report(json.loads(raw))
            publish('report.json',raw)
            publish('incoming.json',json.dumps(h).encode())
            return [1]
        if doc==['E08','receipt']:
            return valid(read('verified.json')) if (R/'verified.json').exists() else []
    raise ValueError('action')

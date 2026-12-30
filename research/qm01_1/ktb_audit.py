"""One-shot independent arithmetic replay. Only anonymised synthetic numerical tapes."""
import socket
import csv
import gzip
import hashlib
import json
import math
from pathlib import Path
from datetime import datetime,timezone


def check(ok):
    if not ok:
        raise ValueError('independent check failed')


def digest(p):
    return hashlib.sha256(Path(p).read_bytes()).hexdigest()


def verify():
    start=datetime.now(timezone.utc)
    worst=0.
    count=0
    def close(a,b):
        nonlocal worst,count
        err=abs(a-b)
        check(math.isfinite(err) and err<1e-7)
        count+=1
        worst=max(worst,err)
    book=1000.
    units=mark=fees=stop=entry=r=0.
    seen=set()
    with open('reference.csv') as f:
        for row in csv.reader(f):
            i,q,p,m,s,valid,*y=map(float,row)
            if i in seen or valid!=1:
                q=0.
            if i not in seen and valid:
                mark=m
                if valid==1:
                    stop=s
                    if units==0 and q:
                        entry=p
                        r=abs(entry-stop)
            seen.add(i)
            fee=abs(q)*p/2000
            book-=q*p+fee
            units+=q
            fees+=fee
            v=units*(entry-stop)
            expected=[q,units,book,book+units*mark,fee,fees,abs(units)*r,max(v,0),abs(v),
                      max(-v,0),abs(units*(mark-stop)),mark]
            check(len(y)==12)
            for u,x in zip(expected,y):
                close(u,x)
    check(count==180)
    jobs=events=0
    pairs={}
    with gzip.open('audit.jsonl.gz','rt') as f:
        for line in f:
            item=json.loads(line)
            if isinstance(item,dict):
                head=item
                if jobs:
                    check(remaining==0)
                jobs+=1
                remaining=head['n']
                wealth=high=head['initial']
                a=[0.,0.]
                last=[0.,0.]
                fees=drag=dd=0.
                returns=[]
                prior=None
                tape=hashlib.sha256()
                continue
            tm,avail,prices,fills,lots,expected=item
            check(avail==tm+1 and (prior is None or tm-prior==14400000))
            prior=tm
            tape.update(json.dumps(fills).encode())
            old=wealth
            wealth+=sum(x*(p-q) for x,p,q in zip(a,prices,last))
            for i,q,p,px,fee in fills:
                close(px,p*(1+math.copysign(head['slip'],q)))
                close(fee,abs(q)*px*head['fee'])
                wealth+=q*(prices[i]-px)-fee
                a[i]+=q
                fees+=fee
                drag+=q*(px-p)
            last=prices
            for i in (0,1):
                close(a[i],sum(t[1] for t in lots if t[0]==i))
            original=loss=locked=protect=0.
            for i,q,entry,stop,init in lots:
                original+=abs(q*(init-entry))
                gain=q*(stop-entry)
                loss+=max(0.,-gain)
                locked+=max(0.,gain)
                protect+=abs(q*(prices[i]-stop))
            values=[wealth,wealth-sum(q*p for q,p in zip(a,prices)),fees,drag,original,loss,loss+locked,locked,protect]
            check(len(expected)==len(values))
            for x,y in zip(expected,values):
                close(x,y)
            high=max(high,wealth)
            dd=max(dd,1-wealth/high)
            returns.append((old-wealth)/old)
            events+=1
            remaining-=1
            if not remaining:
                for q in a:
                    close(q,0.)
                close(wealth,head['final'])
                close(dd,head['dd'])
                losses=sorted(returns,reverse=True)[:math.ceil(.05*len(returns))]
                close(max(0.,sum(losses)/len(losses)),head['tail'])
                if head['arm']=='A0':
                    pairs[head['id']]=tape.digest()
                if head['arm']=='A1':
                    check(pairs.pop(head['id'])==tape.digest())
    check(jobs>0 and remaining==0 and not pairs)
    result=dict(status='PASS_INDEPENDENT_SYNTHETIC_ACCOUNTING',node_digest=hashlib.sha256(socket.gethostname().encode()).hexdigest(),reference_values=180,
                jobs=jobs,events=events,numeric_checks=count,max_abs_error=worst,
                input_sha256=digest('audit.jsonl.gz'),reference_sha256=digest('reference.csv'),
                verifier_sha256=digest(__file__),started=start.isoformat(),finished=datetime.now(timezone.utc).isoformat(),
                excluded=['private policy','market data','live execution'])
    Path('ktb_receipt.json').write_text(json.dumps(result,indent=2))
    print(json.dumps(result))


if __name__=='__main__':
    verify()

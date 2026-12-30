"""QM01.1 offline runner. Every input, config and output is bound to a local freeze."""
import argparse
import csv
import gzip
import json
import math
import os
import platform
import subprocess
import time
from datetime import datetime,timezone
from pathlib import Path
from statistics import mean
from contract import ROOT, OUT, ARCHIVE, SYMS, require, save, sha, frozen
from checks import parity, reference
from market import world, KINDS, LENGTH
from engine import ARMS, BASE, STRESS, simulate, rebook, metrics

REPO=ROOT.parents[1]
D01=REPO/'Reho_BTC_Financial_Validation_v0.1/d01'
OLD=REPO/'Reho_QM01_v0.1'
FILES=['contract.py','market.py','engine.py','checks.py','test_runner.py','ktb_audit.py','run_qm01_1.py','run_qm01_1.m','summary_stats.py','summarize.py']
PLAN=OUT/'frozen.json'


def read(p):
    return json.loads(p.read_bytes())


def hashes():
    return {n:sha(ROOT/n) for n in FILES}


def sources():
    return {str(p.relative_to(REPO)):sha(p) for p in [OLD/'python/qm01_core.py',OLD/'POST_RUN_MANIFEST.json',
            OLD/'negative_results.md',D01/'D01_MANIFEST.json',D01/'audit/verification.json']}


def job(c,spec):
    rows=[];data=world(spec)
    a=None
    cost=spec['cost']
    start=float(c.cfg['capital_usdt'])
    for arm in ARMS:
        path=rebook(a,start) if arm=='A1' else simulate(c,data,spec,arm,cost)
        if arm=='A0':
            a=path
        score=metrics(path,start)
        rows.append(dict(arm=arm,metrics=score,path=path))
    require(rows[0]['metrics']['tape']==rows[1]['metrics']['tape'])
    return dict(spec=spec,capital=start,rows=rows)


def spec_for(kind,i,phase):
    k=KINDS.index(kind)
    mc=phase=='monte-carlo'
    seed={'synthetic':64110000,'monte-carlo':64120000,'pilot':64130000}[phase]+k*1000+i
    split='sealed' if mc or i>=4 else ('train' if i<2 else 'valid')
    # A new world for each stress draw, never a duplicate fee replay counted as new data.
    level=i%4
    cost=BASE
    if mc:
        cost=[BASE,dict(BASE,fee=.001,slip=.0015),dict(BASE,delay=2,fail=.12),STRESS][level]
    return dict(id=f'{phase}-{kind}-{i:03}',seed=seed,kind=kind,phase=phase,split=split,
                cost=cost,stress=level if mc else 0)


def freeze(c):
    require(not PLAN.exists(),'immutable freeze already present')
    for n in ('preflight','baseline-parity','ledger-verify'):
        require(read(OUT/(n+'.json'))['code']==hashes())
    trials=[]
    for k in KINDS:
        begin=time.perf_counter()
        x=job(c,spec_for(k,0,'pilot'))
        trials.append(time.perf_counter()-begin)
        require(len(x['rows'])==len(ARMS))
    per=max(trials)
    n=16 if per<=1.25 else 8
    mc=16 if per<=1.25 else 8
    jobs=[spec_for(k,i,stage) for stage,size in [('synthetic',n),('monte-carlo',mc)] for k in KINDS for i in range(size)]
    require(len(set(x['seed'] for x in jobs))==len(jobs))
    data=dict(version='QM01.1',source=ARCHIVE,private_files=c.hashes,inputs=sources(),code=hashes(),
              pilot_seconds=trials,reference=sha(OUT/'reference.csv'),jobs=jobs,arms=ARMS,
              clock_ms=14400000,events=LENGTH,training='none',timestamp=datetime.now(timezone.utc).isoformat(),
              gate='No promotion. Sealed mean net wealth gain over A1 with positive paired 95% lower bound, no worse mean DD, tail or breach in sealed and MC.',
              git=subprocess.check_output(['git','rev-parse','HEAD'],cwd=ROOT,text=True).strip())
    save(PLAN,data)
    print('pilot',trials,'jobs',len(jobs),'hash',sha(PLAN))


def validate(c):
    f=read(PLAN)
    require(f['code']==hashes() and f['inputs']==sources() and f['private_files']==c.hashes and
            f['reference']==sha(OUT/'reference.csv'),'freeze mismatch')
    return f


def process(c,phase,resume):
    plan=validate(c)
    for spec in plan['jobs']:
        if spec['phase']!=phase:
            continue
        dest=OUT/(spec['id']+'.json.gz')
        receipt=dest.with_suffix('.sha')
        if dest.exists() and receipt.exists():
            require(resume and receipt.read_text()==sha(PLAN)+' '+sha(dest),'immutable slice mismatch')
            continue
        require(not dest.exists() and not receipt.exists(),'incomplete receipt HOLD')
        result=job(c,spec)
        tmp=dest.with_suffix('.part')
        tmp.write_bytes(gzip.compress(json.dumps(result,separators=(',',':'),allow_nan=False).encode(),compresslevel=3,mtime=0))
        tmp.replace(dest)
        receipt.write_text(sha(PLAN)+' '+sha(dest))
        print(spec['id'],flush=True)


def bundles():
    for spec in read(PLAN)['jobs']:
        dest=OUT/(spec['id']+'.json.gz')
        require(dest.with_suffix('.sha').read_text()==sha(PLAN)+' '+sha(dest))
        with gzip.open(dest) as f:
            d=json.load(f)
        require(d['spec']==spec and [r['arm'] for r in d['rows']]==list(ARMS))
        yield d


def audit_input(c):
    validate(c)
    p=OUT/'audit.jsonl.gz'
    with (OUT/'audit.tmp').open('wb') as raw, gzip.GzipFile(filename='',fileobj=raw,mode='wb',mtime=0) as output:
        def emit(o):
            output.write(json.dumps(o,allow_nan=False,separators=(',',':')).encode()+b'\n')
        for d in bundles():
            spec=d['spec']
            for row in d['rows']:
                metric=row['metrics']
                emit(dict(id=spec['id'],initial=d['capital'],arm=row['arm'],n=len(row['path']),
                          final=metric['final'],dd=metric['drawdown'],tail=metric['tail_loss'],
                          fee=spec['cost']['fee'],slip=spec['cost']['slip']))
                for e in row['path']:
                    emit([e['event_ms'],e['available_ms'],e['price'],
                          [[SYMS.index(f[0]),*f[1:5]] for f in e['fills']],
                          [[SYMS.index(v[0]),*v[1:]] for v in e['lots']],
                          [e['equity'],e['cash'],e['fees'],e['slip'],*e['risk'],e['protection']]])
    (OUT/'audit.tmp').replace(p)
    print('KTB numeric input',sha(p))


def historical(c):
    validate(c)
    d=read(D01/'D01_MANIFEST.json')
    v=read(D01/'audit/verification.json')
    # Explicitly unsupported until a new immutable protocol validates all four proofs.
    save(OUT/'historical.json',dict(status='HOLD',rights=v['D01_A_rights'],manifest=d['status'],
        utc=v['D01_B_temporal'],independent=v['D01_D_independent_verify'],same_hash_khs_ktb=False,
        history_executed=False,SN8='INCOMPLETE_4H_EQUITY',SN50='NOT_EVALUATED'))
    print('HOLD D01. No historical return.')


def independent(c):
    plan=validate(c)
    r=read(OUT/'ktb_receipt.json')
    require(r['node_digest']=='72604f595489dac717cd9971821e454741e6a59ee4da4cdaf86b809c30116f7a','expected KTB node')
    require(r['input_sha256']==sha(OUT/'audit.jsonl.gz') and r['verifier_sha256']==sha(ROOT/'ktb_audit.py')
            and r['reference_sha256']==plan['reference'] and r['status']=='PASS_INDEPENDENT_SYNTHETIC_ACCOUNTING'
            and r['jobs']==len(plan['jobs'])*len(ARMS))
    from summarize import report
    report(bundles(),r)


def main():
    ap=argparse.ArgumentParser()
    ap.add_argument('--stage',required=True,choices=['preflight','baseline-parity','ledger-verify','freeze',
        'synthetic','monte-carlo','historical','audit-input','independent-verify'])
    ap.add_argument('--resume',action='store_true')
    a=ap.parse_args()
    t=time.time()
    c=frozen()
    if a.stage=='freeze':
        freeze(c)
    elif a.stage in ('synthetic','monte-carlo'):
        process(c,a.stage,a.resume)
    elif a.stage=='historical':
        historical(c)
    elif a.stage=='audit-input':
        audit_input(c)
    elif a.stage=='independent-verify':
        independent(c)
    else:
        require(not PLAN.exists(),'sealed preflight')
        if a.stage=='preflight':
            d=dict(inputs=sources(),archive=ARCHIVE,python=platform.python_version(),frozen_files=c.hashes)
        elif a.stage=='baseline-parity':
            d=parity(c)
        else:
            d=reference(OUT/'reference.csv')
        save(OUT/(a.stage+'.json'),dict(code=hashes(),**d))
        print(a.stage,'PASS',d if a.stage!='preflight' else 'source pin checked')
    with (OUT/'stages.jsonl').open('a') as f:
        print(json.dumps(dict(stage=a.stage,start=t,end=time.time())),file=f)


if __name__=='__main__':
    main()

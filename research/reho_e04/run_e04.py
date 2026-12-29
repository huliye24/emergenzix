"""E04-v0.1. Execute from this directory. Frozen scientific files are immutable."""
import os
for v in ('OPENBLAS_NUM_THREADS','MKL_NUM_THREADS','OMP_NUM_THREADS','NUMEXPR_NUM_THREADS'):
    os.environ[v]='1'
import argparse,sys,time,hashlib,json,platform,datetime,traceback,shutil
from pathlib import Path
from collections import defaultdict
import numpy as np
P=Path
PARENT=P('../reho_e03')
sys.path.insert(0,str(PARENT.resolve()))
from dynamics import TRUE,batch,fit,trace
from forecast import evaluate,learn,ARM,O,H
from scoring import grid_score,diag_score,decide,write,bootstrap
CONF=P('configs/e04_v01.yaml')
C=json.loads(CONF.read_bytes())
GRID=[(p,s) for p in C['p'] for s in C['sigma']]
CODE=['run_e04.py','dynamics.py','scoring.py','forecast.py','PROTOCOL.md','configs/e04_v01.yaml',
      'configs/models_exp1.json','configs/models_exp2.json','../reho_e03/run_e03.py','../reho_e03/freeze_manifest.json']
def sha(p):
    with P(p).open('rb') as f:return hashlib.file_digest(f,'sha256').hexdigest()
def dump(path,x):
    with P(path).open('x',encoding='utf8') as f:
        json.dump(x,f,indent=2,allow_nan=False,default=lambda a:a.item())
def manifest():
    return {k:sha(k) for k in CODE}
def verify_source():
    m=json.loads((PARENT/'freeze_manifest.json').read_bytes())
    source=(PARENT/'run_e03.py').read_bytes()
    assert hashlib.sha256(source.replace(b'\r\n',b'\n').replace(b'\n',b'\r\n')).hexdigest()==m['code_sha256']
    for i in [1,2]:
        name=f'models_exp{i}.json'
        assert sha(P('configs')/name)==m['files_sha256'][name]
    assert C['seed']==20270104 and C['origins']==O and C['h']==H and C['M']==64
    assert sys.flags.optimize==0
def bundle(folder):
    return {str(k):sha(k) for k in sorted(folder.rglob('*')) if k.is_file()}
def record(folder,name,**kw):
    with (folder/'stages.jsonl').open('a',encoding='utf8') as f:
        print(json.dumps(dict(event=name,utc=datetime.datetime.now(datetime.timezone.utc).isoformat(),**kw)),file=f,flush=True)
def core(folder,stage,seed,n,cells):
    valid=stage=='develop'
    split=1 if valid else 2
    tables=defaultdict(list)
    ix=bootstrap(n,seed)
    key='valid' if valid else 'sealed'
    target=folder/key;target.mkdir()
    if valid:
        train=[batch(seed,2,0,g,24) for g in range(8)]
        np.savez(target/'mechanism_train.npz',x=[v[0] for v in train],s=[v[1] for v in train])
        pure=[batch(seed,3,0,g,24) for g in range(8)]
        np.savez(target/'pure_train.npz',x=[v[0] for v in pure],s=[v[1] for v in pure])
        pars=fit(pure)
        rules=[]
    else:
        lock=json.loads((folder/'valid/rules.json').read_bytes())
        pars=np.array(lock['params']);rules=lock['policy']
    for g in range(cells):
        p,s=GRID[g]
        if valid:
            tr=batch(seed,1,0,g,24,p,s)
            np.savez(target/f'train{g}.npz',x=tr[0],s=tr[1])
            train_y=tr[0]
        else:train_y=np.load(folder/f'valid/train{g}.npz')['x']
        raw=batch(seed,1,split,g,n,p,s)
        np.savez(target/f'grid{g}.npz',x=raw[0],s=raw[1],aux=raw[2])
        model=evaluate(p,s,train_y,raw,pars,[seed,5,split,g],target,f'grid{g}')
        if valid:rules.append(learn(model))
        grid_score(tables,p,s,model,rules[g],ix)
        record(folder,'checkpoint',phase=key,grid=g)
    if valid:
        dump(target/'rules.json',dict(params=pars.tolist(),policy=rules))
    sets=[batch(seed,2,split,g,n) for g in range(8)]
    x=np.concatenate([v[0] for v in sets])
    states=np.concatenate([v[1] for v in sets])
    clock,roll,probs,picks=trace(x,pars)
    np.savez(target/'diagnostics.npz',x=x,s=states,clock=clock,roll=roll,probs=probs,picks=picks)
    diag_score(tables,clock,roll,probs,picks,ix)
    for name,rows in tables.items():write(target/(name+'.csv'),rows)
    if not valid and cells==12:
        dump(target/'decisions.json',decide(tables))
    dump(folder/(key+'_files.json'),bundle(target))

def main():
    cli=argparse.ArgumentParser(description=__doc__)
    sub=cli.add_subparsers(dest='cmd',required=True)
    sub.add_parser('smoke')
    sub.add_parser('preregister').add_argument('--seed',required=True,type=int)
    sub.add_parser('develop').add_argument('--config',type=Path,required=True)
    sub.add_parser('freeze');sub.add_parser('sealed-test')
    args=cli.parse_args();cmd=args.cmd
    verify_source()
    root=P('smoke') if cmd=='smoke' else P('results')
    root.mkdir(exist_ok=True)
    start=time.monotonic()
    env=dict(git=os.environ.get('E04_SHA','unversioned'),protocol=sha('PROTOCOL.md'),
             code=manifest(),python=sys.version,numpy=np.__version__,os=platform.platform())
    record(root,cmd+'_start',**env)
    try:
        if cmd=='smoke':
            core(root,'develop',130417,2,1)
            core(root,'sealed-test',130417,2,1)
        elif cmd=='preregister':
            assert args.seed==C['seed'] and len(env['git'])==40
            dump(root/'preregistration.json',dict(seed=args.seed,config=C,**env))
        else:
            registration=json.loads((root/'preregistration.json').read_bytes())
            assert all(registration[k]==env[k] for k in env)
            if cmd=='develop':
                assert args.config.resolve()==CONF.resolve()
                core(root,cmd,C['seed'],16,12)
            elif cmd=='freeze':
                index=json.loads((root/'valid_files.json').read_bytes())
                assert index==bundle(root/'valid') and len(json.loads((root/'valid/rules.json').read_bytes())['policy'])==12
                dump(root/'freeze.json',dict(valid=index,registration=sha(root/'preregistration.json'),**env))
            else:
                freeze=json.loads((root/'freeze.json').read_bytes())
                assert all(freeze[k]==env[k] for k in env)
                assert freeze['valid']==bundle(root/'valid') and freeze['registration']==sha(root/'preregistration.json')
                dump(root/'SEALED.lock',dict(freeze=sha(root/'freeze.json'),git=env['git']))
                core(root,cmd,C['seed'],32,12)
    except BaseException:
        record(root,cmd+'_failed',trace=traceback.format_exc(),elapsed=time.monotonic()-start)
        raise
    dt=time.monotonic()-start
    record(root,cmd+'_done',elapsed=dt)
    print(cmd,'completed in',round(dt,3),'seconds')

if __name__=='__main__':main()

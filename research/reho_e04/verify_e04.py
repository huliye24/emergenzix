"""Standalone post-seal audit. No imports from the generator or its score code."""
import os
os.environ['OPENBLAS_NUM_THREADS']='1'
import csv,hashlib,json,time,datetime,sys
from pathlib import Path as P
import numpy as np
start=time.monotonic()
assert sys.flags.optimize==0
r=P('results');z=r/'sealed'
def data(p):return json.loads(p.read_bytes())
def digest(p):
    with P(p).open('rb') as file:return hashlib.file_digest(file,'sha256').hexdigest()
def rows(name):
    with (z/(name+'.csv')).open() as f:return list(csv.DictReader(f))
def close(a,b):np.testing.assert_allclose(np.asarray(a,float),np.asarray(b,float),atol=1e-9,rtol=1e-10)
lock=data(r/'SEALED.lock');freeze=data(r/'freeze.json')
assert lock['freeze']==digest(r/'freeze.json') and lock['git']==freeze['git']
assert freeze['registration']==digest(r/'preregistration.json')
assert freeze['valid']==data(r/'valid_files.json')
assert freeze['protocol']==digest('PROTOCOL.md')
for f,h in freeze['code'].items():assert digest(f)==h,f
for part in ['valid','sealed']:
    m=data(r/(part+'_files.json'))
    assert m=={str(f).replace('\\','/'):digest(f) for f in (r/part).iterdir()}
seen=set()
def unique(x):
    for row in x.reshape(-1,640):
        d=hashlib.sha256(row.tobytes()).digest()
        assert d not in seen and np.isfinite(row).all()
        seen.add(d)
for part,n in [('valid',16),('sealed',32)]:
    for g in range(12):
        x=np.load(r/part/f'grid{g}.npz')['x'];assert x.shape==(n,640);unique(x)
    x=np.load(r/part/'diagnostics.npz')['x'];assert x.shape==(8*n,640);unique(x)
for f in [*sorted((r/'valid').glob('train*.npz')),r/'valid/pure_train.npz',r/'valid/mechanism_train.npz']:unique(np.load(f)['x'])
assert len(seen)==1632
grid=rows('grid');assert len(grid)==720
indices=np.random.default_rng([20270104,999]).integers(32,size=(10000,32))
freq=np.zeros((10000,32),int);np.add.at(freq,(np.arange(10000)[:,None],indices),1)
def check(row,a,b):
    x,y=[v.reshape(32,5).mean(1) for v in [a,b]]
    ci=np.percentile(1-(freq@x)/(freq@y),[2.5,97.5])
    close([row['gain'],row['low'],row['high']],[1-x.mean()/y.mean(),*ci])
    assert int(row['wins'])==sum(x<y)
lag=[]; direct=0; scales=data(P('configs/models_exp1.json'))
for g in range(12):
    p=[.025,.05,.1,.2][g//3];s=[1,3,5][g%3]
    f=np.load(z/f'grid{g}-paths.npz');obs=np.load(z/f'grid{g}.npz')
    paths,truth,es,post=[f[k] for k in ['paths','truth','es','post']]
    assert paths.shape==(12,160,64,64) and np.isfinite(paths).all()
    x=obs['x'];o=f['origins']
    close(f['labels'],(obs['s'][:,o]>0).ravel())
    close(truth,np.cumsum(x[:,o[:,None]+np.arange(1,65)].reshape(160,64),axis=1)/scales[f'p{p:g}_s{s}']['train_scale'])
    for k in [1,4,8,16,32,64]:
        lag.append([p,s,k,(1-2*p)**k,.64*(1-2*p)**k,(x[:,:-k]*x[:,k:]).mean()])
    for key in (post,es,paths):
        close(key[7],key[9]);close(key[6],key[8])
    for j,name in enumerate(f['arms']):
        for k,h in enumerate(f['horizons']):
            row=grid[g*60+j*5+k];assert row['arm']==name and int(row['h'])==h
            close([row['es'],row['brier'],row['rho']],[es[j,:,k].mean(),np.mean((post[j]-f['labels'])**2),(1-2*p)**h])
            check(row,es[j,:,k],es[0,:,k])
            # Independent sum over unordered pairs at three deterministic origins.
            for pos in (0,79,159):
                y=paths[j,pos,:,:h];i1,i2=np.triu_indices(64,1)
                val=np.linalg.norm(y-truth[pos,:h],axis=1).mean()-.5*np.linalg.norm(y[i1]-y[i2],axis=1).mean()
                close(val,es[j,pos,k]);direct+=1
    del paths,key
d=np.load(z/'diagnostics.npz');t=d['clock'];calls=d['picks'];probs=d['probs']
close(probs.sum(-1),1);close(calls[2:],np.where(probs.max(-1)>=.8,probs.argmax(-1),8))
conf=rows('confusion');assert len(conf)==864
for row in rows('diagnosis'):
    g=int(row['group']);m=int(row['method'][1]);h=int(row['window'])
    a=calls[m,g*32:g*32+32];b=a[:,(t>=320)&(t<320+h)]
    clean=~np.isin(a[:,t<320],[1,2,6]).any(1)
    close(row['timely'],sum((b==g).any(1)&clean))
    close(row['wrong'],sum(((b!=g)&(b!=8)).any(1)))
    close([v['count'] for v in conf if all(v[k]==row[k] for k in ('method','group','window'))],np.bincount(b[:,-1],minlength=9))
choices=rows('choices');assert len(choices)==15360
for i,row in enumerate(rows('policy')):
    block=choices[160*i:160*(i+1)]
    assert len({(w['world'],w['t']) for w in block})==160
    assert all(w['policy']==row['policy'] and (int(w['active']) or w['base']==w['score']) for w in block)
    close(row['coverage'],np.mean([int(w['active']) for w in block]))
    check(row,*[np.array([float(w[k]) for w in block]) for k in ['score','base']])
out=P('validation');out.mkdir(exist_ok=True)
with (out/'covariance.csv').open('w',newline='') as fp:
    w=csv.writer(fp);w.writerow(['p','sigma','lag','rho','cov_theory','cross_moment_zero_mean']);w.writerows(lag)
report=dict(utc=datetime.datetime.now(datetime.timezone.utc).isoformat(),git=lock['git'],protocol=freeze['protocol'],
            verification_sha=digest(__file__),sealed_manifest=digest(r/'sealed_files.json'),trajectories=len(seen),
            direct_es=direct,grid_intervals=720,policy_intervals=96,confusion_cells=len(conf),elapsed=time.monotonic()-start)
(out/'audit.json').write_text(json.dumps(report,indent=2))
print(report)

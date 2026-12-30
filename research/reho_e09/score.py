"""Sealed scores after all 80 fits. Independent verifier does not import this file."""
from pathlib import Path as P
import hashlib,json
import numpy as np
from worlds import load
from design import TASKS,P as spec,size,TEST
heads=['es4','es8','es16','es32','brier','logloss','change_brier','coverage','calerr','lead4','lead8','lead16','lead32']
def metrics(d,x):
    y=d['x'][:,128:].astype(float)
    a=x[:,:1024].astype(float).reshape(-1,32,32)
    p=x[:,1024:].astype(float)
    target=d['state'].astype(float)
    out=[]
    for h in [4,8,16,32]:
        sample=a[:,:,:h]
        first=np.linalg.norm(sample-y[:,None,:h],axis=2).mean(1)
        pair=sum(np.linalg.norm(sample[:,i+1:]-sample[:,i:i+1],axis=2).sum(1) for i in range(31))
        out.append(first-pair/(32*31))
    q=np.clip(p[:,0],1e-6,1-1e-6)
    lo,hi=np.quantile(a,[.1,.9],axis=1)
    cover=(lo<=y)&(hi>=y)
    out.extend([(p[:,0]-target)**2,-target*np.log(q)-(1-target)*np.log1p(-q),
                (p[:,1]-d['change'])**2,cover.mean(1),abs(cover.mean(1)-.8)])
    out.extend([abs(a[:,:,h-1].mean(1)-y[:,h-1]) for h in [4,8,16,32]])
    return np.array(out).T


def analyze(scores):
    assert np.isfinite(scores).all()
    w=np.array([size(x) for x in spec['width']])
    ds=np.array(spec['data'])
    full=scores.reshape(4,5,4,3,256,13).mean(axis=2)
    summary=full.mean(axis=3)
    cells=[[m,d,j,int(w[m]),int(ds[d]),*summary[m,d,j].tolist()]
           for m in range(4) for d in range(5) for j in range(3)]
    rng=np.random.default_rng(spec['bootstrap_seed'])
    n=spec['bootstrap']
    logscore=[]
    for j in range(3):
        values=full[:,:,j,:,3].reshape(20,256)
        weights=np.zeros((n,256),dtype=np.int16)
        ids=rng.integers(0,256,size=(n,256))
        np.add.at(weights,(np.arange(n)[:,None],ids),1)
        point=values.mean(1,keepdims=True).T
        y=np.vstack((point,weights@values.T/256)).reshape(n+1,4,5)
        assert y.min()>0
        logscore.append(np.log(y))
    x=np.log2(w)
    z=np.log2(ds[1:])
    X,Z=np.meshgrid(x-x.mean(),z-z.mean(),indexing='ij')
    matrix=np.column_stack([np.ones(16),X.ravel(),Z.ravel(),(X*Z).ravel()])
    gains=[];fits=[];hold=[]
    for j,logmean in enumerate(logscore+[np.mean(logscore,axis=0)]):
        gain=logmean[:,:,:1]-logmean[:,:,1:]
        for m in range(4):
            for d in range(4):
                a=gain[:,m,d]
                gains.append([j,m,d+1,a[0],*np.quantile(a[1:],[.025,.975])])
        for metric,values in enumerate([gain,logmean[:,:,1:]]):
            beta=values.reshape(n+1,16)@np.linalg.pinv(matrix).T
            for c in range(4):
                lo=.025/3 if c and metric==0 and j==3 else .025
                fits.append([j,metric,c,beta[0,c],*np.quantile(beta[1:,c],[lo,1-lo])])
        for axis,keep in enumerate([(X<X.max()).ravel(),(Z<Z.max()).ravel()]):
            v=gain[0].ravel()
            fit=np.linalg.lstsq(matrix[keep],v[keep],rcond=None)[0]
            for idx in np.flatnonzero(~keep):
                hold.append([j,axis,int(idx),v[idx],matrix[idx]@fit])
    return dict(cells=cells,gains=gains,fits=fits,hold=hold)

def score():
    stats=np.empty((80,3,256,13))
    with open('paths.part','wb') as f:
        for i,n in enumerate(TASKS):
            for j,k in enumerate(TEST):
                d=load(k)
                a=load(n+'_'+k)
                assert np.array_equal(a['uid'],d['uid'])
                arr=np.column_stack([a['paths'].reshape(256,1024),a['state'],a['change']]).astype('<f4')
                assert arr.shape==(256,1026) and np.isfinite(arr).all() and abs(arr).max()<1e5
                arr.tofile(f)
                stats[i,j]=metrics(d,arr)
    np.save('world_scores.npy',stats)
    report=analyze(stats)
    report['curves']=[]
    for i,t in enumerate(TASKS):
        for step,adapt,l,v in json.loads(P(t+'.curve.json').read_bytes()):
            if step==1 or step%1024==0 or adapt:
                report['curves'].append([i,step,adapt,round(l,6),-1 if v is None else round(v,6)])
    raw=json.dumps(report,allow_nan=False,separators=(',',':')).encode()
    assert len(raw)<450000
    P('report.json').write_bytes(raw)
    P('paths.part').replace('paths.bin')
    hashes=[hashlib.sha256(P(p).read_bytes()).hexdigest() for p in ('paths.bin','report.json')]
    P('ready.part').write_text(json.dumps(hashes))
    P('ready.part').replace('ready.json')
if __name__=='__main__':score()

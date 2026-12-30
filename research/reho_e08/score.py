"""Sealed scores after all 16 fits. Independent verifier does not import this file."""
from pathlib import Path as P
import hashlib,json,csv,os
import numpy as np
from worlds import load,TEST
names=[g+str(i) for g in 'ABCD' for i in range(4)]+['NN','Chronos']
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

def score():
    protocol=json.loads(P('protocol.json').read_bytes())
    stats=np.empty((18,2,256,len(heads)))
    plots=[]
    with open('paths.part','wb') as f:
        for i,n in enumerate(names):
            for j,k in enumerate(TEST):
                d=load(k)
                a=load(n+'_'+k)
                assert np.array_equal(a['uid'],d['uid'])
                z=np.full(256,-1.)
                rows=np.column_stack([a['paths'].reshape(256,-1),a.get('state',z),a.get('change',z)]).astype('<f4')
                assert rows.shape==(256,1026) and np.isfinite(rows).all() and abs(rows).max()<1e5
                rows.tofile(f)
                stats[i,j]=metrics(d,rows)
                if i==17:stats[i,j,:,4:7]=np.nan
                if j==0 and i in (0,4,8,12,16,17):
                    plots.append([i,*np.round(a['paths'][0,:4].flatten().astype(float),6)])
    np.save('world_scores.npy',stats)
    summary=stats.mean(2)
    def clean(x):return np.nan_to_num(x,nan=-1).round(8).tolist()
    effects=[]
    noise=[]
    reliability=[]
    rng=np.random.default_rng(protocol['boot_seed'])
    for j,k in enumerate(TEST):
        group=stats[:16,j].reshape(4,4,256,-1).mean(1)
        idx=rng.integers(256,size=(protocol['replicates'],256))
        for u,v in [(2,1),(3,1),(1,0),(2,0),(3,0)]:
            for col in (3,4,8):
                diff=group[v,:,col]-group[u,:,col]
                a,b=np.quantile(diff[idx].mean(1),[.025,.975])
                effects.append([j,u,v,col,float(diff.mean()),float(a),float(b)])
        d=load(k)
        for u in range(4):
            for x in [.03,.1,.25,.5]:
                mask=d['noise']==x
                noise.append([j,u,x,int(mask.sum()),float(group[u,mask,3].mean())])
            p=np.stack([load(n+'_'+k)['state'] for n in names[4*u:4*u+4]])
            for z in range(10):
                mask=np.minimum((p*10).astype(int),9)==z
                if mask.any():reliability.append([j,u,z,int(mask.sum()),float(p[mask].mean()),
                                                  float(np.broadcast_to(d['state'],p.shape)[mask].mean())])
    curves=[]
    for i,t in enumerate(names[:16]):
        curve=json.loads(P(t+'.curve.json').read_bytes())
        for a,b,c,d in curve:
            if b>0 or a%500==0 or a==1:curves.append([i,a,b,round(c,6),-1 if d is None else round(d,6)])
    report=dict(summary=clean(summary),effects=effects,noise=noise,cal=reliability,paths=plots,
                truth=load('duffing')['x'][0,128:].tolist(),curves=curves)
    raw=json.dumps(report,allow_nan=False,separators=(',',':')).encode()
    assert len(raw)<450000
    P('report.json').write_bytes(raw)
    P('paths.part').replace('paths.bin')
    hashes=[hashlib.sha256(P(p).read_bytes()).hexdigest() for p in ('paths.bin','report.json')]
    P('ready.part').write_text(json.dumps(hashes))
    P('ready.part').replace('ready.json')
if __name__=='__main__':score()

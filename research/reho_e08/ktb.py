"""Separate NumPy scorer: Gram distances and bootstrap world multiplicities."""
import hashlib,json,sys,time
from pathlib import Path as P
import numpy as np

def verify(buf,r):
    a=np.frombuffer(buf,dtype='<f4').reshape(18,2,256,1026)
    assert np.isfinite(a).all()
    scores=np.empty((18,2,256,13))
    summary=np.array(r['summary'])
    for j,name in enumerate(['duffing','lorenz']):
        data=np.load(name+'.npz',allow_pickle=False)
        y=data['x'][:,128:].astype(float)
        truth=data['state'].astype(float)
        for i in range(18):
            paths=a[i,j,:,:1024].astype(float).reshape(256,32,32)
            p=a[i,j,:,1024:].astype(float)
            z=scores[i,j]
            for l,h in enumerate((4,8,16,32)):
                x=paths[:,:,:h]
                obs=np.sqrt(((x-y[:,None,:h])**2).sum(-1)).sum(1)/32
                dot=x@x.swapaxes(1,2)
                norm=np.diagonal(dot,axis1=1,axis2=2)
                dist=np.sqrt(np.maximum(norm[:,:,None]+norm[:,None,:]-2*dot,0))
                z[:,l]=obs-dist.sum((1,2))/(2*32*31)
                z[:,9+l]=abs(x[:,:,-1].mean(1)-y[:,h-1])
            if i==17:
                assert np.all(p==-1)
                z[:,4:7]=-1
            else:
                assert np.all((p>=0)&(p<=1))
                z[:,4]=(p[:,0]-truth)**2
                z[:,5]=-np.log(np.clip(np.where(truth==1,p[:,0],1-p[:,0]),1e-6,1-1e-6))
                z[:,6]=(p[:,1]-data['change'].astype(float))**2
            s=np.sort(paths,axis=1)
            low=.9*s[:,3]+.1*s[:,4]
            high=.9*s[:,28]+.1*s[:,27]
            z[:,7]=((low<=y)&(y<=high)).mean(1)
            z[:,8]=abs(z[:,7]-.8)
    err=np.max(np.abs(summary-scores.mean(2)))
    assert err<1e-7,err
    rng=np.random.default_rng(80808)
    k=0
    for j in range(2):
        counts=np.array([np.bincount(idx,minlength=256) for idx in rng.integers(256,size=(10000,256))])
        avg=scores[:16,j].reshape(4,4,256,13).mean(axis=1)
        for u,v in ((2,1),(3,1),(1,0),(2,0),(3,0)):
            for col in (3,4,8):
                row=r['effects'][k]
                assert row[:4]==[j,u,v,col]
                delta=avg[v,:,col]-avg[u,:,col]
                ci=np.percentile(counts@delta/256,[2.5,97.5])
                np.testing.assert_allclose(row[4:],[delta.mean(),*ci],rtol=0,atol=1e-7)
                k+=1
    assert k==len(r['effects'])==30
    return dict(max_abs=float(err),contrasts=k,rows=18*2*256,verified_utc=time.time())
def main(deadline):
    while not P('incoming.json').exists():
        if time.time()>=deadline:raise SystemExit('INSUFFICIENT')
        time.sleep(60)
    b=b''.join(P('part-%02d'%i).read_bytes() for i in range(96))
    raw=P('report.json').read_bytes()
    h=json.loads(P('incoming.json').read_bytes())
    assert h==[hashlib.sha256(x).hexdigest() for x in (b,raw)]
    receipt=verify(b,json.loads(raw))
    print(receipt)
    P('audit.json').write_text(json.dumps(receipt))
    P('pass.tmp').write_text(json.dumps(h))
    P('pass.tmp').replace('verified.json')
if __name__=='__main__':main(float(sys.argv[1]))

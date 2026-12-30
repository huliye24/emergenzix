"""Separate NumPy scorer: Gram distances and bootstrap world multiplicities."""
import hashlib,json,sys,time
from pathlib import Path as P
import numpy as np

def verify(buf,r):
    a=np.frombuffer(buf,dtype='<f4').reshape(80,3,256,1026)
    assert np.isfinite(a).all()
    scores=np.empty((80,3,256,13))
    for j,name in enumerate(['duffing','lorenz','vdp']):
        data=np.load(name+'.npz',allow_pickle=False)
        y=data['x'][:,128:].astype(float)
        truth=data['state'].astype(float)
        for i in range(80):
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
            assert np.all((p>=0)&(p<=1))
            z[:,4]=(p[:,0]-truth)**2
            z[:,5]=-np.log(np.clip(np.where(truth==1,p[:,0],1-p[:,0]),1e-6,1-1e-6))
            z[:,6]=(p[:,1]-data['change'].astype(float))**2
            s=np.sort(paths,axis=1)
            low=.9*s[:,3]+.1*s[:,4]
            high=.9*s[:,28]+.1*s[:,27]
            z[:,7]=((low<=y)&(y<=high)).mean(1)
            z[:,8]=abs(z[:,7]-.8)

    cells=np.asarray(r['cells'])
    assert cells.shape==(60,18)
    assert np.array_equal(cells[:,:3],list(np.ndindex(4,5,3)))
    assert np.array_equal(cells[:,3].reshape(4,-1)[:,0],[7164610,21827650,44453314,87007170])
    means=scores.reshape(20,4,3,256,13).mean(axis=(1,3)).reshape(60,13)
    err=float(abs(means-cells[:,5:]).max())
    assert err<1e-7
    rng=np.random.default_rng(910240)
    surfaces=[]
    for j in range(3):
        byworld=scores[:,j,:,3].reshape(20,4,256).mean(1).T
        cnt=np.array([np.bincount(row,minlength=256) for row in rng.integers(256,size=(10000,256))])
        surface=np.vstack((byworld.mean(0),cnt@byworld/256)).reshape(-1,4,5)
        surfaces.append(np.log(surface))
    x=np.log2([7164610,21827650,44453314,87007170])
    x-=x.mean()
    z=np.array([-3.,-1.,1.,3.])
    design=np.array([[1,i,j,i*j] for i in x for j in z])
    gains=[];fits=[];hold=[]
    for j,a in enumerate(surfaces+[sum(surfaces)/3]):
        vals=a[:,:,:1]-a[:,:,1:]
        for m,d in np.ndindex(4,4):
            v=vals[:,m,d]
            gains.append([j,m,d+1,v[0],*np.percentile(v[1:],[2.5,97.5])])
        for k,b in enumerate((vals,a[:,:,1:])):
            # Orthogonal centered factorial design, independent closed form slopes.
            for c in range(4):
                coeff=(b.reshape(-1,16)@design[:,c])/sum(design[:,c]**2)
                alpha=2.5/3 if c>0 and k==0 and j==3 else 2.5
                fits.append([j,k,c,coeff[0],*np.percentile(coeff[1:],[alpha,100-alpha])])
        for axis in range(2):
            mask=np.arange(16)//4<3 if axis==0 else np.arange(16)%4<3
            mat=design[mask]
            v=vals[0].flatten()
            beta=np.linalg.solve(mat.T@mat,mat.T@v[mask])
            for idx in np.flatnonzero(~mask):
                hold.append([j,axis,int(idx),v[idx],design[idx]@beta])
    for name,arr in [('gains',gains),('fits',fits),('hold',hold)]:
        np.testing.assert_allclose(arr,r[name],rtol=0,atol=1e-7)
    return dict(rows=61440,max_abs=err,contrasts=len(gains),coefficients=len(fits),extrapolations=len(hold),verified_utc=time.time())

def main(deadline):
    while not P('incoming.json').exists():
        if time.time()>=deadline:raise SystemExit('INSUFFICIENT')
        time.sleep(60)
    h=json.loads(P('incoming.json').read_bytes())
    b=bytearray()
    for i in range(640):b.extend(P('part-%02d'%i).read_bytes())
    raw=P('report.json').read_bytes()
    assert h==[hashlib.sha256(x).hexdigest() for x in (b,raw)]
    receipt=verify(b,json.loads(raw))
    print(receipt)
    P('audit.json').write_text(json.dumps(receipt))
    P('pass.tmp').write_text(json.dumps(h))
    P('pass.tmp').replace('verified.json')
if __name__=='__main__':main(float(sys.argv[1]))

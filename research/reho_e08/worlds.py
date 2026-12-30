"""One independently seeded trajectory per row. No future-dependent normalization."""
import numpy as np
import sys
from pathlib import Path

N = dict(pilot=512, other=16384, wave=16384, adapt=2048, valid=512, cal=512,
         duffing=256, lorenz=256)
SEED = 20270108
TEST = ('duffing','lorenz')

def world(kind, n=None):
    n = n or N[kind]
    key = list(N).index(kind)+1
    r = np.random.default_rng([SEED,key])
    u = lambda a,b:r.uniform(a,b,n)
    change = r.integers(0,2,n)
    onset = r.integers(64,120,n)
    noise = r.choice([.03,.10,.25,.50],n)
    t = np.arange(160)
    switched = change[:,None]*(t >= onset[:,None])
    if kind == 'wave':
        # Periodic wave equation in travel time s; switch is in sensor noise only.
        c = u(.028,.095)
        a = u(.15,.65)
        p,q = u(0,2*np.pi),u(0,2*np.pi)
        y = np.cos(2*c[:,None]*t+p[:,None])+a[:,None]*np.cos(5*c[:,None]*t+q[:,None])
        meta = np.stack([c,a,p,q],1)
        # All domains use a sensor noise change as the shared invalidation label.
    else:
        x,v,z = u(-1,1),u(-1,1),u(1,15)
        w = u(.075,.24)
        y = []
        def field(x,v,z,j):
            if kind=='lorenz':
                return 10*(v-x),x*(28-z)-v,x*v-8*z/3
            force = .33*np.cos(1.2*j*.08+w*25)
            if kind=='duffing':
                return v,x-x**3-.21*v+force,0
            return v,-np.sin(x)-.11*v+force,0
        for j in range(-256,160):
            if kind in ('other','pilot'):
                x,v = x*np.cos(w)-v*np.sin(w),v*np.cos(w)+x*np.sin(w)
                x = .982*x+r.normal(0,.085,n)
                v = .982*v+r.normal(0,.085,n)
            else:
                dt=.018 if kind=='lorenz' else .08
                a,b,d = field(x,v,z,j)
                f,g,h = field(x+dt*a/2,v+dt*b/2,z+dt*d/2,j+.5)
                x,v,z=x+dt*f,v+dt*g,z+dt*h
            if j>=0:y.append(x)
        y=np.stack(y,1)
        if kind=='lorenz':y/=10
        meta=np.zeros((n,0))
    # Change in observation mechanism, not a label for a change in the equation.
    obs = y+noise[:,None]*(1+2*switched)*r.normal(size=y.shape)
    ctx=obs[:,:128]
    sd=np.maximum(.05,ctx.std(1,keepdims=True))
    xx=(obs-ctx.mean(1,keepdims=True))/sd
    out=dict(x=xx.astype('f'),state=(y[:,127]>y[:,126]).astype('f'),
             change=change.astype('f'),uid=key*100000+np.arange(n),noise=noise,
             meta=meta,clean=y.astype('f'),onset=np.where(change,onset,-1))
    assert np.isfinite(xx).all()
    return out

def load(k):
    with np.load(k+'.npz',allow_pickle=False) as f:return dict(f)

def check():
    seen=set()
    for k,n in N.items():
        a=load(k)
        assert a['x'].shape==(n,160) and np.isfinite(a['x']).all()
        assert len(set(a['uid'])-seen)==n
        seen.update(a['uid'])
        assert np.array_equal(a['uid'],(list(N).index(k)+1)*100000+np.arange(n))
        assert np.all(np.abs(a['x'][:,:128].mean(1))<1e-5)
        if k=='wave':
            c,b,p,q=a['meta'].T
            t=np.arange(160)
            y=np.cos(p[:,None]+2*c[:,None]*t)+b[:,None]*np.cos(q[:,None]+5*c[:,None]*t)
            assert np.max(abs(y-a['clean']))<2e-7
            # Two right-travelling modes. Spectral energy and independent finite differences.
            grid=np.arange(64)*2*np.pi/64
            energy=[]
            U=lambda x,t:np.cos(2*(x-c[:,None]*t)+p[:,None])+b[:,None]*np.cos(5*(x-c[:,None]*t)+q[:,None])
            for j in (0,79,159):
                h=.001
                a0=U(grid,j)
                dx=(U(grid+h,j)-U(grid-h,j))/(2*h)
                dt=(U(grid,j+h)-U(grid,j-h))/(2*h)
                residual=(U(grid,j+h)+U(grid,j-h)-2*a0-c[:,None]**2*(U(grid+h,j)+U(grid-h,j)-2*a0))/h**2
                assert abs(residual).max()<1e-6
                energy.append((dt**2+c[:,None]**2*dx**2).mean(1))
            drift=np.max(np.ptp(energy,axis=0)/energy[0])
            assert drift<1e-7
            print('wave energy drift',drift,'last residual',abs(residual).max())
    print('disjoint',len(seen))

def neighbor():
    a=load('adapt')
    for k in TEST:
        b=load(k)
        def phase(x):
            return x[:,96:128:2].astype(float)
        d=phase(b['x'])[:,None]-phase(a['x'])[None]
        ids=np.argsort((d*d).sum(2),axis=1)[:,:32]
        np.savez('NN_'+k+'.npz',paths=a['x'][ids,128:],uid=b['uid'],
                 state=a['state'][ids].mean(1),change=a['change'][ids].mean(1))

if __name__=='__main__':
    for k in sys.argv[1:]:
        if k=='check':check()
        elif k=='neighbor':neighbor()
        else:
            assert not Path(k+'.npz').exists()
            np.savez(k+'.npz',**world(k))
            print(k,N[k])

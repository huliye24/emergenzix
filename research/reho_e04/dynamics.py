"""Causal mechanism bank, with the break clock marginalized out."""
import json, math
from pathlib import Path
import numpy as np
from run_e03 import recent_features, classify_mechanism

LOCK=json.loads(Path("configs/models_exp2.json").read_bytes())
NAMES=['G0','G1','G2','G3','G4','G5','G6','G7','UNKNOWN']
TRUE=np.array([[.025,.025,.8,1],[.2,.2,.8,1],[.15,.01,.8,1],[.025,.025,.8,3],
               [.025,.025,.8,5],[.025,.025,0,1],[.2,.2,.8,3],[.025,.025,.8,1]])

def batch(seed,experiment,split,g,n,p=.025,sigma=1):
    xs=[]; ss=[]; aux=[]
    for i in range(n):
        rng=np.random.default_rng([seed,experiment,split,g,i])
        u=rng.random(640)
        if experiment==1:
            st=np.where(rng.random()<.5,-1,1)*np.cumprod(np.where(u<p,-1,1))
            y=.8*st+sigma*rng.normal(size=640)
        else:
            st=np.empty(640,int);y=np.empty(640);s=rng.choice([-1,1])
            for t in range(640):
                c=g if experiment==3 or (t>=320 and (g!=4 or t<336)) else 0
                a,b,m,sd=TRUE[c]
                if t and u[t]<(a if s<0 else b):s=-s
                st[t]=s
                y[t]=m*s+sd*(rng.standard_t(3)/math.sqrt(3) if c==7 else rng.normal())
        xs.append(y);ss.append(st);aux.append(rng.normal(size=640))
    return np.array(xs),np.array(ss,dtype='i1'),np.array(aux)

def fit(train):
    params=[]
    for g,(x,z,_) in enumerate(train):
        y=x[:,1:];s=z[:,1:]
        pars=[]
        for state in [-1,1]:
            prev=z[:,:-1]==state
            pars.append((1+np.sum(prev & (s!=state)))/(2+np.sum(prev)))
        mu=float(np.mean(s*y))
        params.append(pars+[mu,float(np.sqrt(np.mean((y-mu*s)**2)))])
    return np.array(params)

def bank(x,pars,hazard=1/512):
    # States 0..6: stable and six permanent causes. 7..22: transient ages. 23: recovered.
    kinds=[0,1,2,3,5,6,7]+[4]*16+[0]
    a,b,m,sd=pars[kinds].T
    n,T=x.shape
    q=np.zeros((n,24,2));q[:,0]=.5
    out=np.empty((n,T,8))
    for t in range(T):
        r=np.zeros_like(q)
        r[:,:7]=q[:,:7]
        r[:,0]*=1-hazard
        r[:,1:8]+=q[:,0:1]*(hazard/7)
        r[:,8:]+=q[:,7:23]
        r[:,23]+=q[:,23]
        u,v=r[:,:,0],r[:,:,1]
        q[:,:,0]=u*(1-a)+v*b
        q[:,:,1]=u*a+v*(1-b)
        z=(x[:,t,None,None]-m[:,None]*np.array([-1.,1.]))/sd[:,None]
        den=np.exp(-.5*z*z)/(sd[:,None]*math.sqrt(2*math.pi))
        den[:,6]=2/(math.pi*sd[6])/(1+z[:,6]**2)**2
        q*=den
        q/=q.sum((1,2),keepdims=True)
        out[:,t,[0,1,2,3,5,6,7]]=q[:,:7].sum(2)
        out[:,t,4]=q[:,7:].sum((1,2))
    if not np.isfinite(out).all():raise ValueError("nonfinite sequential evidence")
    return out

def local(ctx):
    # Scaled two-state forward/backward EM, vectorized over independent 96-step prefixes.
    base=LOCK["base"];n,T=ctx.shape
    a,b,m,v=[np.full(n,base[k]) for k in ('p','p','mu','var')]
    for iteration in range(11):
        logodds=2*ctx*m[:,None]/v[:,None]
        emit=1/(1+np.exp(np.clip(-logodds,-700,700)))
        fw=np.empty_like(ctx);fw[:,0]=emit[:,0]
        for t in range(1,T):
            p=a+(1-a-b)*fw[:,t-1]
            fw[:,t]=p*emit[:,t]/(p*emit[:,t]+(1-p)*(1-emit[:,t]))
        gam=np.empty_like(ctx);gam[:,-1]=fw[:,-1]
        i01=np.zeros(n);i10=np.zeros(n)
        for t in range(T-2,-1,-1):
            r=fw[:,t];p=a+(1-a-b)*r
            plus=gam[:,t+1]/p;minus=(1-gam[:,t+1])/(1-p)
            i01+=(1-r)*a*plus;i10+=r*b*minus
            gam[:,t]=r*((1-b)*plus+b*minus)
        if iteration==10:break
        n1=gam[:,:-1].sum(1)
        a=np.clip((i01+10*base['p'])/(T-1-n1+10),.005,.5)
        b=np.clip((i10+10*base['p'])/(n1+10),.005,.5)
        m=np.maximum(0,((2*gam-1)*ctx).mean(1))
        v=np.maximum(1e-8,((1-gam)*(ctx+m[:,None])**2+gam*(ctx-m[:,None])**2).mean(1))
    if not np.isfinite([a,b,m,v]).all():raise ValueError('EM diverged')
    output=[]
    for x,y,z in zip(ctx,a,b):
        feat=dict(p_mean=(y+z)/2,asym=abs(y-z),**recent_features(x))
        label=classify_mechanism(feat,LOCK['m1_thresholds'])['label']
        output.append(dict(FAST=1,ASYM=2,NOISE=3,SIGNAL_LOSS=5,COMBINED=6,HEAVY_TAIL=7).get(label,8))
    return np.array(output)

def trace(x,params):
    base=LOCK['base'];p,m,v=[base[k] for k in ('p','mu','var')]
    q=np.full(len(x),.5);loss=[]
    for obs in x.T:
        pred=p+(1-2*p)*q
        z0=np.log(1-pred)-(obs+m)**2/(2*v)
        z1=np.log(pred)-(obs-m)**2/(2*v)
        z=np.logaddexp(z0,z1);q=np.exp(z1-z)
        loss.append(.5*np.log(2*np.pi*v)-z)
    clock=np.arange(95,640,16)
    roll=np.lib.stride_tricks.sliding_window_view(np.array(loss).T,16,axis=1).mean(2)
    roll=np.pad(roll,((0,0),(15,0)),constant_values=np.nan)
    m1=local(np.lib.stride_tricks.sliding_window_view(x,96,axis=1)[:,clock-95].reshape(-1,96))
    probs=np.stack([bank(x,b)[:,clock] for b in [TRUE,params]])
    picks=np.where(probs.max(-1)>=.8,probs.argmax(-1),8)
    return clock,roll,probs,np.concatenate([np.full((1,len(x),len(clock)),8),m1.reshape(1,len(x),len(clock)),picks])

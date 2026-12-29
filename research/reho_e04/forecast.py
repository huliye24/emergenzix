"""Joint path ensembles. The hidden state is used only for A3 and scoring."""
import json,math
from pathlib import Path
import numpy as np
from dynamics import bank
OLD=json.loads(Path('configs/models_exp1.json').read_bytes())
L=[64,96,128,256]
H=[4,8,16,32,64]
O=[255,335,415,495,575]
M=64
ARM=['A0','A1','A2_96','A2_128','A2_256','A3','A4','C2','C3','C4','C5_50','C5_90']
def memory(p,h):
    a=abs(1-2*p)
    return (1-2*p)**h,0. if a==0 else math.inf if a==1 else math.log(.5)/math.log(a)

def filtered(x,P,means,var):
    a,b=P[0][1],P[1][0]
    pr=np.full(len(x),a/(a+b))
    for z in x.T:
        odds=np.log(pr)-np.log1p(-pr)+((z-means[0])**2-(z-means[1])**2)/(2*var)
        plus=1/(1+np.exp(np.clip(-odds,-700,700)))
        pr=a+(1-a-b)*plus
    return plus

def energy(x,target):
    # x [cases,64,h] unbiased finite-ensemble energy score
    first=np.linalg.norm(x-target[:,None],axis=-1).mean(1)
    r=np.sum(x*x,axis=-1)
    sq=np.maximum(r[:,:,None]+r[:,None,:]-2*(x@x.transpose(0,2,1)),0.)
    j=np.arange(M);sq[:,j,j]=0.
    return first-np.sqrt(sq).sum((1,2))/(2*M*(M-1))

def evaluate(p,sigma,train,data,mechs,seed,folder,tag):
    obs,s,aux=data;n=len(obs);k=n*len(O)
    rng=np.random.default_rng(seed)
    old=OLD[f'p{p:g}_s{sigma:g}'];fit=old['C'];scale=old['train_scale']
    P=np.array(fit['P']);means=np.array(fit['means']);var=fit['variance']
    T=np.array([[1-p,p],[p,1-p]]);true=np.array([-.8,.8])
    def past(a,l):
        return np.stack([a[:,o-l+1:o+1] for o in O],axis=1).reshape(k,l)
    future=np.stack([obs[:,o+1:o+65] for o in O],axis=1).reshape(k,64)
    y=future.cumsum(1)/scale
    labels=(s[:,O].reshape(k)>0).astype(float)
    z=past(obs,64)
    post=[np.full(k,.5)]+[filtered(past(obs,l),P,means,var) for l in L]+[labels,filtered(z,T,true,sigma**2)]
    # Generate extra sensors using independent errors, conditional on the same state.
    latent=.8*past(s,64)
    eps2=sigma*past(aux,64)
    for rho in [0.,1.,0.,.5,.9]:
        second=latent+rho*(z-latent)+math.sqrt(1-rho*rho)*eps2
        fused=z if rho==1 else (z+second)*.5
        post.append(filtered(fused,T,true,sigma**2*(1+rho)/2))
    post=np.array(post)
    # C2 explicitly uses the joint emission; C4 uses the sufficient mean.
    z2=latent+eps2
    prior=np.full(k,.5)
    for left,right in zip(z.T,z2.T):
        lr=np.log(prior)-np.log1p(-prior)+1.6*(left+right)/sigma**2
        prob=1/(1+np.exp(np.clip(-lr,-700,700)))
        prior=p+(1-2*p)*prob
    post[7]=prob
    u=rng.random((k,M));f=rng.random((64,k,M));noise=rng.standard_normal((64,k,M))
    windows=np.lib.stride_tricks.sliding_window_view(train,64,axis=1)
    baseline=windows[rng.integers(len(train),size=(k,M)),rng.integers(windows.shape[1],size=(k,M))]
    sims=[];es=[];miss=[]
    for j,q in enumerate(post):
        if j==0: paths=baseline.cumsum(2)/scale
        else:
            mat,m,sd=(P,means,math.sqrt(var)) if 1<=j<=4 else (T,true,sigma)
            current=(u<q[:,None]).astype('i1')
            moves=[]
            for r,innovation in zip(f,noise):
                current^=r<mat[current,1-current]
                moves.append(m[current]+sd*innovation)
            paths=np.stack(moves,axis=-1).cumsum(-1)/scale
        sims.append(paths)
        es.append(np.stack([energy(paths[:,:,:h],y[:,:h]) for h in H],axis=-1))
        lo,hi=np.quantile(paths[:,:,np.array(H)-1],[.1,.9],axis=1)
        end=y[:,np.array(H)-1]
        miss.append((end<lo)|(end>hi))
    probs=bank(obs,mechs)[:,O].reshape(k,8)
    confidence=np.maximum(post[1],1-post[1])
    evidence=probs.max(axis=-1)
    strata=2*(confidence>=.80).astype(int)+(evidence>=.80)
    np.savez(folder/(tag+'-paths.npz'),paths=np.array(sims),truth=y,post=post,labels=labels,
             mechanism=probs,origins=O,horizons=H,arms=ARM,es=es,miss=miss)
    return dict(es=np.array(es),miss=np.array(miss),post=post,labels=labels,strata=strata,
                confidence=confidence,evidence=evidence,prob=probs)

def learn(d):
    base=d['es'][0].mean(0)
    utility=(d['es'][0]-d['es'][1])/base+.05*np.arange(5)-.25*d['miss'][1]
    fixed=int(utility.mean(0).argmax())
    per=[int(utility[d['strata']==s].mean(0).argmax()) if (d['strata']==s).sum()>=8 else fixed for s in range(4)]
    return dict(scale=base.tolist(),fixed=fixed,per=per)

def choose(d,rule):
    n=len(d['labels']);pos=np.arange(n)
    actions=np.array(rule['per'])[d['strata']]
    weak=(d['confidence']<.65)|(d['evidence']<.60)
    for name,j in [(f'D0_{h}',np.full(n,k)) for k,h in enumerate(H)]+[('D1',np.full(n,rule['fixed'])),('D2',actions),('D3',actions)]:
        active=~weak if name=='D3' else np.ones(n,bool)
        b=d['es'][0,pos,j]
        y=d['es'][active.astype(int),pos,j]
        miss=d['miss'][active.astype(int),pos,j].astype(float)
        util=(b-y)/np.array(rule['scale'])[j]+.05*j-.25*miss
        yield name,dict(action=j,active=active,base=b,score=y,miss=miss,utility=util)

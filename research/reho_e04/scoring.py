import csv
import numpy as np
from forecast import ARM,H,O,choose,memory
from dynamics import LOCK
def write(path,rows):
    with path.open('w',newline='',encoding='utf8') as f:
        w=csv.DictWriter(f,fieldnames=list(rows[0]))
        w.writeheader();w.writerows(rows)

def bootstrap(n,seed):
    return np.random.default_rng([seed,999]).integers(n,size=(10000,n))

def pairs(candidate,base,ix,relative=True):
    a=np.array(candidate).reshape(len(ix[0]),-1).mean(1)
    b=np.array(base).reshape(len(ix[0]),-1).mean(1)
    delta=b-a
    val=delta.mean()
    boots=delta[ix].mean(1)
    if relative:
        val/=b.mean()
        boots/=b[ix].mean(1)
    lo,hi=np.quantile(boots,[.025,.975])
    wins=int((delta>0).sum())
    return dict(gain=float(val),low=float(lo),high=float(hi),wins=wins,n=len(b),
                gate=bool(val>=.05 and lo>0 and wins>=24 and len(b)==32))

def calibration(records,context,q,y):
    bins=np.minimum((10*q).astype(int),9)
    ece=0
    for b in range(10):
        take=bins==b
        m=int(take.sum())
        pred=q[take].mean() if m else ''
        truth=y[take].mean() if m else ''
        if m:ece+=abs(pred-truth)*m/len(q)
        records.append(dict(**context,bin=b,count=m,predicted=pred,observed=truth))
    return ece

def grid_score(tables,p,s,d,rule,ix):
    es=d['es'];posts=d['post'];y=d['labels']
    key=dict(p=p,sigma=s,primary=int(p in (.025,.2) and s in (1,3)))
    brier=(posts-y)**2
    for j,name in enumerate(ARM):
        ece=calibration(tables['state_calibration'],dict(**key,arm=name),posts[j],y)
        for i,h in enumerate(H):
            rho,tau=memory(p,h)
            tables['grid'].append(dict(**key,arm=name,channel={'A4':'C1'}.get(name,name if name.startswith('C') else ''),h=h,rho=rho,tau=tau,es=es[j,:,i].mean(),
                brier=brier[j].mean(),ece=ece,miss=d['miss'][j,:,i].mean(),
                id_gap=(es[6,:,i]-es[5,:,i]).mean(),est_gap=(es[1,:,i]-es[6,:,i]).mean(),
                **pairs(es[j,:,i],es[0,:,i],ix)))
    for i,h in enumerate(H):
        for j,k in [(5,1),(5,6),(6,1),(7,6),(8,6),(9,6),(10,6),(11,6)]:
            tables['contrasts'].append(dict(**key,h=h,a=ARM[j],b=ARM[k],
                **pairs(es[j,:,i],es[k,:,i],ix),
                **{'bs_'+u:v for u,v in pairs(brier[j],brier[k],ix,False).items()}))
    pol=dict(choose(d,rule))
    for name,a in pol.items():
        cnt=np.bincount(a['action'],minlength=5)
        inc=a['active']
        tables['policy'].append(dict(**key,policy=name,origins=len(y),paired=len(y),
            covered=int(inc.sum()),coverage=inc.mean(),abstain=(~inc).mean(),
            **{f'h{h}':cnt[i] for i,h in enumerate(H)},miss=a['miss'].mean(),
            utility=a['utility'].mean(),**pairs(a['score'],a['base'],ix),
            **{'miss_'+u:v for u,v in pairs(a['miss'],pol['D1']['miss'],ix,False).items()},
            **{'util_'+u:v for u,v in pairs(pol['D1']['utility'],a['utility'],ix,False).items()}))
        for i in range(len(y)):
            tables['choices'].append(dict(**key,policy=name,world=i//5,t=O[i%5],
                h=H[a['action'][i]],active=int(inc[i]),base=a['base'][i],score=a['score'][i],
                miss=a['miss'][i],utility=a['utility'][i]))
    for t in [0,.5,.6,.65,.7,.75,.8,.85,.9,.95]:
        take=(d['confidence']>=t)&(d['evidence']>=t)
        tables['risk'].append(dict(**key,cut=t,kept=int(take.sum()),total=len(y),coverage=take.mean(),
            miss=pol['D2']['miss'][take].mean() if take.any() else ''))

def diag_score(tables,clock,roll,probs,picks,ix):
    n=len(ix[0])
    for m in range(4):
        for g in range(8):
            sl=slice(g*n,(g+1)*n)
            calls=picks[m,sl]
            pre=np.isin(calls[:,clock<320],[1,2,6]).any(1)
            for horizon in [32,64,128]:
                sel=(clock>=320)&(clock<320+horizon)
                z=calls[:,sel]
                good=z==g
                timely=good.any(1)&~pre
                when=np.where(good.any(1),clock[sel][good.argmax(1)]-319,-1)
                endpoint=z[:,-1]
                structural=np.isin(z,[1,2,6]).any(1)
                wrong=((z!=g)&(z!=8)).any(1)
                flags=roll[sl,320:320+horizon]>LOCK['m0_threshold']
                alarms=flags.any(1)
                if m==0:
                    for w in range(n):
                        tables['alerts'].append(dict(group=g,world=w,window=horizon,
                            pre=int((roll[sl][w,95:320]>LOCK['m0_threshold']).any()),
                            detected=int(alarms[w]),first=int(flags[w].argmax()+1) if alarms[w] else -1))
                key=dict(method='M'+str(m),group=g,window=horizon)
                bs=ece=''
                if m>=2:
                    prob=probs[m-2,sl][:,sel][:,-1]
                    bs=np.square(prob-np.eye(8)[g]).sum(1).mean()
                    ece=calibration(tables['mechanism_calibration'],key,prob.max(1),
                                    (prob.argmax(1)==g).astype(float))
                tables['diagnosis'].append(dict(**key,n=n,timely=int(timely.sum()),
                  pre_struct=int(pre.sum()),structural=int(structural.sum()),
                  false_struct=int(structural.sum()) if g not in (1,2,6) else '',
                  wrong=int(wrong.sum()),unknown=int((endpoint==8).sum()),alarm=int(alarms.sum()) if m==0 else '',
                  first_median=np.median(when[when>0]) if (when>0).any() else '',brier=bs,ece=ece,
                  rate=timely.mean(),**{'ci_'+k:v for k,v in pairs(np.zeros(n),timely,ix,False).items()}))
                for j,count in enumerate(np.bincount(endpoint,minlength=9)):
                    tables['confusion'].append(dict(**key,call=j,count=int(count)))
                for w in range(n):
                    tables['worlds'].append(dict(**key,world=w,timely=int(timely[w]),first=int(when[w]),
                       call=int(endpoint[w]),wrong=int(wrong[w]),structural=int(structural[w])))
    for g in range(8):
        vals=[[r['timely'] for r in tables['worlds'] if r['group']==g and r['method']==m and r['window']==32]
              for m in ('M1','M2','M3')]
        for i,j in [(1,0),(1,2)]:
            tables['diagnostic_pairs'].append(dict(group=g,a=f'M{i+1}',b=f'M{j+1}',
                **pairs(vals[j],vals[i],ix,False)))

def decide(t):
    def find(tab,**k):
        r,=[x for x in t[tab] if all(x[y]==v for y,v in k.items())]
        return r
    def a(p,s,arm):return find('grid',p=p,sigma=s,arm=arm,h=32)
    fast=[a(.2,s,'A3') for s in (1,3)]
    ref=find('contrasts',p=.025,sigma=3,h=32,a='A3',b='A1')
    h1=all(r['high']<.05 for r in fast) and ref['gate'] and a(.025,1,'A1')['gate']
    diag=[find('diagnosis',group=g,method='M2',window=32) for g in range(8)]
    h2=all(diag[g]['timely']>=24 and find('diagnostic_pairs',group=g,a='M2',b='M1')['low']>0
           for g in (1,2,6)) and diag[0]['structural']<=2 and all(diag[g]['structural']<=4 for g in (3,4))
    c=find('contrasts',p=.025,sigma=3,h=32,a='C2',b='A4')
    b=[a(.025,3,arm) for arm in ['C2','C5_50','C5_90','A4','C3','C4']]
    order=all(x['brier']<y['brier'] for x,y in zip(b[:3],b[1:4]))
    equal=all(abs(b[i][k]-b[j][k])<1e-10 for i,j in [(0,5),(3,4)] for k in ['es','brier'])
    h3=c['gate'] and c['bs_low']>0 and equal and order
    pol=[x for x in t['policy'] if x['primary'] and x['policy']=='D3']
    h4=all(x['gate'] and x['coverage']>=.9 and x['miss_low']>0 and x['util_gain']>0 for x in pol)
    res={k:'SUPPORTED' if ok else 'NOT SUPPORTED' for k,ok in zip(['H1','H2','H3','H4'],[h1,h2,h3,h4])}
    if (all(r['low']<=.05 for r in fast) and any(r['high']>=.05 for r in fast)
            and ref['gate'] and a(.025,1,'A1')['gate']):res['H1']='INSUFFICIENT'
    stable=find('policy',policy='D3',p=.025,sigma=1)
    if stable['gain']<-.05:res['H4']='NOT SUPPORTED'
    if any(x['paired']/x['origins']<.9 for x in pol):res['H4']='INSUFFICIENT'
    return res

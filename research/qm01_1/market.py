"""Synthetic UTC bars only. An optional future decision provider must respect these clocks."""
import math
import statistics
from typing import Protocol
import numpy as np
from contract import SYMS, H, DAY, require

START=1704067200000
WARM=300*6
LENGTH=240
KINDS=('trend','range','switch','shock')


class StateProvider(Protocol):
    def __call__(self, symbol, daily, four_hour, available_ms): ...


def trend(data,n,k):
    if len(data)<n+k+1:
        return 'unknown'
    ema=data[0]['close']
    a=2/(n+1)
    for i,row in enumerate(data):
        ema=a*row['close']+(1-a)*ema
        if i==len(data)-1-k:
            prev=ema
    slope=100*(ema-prev)/prev
    return 'up' if slope>.5 else 'down' if slope<-.5 else 'range'


def state(symbol,daily,h4,available_ms):
    if min(len(daily),len(h4))<220:
        return None
    btc=symbol==SYMS[0]
    for seq,period in ((daily,DAY),(h4,H)):
        if seq[-1]['available']>available_ms or seq[-1]['close_ms']-seq[0]['close_ms']!=(len(seq)-1)*period:
            return None
    rows=daily if btc else h4
    t1=trend(daily,200,20)
    t2=trend(rows,50,5) if btc else trend(rows,200,20)
    side={'up':1,'down':-1}.get(t1,0) if t1==t2 else 0
    tr=[max(x['high'],p['close'])-min(x['low'],p['close']) for p,x in zip(rows[-35:-1],rows[-34:])]
    atr=[sum(tr[j:j+14])/14 for j in range(21)]
    r=rows[-1]
    fifth=r['close']>(r['high']+r['low'])/2 if btc else r['taker_buy_quote']>r['quote_volume']*.5
    bits=list(map(int,[t1=='up',t2=='up',r['close']>rows[-2]['close'],
                       r['volume']>statistics.median(x['volume'] for x in rows[-21:-1]),
                       fifth,atr[-1]>statistics.median(atr[:-1])]))
    label=''.join(map(str,bits))
    s=dict(bits=bits,label=label,state=int(label,2),side=side,atr=atr[-1],close=r['close'],
           last_bar_ms=r['close_ms'],trend_1d=t1)
    if btc:
        s.update(kind='daily',trend_mid=t2)
    else:
        s.update(trend_4h=t2,ret_20_4h=r['close']/rows[-21]['close']-1)
    return s


class Fixture:
    def __init__(self,d,h):
        self.data={'1d':d,'4h':h}

    def klines(self,symbol,period,n):
        return 200,[[0,r['open'],r['high'],r['low'],r['close'],r['volume'],r['close_ms'],
                     r['quote_volume'],0,0,r['taker_buy_quote']] for r in self.data[period][-n:]]


def bars(seed,kind,k):
    rng=np.random.default_rng([seed,k,1101])
    n=WARM+LENGTH
    t=np.arange(n)-WARM
    direction=1 if (seed+k)%2 else -1
    drift=np.full(n,direction*.00055)
    if kind=='range':
        drift=.001*np.sin(t*.45)
    if kind=='switch':
        drift=np.where((t//22)%2,-.002,.002)
    r=drift+rng.normal(0,.00085 if k==0 else .0022,n)
    gap=np.zeros(n)
    if kind=='shock':
        gap[WARM+30::53]=rng.choice([-1.,1.],4)*.04
        r[WARM+16::45]*=12
    px=(60000. if k==0 else 2400.)*np.exp(np.cumsum(gap+r))
    px*=([60000.,2400.][k]/px[WARM-1])
    wick=rng.uniform(.00005,.00065,(2,n))
    vol=rng.lognormal(6,.5,n)
    buy=rng.uniform(.3,.7,n)
    for i in range(n):
        v=float(vol[i]);c=float(px[i]);o=float(px[i]*np.exp(-r[i]))
        tm=START+int(t[i])*H+H-1
        yield dict(open=o,close=c,high=max(o,c)*(1+float(wick[0,i])),
                   low=min(o,c)*(1-float(wick[1,i])),close_ms=tm,available=tm+1,
                   volume=v,quote_volume=v*c,taker_buy_quote=v*c*float(buy[i]))


def day(rows):
    r=rows[-6:]
    require(len(r)==6 and r[-1]['close_ms']-r[0]['close_ms']==5*H)
    return dict(open=r[0]['open'],close=r[-1]['close'],high=max(x['high'] for x in r),
                low=min(x['low'] for x in r),close_ms=r[-1]['close_ms'],available=r[-1]['available'],
                **{k:sum(x[k] for x in r) for k in ('volume','quote_volume','taker_buy_quote')})


def world(spec,provider=state,parity=None):
    result=[{} for _ in range(LENGTH)]
    for k,sym in enumerate(SYMS):
        ds=[];hs=[]
        for i,r in enumerate(bars(spec['seed'],spec['kind'],k)):
            j=i-WARM
            missing=spec['kind']=='shock' and j==LENGTH-14 and k==1
            if missing:
                hs.clear();ds.clear()
            else:
                hs.append(r)
                if (i+1)%6==0 and len(hs)>=6:
                    ds.append(day(hs))
            if j<0:
                continue
            h,d=hs[-300:],ds[-300:]
            due=k==1 or (i+1)%6==0
            s=provider(sym,d,h,r['available']) if due and not missing else None
            if parity and s and j in (5,47,119,239):
                ref=parity.state64(Fixture(d,h),sym,r['available'])
                if not k:
                    ref=ref['daily']
                for key,v in s.items():
                    require(math.isclose(v,ref[key],abs_tol=1e-10) if isinstance(v,float) else v==ref[key],key)
                parity.matches+=1
            result[j][sym]=(None if missing else r,s)
    return result

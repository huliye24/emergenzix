"""Offline fills. Market actions are delayed, native stops are reduce-only."""
import hashlib
import json
import math
from datetime import datetime, timezone
import numpy as np
from contract import SYMS, H, risk_values, require, tails
from market import START

ARMS=('A0','A1','B_risk','B_R','B','C0_cash','C0_hold')
BASE=dict(fee=.0005,slip=.0002,fail=0.,delay=1)
STRESS=dict(fee=.001,slip=.0015,fail=.12,delay=2)


def stop_fill(t,bar):
    p=t['stop']
    if t['qty']>0 and bar['low']<=p:
        return min(bar['open'],p)
    if t['qty']<0 and bar['high']>=p:
        return max(bar['open'],p)
    return None


def simulate(contract,market,spec,arm,cost):
    cfg=contract.cfg
    initial=float(cfg['capital_usdt'])
    symbols={s:dict(tranches=[],last_bar_ms=0,entry_count=0) for s in SYMS}
    pending={}
    marks={s:0. for s in SYMS}
    cash=peak=initial
    fees=slippage=0.
    path=[]
    draws=np.random.default_rng([spec['seed'],711]).random((len(market),2,3))
    fixed=arm in ('C0_cash','C0_hold')
    require(arm in ARMS and arm!='A1' and cost['delay']>=1)
    def tranches():
        return [t for s in SYMS for t in symbols[s]['tranches']]
    def qty(s):
        return sum(t['qty'] for t in symbols[s]['tranches'])
    def net():
        return cash+sum(marks[s]*qty(s) for s in SYMS)
    def fill(s,q,px,reason):
        nonlocal cash,fees,slippage
        price=px*(1+math.copysign(cost['slip'],q))
        fee=abs(q)*price*cost['fee']
        cash-=q*price+fee
        fees+=fee
        slippage+=q*(price-px)
        fills.append([s,q,px,price,fee,reason])
    def reduce(s,t,size,px,reason):
        require(0<size<=abs(t['qty'])+1.e-10)
        fill(s,-math.copysign(size,t['qty']),px,reason)
        t['qty']-=math.copysign(size,t['qty'])
        if abs(t['qty'])<1e-10:
            symbols[s]['tranches'].remove(t)
    def remove_all(s,px,reason):
        for t in list(symbols[s]['tranches']):
            reduce(s,t,abs(t['qty']),px,reason)

    for j,bars in enumerate(market):
        stamp=START+(j+1)*H-1
        actions=[];fills=[];flags=[];reconciled=set();schedule=[]
        # All open marks are observable together. A later close cannot size an earlier order.
        for s,(bar,_) in bars.items():
            if bar:
                marks[s]=bar['open']
        for k,s in enumerate(SYMS):
            st=symbols[s];ts=st['tranches'];bar,signal=bars[s]
            if not bar:
                flags.append('MISSING_'+s)
                if pending.pop(s,None):
                    flags.append('REJECT_MISSING')
                continue
            require(bar['close_ms']==stamp and bar['available']==stamp+1)
            marks[s]=bar['open']
            if arm=='C0_hold' and j==0:
                step=contract.STEPS[s]
                size=math.ceil(contract.MIN_NOTIONAL[s]/bar['open']/step)*step
                fill(s,size,bar['open'],'hold')
                ts.append(dict(qty=size,entry=bar['open'],stop=bar['open'],initial_stop=bar['open'],
                               initial_distance=0.,unprotected=True))
            # Existing gap stops have priority over queued market instructions.
            if not fixed:
                for t in list(ts):
                    px=stop_fill(t,bar)
                    if px is not None and px==bar['open']:
                        reduce(s,t,abs(t['qty']),px,'gap')
                        pending.pop(s,None)
                        if not ts:
                            reconciled.add(s)
        for k,s in enumerate(SYMS):
            bar=bars[s][0]
            st=symbols[s];ts=st['tranches']
            if bar is not None and s in pending and pending[s][0]==j:
                _,p,origin,atr=pending.pop(s)
                px=bar['open'];kind=p['kind'];q=float(contract._fmt_qty(s,p['qty']))
                if draws[j,k,0]<cost['fail'] or q<=0:
                    flags.append('REJECT_'+kind)
                elif kind in ('probe','add'):
                    if q*px<contract.MIN_NOTIONAL[s]-1e-9 or q*px>min(initial,net())*contract.LEVERAGE[s]:
                        flags.append('REJECT_SIZE')
                    else:
                        side=p['side']
                        stop=float(contract._fmt_trigger(s,px-side*atr*float(cfg['plans'][s]['stop_atr'])))
                        fill(s,side*q,px,kind)
                        if draws[j,k,1]<cost['fail']:
                            fill(s,-side*q,px,'protection_failed_flatten')
                            flags.append('REJECT_PROTECTION')
                            st['last_exit_bar_ms']=origin
                        else:
                            ts.append(dict(qty=side*q,entry=px,stop=stop,initial_stop=stop,
                                           initial_distance=abs(px-stop),risk=p['risk'],entry_bar_ms=origin))
                            st['entry_count']+=1
                elif kind=='plan_exit':
                    remove_all(s,px,kind)
                    st['last_exit_bar_ms']=origin
                elif kind=='tranche_exit' and ts:
                    reduce(s,ts[-1],min(q,abs(ts[-1]['qty'])),px,'partial')
                    st['scale_out_done']=True
                else:
                    raise ValueError('stale reduction')
        for s in SYMS:
            bar=bars[s][0]
            ts=symbols[s]['tranches']
            if bar is None:
                continue
            if not fixed:
                for t in list(ts):
                    px=stop_fill(t,bar)
                    if px is not None:
                        reduce(s,t,abs(t['qty']),px,'stop')
                        pending.pop(s,None)
                        if not ts:
                            reconciled.add(s)
            marks[s]=bar['close']
        equity=net()
        peak=max(peak,equity)
        if j==len(market)-1 or equity<=0:
            for s in SYMS:
                require(not qty(s) or bars[s][0] is not None,'no executable terminal quote')
                remove_all(s,marks[s],'terminal')
            if pending:
                flags.append('EXPIRE_PENDING')
            pending.clear()
        elif not fixed:
            for k,s in enumerate(SYMS):
                st=symbols[s]
                if s in reconciled:
                    st['reconciled']=True
                bar,sig=bars[s]
                if not sig or s in pending:
                    continue
                require(sig['last_bar_ms']==stamp)
                now=datetime.fromtimestamp((stamp+1)/1000,timezone.utc)
                if stamp<=st['last_bar_ms']:
                    flags.append('DUPLICATE')
                    continue
                old=st['tranches']
                act,p,risk=contract.plans[arm](cfg,s,sig,symbols,equity,initial,peak,now,st.pop('reconciled',False))
                if act=='TRAIL_STOP' and draws[j,k,2]<cost['fail']:
                    st['tranches']=old
                    act='TRAIL_REJECT_OLD_RETAINED'
                if act:
                    flags.append(act)
                if p:
                    pending[s]=(j+cost['delay'],p,stamp,sig['atr'])
                    schedule.append([s,stamp,stamp+1+(cost['delay']-1)*H,p['kind']])
                    if p['kind']=='plan_exit':
                        policy=cfg['plans'][s]
                        side=1 if st['tranches'][-1]['qty']>0 else -1
                        if sig['side']!=side:
                            flags.append('EXIT_SIDE_OR_TREND')
                        elif policy.get('time_stop_hours') and stamp-min(t['entry_bar_ms'] for t in st['tranches'])>=policy['time_stop_hours']*3600000:
                            flags.append('EXIT_TIME')
                        else:
                            flags.append('EXIT_PROFIT')
                actions.append([s,sig['label'],sig['side'],act or (p['kind'] if p else 'WAIT')])
        lots=[[s,t['qty'],t['entry'],t['stop'],t['initial_stop']] for s in SYMS for t in symbols[s]['tranches']]
        measures=risk_values(tranches())
        equity=net()
        cap=contract.equity_risk_cap(equity,cfg['max_open_risk_pct'],cfg['risk_budget_usdt'])
        loss_cap=contract.equity_risk_cap(equity,cfg['max_session_loss_pct'],cfg['loss_limit_usdt'])
        if not fixed and (measures[1]>cap+1e-9 or peak-equity>loss_cap+1e-9):
            flags.append('RISK_BREACH')
        fill_ms=[stamp if f[-1]=='terminal' else (None if f[-1]=='stop' else stamp-H+1) for f in fills]
        path.append(dict(event_ms=stamp,open_ms=stamp-H+1,fill_ms=fill_ms,schedule=schedule,
                         protection=sum(abs(q*(marks[s]-stop)) for s,q,_,stop,_ in lots),
                         exposure=[qty(s) for s in SYMS],available_ms=stamp+1,price=[marks[s] for s in SYMS],
                         governor_limits=[cap,loss_cap],actions=actions,flags=flags,fills=fills,lots=lots,cash=cash,equity=equity,
                         fees=fees,slip=slippage,risk=measures,reported=measures[2 if arm in ('A0','B_R') else 1]))
        if equity<=0:
            flags.append('INSOLVENT')
            break
    require(not tranches())
    return path


def rebook(path,initial):
    # Independent futures accounting using variation margin and identical fills.
    bal=initial;old={s:0. for s in SYMS};position=old.copy()
    out=[]
    for e in path:
        marks=dict(zip(SYMS,e['price']))
        bal+=sum(position[s]*(marks[s]-old[s]) for s in SYMS)
        for s,q,_,price,fee,_ in e['fills']:
            bal+=q*(marks[s]-price)-fee
            position[s]+=q
        old=marks
        require(abs(e['equity']-bal)<1e-7,'wealth divergence')
        rem=sum(max(q*(p-stop),0.) for _,q,p,stop,_ in e['lots'])
        out.append(dict(e,equity=bal,reported=rem))
    return out


def metrics(path,initial):
    eq=[initial]+[e['equity'] for e in path]
    peak=initial;drawdown=0.
    for x in eq:
        peak=max(peak,x)
        drawdown=max(drawdown,1-x/peak)
    v,tail=tails(eq)
    trades=[f for e in path for f in e['fills']]
    dm=[(a['exposure'][i],b['price'][i]/a['price'][i]-1) for a,b in zip(path,path[1:]) for i in range(2)
        if not any(f.startswith('MISSING') for f in a['flags']+b['flags'])]
    moves=sum(abs(delta) for q,delta in dm)
    return dict(final=eq[-1],pnl=eq[-1]-initial,fees=path[-1]['fees'],slip=path[-1]['slip'],
                before_costs=eq[-1]-initial+path[-1]['fees']+path[-1]['slip'],
                drawdown=drawdown,VaR95=v,tail_loss=tail,fills=len(trades),
                turnover=sum(abs(f[1]*f[3]) for f in trades),
                breach=int(any('RISK_BREACH' in e['flags'] for e in path)),
                risk_error=max(abs(e['reported']-e['risk'][1]) for e in path),
                capture=sum(math.copysign(1.,q)*delta for q,delta in dm if q)/max(moves,1e-10),
                tape=hashlib.sha256(json.dumps([[e['actions'],e['fills']] for e in path]).encode()).hexdigest())

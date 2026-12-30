import csv
import math
from datetime import datetime, timezone
from collections import Counter
from contract import SYMS, OUT, H, DAY, require, frozen, tails, transitions, risk_values
from market import world, KINDS
from engine import BASE, STRESS, simulate, rebook, stop_fill


def reference(file):
    seen=set()
    q=price=avg=stop=original=fees=0.
    eq=1000.
    errors=[]
    with open(file,encoding='utf8') as f:
        for fields in csv.reader(f):
            key,order,fill,mark,barrier,status,*actual=map(float,fields)
            dq=0.
            if key not in seen:
                seen.add(key)
                if status:
                    eq+=q*(mark-price)
                    price=mark
                if status==1:
                    dq=order
                    if not q and dq:
                        avg=fill
                        original=barrier
                    q+=dq
                    stop=barrier
            fee=abs(dq*fill)*.0005
            eq+=dq*(price-fill)-fee
            fees+=fee
            vals=risk_values([dict(entry=avg,qty=q,stop=stop,initial_distance=abs(avg-original))])
            expected=[dq,q,eq-q*price,eq,fee,fees,*vals,abs(q*(price-stop)),price]
            require(len(actual)==len(expected))
            errors.extend(abs(a-b) for a,b in zip(expected,actual))
    require(len(errors)==180 and max(errors)<1e-8 and q==0)
    return dict(rows=15,fields=180,max_abs=max(errors))


def plan_cases(c):
    cases=[]
    sym=SYMS[1]
    def attempt(side,held,price,hours,expect,arm='A0',label='111110',scale=False):
        stamp=1704067200000+hours*3600000
        ts=[dict(t,entry_bar_ms=1704067200000) for t in held]
        st=dict(tranches=ts,last_bar_ms=0,scale_out_done=scale)
        state=dict(last_bar_ms=stamp,side=side,close=price,atr=2.,label=label,trend_1d='up',bits=list(map(int,label)))
        act,p,_=c.plans[arm](c.cfg,sym,state,{sym:st},29.5,29.5,29.5,
                             datetime.fromtimestamp(stamp/1000,timezone.utc),False)
        got=act or (p['kind'] if p else 'WAIT')
        require(got==expect,(got,expect))
        cases.append(got)
    t=dict(qty=.05,entry=100.,stop=95.,risk=.25,initial_stop=95.,initial_distance=5.)
    attempt(1,[t],101.,72,'plan_exit')
    attempt(-1,[t],100.,4,'plan_exit')
    attempt(1,[t],110.,4,'plan_exit')
    attempt(1,[t],105.,4,'tranche_exit')
    attempt(1,[t],103.,4,'TRAIL_STOP')
    attempt(1,[dict(t,stop=101.)],103.,4,'plan_exit')
    attempt(1,[dict(t,stop=101.)],103.,4,'ADD_BLOCKED_BY_PLAYBOOK','B')
    attempt(-1,[dict(t,qty=-.05,stop=102.,initial_stop=105.)],98.,4,'PLAN_BELOW_MIN_NOTIONAL_FLAT',label='000100')
    return cases


def parity(c):
    c.matches=0
    cases=plan_cases(c)
    counts=Counter()
    for i,kind in enumerate(KINDS):
        spec=dict(kind=kind,seed=204060+i)
        tape=world(spec,parity=c)
        a=simulate(c,tape,spec,'A0',BASE)
        b=rebook(a,c.cfg['capital_usdt'])
        require(all(x['actions']==y['actions'] and x['fills']==y['fills'] for x,y in zip(a,b)))
        counts.update(fill[-1] for event in a for fill in event['fills'])
    require(c.matches>=24 and all(counts[k] for k in ('probe','stop','partial','plan_exit','terminal')))
    return dict(state_comparisons=c.matches,planner='pinned pure blocks only',fixture_actions=cases,
                fills=dict(counts),scope='synthetic execution only')

"""Offline, hash-pinned adapter. No executor import, client, service or credentials."""
from __future__ import annotations
import ast
import hashlib
import json
import math
import os
import statistics
import textwrap
import zipfile
from datetime import datetime, timezone
from pathlib import Path
from types import MappingProxyType, SimpleNamespace
from typing import Any, Mapping

ARCHIVE = 'e15cc6de2ec0d1e7f89e4d39f28d4a8d62519cb49089f655562e39faa9f0f98a'
SYMS = ('BTCUSDT','ETHUSDT')
H = 14400000
DAY = 6*H
ROOT = Path(__file__).resolve().parent
OUT = ROOT/'out'
OUT.mkdir(exist_ok=True)


def require(value, message='contract failed'):
    if not value:
        raise ValueError(message)


def sha(p):
    return hashlib.sha256(Path(p).read_bytes()).hexdigest()


def save(path, data):
    p = Path(path)
    temp = p.with_suffix('.tmp')
    temp.write_text(json.dumps(data, sort_keys=True, allow_nan=False, indent=2), encoding='utf8')
    temp.replace(p)


def risk_values(tranches):
    initial = remaining = distance = locked = 0.
    for t in tranches:
        q = t['qty']
        initial += abs(q)*t['initial_distance']
        gap = q*(t['entry']-t['stop'])
        remaining += max(gap,0.)
        locked += max(-gap,0.)
        distance += abs(gap)
    return initial,remaining,distance,locked


def frozen():
    import builtins
    path=Path(os.environ.get('QM011_EXPORT','missing.zip'))
    require(path.is_file() and sha(path)==ARCHIVE,'Original offline export required. Set QM011_EXPORT.')
    with zipfile.ZipFile(path) as z:
        names=['source/'+s+'.py' for s in ('state64_live','position_management','ai_monitor_executor')]
        names+=['config/state64-live-config.json']
        raw={k:z.read(k) for k in names}
    src,pm,fmt,config=[v.decode('utf-8-sig') for v in raw.values()]
    cfg={k:v for k,v in json.loads(config).items() if k not in
         ('proxy','enabled','note','session_start_equity_usdt')}
    hashes={k:hashlib.sha256(b).hexdigest() for k,b in raw.items()}
    hashes['effective']=hashlib.sha256(json.dumps(cfg,sort_keys=True).encode()).hexdigest()
    require(tuple(cfg['plans'][s].get('state_model','4h') for s in SYMS)==('daily','4h'))
    ns=dict(math=math,statistics=statistics,Mapping=Mapping,Any=Any,
            __builtins__={k:getattr(builtins,k) for k in
              'abs float int round min max sum bool list dict str isinstance all any len range enumerate zip sorted tuple Exception ValueError'.split()})
    def pure(source, names, constants=()):
        tree=ast.parse(source)
        for node in tree.body:
            if isinstance(node,ast.Assign) and isinstance(node.targets[0],ast.Name) and node.targets[0].id in constants:
                ns[node.targets[0].id]=ast.literal_eval(node.value)
            if isinstance(node,ast.FunctionDef) and node.name in names:
                exec(compile(ast.get_source_segment(source,node),'<offline-pure>','exec'),ns)
    pure(pm,{n.name for n in ast.parse(pm).body if isinstance(n,ast.FunctionDef)})
    pure(fmt,{'_fmt_trigger','_fmt_qty'},('TICK','QTY_FORMAT'))
    pure(src,{'policy_for','plan_for','policy_allows','plan_exit_required','loss_governor_state',
              '_section','_ema','_trend','_trend_custom','_daily_state64','_atr','state64','_state64_qty'},
         ('LEVERAGE','MIN_NOTIONAL','STEPS'))
    for n in ('entry_risk','add_risk','base_risk'):
        ns['pm_'+n]=ns[n]
    # Only the pinned arithmetic / decision blocks. No original run_once or execution branch.
    lines=src.splitlines()
    def block(i,j,spaces):
        return textwrap.indent(textwrap.dedent('\n'.join(lines[i-1:j])),' '*spaces)+'\n'
    code=('def planner(cfg,symbol,s,symbols,equity,start_equity,peak_equity,now,reconciled_flat):\n'
          '    out={"symbols":{}}\n    risk={}\n    plan=None\n    execute=True\n    adapter=None\n'
          '    target_lev=LEVERAGE[symbol]\n'+block(454,464,4)+
          '    for _ in (0,):\n'+block(480,496,8)+block(499,504,8)+
          '        pos=sum(t["qty"] for t in tranches)\n'+block(554,740,8)+
          '    return out["symbols"].get(symbol,{}).get("action"),plan,risk\n')
    code=code.replace('now.strftime("%Y-%m-%d")','now.date().isoformat()')
    require(not any(t in code for t in ('adapter.', 'import ', 'open(', 'place_', '_save(', '_load(')))
    def trail(_,symbol,ts,state,policy,execute):
        changes=[]
        updated=[]
        for t in ts:
            x=dict(t)
            v=ns['trailing_stop_target'](policy,t,state)
            if v is not None:
                x['stop']=float(ns['_fmt_trigger'](symbol,v))
                changes.append(True)
            updated.append(x)
        return dict(errors=[],changes=changes,tranches=updated)
    ns['_trail_open_stops']=trail
    original=ns['plan_exit_required']
    def fixed_exit(policy,state,side,new,ts):
        anchored=[dict(t,stop=t['initial_stop']) for t in ts]
        return original(policy,state,side,new,anchored)
    def remaining(symbols):
        return sum(risk_values(v['tranches'])[1] for v in symbols.values())
    planners={}
    for arm in ('A0','B_risk','B_R','B'):
        scope=ns.copy()
        if arm in ('B_risk','B'):
            scope['open_risk_usdt']=remaining
        if arm in ('B_R','B'):
            scope['plan_exit_required']=fixed_exit
        exec(compile(code,'<frozen-planning-only>','exec'),scope)
        planners[arm]=scope['planner']
    ns.pop('__builtins__',None)
    return SimpleNamespace(cfg=cfg,hashes=hashes,plans=MappingProxyType(planners),**ns)


def transitions(states, valid, event, available, step):
    """No fitting. Each original adjacent UTC pair must independently qualify."""
    require(len(states)==len(valid)==len(event)==len(available) and step>0)
    m=[[0]*3 for _ in range(3)]
    for i in range(1,len(states)):
        if (event[i]-event[i-1]==step and all(valid[j] and states[j] in (0,1,2)
            and available[j] is not None and event[j]<=available[j]<event[j]+step
            for j in (i-1,i))):
            m[states[i-1]][states[i]]+=1
    return m


def corrected_matrix(states,valid,event,available,step):
    counts=transitions(states,valid,event,available,step)
    return [[(n+.5)/(sum(row)+1.5) for n in row] for row in counts]


def tails(wealth):
    ret=[(b-a)/a for a,b in zip(wealth,wealth[1:]) if a>0]
    require(ret and all(map(math.isfinite,ret)))
    worst=sorted(ret)[:math.ceil(len(ret)*.05)]
    return max(0.,-worst[-1]),max(0.,-statistics.mean(worst))

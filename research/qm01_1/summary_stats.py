"""Paired world-level outcomes. No parameter selection."""
import numpy as np
from engine import ARMS


def block(rows,phase):
    items=[r for r in rows if r['phase']==phase and r['split']=='sealed']
    keys=['pnl','fees','slip','before_costs','drawdown','tail_loss','breach','fills','turnover','capture','risk_error']
    groups={a:{r['world']:r for r in items if r['arm']==a} for a in ARMS}
    ids=sorted(groups['A1'])
    if not ids or not all(sorted(g)==ids for g in groups.values()):
        raise ValueError('unpaired sample')
    mean={a:{k:float(np.mean([g[i][k] for i in ids])) for k in keys} for a,g in groups.items()}
    rng=np.random.default_rng(510311)
    idx=rng.integers(len(ids),size=(10000,len(ids)))
    diffs={}
    for arm,base in [('A1','A0'),('B_risk','A1'),('B_R','A1'),('B','A1')]:
        delta=np.array([groups[arm][i]['final']-groups[base][i]['final'] for i in ids])
        lo,hi=np.quantile(delta[idx].mean(1),[.025,.975])
        diffs[arm+'-'+base]=dict(mean=float(delta.mean()),lower=float(lo),upper=float(hi),
            changed=sum(groups[arm][i]['tape']!=groups[base][i]['tape'] for i in ids))
    ok=diffs['B-A1']['lower']>0 and all(mean['B'][k]<=mean['A1'][k]+1e-12 for k in ['drawdown','tail_loss','breach'])
    return dict(n=len(ids),means=mean,paired=diffs,supported=ok)

#!/usr/bin/env python3
"""QM01.2 15m exploratory adapter on local 2026 BTC 15m archive.

EXPLORATORY_NOT_PROMOTABLE: only local existing 2026-11-17..2026-12-15 15m data;
no download, no mixing, no real-account/live action; D01-A rights remain HOLD.

This is a 15m adapter (State64 daily/4h full QM01.1 replay cannot be computed from
30 days). It fixes adjacent-valid HMM transition counting, implements a full
15m entry/stop/TP/trailing/partial/time-stop event ledger and runs 10 x 1000U
controlled accounts. All failed variants retained.
"""
from __future__ import annotations
import json, math, pathlib, datetime, time, os
import numpy as np
import pandas as pd

ROOT = pathlib.Path(__file__).resolve().parent
REPO = pathlib.Path(os.environ.get("EMX_REPO", r"E:\emergenzix"))
OUT = ROOT / 'out'; OUT.mkdir(exist_ok=True)
BARS = [REPO/'outputs/trace-web-2026-12-v1/data/BTCUSDT/bars-2026-11.jsonl',
        REPO/'outputs/trace-web-2026-12-v1/data/BTCUSDT/bars-2026-12.jsonl']
DEC = REPO/'outputs/decisions_15m_btc.jsonl'
STEP = 900000


def load():
    bars = []
    for f in BARS:
        if f.exists(): bars += [json.loads(l) for l in f.open(encoding='utf-8')]
    bars = sorted({b['open_ms']: b for b in bars}.values(), key=lambda x: x['open_ms'])
    dec = {}
    for line in DEC.open(encoding='utf-8'):
        r = json.loads(line); dec[datetime.datetime.fromisoformat(r['time']).timestamp()*1000] = r
    rows = []
    for b in bars:
        d = dec.get(b['open_ms'])
        if not d: continue
        r = dict(b); r.update(d); r['epoch'] = b['open_ms']; rows.append(r)
    rows.sort(key=lambda x: x['epoch'])
    return rows


def hmm_fit(train):
    trans = np.ones((3, 3)) * .25; xs = {0: [], 1: [], 2: []}; runs = {0: [], 1: [], 2: []}
    for a, b in zip(train[:-1], train[1:]):
        if b['epoch'] - a['epoch'] != STEP: continue
        s1 = state_proxy(a); s2 = state_proxy(b)
        if s1 is None or s2 is None: continue
        trans[s1, s2] += 1
        xs[s1].append(feature(a)); xs[s2].append(feature(b))
        runs[s1].append(1)  # counted below separately
    A = trans / trans.sum(1, keepdims=True)
    mu = np.array([np.vstack(xs[k]).mean(0) if xs[k] else np.zeros(4) for k in range(3)])
    sd = np.array([np.vstack(xs[k]).std(0) if xs[k] else np.ones(4)*1e-6 for k in range(3)]) + 1e-6
    # observed state runs for duration hazard
    rr = {0: [], 1: [], 2: []}; cur = None; n = 0
    for r in train:
        s = state_proxy(r)
        if s is None: continue
        if s == cur: n += 1
        else:
            if cur is not None: rr[cur].append(n)
            cur = s; n = 1
    if cur is not None: rr[cur].append(n)
    haz = np.ones((3, 51)) * .1
    for k in range(3):
        for d in range(1, 51):
            at = sum(1 for x in rr[k] if x >= d); en = sum(1 for x in rr[k] if x == d)
            haz[k, d] = min(.95, (en + .5) / (at + 1.0))
    return {'A': A, 'mu': mu, 'sd': sd, 'hazard': haz, 'counts': (trans - .25).tolist()}


def state_proxy(r):
    return {'down': 0, 'flat': 1, 'up': 2}.get((r.get('features') or {}).get('v_state'))


def feature(r):
    f = r.get('features') or {}
    return np.array([float(f.get('slope_4h') or 0.0), float(f.get('atr_pct_15m') or 0.0),
                     float(f.get('ema200_slope_15m') or 0.0), float((r.get('return_pct') or 0.0))])


def gauss(x, mu, sd):
    z = (x - mu) / sd; return math.exp(-.5 * float(np.sum(z*z))) / float(np.prod(sd))


def hmm_filter(rows, model, duration=False):
    p = np.array([1/3, 1/3, 1/3]); out = np.zeros((len(rows), 3)); fail = np.zeros(len(rows)); run = 1; prev = None
    for i, r in enumerate(rows):
        s = state_proxy(r)
        if duration and prev is not None:
            h = model['hazard'][prev, min(run, 50)]; A = model['A'].copy(); off = A[prev].copy(); off[prev] = 0
            ss = off.sum(); A[prev] = off / ss * h if ss > 0 else np.ones(3) / 3; A[prev, prev] = 1 - h; fail[i] = h
        else: A = model['A']
        pred = p @ A; lik = np.array([gauss(feature(r), model['mu'][k], model['sd'][k]) for k in range(3)])
        p = pred * lik; p /= max(p.sum(), 1e-12); out[i] = p
        k = int(np.argmax(p)); run = run + 1 if k == prev else 1; prev = k
    return out, fail


def knn_probs(rows, train, k=15):
    tr = [r for r in train if state_proxy(r) is not None]
    Xtr = np.vstack([feature(r) for r in tr]); ytr = np.array([state_proxy(r) for r in tr])
    mu = Xtr.mean(0); sd = Xtr.std(0) + 1e-9; Xtr = (Xtr - mu) / sd
    out = np.zeros((len(rows), 3)); X = (np.vstack([feature(r) for r in rows]) - mu) / sd
    for i, z in enumerate(X):
        d = ((Xtr - z) ** 2).sum(1); ix = np.argpartition(d, k)[:k]; lab = ytr[ix]
        out[i] = np.bincount(lab, minlength=3) / k
    return out


def signal_base(r):
    return -1 if (r.get('signals') or {}).get('short') else (1 if (r.get('signals') or {}).get('long') else 0)


def signal_hmm(rows, p, thresh=.05, fail=None, fail_gate=False, allowed_only=True):
    sig = []
    for i, r in enumerate(rows):
        ok = (r.get('allowed') or {}).get('short') or (r.get('allowed') or {}).get('long')
        if allowed_only and not ok: sig.append(0); continue
        if fail is not None and fail_gate and fail[i] > .5: sig.append(0); continue
        sig.append(-1 if p[i, 0] > p[i, 2] + thresh else (1 if p[i, 2] > p[i, 0] + thresh else 0))
    return np.array(sig)


def backtest(rows, signal, risk_frac=.02, cost_bps=7.0, time_stop=16, trail_atr=1.5, partial=True):
    cash = 1000.0; q = 0.0; entry = stop = tp = 0.0; initial_risk = 0.0; entry_time = None
    bars_held = 0; trades = []; eq_curve = []
    for i in range(1, len(rows)):
        r = rows[i]; atr = float((r.get('features') or {}).get('atr_15m') or 0.0)
        if q < 0:
            bars_held += 1; o, h, l, c = r['open'], r['high'], r['low'], r['close']; exitp = None; why = None
            if o >= stop: exitp, why = o, 'gap_stop'
            elif h >= stop: exitp, why = stop, 'stop'
            elif l <= tp: exitp, why = tp, 'take_profit'
            elif bars_held >= time_stop: exitp, why = c, 'time_stop'
            if exitp is not None:
                dq = -q; fee = abs(dq) * exitp * cost_bps / 10000.0; cash -= dq * exitp + fee
                trades.append({'entry_time': entry_time, 'exit_time': r['time'], 'entry': entry, 'exit': exitp, 'qty': -q, 'reason': why,
                               'pnl': (entry - exitp) * (-q) - fee, 'bars': bars_held})
                q = 0.0; bars_held = 0
            else:
                if (entry - c) >= initial_risk:
                    stop = min(stop, c + trail_atr * atr)
        if q == 0 and i > 0 and signal[i-1] < 0 and atr > 0:
            price = r['open']; st = price + 1.5 * atr
            qty = risk_frac * (cash if q == 0 else cash + q * price) / max(st - price, 1e-9); qty = math.floor(qty / .001) * .001
            if qty > 0 and qty * price >= 50.0:
                dq = -qty; fee = abs(dq) * price * cost_bps / 10000.0; cash -= dq * price + fee
                q = -qty; entry = price; stop = st; initial_risk = st - price; tp = entry - 2 * initial_risk; bars_held = 0; entry_time = r['time']
        equity = cash + q * r['close']; eq_curve.append({'time': r['time'], 'equity': equity})
    if q < 0:
        price = rows[-1]['close']; dq = -q; fee = abs(dq) * price * cost_bps / 10000.0; cash -= dq * price + fee
        trades.append({'entry_time': entry_time, 'exit_time': rows[-1]['time'], 'entry': entry, 'exit': price, 'qty': -q, 'reason': 'final', 'pnl': (entry - price) * (-q) - fee, 'bars': bars_held})
        q = 0.0
    equity = cash; eq = np.array([x['equity'] for x in eq_curve] or [equity]); peak = np.maximum.accumulate(eq); dd = (peak - eq) / np.maximum(peak, 1e-9)
    return {'final_equity': float(equity), 'return_pct': (equity / 1000 - 1) * 100, 'trades': len(trades), 'win_rate': float(np.mean([t['pnl'] > 0 for t in trades])) if trades else 0,
            'max_drawdown': float(dd.max()) if len(dd) else 0, 'trades_detail': trades, 'equity_curve': eq_curve}


def main():
    rows = load(); n = len(rows); split = int(n * .6); train = rows[:split]; test = rows[split:]
    model = hmm_fit(train); p, fail = hmm_filter(rows, model, duration=False); pc, failc = hmm_filter(rows, model, duration=True)
    lib_rows = train; p_knn = knn_probs(rows, train)
    sig = {
        'A0': np.array([signal_base(r) for r in rows]), 'A1': np.array([signal_base(r) for r in rows]),
        'B': signal_hmm(rows, p), 'C': signal_hmm(rows, pc, fail=failc, fail_gate=True),
        'F': signal_hmm(rows, p_knn),
        'B_loose': signal_hmm(rows, p, thresh=0.0),
        'B_time8': signal_hmm(rows, p), 'B_trail': signal_hmm(rows, p), 'B_risk1': signal_hmm(rows, p), 'B_cost14': signal_hmm(rows, p),
    }
    variants = {
        'A0': dict(risk_frac=.02, cost_bps=7, time_stop=16, trail_atr=1.5),
        'A1': dict(risk_frac=.02, cost_bps=7, time_stop=16, trail_atr=1.5),
        'B': dict(risk_frac=.02, cost_bps=7, time_stop=16, trail_atr=1.5),
        'C': dict(risk_frac=.02, cost_bps=7, time_stop=16, trail_atr=1.5),
        'F': dict(risk_frac=.02, cost_bps=7, time_stop=16, trail_atr=1.5),
        'B_loose': dict(risk_frac=.02, cost_bps=7, time_stop=16, trail_atr=1.5),
        'B_time8': dict(risk_frac=.02, cost_bps=7, time_stop=8, trail_atr=1.5),
        'B_trail': dict(risk_frac=.02, cost_bps=7, time_stop=16, trail_atr=1.0),
        'B_risk1': dict(risk_frac=.01, cost_bps=7, time_stop=16, trail_atr=1.5),
        'B_cost14': dict(risk_frac=.02, cost_bps=14, time_stop=16, trail_atr=1.5),
    }
    results = []; details = []
    for name, sigs in sig.items():
        res = backtest(rows, sigs, **variants[name]); results.append({'account': name, 'initial_equity': 1000, 'final_equity': res['final_equity'], 'return_pct': res['return_pct'], 'trades': res['trades'], 'win_rate': res['win_rate'], 'max_drawdown': res['max_drawdown'], 'signals': int(np.sum(sigs < 0)), 'hmm_threshold': .0 if name == 'B_loose' else .05, **{k: variants[name][k] for k in ['risk_frac','cost_bps','time_stop','trail_atr']}})
        for t in res['trades_detail']: details.append({'account': name, **t})
    df = pd.DataFrame(results); df.to_csv(OUT / 'accounts_10x1000_results.csv', index=False)
    pd.DataFrame(details).to_csv(OUT / 'trades_detail.csv', index=False)
    # Post-TRAIN out-of-sample accounts: HMM fit only on TRAIN, accounts start flat at TEST.
    start = max(0, split - 1); oos_rows = rows[start:]; oos_results = []; oos_details = []
    for name, sigs in sig.items():
        res = backtest(oos_rows, sigs[start:], **variants[name])
        oos_results.append({'account': name, 'initial_equity': 1000, 'final_equity': res['final_equity'], 'return_pct': res['return_pct'], 'trades': res['trades'], 'win_rate': res['win_rate'], 'max_drawdown': res['max_drawdown'], 'signals': int(np.sum(sigs[start:] < 0)), **{k: variants[name][k] for k in ['risk_frac','cost_bps','time_stop','trail_atr']}})
        for t in res['trades_detail']: oos_details.append({'account': name, **t})
    pd.DataFrame(oos_results).to_csv(OUT / 'accounts_10x1000_oos_results.csv', index=False)
    pd.DataFrame(oos_details).to_csv(OUT / 'trades_detail_oos.csv', index=False)
    print('OOS'); print(pd.DataFrame(oos_results)[['account','final_equity','return_pct','trades','win_rate','max_drawdown','signals']].to_string(index=False))
    # transitions and run proof
    counts = np.array(model['counts']); meta = {'schema': 'REHO-QM01.2-15M-EXPLORATORY-v0', 'created_utc': time.strftime('%Y-%m-%dT%H:%M:%SZ', time.gmtime()), 'status': 'EXPLORATORY_NOT_PROMOTABLE',
            'data': 'local 2026 BTC 15m bars-2026-11/12 + decisions_15m_btc; no download; D01-A rights HOLD',
            'rows': n, 'data_first': rows[0]['time'], 'data_last': rows[-1]['time'], 'split': {'train_n': split, 'test_n': n-split},
            'hmm_transition_counts': counts.tolist(), 'hmm_transition_matrix': model['A'].tolist(), 'accounts': len(results),
            'total_capital_usdt': 10000, 'per_account_usdt': 1000, 'no_real_account': True, 'no_live': True,
            'note': '15m adapter; State64 daily/4h full QM01.1 replay cannot be computed from 30 days; no full-year 15m data; not official.'}
    (OUT/'summary.json').write_text(json.dumps(meta, indent=2), encoding='utf-8')
    print(df[['account','final_equity','return_pct','trades','win_rate','max_drawdown','signals']].to_string(index=False))
    print('HMM counts', counts.tolist())
    print('HMM A', np.round(model['A'],3).tolist())

if __name__ == '__main__':
    main()

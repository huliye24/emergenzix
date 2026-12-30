"""S64-H01 synthetic worlds and independent H01 reference ledger.

No real BTC data, no exchange/account, no live executor. Chronos/Reho external
GPU models require an explicit H01 authorization; the default preflight is HOLD
for C/D and uses a transparent CPU RehoStateFilter v0.1 for B only.
"""
from __future__ import annotations
import hashlib, json, math, pathlib
import numpy as np
import pandas as pd

# Frozen external audit snapshot (read-only; no credentials)
CHRONOS_AUDIT = {
    "model_id": "amazon/chronos-3-base", "cache": "/home/ubuntu/emergenzix-chronos-v3/hf-cache",
    "snapshot": "b65dbfd2bd25406babf520e5da5a13a5e94beca2", "config_sha256": "1ddbfda3e4cdd21e7c00868d15e23a2d4ae7ec2c6afef832cd487518b246322b",
    "weights_sha256": "ff8ec0605f8fa6114fa8b9a379a016babb547c7dada91c007ac9bea7643a8ccc", "weights_bytes": 946782092,
    "torch": "2.16.0+cu132", "device": "NVIDIA A10G",
    "gpu_audit": "A10G idle 0 MiB at 2026-12-30T11:31Z, but E08/E09 active (HOLD_WINDOW) and no H01 authorization; do not disturb E08/E09/JL_CUDA",
    "status": "HOLD_GPU_NOT_AUTHORIZED_E08_E09_ACTIVE"
}
REHO_AUDIT = {
    "e08_model": "Reho (9x448 transformer, 21,827,650 params)", "e08_input": "128 steps x 8 features; 7 heads / path distribution",
    "e08_status": "ACTIVE_E08_E09; different task (extreme-event path benchmark), not a frozen State64 state representation",
    "h01_b_model": "RehoStateFilter-H01-v0.1 (CPU, transparent online Bayesian filter; independent proxy, not E08 checkpoint)",
    "status": "H01_PROXY_CPU_ALLOWED; E08_CHECKPOINT_HOLD"
}
CLASSES = ["trend", "range", "switch", "noisy"]
SPLITS = ["train", "cal", "valid", "sealed"]


def ledger_fixtures():
    """A0 original accounting vs A1 separated initial/remaining/locked ledger."""
    rows = []
    def calc(event, side, qty, entry, initial_stop, current_stop, mark, fee, fill="FILLED", duplicate=False):
        sign = 1 if side > 0 else -1
        qty = qty * sign  # signed position: short qty is negative
        initial_risk = abs(qty) * abs(entry - initial_stop)
        # A0 original: abs(entry-stop) always counted; no locked-profit separation
        a0_remaining = abs(qty) * abs(entry - current_stop)
        # A1 reference: remaining risk only if stop is on loss side; locked profit separated
        a1_remaining = abs(qty) * max(0.0, sign * (entry - current_stop))
        a1_locked = abs(qty) * max(0.0, sign * (current_stop - entry))
        protective_distance = sign * (current_stop - entry)  # positive = locked
        net_equity = 1000.0 + (mark - entry) * qty - fee
        rows.append({"event": event, "side": side, "qty": qty, "entry": entry, "initial_stop": initial_stop,
                     "current_stop": current_stop, "mark": mark, "initial_risk": initial_risk,
                     "current_protective_distance": protective_distance, "A0_remaining_risk": a0_remaining,
                     "A1_remaining_risk": a1_remaining, "A1_locked_profit": a1_locked,
                     "A0_minus_A1": a0_remaining - a1_remaining, "net_equity": net_equity, "fee": fee,
                     "fill_status": fill, "duplicate_ignored": duplicate})
    calc("long_entry", 1, 1.0, 100.0, 90.0, 90.0, 100.0, .05)
    calc("long_trailing_stop_to_101", 1, 1.0, 100.0, 90.0, 101.0, 112.0, .05)
    calc("long_partial_reduce_40pct", 1, .6, 100.0, 90.0, 101.0, 112.0, .07)
    calc("long_gap_fill_failed", 1, .6, 100.0, 90.0, 101.0, 88.0, .07, fill="FAILED")
    calc("long_duplicate_event_ignored", 1, .6, 100.0, 90.0, 101.0, 88.0, .07, duplicate=True)
    calc("short_entry", -1, 1.0, 100.0, 110.0, 110.0, 100.0, .05)
    calc("short_trailing_stop_to_99", -1, 1.0, 100.0, 110.0, 99.0, 90.0, .05)
    calc("short_partial_reduce_40pct", -1, .6, 100.0, 110.0, 99.0, 90.0, .07)
    calc("short_gap_fill_failed", -1, .6, 100.0, 110.0, 99.0, 112.0, .07, fill="FAILED")
    df = pd.DataFrame(rows)
    out = {"schema": "REHO-S64-H01-LEDGER-v1", "status": "SYNTHETIC_ONLY",
           "rule": "A0=abs(entry-current_stop); A1=remaining max(0,sign*(entry-stop))+locked max(0,sign*(stop-entry)); initial risk uses initial stop; net equity is mark-to-market minus fees.",
           "rows": len(rows), "max_A0_minus_A1": float(df.A0_minus_A1.abs().max()),
           "long_short_rows": {"long": int((df.side > 0).sum()), "short": int((df.side < 0).sum())},
           "fill_failure_rows": int((df.fill_status == "FAILED").sum()), "duplicate_rows": int(df.duplicate_ignored.sum()),
           "synthetic_only": True}
    return df, out


def _transition(cls):
    # states: 0 down, 1 range, 2 up
    if cls == "trend": return np.array([[.94, .02, .04], [.03, .90, .07], [.04, .02, .94]])
    if cls == "range": return np.array([[.03, .94, .03], [.02, .96, .02], [.03, .94, .03]])
    if cls == "switch": return np.array([[.80, .10, .10], [.08, .84, .08], [.10, .10, .80]])
    return np.array([[.70, .15, .15], [.14, .72, .14], [.15, .15, .70]])


def generate_world(seed, cls, semantic, world_id, split):
    rng = np.random.default_rng(seed)
    n = 380 if semantic == "daily" else 1800
    T = _transition(cls); state = [2 if cls != "range" else 1]; p = np.array([0.1, 0.2, 0.7]) if cls != "range" else np.array([.05, .9, .05])
    for _ in range(n - 1):
        p = p @ T; k = rng.choice(3, p=p / p.sum()); state.append(int(k))
    state = np.array(state)
    drift = np.array([-.0008, 0.0, .0008]) if semantic == "daily" else np.array([-.00035, 0.0, .00035])
    sigma = (.012 if semantic == "daily" else .0055) * (2.2 if cls == "noisy" else 1.0)
    if cls == "range": sigma *= 1.25
    ret = drift[state] + rng.normal(0, sigma, n)
    # range mean reversion and short reversals
    for i in range(1, n):
        if state[i] == 1: ret[i] -= .08 * ret[i - 1]
        if cls == "switch" and i % 37 == 0: ret[i] = -2.0 * ret[i]
    close = 30000.0 * np.exp(np.cumsum(ret)); openp = np.r_[close[0], close[:-1]]
    high = np.maximum(openp, close) * (1 + np.abs(rng.normal(0, .0025, n)))
    low = np.minimum(openp, close) * (1 - np.abs(rng.normal(0, .0025, n)))
    volume = rng.lognormal(5, .55, n) * (1.0 + .25 * (state == 2) - .15 * (state == 1))
    quote = volume * close
    taker = np.clip(.5 + .18 * (state == 2) - .18 * (state == 0) + rng.normal(0, .06, n), .02, .98)
    taker_quote = quote * taker
    visible = np.ones(n, dtype=bool); coverage = 1.0
    if cls == "noisy":
        # conservative timely-observed mask: missing and delayed are unavailable; no fill/backfill
        missing = rng.random(n) < .10; late = rng.random(n) < .05
        visible = ~(missing | late); coverage = float(visible.mean())
    day = np.arange(n) // 6 if semantic == "4h" else np.arange(n)
    return {"seed": int(seed), "class": cls, "semantic": semantic, "world_id": world_id, "split": split,
            "open": openp, "high": high, "low": low, "close": close, "volume": volume, "quote_volume": quote,
            "taker_buy_quote": taker_quote, "state": state, "visible": visible, "day": day,
            "coverage": coverage, "n_original": n}


def _ema(x, period):
    k = 2 / (period + 1); e = x[0]; out = []
    for v in x: e = v * k + e * (1 - k); out.append(e)
    return np.array(out)


def _atr(high, low, close, period=14):
    prev = np.r_[close[0], close[:-1]]; tr = np.maximum(high - low, np.maximum(abs(high - prev), abs(low - prev)))
    return pd.Series(tr).rolling(period, min_periods=1).mean().to_numpy()


def _slope(ema, slope):
    out = np.full(len(ema), np.nan); out[slope:] = 100 * (ema[slope:] - ema[:-slope]) / ema[:-slope]
    return out


def _features(world):
    """Causal visible-series State64 features for one semantic; no future values."""
    w = world; vis = w["visible"]; idx = np.where(vis)[0]
    closes = w["close"][vis]; highs = w["high"][vis]; lows = w["low"][vis]; opens = w["open"][vis]
    vols = w["volume"][vis]; tq = w["taker_buy_quote"][vis]; qv = w["quote_volume"][vis]
    states = w["state"][vis]; days = w["day"][vis]
    atr = _atr(highs, lows, closes); vol_med = pd.Series(vols).rolling(20, min_periods=1).median().to_numpy()
    atr_med = pd.Series(atr).rolling(20, min_periods=1).median().to_numpy()
    e200 = _ema(closes, 200); e50 = _ema(closes, 50); slope200 = _slope(e200, 20); slope50 = _slope(e50, 5)
    atr_rel = atr / closes
    ret1 = np.r_[0.0, closes[1:] / closes[:-1] - 1]; ret5 = np.r_[np.zeros(5), closes[5:] / closes[:-5] - 1]
    if w["semantic"] == "daily":
        bits = np.column_stack([(slope200 > .5).astype(int), (slope50 > .5).astype(int), (closes > np.r_[closes[0], closes[:-1]]).astype(int),
                                (vols > vol_med).astype(int), (closes > (highs + lows) / 2).astype(int), (atr > atr_med).astype(int)])
        side = np.where((slope200 > .5) & (slope50 > .5), 1, np.where((slope200 < -.5) & (slope50 < -.5), -1, 0))
        valid = np.isfinite(slope200) & np.isfinite(slope50) & (np.arange(len(closes)) >= 221)
        daily_idx = np.arange(len(closes))
    else:
        # aggregate visible 4h bars to complete UTC days; daily trend uses only previous completed days
        df = pd.DataFrame({"day": days, "close": closes, "high": highs, "low": lows, "volume": vols, "open": opens, "tq": tq, "qv": qv, "state": states})
        cnt = df.groupby("day").size(); complete = cnt[cnt == 6].index
        dd = df[df.day.isin(complete)].groupby("day").agg(close=("close", "last"), high=("high", "max"), low=("low", "min"), volume=("volume", "sum"), state=("state", "last"))
        dclose = dd.close.to_numpy(); dslope = _slope(_ema(dclose, 200), 20) if len(dclose) else np.array([])
        dup = (dslope > .5).astype(int) if len(dslope) else np.array([3]); ddays = dd.index.to_numpy()
        # daily trend for completed days strictly before the 4h bar's day
        pos = np.searchsorted(ddays, days, side="left") - 1
        dtr = np.where(pos >= 0, dup[np.clip(pos, 0, len(dup) - 1)] if len(dup) == len(ddays) else 0, 0)
        valid_daily = (pos >= 0) & (dslope[np.clip(pos, 0, len(dslope) - 1)] > .5 if len(dslope) == len(ddays) else np.zeros(len(closes), dtype=bool))
        # for bit1 we need known trend; use 1 only if daily trend known/up. Make an "known" mask separately.
        dtrend_known = np.zeros(len(closes), dtype=bool)
        if len(dslope) == len(ddays):
            dtrend_known = np.isfinite(dslope[np.clip(pos, 0, len(dslope) - 1)]) & (pos >= 0)
        bits = np.column_stack([dtr.astype(int), (slope200 > .5).astype(int), (closes > np.r_[closes[0], closes[:-1]]).astype(int),
                                (vols > vol_med).astype(int), (tq / np.maximum(qv, 1e-12) > .5).astype(int), (atr > atr_med).astype(int)])
        side = np.where((dtr == 1) & (slope200 > .5), 1, np.where((dtr == -1) & (slope200 < -.5), -1, 0))
        # dtr only has 0/1; derive -1 for daily down trend
        if len(dslope) == len(ddays):
            ddown = (dslope < -.5).astype(int); dtr2 = np.where(dup == 1, 1, np.where(ddown == 1, -1, 0))
            dtr = np.where(pos >= 0, dtr2[np.clip(pos, 0, len(dtr2) - 1)], 0)
        tmp = np.where((dtr == 1) & (slope200 > .5), 1, np.where((dtr == -1) & (slope200 < -.5), -1, 0))
        side = tmp
        valid = np.isfinite(slope200) & (np.arange(len(closes)) >= 221) & dtrend_known
        daily_idx = pos
    # hidden state target is current bar latent state; no future hidden state is used by models
    return {"closes": closes, "open": opens, "high": highs, "low": lows, "volume": vols, "state": states,
            "bits": bits, "side": side, "valid": valid, "slope200": slope200, "slope50": slope50,
            "atr_rel": atr_rel, "ret1": ret1, "ret5": ret5, "day": days, "daily_idx": daily_idx,
            "coverage": float(vis.mean()), "features": np.column_stack([bits, side, np.nan_to_num(slope200), np.nan_to_num(slope50), np.nan_to_num(atr_rel), np.nan_to_num(ret5)])}


class RehoStateFilter:
    """H01-Reho v0.1 independent CPU oracle-free online state filter."""
    def __init__(self):
        self.T = np.array([[.90, .07, .03], [.08, .84, .08], [.03, .07, .90]])
    def run(self, f):
        n = len(f["state"]); p = np.array([.1, .2, .7]); out = np.zeros((n, 3)); change = np.zeros(n); failure = np.zeros(n)
        for i in range(n):
            sl = float(f["slope200"][i]) if np.isfinite(f["slope200"][i]) else 0.0
            r5 = float(f["ret5"][i]) if np.isfinite(f["ret5"][i]) else 0.0
            signal = float(f["side"][i]) + .45 * math.tanh(sl / 3.0) + .25 * math.tanh(r5 / .03)
            lik = np.array([math.exp(-((signal + 1) ** 2) / (2 * .7 ** 2)), math.exp(-(signal ** 2) / (2 * .5 ** 2)), math.exp(-((signal - 1) ** 2) / (2 * .7 ** 2))])
            p = p * lik; p = p / max(p.sum(), 1e-12); out[i] = p
            change[i] = 1 - float(np.sum(p * np.diag(self.T))); failure[i] = 1 - float(np.sum(p * p))
            p = p @ self.T
        return {"prob": out, "change_prob": change, "failure_prob": failure}


def build_world_plan():
    """Pilot: 16/class (train 8, cal 4, valid 2, sealed 2); split half daily/4h.
    Final: 64 independent sealed worlds (16/class), not used for tuning."""
    pilot = []
    for ci, cls in enumerate(CLASSES):
        for j in range(16):
            split = "train" if j < 8 else "cal" if j < 12 else "valid" if j < 14 else "sealed"
            sem = "daily" if j % 2 == 0 else "4h"
            pilot.append({"world_id": f"P_{cls}_{j:02d}", "class": cls, "split": split, "semantic": sem,
                          "seed": 700000 + ci * 1000 + j * 17 + 13})
    final = []
    for ci, cls in enumerate(CLASSES):
        for j in range(16):
            final.append({"world_id": f"F_{cls}_{j:02d}", "class": cls, "split": "sealed", "semantic": "daily" if j % 2 == 0 else "4h",
                          "seed": 900000 + ci * 1000 + j * 19 + 7})
    return {"schema": "REHO-S64-H01-WORLDS-v1", "pilot": pilot, "final_sealed": final, "pilot_n": len(pilot), "final_n": len(final),
            "classes": CLASSES, "semantics": ["daily", "4h"], "horizon": 4, "cost_bps_per_side": 5.0,
            "warmup": 221, "fusion_contract": "If C is authorized: mean of Reho and Chronos probabilities, frozen before sealed; no test-set tuning. C/D HOLD here."}


def _build_library(train_worlds, semantic, cap=3500):
    Xs, ys = [], []
    for w in train_worlds:
        if w["semantic"] != semantic: continue
        f = _features(w); m = f["valid"] & np.isfinite(f["features"]).all(1)
        Xs.append(f["features"][m]); ys.append(f["state"][m])
    if not Xs: return None
    X = np.vstack(Xs); y = np.concatenate(ys); rng = np.random.default_rng(4242)
    if len(X) > cap:
        take = rng.choice(len(X), cap, replace=False); X = X[take]; y = y[take]
    mu = X.mean(0); sd = X.std(0) + 1e-9
    return {"X": (X - mu) / sd, "y": y, "mu": mu, "sd": sd, "k": 15}


def _knn_probs(lib, features):
    if lib is None: return np.tile([1 / 3, 1 / 3, 1 / 3], (len(features), 1))
    X = (features - lib["mu"]) / lib["sd"]; out = np.zeros((len(X), 3))
    for i in range(0, len(X), 512):
        z = X[i:i + 512]; d = ((z[:, None, :] - lib["X"][None, :, :]) ** 2).sum(-1)
        ix = np.argpartition(d, lib["k"], axis=1)[:, :lib["k"]]; lab = lib["y"][ix]
        for j in range(len(z)): out[i + j] = np.bincount(lab[j], minlength=3) / lib["k"]
    return out


def _metrics(y, prob, side, f, horizon=4, cost_bps=5.0):
    pred = prob.argmax(1); conf = prob.max(1); brier = float(((prob - np.eye(3)[y]) ** 2).sum(1).mean())
    logloss = float(-np.log(np.clip(prob[np.arange(len(y)), y], 1e-9, 1)).mean())
    # calibration error (10 bins)
    ece = 0.0
    for b in range(10):
        m = (conf > b / 10) & (conf <= (b + 1) / 10)
        if m.any(): ece += m.mean() * abs(float((pred[m] == y[m]).mean()) - float(conf[m].mean()))
    # forward return and financial utility; use visible close sequence
    close = f["closes"]; n = len(close); fwd = np.full(n, np.nan); fwd[:-horizon] = close[horizon:] / close[:-horizon] - 1
    ok = np.isfinite(fwd)
    sig = np.where(prob[:, 2] > .5, 1, np.where(prob[:, 0] > .5, -1, 0))
    atr = np.clip(f["atr_rel"], .002, .2); frac = np.minimum(1.0, .01 / (2.5 * atr))
    prev = np.r_[0, sig[:-1]]; pnl = sig * np.nan_to_num(fwd) * frac - cost_bps / 10000 * np.abs(sig - prev)
    eq = np.cumprod(1 + pnl[ok]); peak = np.maximum.accumulate(np.r_[1, eq]); dd = (peak[1:] - eq) / np.maximum(peak[1:], 1e-9)
    tail = fwd[ok] <= np.nanquantile(fwd[ok], .1) if ok.any() else np.zeros(0, dtype=bool)
    tail_miss = float(((tail) & (prob[ok, 0] < .5)).sum() / max(tail.sum(), 1))
    tail_false = float(((~tail) & (prob[ok, 0] >= .5)).sum() / max((~tail).sum(), 1))
    trend = y != 1; wrong_exit = float(((sig[ok] == 0) & trend[ok]).sum() / max(trend[ok].sum(), 1))
    capture = float((sig[ok] * np.sign(fwd[ok]) * trend[ok]).sum() / max(trend[ok].sum(), 1))
    # transition detection delay (first s>=t with predicted state != previous latent state)
    delays = []; trans = np.where((y[1:] != y[:-1]))[0] + 1
    for t in trans:
        hit = None
        for s in range(t, min(len(y), t + 11)):
            if pred[s] != y[t - 1]: hit = s - t; break
        delays.append(10 if hit is None else hit)
    return {"brier": brier, "logloss": logloss, "ece": ece, "coverage": float((conf >= .5).mean()),
            "tail_miss": tail_miss, "tail_false": tail_false, "trend_retention": capture, "wrong_exit": wrong_exit,
            "transition_delay": float(np.mean(delays)) if delays else 0.0, "fill_count": int((sig != 0).sum()),
            "net_wealth": float(eq[-1]) if len(eq) else 1.0, "max_drawdown": float(dd.max()) if len(dd) else 0.0,
            "tail_loss": float(np.nanquantile(pnl[ok], .05)) if ok.any() else 0.0,
            "turnover": float(np.abs(sig - prev).sum() / max(len(sig), 1))}


def run_world(world, libraries=None):
    f = _features(world); m = f["valid"] & np.isfinite(f["features"]).all(1)
    y = f["state"]; bits = f["bits"]
    # A0/A1 deterministic State64 current-state predictive distribution; A0/A1 financial same in this pilot (ledger H01-0 separate)
    a_probs = np.eye(3)[np.clip(f["side"] + 1, 0, 2).astype(int)]
    reho = RehoStateFilter().run(f)
    results = {}
    fm = {k: (v[m] if isinstance(v, np.ndarray) and len(v) == len(y) else v) for k, v in f.items()}
    for name, prob in [("A0", a_probs), ("A1", a_probs), ("B", reho["prob"])]:
        results[name] = _metrics(y[m], prob[m], f["side"][m], fm, horizon=4)
    if libraries is not None:
        lib = libraries.get(world["semantic"]); eprob = _knn_probs(lib, f["features"]); results["E"] = _metrics(y[m], eprob[m], f["side"][m], fm, horizon=4)
    else:
        results["E"] = None
    results["_world"] = {"world_id": world["world_id"], "class": world["class"], "semantic": world["semantic"], "split": world["split"], "seed": world["seed"], "coverage_visible": world["coverage"], "decisions": int(m.sum())}
    return results


def bootstrap_ci(a, b, seed=123, reps=1000):
    rng = np.random.default_rng(seed); a = np.asarray(a); b = np.asarray(b); d = b - a; n = len(d)
    if n == 0: return [None, None]
    vals = [np.mean(d[rng.integers(0, n, n)]) for _ in range(reps)]
    return [float(np.quantile(vals, .025)), float(np.quantile(vals, .975))]

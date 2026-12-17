"""15m feedback analysis + first meta-labeling baseline (research only).

Reads decisions_15m_btc.jsonl, evaluates pre-registered filters on short signals,
then trains a small logistic regression to predict short_labels.hit_2R over 4h
using only data timestamps before the split (time-based train/test split).
No live use.
"""
from __future__ import annotations

import json
import math
import sys
from collections import defaultdict
from datetime import UTC, datetime
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
DATA = ROOT / "outputs/decisions_15m_btc.jsonl"
OUT = ROOT / "outputs/model_15m_baseline.json"
REPORT = ROOT / "outputs/feedback-model-report-15m.md"


def load(path):
    with open(path, encoding="utf-8") as f:
        return [json.loads(l) for l in f if l.strip()]


def time_split(rows, frac=0.7):
    rows = sorted(rows, key=lambda r: r["time"])
    k = int(len(rows) * frac)
    return rows[:k], rows[k:]


def hit_stats(rows, label="short_labels"):
    vals = [r.get(label) for r in rows if isinstance(r.get(label), dict)]
    if not vals:
        return {"n": 0}
    return {"n": len(vals),
            "hit_1R": round(sum(1 for v in vals if v.get("hit_1R")) / len(vals), 3),
            "hit_2R": round(sum(1 for v in vals if v.get("hit_2R")) / len(vals), 3),
            "avg_mfe_r": round(sum(float(v.get("mfe_r") or 0) for v in vals) / len(vals), 3),
            "avg_mae_r": round(sum(float(v.get("mae_r") or 0) for v in vals) / len(vals), 3)}


def feature_names():
    return (["slope_4h", "e_slope", "atr_pct_15m", "ema_dist_pct", "ema_slope_pct", "donchian_pos",
             "confirm_5m_short", "has_short_signal"]
            + [f"wave_{x}" for x in ("normal", "cold", "extreme_cold", "hot", "extreme_hot")]
            + [f"e_{x}" for x in ("neutral", "bullish", "bearish", "extreme_bull", "extreme_bear")]
            + [f"vstate_{x}" for x in ("flat", "up", "down")]
            + [f"pos_{x}" for x in ("inside_value_range", "above_value_range", "below_value_range")]
            + [f"web_{x}" for x in ("above_support", "at_support", "between_nodes", "below_resistance", "at_resistance")])


def vec(r):
    f = r.get("features") or {}
    close = float(r.get("bar_close") or 0.0)
    e200 = float(f.get("ema200_15m") or 0.0)
    dhi = float(f.get("donchian_high") or 0.0); dlo = float(f.get("donchian_low") or 0.0)
    names = feature_names(); x = []
    x += [float(f.get("slope_4h") or 0.0), float(f.get("e_slope") or 0.0),
          float(f.get("atr_pct_15m") or 0.0),
          (close - e200) / e200 * 100 if e200 else 0.0,
          float(f.get("ema200_slope_15m") or 0.0) / close * 100 if close else 0.0,
          (close - dlo) / (dhi - dlo) if dhi > dlo else 0.5,
          1.0 if f.get("confirm_5m_short") else 0.0,
          1.0 if (r.get("signals") or {}).get("short") else 0.0]
    for cat in ("normal", "cold", "extreme_cold", "hot", "extreme_hot"):
        x.append(1.0 if f.get("wave_4h") == cat else 0.0)
    for cat in ("neutral", "bullish", "bearish", "extreme_bull", "extreme_bear"):
        x.append(1.0 if f.get("e_state") == cat else 0.0)
    for cat in ("flat", "up", "down"):
        x.append(1.0 if f.get("v_state") == cat else 0.0)
    for cat in ("inside_value_range", "above_value_range", "below_value_range"):
        x.append(1.0 if f.get("price_position") == cat else 0.0)
    for cat in ("above_support", "at_support", "between_nodes", "below_resistance", "at_resistance"):
        x.append(1.0 if f.get("web_state") == cat else 0.0)
    return x


def auc(y, p):
    pairs = sorted(zip(p, y))
    pos = sum(y); neg = len(y) - pos
    if pos == 0 or neg == 0:
        return None
    rank_sum = 0.0
    for i, (_, yy) in enumerate(pairs, 1):
        if yy:
            rank_sum += i
    return (rank_sum - pos * (pos + 1) / 2) / (pos * neg)


def train_logistic(X, y, lr=0.05, iters=500, l2=0.01):
    import numpy as np
    X = np.asarray(X, dtype=float); y = np.asarray(y, dtype=float)
    mu = X.mean(axis=0); sd = X.std(axis=0); sd[sd == 0] = 1.0
    Xs = (X - mu) / sd
    Xs = np.hstack([np.ones((len(Xs), 1)), Xs])
    w = np.zeros(Xs.shape[1])
    for _ in range(iters):
        p = 1 / (1 + np.exp(-Xs @ w))
        grad = Xs.T @ (p - y) / len(y) + l2 * w
        w -= lr * grad
    def pred(Xraw):
        Z = (np.asarray(Xraw, dtype=float) - mu) / sd
        Z = np.hstack([np.ones((len(Z), 1)), Z])
        return 1 / (1 + np.exp(-Z @ w))
    return pred, w, mu, sd


def main():
    rows = load(DATA)
    # use only 4h-down allowed short context (all short candidates)
    short_ctx = [r for r in rows if (r.get("allowed") or {}).get("short")]
    signals = [r for r in short_ctx if (r.get("signals") or {}).get("short")]
    # filters on all short signals (descriptive, not training)
    def filt(name, fn):
        vals = [r for r in signals if fn(r)]
        return {"name": name, **hit_stats(vals, "short_labels")}
    atr_vals = sorted([float((r.get("features") or {}).get("atr_pct_15m") or 0) for r in signals])
    atr_med = atr_vals[len(atr_vals)//2] if atr_vals else 0
    filters = [
        filt("all_short_signals", lambda r: True),
        filt("atr_high", lambda r: (r["features"].get("atr_pct_15m") or 0) > atr_med),
        filt("atr_low", lambda r: (r["features"].get("atr_pct_15m") or 0) <= atr_med),
        filt("wave_extreme_cold", lambda r: r["features"].get("wave_4h") == "extreme_cold"),
        filt("exclude_extreme_cold", lambda r: r["features"].get("wave_4h") != "extreme_cold"),
        filt("wave_cold", lambda r: r["features"].get("wave_4h") == "cold"),
        filt("price_inside_value", lambda r: r["features"].get("price_position") == "inside_value_range"),
        filt("price_below_value", lambda r: r["features"].get("price_position") == "below_value_range"),
    ]
    # ML baseline: use short-allowed context, target 4h 2R hit
    train, test = time_split(short_ctx, 0.7)
    Xtr = [vec(r) for r in train]; ytr = [1 if (r.get("short_labels") or {}).get("hit_2R") else 0 for r in train]
    Xte = [vec(r) for r in test]; yte = [1 if (r.get("short_labels") or {}).get("hit_2R") else 0 for r in test]
    pred, w, mu, sd = train_logistic(Xtr, ytr)
    pte = pred(Xte)
    # train threshold by F1
    ptr = pred(Xtr)
    best_thr, best_f1 = 0.5, -1.0
    for thr in [i / 20 for i in range(1, 20)]:
        tp = sum(1 for yy, pp in zip(ytr, ptr) if yy and pp >= thr)
        fp = sum(1 for yy, pp in zip(ytr, ptr) if (not yy) and pp >= thr)
        fn = sum(1 for yy, pp in zip(ytr, ptr) if yy and pp < thr)
        f1 = 2 * tp / (2 * tp + fp + fn) if (2 * tp + fp + fn) else 0
        if f1 > best_f1:
            best_f1, best_thr = f1, thr
    test_pred = [1 if p >= best_thr else 0 for p in pte]
    tp = sum(1 for yy, q in zip(yte, test_pred) if yy and q); fp = sum(1 for yy, q in zip(yte, test_pred) if (not yy) and q)
    fn = sum(1 for yy, q in zip(yte, test_pred) if yy and (not q)); tn = sum(1 for yy, q in zip(yte, test_pred) if (not yy) and (not q))
    # test signal subset
    test_sig = [r for r in test if (r.get("signals") or {}).get("short")]
    psig = pred([vec(r) for r in test_sig]) if test_sig else []
    sig_base = hit_stats(test_sig)
    sig_model = {"n": len(test_sig),
                 "model_threshold": round(best_thr, 2),
                 "signal_2R_baseline": sig_base.get("hit_2R"),
                 "signal_2R_model_filtered": (round(sum(1 for r, p in zip(test_sig, psig) if (r.get("short_labels") or {}).get("hit_2R") and p >= best_thr) / max(1, sum(1 for p in psig if p >= best_thr)), 3) if any(p >= best_thr for p in psig) else None),
                 "signals_kept": sum(1 for p in psig if p >= best_thr)}
    out = {"generated_at": datetime.now(UTC).isoformat(),
           "rows_total": len(rows), "short_context_rows": len(short_ctx), "short_signal_rows": len(signals),
           "time_split": {"train_until": train[-1]["time"] if train else None, "test_from": test[0]["time"] if test else None},
           "filters": filters,
           "ml_baseline": {"target": "short_labels.hit_2R (4h horizon)", "train_n": len(train), "test_n": len(test),
                           "test_positive_rate": round(sum(yte) / max(1, len(yte)), 3),
                           "auc": round(auc(yte, pte), 3) if auc(yte, pte) is not None else None,
                           "threshold": round(best_thr, 2), "train_f1": round(best_f1, 3),
                           "test_precision": round(tp / max(1, tp + fp), 3), "test_recall": round(tp / max(1, tp + fn), 3),
                           "test_accuracy": round((tp + tn) / max(1, len(yte)), 3),
                           "test_confusion": {"tp": tp, "fp": fp, "fn": fn, "tn": tn},
                           "test_signal_subset": sig_model},
           "limitations": ["small 15m OI/E history", "all sample 4h trend was down/range; no long samples", "70 short signals; split signal subset tiny"]}
    OUT.write_text(json.dumps(out, ensure_ascii=False, indent=1), encoding="utf-8")
    # markdown report
    lines = ["# 15m Feedback + ML Baseline Report", "", f"Rows: {len(rows)}; short-context rows: {len(short_ctx)}; short signals: {len(signals)}", "",
             "## Pre-registered filter snapshot (all short signals, descriptive only)", "", "| Filter | n | 1R hit | 2R hit |", "|---|---:|---:|---:|"]
    for x in filters:
        lines.append(f"| {x['name']} | {x.get('n',0)} | {x.get('hit_1R','-')} | {x.get('hit_2R','-')} |")
    ml = out["ml_baseline"]
    lines += ["", "## ML baseline (time-split, no live use)", "",
              f"- Target: {ml['target']}",
              f"- Train: {ml['train_n']} rows; Test: {ml['test_n']} rows",
              f"- Test positive rate: {ml['test_positive_rate']}",
              f"- Test AUC: {ml['auc']}",
              f"- Train-selected threshold: {ml['threshold']} (train F1 {ml['train_f1']})",
              f"- Test precision/recall/accuracy: {ml['test_precision']}/{ml['test_recall']}/{ml['test_accuracy']}",
              f"- Test confusion: {ml['test_confusion']}",
              f"- Test short-signal subset: {ml['test_signal_subset']}",
              "", "## Limitations", "", *["- " + x for x in out["limitations"]]]
    REPORT.write_text("\n".join(lines), encoding="utf-8")
    print(json.dumps(out, ensure_ascii=False, indent=1))


if __name__ == "__main__":
    main()

#!/usr/bin/env python3
"""EE02-0 independent CPU recomputation of EE01 predictions/metrics.

Separate implementation; does not import EE01 scripts. Reads PR #1571 frozen
artifacts read-only and writes under ee02/repro.
"""
from __future__ import annotations
import json, pathlib, sys, time
import numpy as np
import pandas as pd

HERE = pathlib.Path(__file__).resolve(); PROJECT = HERE.parents[2]; OUT = HERE.parent


def brier(y, p):
    y = np.asarray(y, float); p = np.asarray(p, float)
    return float(np.mean((p - y) ** 2))


def logloss(y, p):
    p = np.clip(np.asarray(p, float), 1e-12, 1 - 1e-12); y = np.asarray(y, float)
    return float(-np.mean(y * np.log(p) + (1 - y) * np.log(1 - p)))


def pr_auc(y, p):
    y = np.asarray(y, int); p = np.asarray(p, float)
    order = np.argsort(-p, kind="mergesort"); ys = y[order]; ps = p[order]
    total = int(ys.sum()); tp = fp = 0; ap = 0.0; i = 0
    while i < len(ys):
        j = i
        while j + 1 < len(ys) and ps[j + 1] == ps[i]:
            j += 1
        t = int(ys[i:j + 1].sum()); f = (j - i + 1) - t; tp += t; fp += f
        ap += (tp / (tp + fp)) * (t / total); i = j + 1
    return float(ap)


def recall_at_fpr(y, p, budget=0.05):
    y = np.asarray(y, int); p = np.asarray(p, float)
    order = np.argsort(-p, kind="mergesort"); ys = y[order]; ps = p[order]
    pos = int(ys.sum()); neg = len(ys) - pos; best = 0.0
    for i in range(len(ys)):
        if i + 1 < len(ys) and ps[i + 1] == ps[i]: continue
        tp = int(ys[:i + 1].sum()); fp = (i + 1) - tp
        if fp / neg <= budget: best = max(best, tp / pos)
    return float(best)


def qprob(qvals, levels, u):
    q = np.asarray(qvals, float); lv = np.asarray(levels, float)
    order = np.argsort(q); q = q[order]; lv = lv[order]; q = np.maximum.accumulate(q)
    if u <= q[0]: return 1 - lv[0] / 2, 1 - lv[0], 1.0, "below_qmin"
    if u >= q[-1]: return (1 - lv[-1]) / 2, 0.0, 1 - lv[-1], "above_qmax"
    j = max(0, min(int(np.searchsorted(q, u, side="right") - 1), len(q) - 2))
    f = lv[j] if q[j + 1] == q[j] else lv[j] + (lv[j + 1] - lv[j]) * (u - q[j]) / (q[j + 1] - q[j])
    return 1 - f, 1 - f, 1 - f, "interpolated"


def bootstrap_rel(y, pm, pr, traj, seed=20270201, nboot=1000):
    uniq = np.unique(traj); rng = np.random.default_rng(seed); out = []
    for _ in range(nboot):
        pick = rng.choice(uniq, size=len(uniq), replace=True)
        idx = np.concatenate([np.flatnonzero(traj == t) for t in pick])
        bm = brier(y[idx], pm[idx]); br = brier(y[idx], pr[idx])
        out.append(1.0 - bm / br if br > 0 else np.nan)
    point = 1.0 - brier(y, pm) / brier(y, pr) if brier(y, pr) > 0 else float("nan")
    return {"point": float(point), "ci_low": float(np.nanquantile(out, 0.025)), "ci_high": float(np.nanquantile(out, 0.975)), "n_boot": nboot, "clusters": int(len(uniq))}


def main():
    t0 = time.time(); root = PROJECT; res = root / "results"; data = root / "data/frozen"
    thresholds = json.loads((data / "thresholds.json").read_text())
    event_stats = json.loads((data / "event_stats.json").read_text())
    base = pd.read_csv(res / "baselines_predictions.csv")
    chron = pd.read_csv(res / "chronos_predictions_sealed.csv")
    ev = pd.read_csv(res / "evaluation_sealed_metrics.csv")
    h1 = json.loads((res / "h1_decision.json").read_text())
    checks = {}; details = {}
    def ck(name, cond, detail=None):
        checks[name] = {"pass": bool(cond), "detail": detail}
        if not cond: raise AssertionError(f"{name}: {detail}")
    # threshold provenance from TRAIN/reference
    for s in ["S01", "S02", "S03"]:
        d = np.load(data / f"{s}.npz")
        src = d["train_y"] if s != "S03" else d["reference_y"]
        vals = np.asarray(src, float).ravel()
        q99 = float(np.quantile(vals, 0.99)); scale = float(np.std(vals))
        ck(f"threshold_{s}", abs(q99 - thresholds[s]["q99"]) < 1e-10 and abs(scale - thresholds[s]["scale"]) < 1e-10, {"q99": q99, "scale": scale})
    # labels/current reconstruction from raw sealed trajectories
    all_labels = 0; all_rows = 0; sys_cov = {}
    for s in ["S01", "S02", "S03"]:
        d = np.load(data / f"{s}.npz"); y = d["sealed_y"]; u = thresholds[s]["q99"]
        cb = chron[chron.system == s].reset_index(drop=True)
        ctx = np.load(data / f"contexts_{s}_sealed.npz")
        labels = np.asarray([int(np.max(y[int(r.trajectory), int(r.start):int(r.start) + 16]) > u) for r in cb.itertuples()])
        cur = np.asarray([float(y[int(r.trajectory), int(r.start) - 1]) for r in cb.itertuples()])
        ck(f"labels_{s}", np.array_equal(labels, cb.label.to_numpy(int)), {"labels": int(labels.sum()), "events_expected": int(event_stats[s]["primary_evaluation"]["n_events_eligible"])})
        ck(f"current_{s}", np.all(cur <= u) and np.allclose(cur, cb.current.to_numpy(float)))
        ck(f"eligible_count_{s}", len(cb) == int(event_stats[s]["primary_evaluation"]["n_origins_eligible"]))
        all_labels += int(labels.sum()); all_rows += len(cb)
        sys_cov[s] = {"rows": int(len(cb)), "events": int(labels.sum()), "event_rate": float(labels.mean())}
        # quantile probability/bounds recomputation from saved EE01 quantiles
        qd = np.load(res / f"chronos3_base_quantiles_{s}.npz"); levels = qd["levels"]; q = qd["quantiles"]
        maxdiff = 0.0; badst = 0
        for j in range(len(cb)):
            p, lo, hi, st = qprob(q[j], levels, u)
            maxdiff = max(maxdiff, abs(p - float(cb.C3_base_available_p.iloc[j])), abs(lo - float(cb.C3_base_available_lower.iloc[j])), abs(hi - float(cb.C3_base_available_upper.iloc[j])))
            if st != str(cb.bound_status.iloc[j]): badst += 1
        ck(f"qprob_{s}", maxdiff < 1e-9 and badst == 0, {"max_abs_diff": maxdiff, "bad_status": badst})
    ck("rows_total", all_rows == 38021, all_rows); ck("events_total", all_labels == 410, all_labels)
    # metric recomputation vs EE01 table
    maxerr = {"brier": 0.0, "log_loss": 0.0, "pr_auc": 0.0, "recall_at_fpr05": 0.0}; recomputed = []
    for s in ["S01", "S02", "S03"]:
        for model in ["B0", "B1", "B2", "B3"]:
            dd = base[(base.system == s) & (base.split == "SEALED")]
            vals = {"brier": brier(dd.label, dd[model]), "log_loss": logloss(dd.label, dd[model]),
                    "pr_auc": pr_auc(dd.label.to_numpy(int), dd[model].to_numpy(float)), "recall_at_fpr05": recall_at_fpr(dd.label.to_numpy(int), dd[model].to_numpy(float))}
            r = ev[(ev.system == s) & (ev.model == model)].iloc[0]
            for k, v in vals.items(): maxerr[k] = max(maxerr[k], abs(v - float(r[k])))
            recomputed.append({"system": s, "model": model, **vals})
        cb = chron[chron.system == s]
        vals = {"brier": brier(cb.label, cb.C3_base_available_p), "log_loss": logloss(cb.label, cb.C3_base_available_p),
                "pr_auc": pr_auc(cb.label.to_numpy(int), cb.C3_base_available_p.to_numpy(float)), "recall_at_fpr05": recall_at_fpr(cb.label.to_numpy(int), cb.C3_base_available_p.to_numpy(float))}
        r = ev[(ev.system == s) & (ev.model == "C3_base_available")].iloc[0]
        for k, v in vals.items(): maxerr[k] = max(maxerr[k], abs(v - float(r[k])))
        recomputed.append({"system": s, "model": "C3_base_available", **vals})
    ck("metric_error_tolerance", all(v < 1e-8 for v in maxerr.values()), maxerr)
    # H1 paired bootstrap recomputation for S01/S02
    boot_rows = []
    for s in ["S01", "S02"]:
        bsel = h1["systems"][s]["selected_baseline"]
        mb = base[(base.system == s) & (base.split == "SEALED")].rename(columns={bsel: "selected_baseline"})
        cb = chron[chron.system == s]
        m = cb.merge(mb[["trajectory", "start", "label", "selected_baseline"]], on=["trajectory", "start", "label"], how="inner")
        ck(f"paired_coverage_{s}", len(m) == len(cb) == len(mb), {"merged": len(m), "chron": len(cb), "base": len(mb)})
        boot = bootstrap_rel(m.label.to_numpy(float), m.C3_base_available_p.to_numpy(float), m.selected_baseline.to_numpy(float), m.trajectory.to_numpy(), 20270201, 1000)
        old = h1["systems"][s]["relative_brier_skill"]
        ck(f"H1_boot_{s}", abs(boot["point"] - old["point"]) < 1e-8 and abs(boot["ci_low"] - old["ci_low"]) < 1e-6 and abs(boot["ci_high"] - old["ci_high"]) < 1e-6, {"new": boot, "old": old})
        boot_rows.append({"system": s, "baseline": bsel, **boot})
    rec = {"schema": "REHO-EE02-0-INDEPENDENT-CPU-STATS-v1", "created_utc": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()),
           "checks": checks, "all_checks_pass": all(v["pass"] for v in checks.values()),
           "rows_total": int(all_rows), "events_total": int(all_labels), "per_system": sys_cov,
           "max_metric_abs_error": maxerr, "recomputed_metrics": recomputed, "h1_bootstrap": boot_rows,
           "wall_seconds": round(time.time() - t0, 3), "note": "Independent CPU implementation; no import of EE01 scoring functions. Uses EE01 frozen files read-only."}
    (OUT / "repro_stats.json").write_text(json.dumps(rec, indent=2), encoding="utf-8")
    pd.DataFrame(recomputed).to_csv(OUT / "repro_metrics.csv", index=False)
    print(json.dumps({"passed": rec["all_checks_pass"], "checks": len(checks), "rows": all_rows, "events": all_labels,
                      "max_metric_error": maxerr, "wall_s": rec["wall_seconds"]}, indent=2))


if __name__ == "__main__":
    main()

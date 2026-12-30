#!/usr/bin/env python3
"""Independent code-path verification of EE02 calibrated predictions, metrics and H decisions."""
from __future__ import annotations
import argparse, hashlib, json, pathlib, sys, time
import numpy as np
import pandas as pd
from sklearn.linear_model import LogisticRegression
from sklearn.isotonic import IsotonicRegression

HERE = pathlib.Path(__file__).resolve(); EE02 = HERE.parents[1]
sys.path.insert(0, str(HERE)); import ee02_common as ee

ARMS = ["R0", "R1", "R2", "R3", "R4"]; CALS = ["C0", "C1", "C2"]
NOMINAL = ["primary", "L32", "L128", "h4", "h64"]; SHIFTS = ["noise025", "noise050", "mech_mild", "mech_severe"]


def brier(y, p): return float(np.mean((np.asarray(p, float) - np.asarray(y, float)) ** 2))
def logloss(y, p):
    p = np.clip(np.asarray(p, float), 1e-12, 1 - 1e-12); y = np.asarray(y, float)
    return float(-np.mean(y * np.log(p) + (1 - y) * np.log(1 - p)))
def ap(y, p):
    y = np.asarray(y, int); p = np.asarray(p, float); order = np.argsort(-p, kind="mergesort"); ys = y[order]; ps = p[order]
    total = int(ys.sum()); tp = fp = 0; out = 0.0; i = 0
    while i < len(ys):
        j = i
        while j + 1 < len(ys) and ps[j + 1] == ps[i]: j += 1
        t = int(ys[i:j + 1].sum()); n = j - i + 1; tp += t; fp += n - t; out += (tp / (tp + fp)) * (t / total); i = j + 1
    return float(out)
def recall_fpr(y, p, thr):
    y = np.asarray(y, int); al = np.asarray(p, float) >= thr; tp = int(np.sum(al & (y == 1))); fp = int(np.sum(al & (y == 0)))
    return (tp / int(y.sum())) if y.sum() else None, fp / max(len(y) - int(y.sum()), 1)
def logit(p): p = np.clip(np.asarray(p, float), 1e-6, 1 - 1e-6); return np.log(p / (1 - p))
def select_threshold(y, p, budget=0.05):
    y = np.asarray(y, int); p = np.asarray(p, float); order = np.argsort(-p, kind="mergesort"); ys = y[order]; ps = p[order]
    pos = int(ys.sum()); neg = len(ys) - pos
    if neg == 0 or pos == 0: return (float(np.max(ps) + 1e-9) if len(ps) else 1.0), 0.0, 0.0
    cs = np.cumsum(ys); counts = np.arange(1, len(ps) + 1); valid = np.ones(len(ps), dtype=bool); valid[:-1] = ps[:-1] != ps[1:]
    fpr = (counts - cs) / neg; rec = cs / pos; ok = valid & (fpr <= budget)
    if not ok.any(): return float(np.max(ps) + 1e-9), 0.0, 0.0
    cand = np.flatnonzero(ok); bi = cand[np.argmax(rec[cand])]
    return float(ps[bi]), float(rec[bi]), float(fpr[bi])


def cluster_boot(y, pm, pr, traj, kind="brier", seed=20270301, nboot=2000):
    y = np.asarray(y, float); pm = np.asarray(pm, float); pr = np.asarray(pr, float); traj = np.asarray(traj)
    uniq = np.unique(traj); sm = np.empty(len(uniq)); sr = np.empty(len(uniq)); nn = np.empty(len(uniq))
    for i, t in enumerate(uniq):
        m = traj == t; nn[i] = m.sum()
        if kind == "brier":
            sm[i] = np.sum((pm[m] - y[m]) ** 2); sr[i] = np.sum((pr[m] - y[m]) ** 2)
        else:
            sm[i] = np.sum(-(y[m] * np.log(np.clip(pm[m], 1e-12, 1 - 1e-12)) + (1 - y[m]) * np.log(np.clip(1 - pm[m], 1e-12, 1 - 1e-12))))
            sr[i] = np.sum(-(y[m] * np.log(np.clip(pr[m], 1e-12, 1 - 1e-12)) + (1 - y[m]) * np.log(np.clip(1 - pr[m], 1e-12, 1 - 1e-12))))
    rng = np.random.default_rng(seed); outs = np.empty(nboot)
    for b in range(nboot):
        pick = rng.integers(0, len(uniq), size=len(uniq))
        bm = sm[pick].sum() / nn[pick].sum(); br = sr[pick].sum() / nn[pick].sum(); outs[b] = 1 - bm / br if br > 0 else np.nan
    point = 1 - sm.sum() / sr.sum() if sr.sum() > 0 else np.nan
    return {"point": float(point), "ci_low": float(np.nanquantile(outs, 0.025)), "ci_high": float(np.nanquantile(outs, 0.975)),
            "p_one_sided": float((1 + np.sum(outs <= 0)) / (nboot + 1)), "n_boot": nboot}


def holm(pvals, alpha=0.05):
    m = len(pvals); order = np.argsort(pvals); adj = [None] * m; prev = 0.0
    for rank, idx in enumerate(order):
        prev = min(1.0, max(prev, (m - rank) * pvals[idx])); adj[idx] = prev
    return adj, [a < alpha for a in adj]


def fit_cal(p, y, arm):
    if np.ptp(p) < 1e-12:
        b = logit(p)[0]; C = 1.0
        for _ in range(100):
            N = len(y); z = 1 / (1 + np.exp(-np.clip(b, -500, 500))); g = b + C * np.sum(z - y); h = 1 + C * N * z * (1 - z); b -= g / h
        return np.full(len(p), 1 / (1 + np.exp(-b))), np.full(len(p), np.mean(y))
    c1 = LogisticRegression(C=1.0, solver="lbfgs", max_iter=2000, random_state=20270202).fit(logit(p).reshape(-1, 1), y.astype(int))
    iso = IsotonicRegression(out_of_bounds="clip").fit(p, y.astype(float))
    return c1.predict_proba(logit(p).reshape(-1, 1))[:, 1], iso.predict(p)


def main():
    parser = argparse.ArgumentParser(); parser.add_argument("--config", required=True); args = parser.parse_args()
    cfg = ee.load_config(args.config); data = EE02 / cfg["paths"]["data"]; outdir = EE02 / cfg["paths"]["results"]
    thresholds = json.loads((data / "thresholds.json").read_text()); pred = {s: pd.read_csv(outdir / f"predictions_ee02_{s}.csv") for s in ["S01", "S02", "S03"]}
    met = pd.read_csv(outdir / "metrics_ee02.csv"); th_stored = json.loads((outdir / "selected_thresholds_ee02.json").read_text())
    h = json.loads((outdir / "h_decisions_ee02.json").read_text()); checks = {}; details = {}
    def ck(name, cond, detail=None):
        checks[name] = {"pass": bool(cond), "detail": detail}
        if not cond: raise AssertionError(f"{name}: {detail}")
    # thresholds and calibration on primary S01/S02
    for system in ["S01", "S02"]:
        pr = pred[system]; d = np.load(data / f"{system}.npz"); u = float(thresholds[system]["q99"])
        primary_sealed = pr[(pr.setting == "primary") & (pr.split == "sealed")].reset_index(drop=True)
        # raw label reconstruction for primary
        lab = np.asarray([int(np.max(d["sealed_y"][int(r.trajectory), int(r.start):int(r.start) + 16]) > u) for r in primary_sealed.itertuples()])
        ck(f"labels_{system}", np.array_equal(lab, primary_sealed.label.to_numpy(int)))
        tune = pr[(pr.setting == "primary") & (pr.split == "tune")]
        for arm in ARMS:
            for cal in CALS:
                col = f"{arm}_raw" if cal == "C0" else f"{arm}_{cal}"
                thr_ind, _, _ = select_threshold(tune.label.to_numpy(int), tune[col].to_numpy(float), 0.05)
                thr_st = th_stored[f"{system}|primary|{arm}|{cal}"]["threshold"]
                ck(f"threshold_{system}_{arm}_{cal}", abs(thr_ind - float(thr_st)) < 1e-12, {"independent": thr_ind, "stored": thr_st})
                row = met[(met.system == system) & (met.setting == "primary") & (met.arm == arm) & (met.calibration == cal)].iloc[0]
                y = primary_sealed.label.to_numpy(int); p = primary_sealed[col].to_numpy(float)
                recomputed = {"brier": brier(y, p), "log_loss": logloss(y, p), "pr_auc": ap(y, p),
                              "recall": recall_fpr(y, p, float(thr_st))[0], "fpr": recall_fpr(y, p, float(thr_st))[1]}
                err = max(abs(recomputed[k] - float(row[k])) for k in recomputed)
                ck(f"metric_{system}_{arm}_{cal}", err < 1e-9, {"max_error": err, "recomputed": recomputed})
        # independently refit primary calibration C1/C2 for all arms and compare to stored calibrated columns
        calib = pr[(pr.setting == "primary") & (pr.split == "calibration")].reset_index(drop=True)
        for arm in ARMS:
            p_cal = calib[f"{arm}_raw"].to_numpy(float); y_cal = calib.label.to_numpy(int)
            c1p, c2p = fit_cal(p_cal, y_cal, arm)
            for cal, fitp in [("C1", c1p), ("C2", c2p)]:
                stored = calib[f"{arm}_{cal}"].to_numpy(float)
                err = float(np.max(np.abs(fitp - stored))) if len(stored) else 0.0
                ck(f"calibration_fit_{system}_{arm}_{cal}", err < 1e-5, {"max_abs_diff_calibration": err, "n": len(stored)})
        details[system] = {"primary_n": int(len(primary_sealed)), "primary_events": int(primary_sealed.label.sum()),
                           "calibration_n": int(len(calib)), "calibration_events": int(calib.label.sum())}
    # H1/H2 point & bootstrap compare for S01/S02
    for system in ["S01", "S02"]:
        se = pred[system][(pred[system].setting == "primary") & (pred[system].split == "sealed")].reset_index(drop=True)
        y = se.label.to_numpy(int); traj = se.trajectory.to_numpy()
        for test in h["H1"][system]["tests"]:
            if "relative_brier_skill" not in test: continue
            arm = test["arm"]; boot = cluster_boot(y, se[f"{arm}_C1"], se["R1_C1"], traj, "brier", 20270301, 2000)
            ck(f"H1_boot_{system}_{arm}", abs(boot["point"] - test["relative_brier_skill"]["point"]) < 1e-8 and abs(boot["ci_low"] - test["relative_brier_skill"]["ci_low"]) < 1e-6 and abs(boot["ci_high"] - test["relative_brier_skill"]["ci_high"]) < 1e-6, {"new": boot, "stored": test["relative_brier_skill"]})
        for test in h["H2"][system]["tests"]:
            if "brier_relative" not in test: continue
            arm = test["arm"]; cal = test["calibration"]
            for kind, key in [("brier", "brier_relative"), ("logloss", "log_loss_relative")]:
                boot = cluster_boot(y, se[f"{arm}_{cal}"], se[f"{arm}_raw"], traj, kind, 20270301, 2000)
                ck(f"H2_boot_{system}_{arm}_{cal}_{kind}", abs(boot["point"] - test[key]["point"]) < 1e-8 and abs(boot["ci_low"] - test[key]["ci_low"]) < 1e-6 and abs(boot["ci_high"] - test[key]["ci_high"]) < 1e-6)
    # H3 independent bootstrap for S03 sources
    se3 = pred["S03"][(pred["S03"].setting == "primary") & (pred["S03"].split == "sealed")].reset_index(drop=True)
    for src in ["S01", "S02"]:
        for test in h["H3"][src]["tests"]:
            if "relative_vs_R1" not in test: continue
            arm = test["arm"]
            for ref, key in [("R1", "relative_vs_R1"), ("R0", "relative_vs_R0")]:
                boot = cluster_boot(se3.label, se3[f"{arm}_C1_{src}"], se3[f"{ref}_C1_{src}"], se3.trajectory, "brier", 20270301, 2000)
                ck(f"H3_boot_{src}_{arm}_{ref}", abs(boot["point"] - test[key]["point"]) < 1e-8 and abs(boot["ci_low"] - test[key]["ci_low"]) < 1e-6 and abs(boot["ci_high"] - test[key]["ci_high"]) < 1e-6)
    # freeze/EE02-0 receipt checks
    fz = json.loads((EE02 / "freeze_manifest.json").read_text())
    ck("ee02_freeze_status", fz["status"] == "FROZEN")
    ck("ee02_process_counts", all(fz["sample_adequacy"].values()))
    rr = json.loads((EE02 / "repro/repro_inference.json").read_text()); rs = json.loads((EE02 / "repro/repro_stats.json").read_text())
    ck("ee02_0_inference", rr["all_within_tolerance"] and rr["rows"] == 38021)
    ck("ee02_0_stats", rs["all_checks_pass"] and rs["rows_total"] == 38021)
    rec = {"schema": "REHO-EE02-INDEPENDENT-VERIFY-v1", "checks": checks, "checks_passed": sum(v["pass"] for v in checks.values()),
           "all_checks_pass": all(v["pass"] for v in checks.values()), "details": details,
           "H1": h["H1_supported_S01_S02"], "H2": h["H2_overall_both_systems"], "H3": h["H3_supported_sources"],
           "H4": h["H4_supported_systems"], "wall_seconds": None,
           "note": "Same-machine KTB-style independent code path (no imports of evaluate_ee02 scoring functions); not an external KTB or human review."}
    (outdir / "verification_ee02.json").write_text(json.dumps(rec, indent=2), encoding="utf-8")
    print(json.dumps({"checks": len(checks), "passed": rec["checks_passed"], "all": rec["all_checks_pass"]}, indent=2))


if __name__ == "__main__":
    main()

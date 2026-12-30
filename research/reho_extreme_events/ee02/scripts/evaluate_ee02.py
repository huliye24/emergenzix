#!/usr/bin/env python3
"""EE02 evaluation: thresholds on TUNE, SEALED metrics, H1-H4, calibration, risk-coverage."""
from __future__ import annotations
import argparse, json, pathlib, sys, time, math
import numpy as np
import pandas as pd
from sklearn.linear_model import LogisticRegression

HERE = pathlib.Path(__file__).resolve(); EE02 = HERE.parents[1]
sys.path.insert(0, str(HERE)); import ee02_common as ee

NOMINAL = ["primary", "L32", "L128", "h4", "h64"]
SHIFTS = ["noise025", "noise050", "mech_mild", "mech_severe"]
ARMS = ["R0", "R1", "R2", "R3", "R4"]
CALS = ["C0", "C1", "C2"]
SPLIT_FILE = {"train": "train_y", "tune": "tune_y", "calibration": "calibration_y", "sealed": "sealed_y"}
SHIFT_FILE = {"noise025": "noise_025_sealed_y", "noise050": "noise_050_sealed_y", "mech_mild": "mech_mild_sealed_y", "mech_severe": "mech_severe_sealed_y"}


def brier(y, p): return float(np.mean((np.asarray(p, float) - np.asarray(y, float)) ** 2))


def logloss(y, p):
    p = np.clip(np.asarray(p, float), 1e-12, 1 - 1e-12); y = np.asarray(y, float)
    return float(-np.mean(y * np.log(p) + (1 - y) * np.log(1 - p)))


def pr_auc(y, p):
    y = np.asarray(y, int); p = np.asarray(p, float)
    order = np.argsort(-p, kind="mergesort"); ys = y[order]; ps = p[order]
    total = int(ys.sum()); tp = fp = 0; ap = 0.0; i = 0
    while i < len(ys):
        j = i
        while j + 1 < len(ys) and ps[j + 1] == ps[i]: j += 1
        t = int(ys[i:j + 1].sum()); n = j - i + 1; tp += t; fp += n - t
        ap += (tp / (tp + fp)) * (t / total); i = j + 1
    return float(ap)


def select_threshold(y, p, budget=0.05):
    y = np.asarray(y, int); p = np.asarray(p, float)
    order = np.argsort(-p, kind="mergesort"); ys = y[order]; ps = p[order]
    pos = int(ys.sum()); neg = len(ys) - pos
    if neg == 0 or pos == 0:
        return {"threshold": float(np.max(p) + 1e-9) if len(p) else 1.0, "tune_recall": 0.0, "tune_fpr": 0.0, "feasible": False}
    cs = np.cumsum(ys)
    counts = np.arange(1, len(ps) + 1)
    valid = np.ones(len(ps), dtype=bool)
    valid[:-1] = ps[:-1] != ps[1:]
    fpr = (counts - cs) / neg
    rec = cs / pos
    ok = valid & (fpr <= budget)
    if not ok.any():
        return {"threshold": float(np.max(ps) + 1e-9), "tune_recall": 0.0, "tune_fpr": 0.0, "feasible": False}
    cand = np.flatnonzero(ok)
    best_i = cand[np.argmax(rec[cand])]
    return {"threshold": float(ps[best_i]), "tune_recall": float(rec[best_i]), "tune_fpr": float(fpr[best_i]), "feasible": True}

def alarm_metrics(y, p, thr):
    y = np.asarray(y, int); p = np.asarray(p, float); al = p >= thr
    tp = int(np.sum(al & (y == 1))); fp = int(np.sum(al & (y == 0))); pos = int(y.sum()); neg = len(y) - pos
    return {"alarm": al, "recall": float(tp / pos) if pos else None, "fpr": float(fp / neg) if neg else None,
            "n_alarm": int(al.sum()), "threshold": float(thr), "tp": tp, "fp": fp}


def reliability(y, p, bins=10):
    y = np.asarray(y, float); p = np.asarray(p, float); edges = np.linspace(0, 1, bins + 1); rows = []
    for i in range(bins):
        m = (p >= edges[i]) & (p < edges[i + 1] if i < bins - 1 else p <= 1.0)
        if m.sum() == 0: continue
        rows.append({"bin": f"{edges[i]:.1f}-{edges[i+1]:.1f}", "count": int(m.sum()), "mean_pred": float(p[m].mean()),
                     "observed": float(y[m].mean()), "lower": float(edges[i]), "upper": float(edges[i + 1])})
    ece = float(sum(r["count"] / len(y) * abs(r["mean_pred"] - r["observed"]) for r in rows))
    return rows, ece


def process_table(y, u, gap=16):
    proc = np.full(y.shape, -1, dtype=np.int32); counts = []
    for ti in range(y.shape[0]):
        idx = np.flatnonzero(y[ti] > u)
        if len(idx) == 0: counts.append(0); continue
        gid = 0; prev = idx[0]; proc[ti, idx[0]] = gid
        for cur in idx[1:]:
            if int(cur - prev) > gap: gid += 1
            proc[ti, cur] = gid; prev = cur
        counts.append(gid + 1)
    return proc, int(sum(counts))


def lead_and_process(y, rows, proc, u, h):
    lead = np.zeros(len(rows)); pid = np.full(len(rows), -1)
    for i, r in enumerate(rows.itertuples()):
        start = int(r.start); fut = y[int(r.trajectory), start:start + h]; idx = np.flatnonzero(fut > u)
        if len(idx):
            first = int(idx[0]); lead[i] = first + 1
            pid[i] = int(proc[int(r.trajectory), start + first])
    return lead, pid


def cluster_sums(y, p, traj, kind="brier"):
    y = np.asarray(y, float); p = np.asarray(p, float); traj = np.asarray(traj)
    uniq = np.unique(traj); s = np.empty(len(uniq)); n = np.empty(len(uniq))
    for i, t in enumerate(uniq):
        m = traj == t; n[i] = m.sum()
        if kind == "brier": s[i] = np.sum((p[m] - y[m]) ** 2)
        else: s[i] = np.sum(-(y[m] * np.log(np.clip(p[m], 1e-12, 1 - 1e-12)) + (1 - y[m]) * np.log(np.clip(1 - p[m], 1e-12, 1 - 1e-12))))
    return uniq, s, n


def boot_relative(y, pm, pr, traj, kind="brier", seed=20270301, nboot=2000):
    uniq, sm, n = cluster_sums(y, pm, traj, kind); _, sr, _ = cluster_sums(y, pr, traj, kind)
    rng = np.random.default_rng(seed); out = np.empty(nboot)
    for b in range(nboot):
        pick = rng.integers(0, len(uniq), size=len(uniq))
        bm = sm[pick].sum() / n[pick].sum(); br = sr[pick].sum() / n[pick].sum()
        out[b] = 1.0 - bm / br if br > 0 else np.nan
    point = 1.0 - (sm.sum() / n.sum()) / (sr.sum() / n.sum()) if sr.sum() > 0 else float("nan")
    return {"point": float(point), "ci_low": float(np.nanquantile(out, 0.025)), "ci_high": float(np.nanquantile(out, 0.975)),
            "p_one_sided": float((1 + np.sum(out <= 0)) / (nboot + 1)), "n_boot": nboot, "clusters": int(len(uniq))}


def holm(pvals, alpha=0.05):
    m = len(pvals); order = np.argsort(pvals); adj = [None] * m; prev = 0.0
    for rank, idx in enumerate(order):
        val = min(1.0, max(prev, (m - rank) * pvals[idx]))
        adj[idx] = val; prev = val
    return adj, [a < alpha for a in adj]


def column(arm, cal):
    return f"{arm}_raw" if cal == "C0" else f"{arm}_{cal}"


def main():
    ap = argparse.ArgumentParser(); ap.add_argument("--config", required=True); args = ap.parse_args()
    cfg = ee.load_config(args.config); data = EE02 / cfg["paths"]["data"]; outdir = EE02 / cfg["paths"]["results"]
    thresholds = json.loads((data / "thresholds.json").read_text()); timeout = 0
    pred = {s: pd.read_csv(outdir / f"predictions_ee02_{s}.csv") for s in ["S01", "S02", "S03"]}
    gpu = {s: pd.read_csv(outdir / f"chronos_ee02_{s}.csv") for s in ["S01", "S02", "S03"]}
    # threshold table by system/setting/arm/cal
    thr_table = {}; primary_thr = {}
    for system in ["S01", "S02"]:
        d = np.load(data / f"{system}.npz"); u = float(thresholds[system]["q99"])
        for setting in NOMINAL:
            st = cfg["evaluation"]["settings"][setting]; L = int(st["L"]); h = int(st["h"])
            tune = pred[system][(pred[system].setting == setting) & (pred[system].split == "tune")]
            for arm in ARMS:
                for cal in CALS:
                    p = tune[column(arm, cal)].to_numpy(float)
                    if np.isnan(p).any():
                        thr = {"threshold": None, "tune_recall": None, "tune_fpr": None, "feasible": False, "status": "HOLD"}
                    else:
                        thr = select_threshold(tune.label.to_numpy(int), p, float(cfg["evaluation"]["fpr_budget"])); thr["status"] = "SELECTED"
                    thr_table[(system, setting, arm, cal)] = thr
                    if setting == "primary": primary_thr[(system, arm, cal)] = thr
        for setting in SHIFTS:
            for arm in ARMS:
                for cal in CALS: thr_table[(system, setting, arm, cal)] = primary_thr[(system, arm, cal)]
    # S03 thresholds copied from source primary TUNE
    for src in ["S01", "S02"]:
        for arm in ARMS:
            for cal in CALS: thr_table[("S03", src, arm, cal)] = primary_thr[(src, arm, cal)]
    metrics = []; reliability_rows = []; risk_rows = []; lead_rows = []; unknown_rows = []
    # source systems sealed metrics
    for system in ["S01", "S02"]:
        d = np.load(data / f"{system}.npz"); u = float(thresholds[system]["q99"])
        for setting in NOMINAL + SHIFTS:
            st = cfg["evaluation"]["settings"][setting]; L = int(st["L"]); h = int(st["h"])
            yraw = d[SHIFT_FILE[setting]] if setting in SHIFTS else d["sealed_y"]
            proc, nproc = process_table(yraw, u, int(cfg["evaluation"]["event_process_gap_steps"]))
            se = pred[system][(pred[system].setting == setting) & (pred[system].split == "sealed")].reset_index(drop=True)
            gb = gpu[system][(gpu[system].setting == setting) & (gpu[system].split == "sealed")][["trajectory", "start", "R3_lower", "R3_upper"]]
            gb = se[["trajectory", "start"]].merge(gb, on=["trajectory", "start"], how="left")
            mean_bound_width = float(np.mean(gb["R3_upper"].to_numpy(float) - gb["R3_lower"].to_numpy(float))) if len(gb) and not gb["R3_upper"].isna().any() else None
            y = se.label.to_numpy(int); traj = se.trajectory.to_numpy()
            lead, pid = lead_and_process(yraw, se, proc, u, h)
            if nproc < int(cfg["evaluation"]["min_sealed_processes"]):
                unknown_rows.append({"system": system, "setting": setting, "reason": "sealed_extreme_processes<30", "processes": nproc})
            # primary risk-coverage
            for arm in ARMS:
                for cal in CALS:
                    p = se[column(arm, cal)].to_numpy(float); thr = thr_table[(system, setting, arm, cal)]["threshold"]
                    if np.isnan(p).any() or thr is None:
                        unknown_rows.append({"system": system, "setting": setting, "arm": arm, "cal": cal, "reason": "HOLD_missing_probability_or_threshold"})
                        continue
                    am = alarm_metrics(y, p, thr)
                    rel, ece = reliability(y, p, int(cfg["evaluation"]["calibration_bins"]))
                    for r in rel:
                        reliability_rows.append({"system": system, "setting": setting, "arm": arm, "cal": cal, **r})
                    # calibration intercept/slope
                    try:
                        lg = LogisticRegression(C=1e6, solver="lbfgs", max_iter=1000).fit(np.log(np.clip(p, 1e-6, 1 - 1e-6) / (1 - np.clip(p, 1e-6, 1 - 1e-6))).reshape(-1, 1), y)
                        cint = float(lg.intercept_[0]); cslope = float(lg.coef_[0, 0])
                    except Exception:
                        cint = float("nan"); cslope = float("nan")
                    refcol = column("R0", cal)
                    bss_r0 = 1.0 - brier(y, p) / brier(y, se[refcol].to_numpy(float)) if brier(y, se[refcol].to_numpy(float)) > 0 else float("nan")
                    proc_rec = None
                    if proc is not None:
                        evmask = y == 1; alarm = am["alarm"]
                        det = set(int(pid[i]) for i in np.flatnonzero(alarm & evmask) if pid[i] >= 0)
                        proc_rec = float(len(det) / nproc) if nproc > 0 else None
                    overconf = int(np.sum((p >= 0.9) & (y == 0)) + np.sum((p <= 0.1) & (y == 1)))
                    metrics.append({"system": system, "setting": setting, "source": system, "arm": arm, "calibration": cal,
                                    "split": "SEALED", "n": int(len(y)), "events": int(y.sum()), "base_rate": float(y.mean()),
                                    "threshold": float(thr), "tune_recall": thr_table[(system, setting, arm, cal)].get("tune_recall"),
                                    "tune_fpr": thr_table[(system, setting, arm, cal)].get("tune_fpr"),
                                    "brier": brier(y, p), "log_loss": logloss(y, p), "pr_auc": pr_auc(y, p), "bss_vs_R0_same_cal": bss_r0,
                                    "recall": am["recall"], "fpr": am["fpr"], "n_alarm": am["n_alarm"], "tp": am["tp"], "fp": am["fp"],
                                    "ece": ece, "cal_intercept": cint, "cal_slope": cslope, "overconfident_errors": overconf,
                                    "process_recall": proc_rec, "sealed_processes": nproc,
                                    "lead_mean_all": float(lead[y == 1].mean()) if (y == 1).any() else None,
                                    "lead_median_all": float(np.median(lead[y == 1])) if (y == 1).any() else None,
                                    "lead_mean_detected": float(lead[(y == 1) & am["alarm"]].mean()) if np.any((y == 1) & am["alarm"]) else None,
                                    "lead_median_detected": float(np.median(lead[(y == 1) & am["alarm"]])) if np.any((y == 1) & am["alarm"]) else None,
                                    "mean_bound_width_R3": mean_bound_width,
                                    "status": "UNKNOWN" if nproc < int(cfg["evaluation"]["min_sealed_processes"]) else "OK"})
                    # risk-coverage curves for primary and shifts, all arms/cals
                    if setting in ["primary"] + SHIFTS:
                        conf = np.abs(p - 0.5)
                        for frac in np.linspace(0.05, 1.0, 20):
                            q = np.quantile(conf, 1 - frac); acc = conf >= q
                            if acc.sum() == 0: continue
                            risk_rows.append({"system": system, "setting": setting, "arm": arm, "calibration": cal, "target_coverage": float(frac),
                                              "coverage": float(acc.mean()), "risk_brier": float(np.mean((p[acc] - y[acc]) ** 2)),
                                              "n_accepted": int(acc.sum()), "missed_events": int(np.sum((~acc) & (y == 1))), "events": int(y.sum())})
                    if setting == "primary":
                        lead_rows.append({"system": system, "arm": arm, "calibration": cal, "n_events": int(y.sum()),
                                          "lead_mean_all": float(lead[y == 1].mean()), "lead_median_all": float(np.median(lead[y == 1])),
                                          "lead_mean_detected": float(lead[(y == 1) & am["alarm"]].mean()) if np.any((y == 1) & am["alarm"]) else None,
                                          "lead_median_detected": float(np.median(lead[(y == 1) & am["alarm"]])) if np.any((y == 1) & am["alarm"]) else None})
        print("metrics", system, len(metrics), flush=True)
    # S03 source transfer metrics
    d3 = np.load(data / "S03.npz"); u3 = float(thresholds["S03"]["q99"])
    yraw3 = d3["sealed_y"]; proc3, nproc3 = process_table(yraw3, u3, int(cfg["evaluation"]["event_process_gap_steps"]))
    se3 = pred["S03"][(pred["S03"].setting == "primary") & (pred["S03"].split == "sealed")].reset_index(drop=True)
    gb3 = gpu["S03"][(gpu["S03"].setting == "primary") & (gpu["S03"].split == "sealed")][["trajectory", "start", "R3_lower", "R3_upper"]]
    gb3 = se3[["trajectory", "start"]].merge(gb3, on=["trajectory", "start"], how="left")
    mean_bw3 = float(np.mean(gb3["R3_upper"].to_numpy(float) - gb3["R3_lower"].to_numpy(float))) if len(gb3) and not gb3["R3_upper"].isna().any() else None
    y3 = se3.label.to_numpy(int)
    if nproc3 < 30: unknown_rows.append({"system": "S03", "setting": "primary", "reason": "sealed_extreme_processes<30", "processes": nproc3})
    for src in ["S01", "S02"]:
        for arm in ARMS:
            for cal in CALS:
                col = f"{arm}_{cal}_{src}" if cal != "C0" else f"{arm}_raw_{src}"
                if col not in se3.columns:
                    unknown_rows.append({"system": "S03", "source": src, "arm": arm, "calibration": cal, "reason": "missing_transfer_column"})
                    continue
                p = se3[col].to_numpy(float); thr = thr_table[("S03", src, arm, cal)]["threshold"]
                if np.isnan(p).any() or thr is None:
                    unknown_rows.append({"system": "S03", "source": src, "arm": arm, "calibration": cal, "reason": "HOLD_transfer"}); continue
                am = alarm_metrics(y3, p, thr); rel, ece = reliability(y3, p, 10)
                for r in rel: reliability_rows.append({"system": "S03", "setting": "primary", "source": src, "arm": arm, "cal": cal, **r})
                try:
                    lg = LogisticRegression(C=1e6, solver="lbfgs", max_iter=1000).fit(np.log(np.clip(p, 1e-6, 1 - 1e-6) / (1 - np.clip(p, 1e-6, 1 - 1e-6))).reshape(-1, 1), y3)
                    cint = float(lg.intercept_[0]); cslope = float(lg.coef_[0, 0])
                except Exception: cint = float("nan"); cslope = float("nan")
                refcol = f"R0_raw_{src}"
                metrics.append({"system": "S03", "setting": "primary", "source": src, "arm": arm, "calibration": cal, "split": "SEALED",
                                "n": int(len(y3)), "events": int(y3.sum()), "base_rate": float(y3.mean()), "threshold": float(thr),
                                "tune_recall": thr_table[("S03", src, arm, cal)].get("tune_recall"), "tune_fpr": thr_table[("S03", src, arm, cal)].get("tune_fpr"),
                                "brier": brier(y3, p), "log_loss": logloss(y3, p), "pr_auc": pr_auc(y3, p),
                                "bss_vs_R0_same_cal": 1.0 - brier(y3, p) / brier(y3, se3[refcol].to_numpy(float)) if brier(y3, se3[refcol].to_numpy(float)) > 0 else float("nan"),
                                "recall": am["recall"], "fpr": am["fpr"], "n_alarm": am["n_alarm"], "tp": am["tp"], "fp": am["fp"],
                                "ece": ece, "cal_intercept": cint, "cal_slope": cslope,
                                "overconfident_errors": int(np.sum((p >= 0.9) & (y3 == 0)) + np.sum((p <= 0.1) & (y3 == 1))),
                                "process_recall": None, "sealed_processes": nproc3, "lead_mean_all": None, "lead_median_all": None,
                                "lead_mean_detected": None, "lead_median_detected": None, "mean_bound_width_R3": mean_bw3,
                                "status": "UNKNOWN" if nproc3 < 30 or np.isnan(p).any() else "OK"})
    met = pd.DataFrame(metrics); met.to_csv(outdir / "metrics_ee02.csv", index=False)
    pd.DataFrame(reliability_rows).to_csv(outdir / "reliability_ee02.csv", index=False)
    pd.DataFrame(risk_rows).to_csv(outdir / "risk_coverage_ee02.csv", index=False)
    pd.DataFrame(lead_rows).to_csv(outdir / "lead_time_ee02.csv", index=False)
    pd.DataFrame(unknown_rows).to_csv(outdir / "unknown_hold_ee02.csv", index=False)
    # thresholds json
    th_out = {f"{k[0]}|{k[1]}|{k[2]}|{k[3]}": v for k, v in thr_table.items() if k[1] != "S03"}
    (outdir / "selected_thresholds_ee02.json").write_text(json.dumps(th_out, indent=2), encoding="utf-8")
    # ---------- H1/H2/H4 per primary system ----------
    h = {"schema": "REHO-EE02-H-DECISIONS-v1", "H1": {}, "H2": {}, "H3": {}, "H4": {}, "note": "TUNE-selected thresholds; 2,000 trajectory-cluster bootstrap; Holm families as pre-registered."}
    h1_family = {}; h2_family = {}
    for system in ["S01", "S02"]:
        se = pred[system][(pred[system].setting == "primary") & (pred[system].split == "sealed")].reset_index(drop=True)
        y = se.label.to_numpy(int); traj = se.trajectory.to_numpy()
        # H1 family R3-C1/R4-C1 vs R1-C1
        h1_tests = []
        for arm in ["R3", "R4"]:
            pm = se[f"{arm}_C1"].to_numpy(float); pr = se["R1_C1"].to_numpy(float)
            if np.isnan(pm).any() or np.isnan(pr).any():
                h1_tests.append({"arm": arm, "status": "HOLD"}); continue
            boot = boot_relative(y, pm, pr, traj, "brier", int(cfg["evaluation"]["bootstrap_seed"]), int(cfg["evaluation"]["bootstrap_resamples"]))
            ap_m = pr_auc(y, pm); ap_r = pr_auc(y, pr)
            h1_tests.append({"arm": arm, "baseline": "R1", "calibration": "C1", "relative_brier_skill": boot,
                             "ap_model": ap_m, "ap_R1": ap_r, "ap_diff": float(ap_m - ap_r),
                             "passes_raw": bool(boot["point"] >= 0.05 and boot["ci_low"] > 0 and (ap_m - ap_r) >= -0.02)})
        pvals = [t["relative_brier_skill"]["p_one_sided"] if "relative_brier_skill" in t else 1.0 for t in h1_tests]
        adj, rej = holm(pvals, 0.05)
        for i, t in enumerate(h1_tests):
            t["p_holm"] = float(adj[i]); t["holm_reject"] = bool(rej[i])
            if "passes_raw" in t: t["H1_supported"] = bool(t["passes_raw"] and rej[i])
        h["H1"][system] = {"tests": h1_tests, "supported": bool(any(t.get("H1_supported", False) for t in h1_tests))}
        h1_family[system] = h1_tests
        # H2 family 4 tests
        h2_tests = []
        for arm in ["R1", "R3"]:
            for cal in ["C1", "C2"]:
                pm = se[f"{arm}_{cal}"].to_numpy(float); pr = se[f"{arm}_raw"].to_numpy(float)
                if np.isnan(pm).any():
                    h2_tests.append({"arm": arm, "calibration": cal, "status": "HOLD"}); continue
                bb = boot_relative(y, pm, pr, traj, "brier", int(cfg["evaluation"]["bootstrap_seed"]), int(cfg["evaluation"]["bootstrap_resamples"]))
                ll = boot_relative(y, pm, pr, traj, "logloss", int(cfg["evaluation"]["bootstrap_seed"]), int(cfg["evaluation"]["bootstrap_resamples"]))
                brier_ok = bb["point"] >= 0.05 and bb["ci_low"] > 0
                ll_ok = ll["point"] >= 0.05 and ll["ci_low"] > 0
                other_brier = (1 - brier(y, pm) / brier(y, pr)) >= -0.05 if brier(y, pr) > 0 else False
                other_ll = (1 - logloss(y, pm) / logloss(y, pr)) >= -0.05 if logloss(y, pr) > 0 else False
                thr_ref = primary_thr[(system, arm, "C0")]["threshold"]; thr_cal = primary_thr[(system, arm, cal)]["threshold"]
                rec_ref = alarm_metrics(y, pr, thr_ref)["recall"]; rec_cal = alarm_metrics(y, pm, thr_cal)["recall"]
                recall_ok = bool(rec_cal is not None and rec_ref is not None and rec_cal >= rec_ref - 0.05)
                if brier_ok and other_ll: pmetric, pval = "brier", bb["p_one_sided"]
                elif ll_ok and other_brier: pmetric, pval = "log_loss", ll["p_one_sided"]
                else: pmetric, pval = None, 1.0
                h2_tests.append({"arm": arm, "calibration": cal, "brier_relative": bb, "log_loss_relative": ll,
                                 "brier_improves_5pct": bool(brier_ok), "log_loss_improves_5pct": bool(ll_ok),
                                 "other_brier_not_worse_5pct": bool(other_brier), "other_logloss_not_worse_5pct": bool(other_ll),
                                 "recall_C0": rec_ref, "recall_calibrated": rec_cal, "recall_delta": (None if rec_ref is None or rec_cal is None else float(rec_cal - rec_ref)),
                                 "recall_ok": recall_ok, "deciding_metric": pmetric, "p_one_sided": float(pval)})
        pvals = [t["p_one_sided"] for t in h2_tests]; adj, rej = holm(pvals, 0.05)
        for i, t in enumerate(h2_tests):
            t["p_holm"] = float(adj[i]); t["holm_reject"] = bool(rej[i])
            t["H2_supported"] = bool(t["deciding_metric"] is not None and t["recall_ok"] and rej[i])
        h["H2"][system] = {"tests": h2_tests, "supported": bool(any(t.get("H2_supported", False) for t in h2_tests))}
        h2_family[system] = h2_tests
        # H4 primary R3-C1
        p = se["R3_C1"].to_numpy(float); conf = np.abs(p - 0.5); cov = float(cfg["evaluation"]["h4_coverage"])
        q = np.quantile(conf, 1 - cov); acc = conf >= q
        risk_all = float(np.mean((p - y) ** 2)); risk_acc = float(np.mean((p[acc] - y[acc]) ** 2)) if acc.any() else None
        h["H4"][system] = {"arm": "R3", "calibration": "C1", "target_coverage": cov, "achieved_coverage": float(acc.mean()),
                           "risk_brier_all": risk_all, "risk_brier_accepted": risk_acc,
                           "risk_reduction_relative": None if risk_acc is None else float(1 - risk_acc / risk_all),
                           "abstention_rate": float(1 - acc.mean()), "events": int(y.sum()),
                           "missed_events": int(np.sum((~acc) & (y == 1))), "missed_event_fraction": float(np.sum((~acc) & (y == 1)) / y.sum()) if y.sum() else None,
                           "H4_supported": bool(risk_acc is not None and risk_acc <= (1 - float(cfg["evaluation"]["h4_risk_reduction"])) * risk_all)}
    # ---------- H3 S03 source transfer ----------
    for src in ["S01", "S02"]:
        tests = []
        for arm in ["R3", "R4"]:
            pm = se3[f"{arm}_C1_{src}"].to_numpy(float) if f"{arm}_C1_{src}" in se3.columns else np.full(len(y3), np.nan)
            pr1 = se3[f"R1_C1_{src}"].to_numpy(float) if f"R1_C1_{src}" in se3.columns else np.full(len(y3), np.nan)
            pr0 = se3[f"R0_C1_{src}"].to_numpy(float) if f"R0_C1_{src}" in se3.columns else np.full(len(y3), np.nan)
            if np.isnan(pm).any() or np.isnan(pr1).any() or np.isnan(pr0).any():
                tests.append({"arm": arm, "status": "HOLD"}); continue
            b1 = boot_relative(y3, pm, pr1, se3.trajectory.to_numpy(), "brier", int(cfg["evaluation"]["bootstrap_seed"]), int(cfg["evaluation"]["bootstrap_resamples"]))
            b0 = boot_relative(y3, pm, pr0, se3.trajectory.to_numpy(), "brier", int(cfg["evaluation"]["bootstrap_seed"]), int(cfg["evaluation"]["bootstrap_resamples"]))
            ap_m = pr_auc(y3, pm); ap_1 = pr_auc(y3, pr1)
            tests.append({"arm": arm, "source": src, "relative_vs_R1": b1, "relative_vs_R0": b0, "ap_model": ap_m, "ap_R1": ap_1,
                          "passes_raw": bool(b1["point"] >= 0.05 and b1["ci_low"] > 0 and b0["point"] > 0)})
        pvals = [t["relative_vs_R1"]["p_one_sided"] if "relative_vs_R1" in t else 1.0 for t in tests]; adj, rej = holm(pvals, 0.05)
        for i, t in enumerate(tests):
            t["p_holm"] = float(adj[i]); t["holm_reject"] = bool(rej[i]); t["H3_supported"] = bool(t.get("passes_raw", False) and rej[i])
        h["H3"][src] = {"tests": tests, "supported": bool(any(t.get("H3_supported", False) for t in tests))}
    # global H labels
    h["H1_supported_S01_S02"] = {s: h["H1"][s]["supported"] for s in ["S01", "S02"]}
    h["H1_overall_both_systems"] = bool(all(h["H1_supported_S01_S02"].values()))
    h["H2_overall_both_systems"] = bool(all(h["H2"][s]["supported"] for s in ["S01", "S02"]))
    h["H3_supported_sources"] = {s: h["H3"][s]["supported"] for s in ["S01", "S02"]}
    h["H4_supported_systems"] = {s: h["H4"][s]["H4_supported"] for s in ["S01", "S02"]}
    (outdir / "h_decisions_ee02.json").write_text(json.dumps(h, indent=2), encoding="utf-8")
    print(json.dumps({"H1": h["H1_supported_S01_S02"], "H2": {s: h["H2"][s]["supported"] for s in ["S01", "S02"]},
                      "H3": h["H3_supported_sources"], "H4": h["H4_supported_systems"], "unknown": len(unknown_rows),
                      "metrics_rows": len(metrics), "wall": round(time.time() - 0 if False else time.time(), 2)}, indent=2))


if __name__ == "__main__":
    main()

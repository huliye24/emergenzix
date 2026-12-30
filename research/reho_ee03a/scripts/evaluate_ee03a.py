#!/usr/bin/env python3
"""EE03-A evaluation, H1-H3 decisions, bootstrap, calibration and selection metrics."""
from __future__ import annotations
import json, pathlib, sys
import numpy as np
import pandas as pd
HERE = pathlib.Path(__file__).resolve(); EE = HERE.parents[1]; sys.path.insert(0, str(HERE)); import ee03a_common as ee
ROOT = EE; OUT = ROOT / "results"; DATA = ROOT / "data/frozen"
BOOT = 2000; BSEED = 20270401


def brier(y, p): return float(np.mean((np.asarray(p, float) - np.asarray(y, float)) ** 2))
def logloss(y, p):
    p = np.clip(np.asarray(p, float), 1e-12, 1 - 1e-12); y = np.asarray(y, float)
    return float(-np.mean(y * np.log(p) + (1 - y) * np.log(1 - p)))
def ap(y, p):
    y = np.asarray(y, int); p = np.asarray(p, float); o = np.argsort(-p, kind="mergesort"); ys = y[o]; ps = p[o]
    total = int(ys.sum()); tp = fp = 0; out = 0.0; i = 0
    while i < len(ys):
        j = i
        while j + 1 < len(ys) and ps[j + 1] == ps[i]: j += 1
        t = int(ys[i:j + 1].sum()); n = j - i + 1; tp += t; fp += n - t; out += (tp / (tp + fp)) * (t / total); i = j + 1
    return float(out)
def alarm(y, p, thr):
    y = np.asarray(y, int); a = np.asarray(p, float) >= thr; pos = int(y.sum()); neg = len(y) - pos
    return {"recall": float(np.sum(a & (y == 1)) / pos) if pos else None, "fpr": float(np.sum(a & (y == 0)) / neg) if neg else None,
            "missed": float(np.sum((~a) & (y == 1)) / pos) if pos else None, "n_alarm": int(a.sum())}
def ece(y, p, bins=10):
    y = np.asarray(y, float); p = np.asarray(p, float); e = 0.0; n = len(y)
    for k in range(bins):
        m = (p >= k / bins) & (p < (k + 1) / bins) if k < bins - 1 else (p >= k / bins)
        if m.any(): e += m.sum() / n * abs(p[m].mean() - y[m].mean())
    return float(e)
def boot(y, pm, pr, traj, seed=BSEED, nboot=BOOT):
    y = np.asarray(y, float); pm = np.asarray(pm, float); pr = np.asarray(pr, float); traj = np.asarray(traj)
    u = np.unique(traj); sm = np.empty(len(u)); sr = np.empty(len(u)); nn = np.empty(len(u))
    for i, t in enumerate(u):
        m = traj == t; nn[i] = m.sum(); sm[i] = np.sum((pm[m] - y[m]) ** 2); sr[i] = np.sum((pr[m] - y[m]) ** 2)
    rng = np.random.default_rng(seed); bs = np.empty(nboot)
    for b in range(nboot):
        q = rng.integers(0, len(u), len(u)); bs[b] = 1 - sm[q].sum() / nn[q].sum() / (sr[q].sum() / nn[q].sum())
    return {"point": float(1 - sm.sum() / sr.sum()), "ci_low": float(np.quantile(bs, .025)), "ci_high": float(np.quantile(bs, .975)),
            "p_one_sided": float((1 + np.sum(bs <= 0)) / (nboot + 1)), "n_boot": nboot}


def main():
    cfg = ee.load_config(ROOT / "configs/ee03a_v01.yaml"); thresholds = json.loads((DATA / "thresholds.json").read_text())
    ev = json.loads((DATA / "event_stats.json").read_text()); sel = json.loads((OUT / "selected_thresholds_ee03a.json").read_text())
    preds = {s: pd.read_csv(OUT / f"predictions_ee03a_{s}.csv") for s in ["S01", "S02", "S03"]}
    sel = {k.replace("|", "|"): v for k, v in sel.items()}
    rows = []; decisions = {"schema": "REHO-EE03A-DECISIONS-v1", "bootstrap_resamples": BOOT, "bootstrap_seed": BSEED,
                            "hold": cfg["hold"], "primary_metric": "Brier; AP; recall at TUNE-selected 5% FPR"}
    bootout = {}
    # dense per-condition metrics
    for s in ["S01", "S02"]:
        d = preds[s]
        for setting in sorted(d.setting.unique(), key=lambda x: (x.startswith("M"), x)):
            if setting.startswith("M_"): arms = ["R0_C1", "R1_C1", "R4_C1"]; thr_key = f"{s}|0.0"
            else:
                lev = float(setting[1:]) / 100; thr_key = f"{s}|{0.0 if lev == 0 else 0.25}"
                arms = ["R0_C1", "R1_C1", "R4_C1", "U0", "U1", "U2", "U3"] if setting in ["N0", "N25"] else ["R0_C1", "R1_C1", "R4_C1"]
            for arm in arms:
                key = "U0" if arm == "U0" else (arm if arm.startswith("U") else arm.replace("_C1", ""))
                thr = sel[thr_key].get(key, sel[thr_key]["R4"])
                p = d.loc[d.setting == setting, arm].to_numpy(float); y = d.loc[d.setting == setting, "label"].to_numpy(int)
                a = alarm(y, p, thr)
                rows.append({"system": s, "setting": setting, "arm": arm, "calibration": "C1" if arm.endswith("_C1") else "selection",
                             "n": len(y), "events": int(y.sum()), "brier": brier(y, p), "log_loss": logloss(y, p), "pr_auc": ap(y, p),
                             "ece": ece(y, p), "threshold": thr, "recall": a["recall"], "fpr": a["fpr"], "missed": a["missed"], "n_alarm": a["n_alarm"],
                             "review_fraction": float(d.loc[d.setting == setting, "review_fraction"].iloc[0])})
    # S03 per source
    d3 = preds["S03"]
    for src in ["S01", "S02"]:
        for arm in ["R0_C1", "R1_C1", "R4_C1", "R5_16", "R5_64", "R5_256"]:
            col = f"{arm}_{src}"; thr = sel[f"S03|{src}"]["R4"]; y = d3.label.to_numpy(int); p = d3[col].to_numpy(float); a = alarm(y, p, thr)
            rows.append({"system": "S03", "setting": "primary", "arm": f"{arm}_{src}", "calibration": "C1", "n": len(y), "events": int(y.sum()),
                         "brier": brier(y, p), "log_loss": logloss(y, p), "pr_auc": ap(y, p), "ece": ece(y, p), "threshold": thr,
                         "recall": a["recall"], "fpr": a["fpr"], "missed": a["missed"], "n_alarm": a["n_alarm"], "review_fraction": 0.0})
    metrics = pd.DataFrame(rows); metrics.to_csv(OUT / "metrics_ee03a.csv", index=False)
    # H1 noise curve + primary N3 bootstrap per system
    ncurve = metrics[(metrics.system.isin(["S01", "S02"])) & (metrics.arm.isin(["R0_C1", "R1_C1", "R4_C1"])) & (metrics.setting.str.startswith("N"))].copy()
    ncurve.to_csv(OUT / "noise_curve_ee03a.csv", index=False)
    h1 = {}
    for s in ["S01", "S02"]:
        d = preds[s]; se = d[d.setting == "N25"]; y = se.label.to_numpy(int)
        p4 = se["R4_C1"].to_numpy(float); p1 = se["R1_C1"].to_numpy(float)
        b = boot(y, p4, p1, se.trajectory.to_numpy()); b["ap_r4"] = ap(y, p4); b["ap_r1"] = ap(y, p1); b["ap_diff"] = b["ap_r4"] - b["ap_r1"]; b["brier_r4"] = brier(y, p4); b["brier_r1"] = brier(y, p1)
        b["pass"] = bool(b["point"] >= .05 and b["ci_low"] > 0 and b["ap_diff"] >= -.02); h1[s] = b
    decisions["H1"] = {"supported": bool(all(h1[s]["pass"] for s in h1)), "systems": h1,
                       "decision": "SUPPORTED" if all(h1[s]["pass"] for s in h1) else "NOT SUPPORTED"}
    # H2 S03 per source
    h2 = {}
    for src in ["S01", "S02"]:
        y = d3.label.to_numpy(int); p4 = d3[f"R4_C1_{src}"].to_numpy(float); p1 = d3[f"R1_C1_{src}"].to_numpy(float)
        b = boot(y, p4, p1, d3.trajectory.to_numpy()); b.update({"ap_r4": ap(y, p4), "ap_r1": ap(y, p1)}); b["ap_diff"] = b["ap_r4"] - b["ap_r1"]
        b["brier_r4"] = brier(y, p4); b["brier_r1"] = brier(y, p1); b["pass"] = bool(b["point"] >= .05 and b["ci_low"] > 0 and b["ap_diff"] >= -.02); h2[src] = b
    decisions["H2"] = {"supported_per_source": {s: h2[s]["pass"] for s in h2}, "sources": h2,
                       "decision": "SUPPORTED" if all(h2[s]["pass"] for s in h2) else "NOT SUPPORTED", "R2_R3": "HOLD"}
    fewshot = []
    for src in ["S01", "S02"]:
        # calibrator source zero shot vs R5 few-shot on S03; full sample
        y = d3.label.to_numpy(int)
        for N in [16, 64, 256]:
            p = d3[f"R5_{N}_{src}"].to_numpy(float); b = boot(y, p, d3[f"R4_C1_{src}"].to_numpy(float), d3.trajectory.to_numpy())
            fewshot.append({"source": src, "target": "S03", "labels": N, "brier": brier(y, p), "pr_auc": ap(y, p),
                            "brier_skill_vs_R4": b["point"], "ci_low": b["ci_low"], "ci_high": b["ci_high"]})
    pd.DataFrame(fewshot).to_csv(OUT / "fewshot_ee03a.csv", index=False)
    # H3 selection at N3 (primary) and N0 secondary
    h3 = {}
    for lev, tag in [("N25", "N3"), ("N0", "N0")]:
        h3[tag] = {}
        for s in ["S01", "S02"]:
            d = preds[s]; se = d[d.setting == lev]; y = se.label.to_numpy(int); vals = {}
            for u in ["U1", "U2", "U3"]:
                thr = sel[f"{s}|{0.25 if lev == 'N25' else 0.0}"][u]; p = se[u].to_numpy(float); a = alarm(y, p, thr)
                vals[u] = {"recall": a["recall"], "missed": a["missed"], "brier": brier(y, p), "fpr": a["fpr"], "review_fraction": .20}
            c = bool(vals["U3"]["missed"] < vals["U1"]["missed"] and vals["U3"]["missed"] < vals["U2"]["missed"]
                     and vals["U3"]["brier"] <= vals["U1"]["brier"] + 1e-12 and vals["U3"]["brier"] <= vals["U2"]["brier"] + 1e-12)
            vals["pass"] = c; h3[tag][s] = vals
    decisions["H3"] = {"primary_N3": h3["N3"], "secondary_N0": h3["N0"],
                       "supported": bool(h3["N3"]["S01"]["pass"] and h3["N3"]["S02"]["pass"]),
                       "decision": "SUPPORTED" if (h3["N3"]["S01"]["pass"] and h3["N3"]["S02"]["pass"]) else "NOT SUPPORTED"}
    decisions["metrics"] = {"WARNING": "R2/R3/R5_chronos HOLD; no fabricated Chronos results", "sealed_processes": {s: ev[s]["sealed_processes"] for s in ["S01", "S02", "S03"]}}
    (OUT / "bootstrap_ee03a.json").write_text(json.dumps({"schema": "REHO-EE03A-BOOT-v1", "n_boot": BOOT, "seed": BSEED, "H1": h1, "H2": h2, "H3": {"N3": h3["N3"], "N0": h3["N0"]}}, indent=2), encoding="utf-8")
    (OUT / "h_decisions_ee03a.json").write_text(json.dumps(decisions, indent=2), encoding="utf-8")
    print(json.dumps({"H1": decisions["H1"]["decision"], "H2": decisions["H2"]["decision"], "H3": decisions["H3"]["decision"],
                      "H1_systems": {s: {k: h1[s][k] for k in ["point", "ci_low", "ci_high", "ap_diff", "pass"]} for s in h1},
                      "H2_sources": {s: {k: h2[s][k] for k in ["point", "ci_low", "ci_high", "ap_diff", "pass"]} for s in h2},
                      "H3_N3": {s: {u: h3["N3"][s][u] for u in ["U1", "U2", "U3"]} for s in h3["N3"]}}, indent=2))


if __name__ == "__main__":
    main()

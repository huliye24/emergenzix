#!/usr/bin/env python3
"""EE03-A v0.2 figure inputs and paired v0.1/v0.2 comparison summaries."""
from __future__ import annotations
import json, pathlib, sys
import numpy as np
import pandas as pd
HERE = pathlib.Path(__file__).resolve().parent; ROOT = HERE.parent; sys.path.insert(0, str(HERE)); import v02_core as c
OUT = ROOT / "results"; DATA = ROOT / "data/frozen"; FIG = ROOT / "matlab/inputs"; FIG.mkdir(parents=True, exist_ok=True)


def main():
    th = json.loads((DATA / "thresholds.json").read_text()); ts = json.loads((OUT / "tune_selection_ee03a_v02.json").read_text())
    selm = pd.read_csv(OUT / "selection_metrics_ee03a_v02.csv"); thresholds = json.loads((OUT / "selection_thresholds_ee03a_v02.json").read_text())
    # 1 uncertainty direction validation: selected mean |p-.5| vs all for V0/V2 and V3/V4 selection
    dirs = []
    for s in ["S01", "S02"]:
        d = pd.read_csv(OUT / f"selection_ee03a_v02_{s}.csv")
        for mode in ["V0", "V2", "V3", "V4", "V5"]:
            flags = d[f"{mode}_selected"].to_numpy(bool); ab = np.abs(d.R4_C1.to_numpy(float) - .5)
            dirs.append({"system": s, "mode": mode, "selected_mean_abs_p": float(ab[flags].mean()) if flags.any() else None,
                         "all_mean_abs_p": float(ab.mean()), "selected_mean_v2": float(d.v2_score[flags].mean()) if flags.any() else None,
                         "selected_mean_v3": float(d.v3_score[flags].mean()) if flags.any() else None,
                         "review_fraction": float(flags.mean())})
    pd.DataFrame(dirs).to_csv(FIG / "uncertainty_direction_v02.csv", index=False)
    # 2 risk-coverage-miss budget curves
    risk = []
    for s in ["S01", "S02"]:
        d = pd.read_csv(OUT / f"selection_ee03a_v02_{s}.csv"); y = d.label.to_numpy(int); traj = d.trajectory.to_numpy(int)
        p0 = d.R0_C1.to_numpy(float); p1 = d.R1_C1.to_numpy(float); p4 = d.R4_C1.to_numpy(float)
        v2 = d.v2_score.to_numpy(float); v3 = d.v3_score.to_numpy(float)
        st = ts[f"{s}|0.25"]
        for mode in ["V1", "V2", "V3", "V4", "V5"]:
            for budget in [0.0, 0.05, 0.10, 0.15, 0.20, 0.30, 0.40]:
                n = len(y); cap = int(np.floor(budget * n)); p = p4.copy()
                if mode == "V1":
                    pass
                else:
                    if mode == "V2": score, thr = v2, st["v2_threshold_q80"]
                    elif mode == "V3" or mode == "V4": score, thr = v3, st["v3_threshold_q80"]
                    else: score, thr = np.random.default_rng([20270415, int(s[1:]), 5]).random(n), st["v5_random_threshold"]
                    used = 0
                    for i in range(n):
                        if used < cap and score[i] >= thr:
                            p[i] = p1[i] if mode in ["V4", "V5"] else p0[i]; used += 1
                thr = thresholds[f"{s}|{mode}"]; a = p >= thr; pos = max(int(y.sum()), 1); neg = max(len(y) - pos, 1)
                risk.append({"system": s, "mode": mode, "budget": budget, "coverage": 1 - budget, "brier": float(np.mean((p - y) ** 2)),
                             "missed": float(np.sum((~a) & (y == 1)) / pos), "recall": float(np.sum(a & (y == 1)) / pos),
                             "fpr": float(np.sum(a & (y == 0)) / neg)})
    pd.DataFrame(risk).to_csv(FIG / "risk_coverage_v02.csv", index=False)
    # 3 causal budget timeline (cumulative reviews at chronological origins)
    tl = []
    for s in ["S01", "S02"]:
        d = pd.read_csv(OUT / f"selection_ee03a_v02_{s}.csv").sort_values(["start", "trajectory"])
        for mode in ["V4", "V5"]:
            f = d[mode + "_selected"].cumsum(); q = d.groupby("start").agg(cum=("", "size")) if False else None
            tmp = pd.DataFrame({"system": s, "mode": mode, "start": d.start.to_numpy(), "cum_selected": f.to_numpy(), "flag": d[mode + "_selected"].to_numpy()})
            tmp = tmp.groupby("start", as_index=False).agg(cum_selected=("cum_selected", "last"), flag=("flag", "sum"))
            tl.append(tmp.assign(system=s, mode=mode))
    pd.concat(tl, ignore_index=True).to_csv(FIG / "review_timeline_v02.csv", index=False)
    # 4 calibration predictions for distributions
    pd.read_csv(OUT / "calibration_predictions_1024_primary_ee03a_v02.csv").to_csv(FIG / "calibration_predictions_1024_v02.csv", index=False)
    # 5/6 calibration summaries
    cal = pd.read_csv(OUT / "calibration_groups_ee03a_v02.csv"); cal.to_csv(FIG / "calibration_groups_v02.csv", index=False)
    # 7 noise robustness matrix
    noise = []
    for s in ["S01", "S02"]:
        d = pd.read_csv(OUT / f"predictions_ee03a_{s}.csv")
        for setting in ["N0", "N5", "N10", "N25", "N50"]:
            q = d[d.setting == setting]
            for arm in ["R1_C1", "R4_C1"]:
                p = q[arm].to_numpy(float); y = q.label.to_numpy(int)
                noise.append({"system": s, "setting": setting, "arm": arm, "brier": float(np.mean((p - y) ** 2)),
                              "log_loss": float(-np.mean(y * np.log(np.clip(p, 1e-12, 1)) + (1 - y) * np.log(np.clip(1 - p, 1e-12, 1))))})
    pd.DataFrame(noise).to_csv(FIG / "noise_metrics_v02.csv", index=False)
    # 8 v0.1 vs v0.2 paired result summary (primary Brier; AP where available)
    v01p = pathlib.Path(r"E:\emergenzix-reho-ee03a-v02\research\reho_ee03a\results\metrics_ee03a.csv")
    comp = []
    if v01p.exists():
        v01 = pd.read_csv(v01p)
        for s, setting, arm in [("S01", "N25", "R4_C1"), ("S02", "N25", "R4_C1"), ("S01", "N25", "R1_C1"), ("S02", "N25", "R1_C1")]:
            a = v01[(v01.system == s) & (v01.setting == setting) & (v01.arm == arm)]
            b = pd.read_csv(OUT / f"predictions_ee03a_{s}.csv"); b = b[b.setting == setting]; y = b.label.to_numpy(int)
            pb = b[arm].to_numpy(float); comp.append({"source": "v0.1", "system": s, "setting": setting, "arm": arm, "brier": float(a.brier.iloc[0]) if len(a) else np.nan,
                                                      "log_loss": float(a.log_loss.iloc[0]) if len(a) else np.nan})
            comp.append({"source": "v0.2", "system": s, "setting": setting, "arm": arm, "brier": float(np.mean((pb - y) ** 2)),
                         "log_loss": float(-np.mean(y * np.log(np.clip(pb, 1e-12, 1)) + (1 - y) * np.log(np.clip(1 - pb, 1e-12, 1))))})
    pd.DataFrame(comp).to_csv(FIG / "v01_v02_compare.csv", index=False)
    # copy decisions/final metrics for figure/MATLAB
    pd.read_csv(OUT / "selection_metrics_ee03a_v02.csv").to_csv(FIG / "selection_metrics_v02.csv", index=False)
    print("figure inputs written", FIG)


if __name__ == "__main__": main()

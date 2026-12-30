#!/usr/bin/env python3
"""EE03-A figure inputs: calibration, risk-coverage, lead time, representation and raw trace."""
from __future__ import annotations
import json, pathlib, sys
import numpy as np
import pandas as pd
from sklearn.preprocessing import StandardScaler
from sklearn.decomposition import PCA
HERE = pathlib.Path(__file__).resolve().parent; EE = HERE.parent; sys.path.insert(0, str(HERE)); import ee03a_common as ee
import importlib.util
spec = importlib.util.spec_from_file_location("r", HERE / "run_ee03a.py"); r = importlib.util.module_from_spec(spec); spec.loader.exec_module(r)

OUT = EE / "results"; DATA = EE / "data/frozen"; FIG = EE / "matlab/inputs"; FIG.mkdir(parents=True, exist_ok=True)
TH = json.loads((DATA / "thresholds.json").read_text()); SEL = {k: v for k, v in json.loads((OUT / "selected_thresholds_ee03a.json").read_text()).items()}


def main():
    preds = {s: pd.read_csv(OUT / f"predictions_ee03a_{s}.csv") for s in ["S01", "S02", "S03"]}
    # calibration deciles for N0 primary
    cal = []
    for s in ["S01", "S02"]:
        d = preds[s]; d = d[d.setting == "N0"]
        for arm in ["R1_C1", "R4_C1"]:
            p = d[arm].to_numpy(float); y = d.label.to_numpy(int)
            for b in range(10):
                m = (p >= b / 10) & (p < (b + 1) / 10) if b < 9 else (p >= b / 10)
                if m.any(): cal.append({"system": s, "arm": arm, "bin": b, "count": int(m.sum()), "predicted": float(p[m].mean()), "observed": float(y[m].mean())})
    pd.DataFrame(cal).to_csv(FIG / "calibration_curve_ee03a.csv", index=False)
    # risk-coverage-miss for N3, budgets 0..0.4 with the 20%-tuned threshold
    risk = []
    for s in ["S01", "S02"]:
        d = preds[s]; d = d[d.setting == "N25"]; y = d.label.to_numpy(int); p4 = d.U0.to_numpy(float); p1 = d.R1_C1.to_numpy(float); p0 = d.R0_C1.to_numpy(float)
        conf = -np.abs(p4 - 0.5); unc = d.uncertainty.to_numpy(float)
        for strat in ["U0", "U1", "U2", "U3"]:
            for budget in [0.0, 0.05, 0.10, 0.15, 0.20, 0.30, 0.40]:
                p = p4.copy(); k = int(np.ceil(budget * len(p)))
                if strat in ["U1", "U2", "U3"] and k > 0:
                    idx = np.argpartition(conf if strat == "U1" else unc, k - 1)[:k]
                    p[idx] = p1[idx] if strat == "U3" else p0[idx]
                thr = SEL[f"{s}|0.25"][strat]; a = p >= thr
                pos = max(int(y.sum()), 1); neg = max(len(y) - int(y.sum()), 1)
                risk.append({"system": s, "strategy": strat, "budget": budget, "coverage": 1 - budget,
                             "brier": r.brier(y, p), "missed": float(np.sum((~a) & (y == 1)) / pos),
                             "recall": float(np.sum(a & (y == 1)) / pos), "fpr": float(np.sum(a & (y == 0)) / neg)})
    pd.DataFrame(risk).to_csv(FIG / "risk_coverage_ee03a.csv", index=False)
    # lead times: first future exceedance for event rows at N3, alarm before/after review
    lead = []
    for s in ["S01", "S02"]:
        d = np.load(DATA / f"{s}.npz"); clean = d["sealed_y"]; u = float(TH[s]["q99"]); d3 = preds[s]; d3 = d3[d3.setting == "N25"].reset_index(drop=True)
        for i, row in d3[d3.label == 1].iterrows():
            fut = clean[int(row.trajectory), int(row.start):int(row.start) + 16]; ex = np.flatnonzero(fut > u)
            if len(ex) == 0: continue
            tau = int(ex[0] + 1)
            lead.append({"system": s, "tau": tau, "U0_alarm": int(row.U0 >= SEL[f"{s}|0.25"]["U0"]),
                         "U1_alarm": int(row.U1 >= SEL[f"{s}|0.25"]["U1"]), "U2_alarm": int(row.U2 >= SEL[f"{s}|0.25"]["U2"]),
                         "U3_alarm": int(row.U3 >= SEL[f"{s}|0.25"]["U3"]), "U0_p": row.U0, "U3_p": row.U3})
    pd.DataFrame(lead).to_csv(FIG / "leadtime_ee03a.csv", index=False)
    # representation space: R4 features, 2D PCA; domain centroid distances
    reps = []; rows = []
    for s in ["S01", "S02", "S03"]:
        d = np.load(DATA / f"{s}.npz"); y = d["sealed_y"]; u = float(TH[s]["q99"]); rr = r.build_origins(y, y, u)
        idx = np.random.default_rng(20270303).choice(len(rr["label"]), size=min(2500, len(rr["label"])), replace=False)
        X = r.feat_r4(rr["contexts"][idx]); reps.append({"system": s, "X": X, "label": rr["label"][idx]})
    allX = np.concatenate([z["X"] for z in reps], axis=0); sc = StandardScaler().fit(allX); pca = PCA(n_components=2, random_state=20270303).fit(sc.transform(allX))
    for z in reps:
        Z = pca.transform(sc.transform(z["X"]))
        for i in range(len(Z)): rows.append({"system": z["system"], "pc1": Z[i, 0], "pc2": Z[i, 1], "label": int(z["label"][i])})
    pd.DataFrame(rows).to_csv(FIG / "representation_ee03a.csv", index=False)
    cents = {}
    mus = {z["system"]: sc.transform(z["X"]).mean(axis=0) for z in reps}
    for a in ["S01", "S02", "S03"]:
        for b in ["S01", "S02", "S03"]:
            if a < b: cents[f"{a}_{b}"] = float(np.linalg.norm(mus[a] - mus[b]))
    (FIG / "domain_distance_ee03a.json").write_text(json.dumps({"centroid_distance_standardized_R4": cents, "pca_variance_ratio": pca.explained_variance_ratio_.tolist()}, indent=2), encoding="utf-8")
    # Figure 1: S01 raw trace and one event window (clean vs N3 history, fixed clean labels)
    d = np.load(DATA / "S01.npz"); clean = d["sealed_y"]; n3 = d["noise_025_sealed_y"]; u = float(TH["S01"]["q99"])
    T = min(1800, clean.shape[1]); pd.DataFrame({"t": np.arange(T), "clean": clean[0, :T], "noisy_n3": n3[0, :T]}).to_csv(FIG / "figure1_trajectory_ee03a.csv", index=False)
    rr = r.build_origins(clean, clean, u); cand = np.flatnonzero((rr["label"] == 1) & (rr["trajectory"] == 0))
    idx = int(cand[len(cand) // 2]); start = int(rr["start"][idx]); seg = np.arange(start - 64, start + 16); t0 = seg[0]
    pd.DataFrame({"t": seg, "clean": clean[0, seg], "noisy_n3": n3[0, seg], "is_history": (seg < start).astype(int),
                  "is_future": (seg >= start).astype(int), "origin": int(start), "threshold": u, "label": int(rr["label"][idx]),
                  "future": (clean[0, seg] > u).astype(int)}).to_csv(FIG / "figure1_window_ee03a.csv", index=False)
    # Figure 2-5 source data: copy metrics/fewshot with clean names
    pd.read_csv(OUT / "noise_curve_ee03a.csv").to_csv(FIG / "noise_curve_ee03a.csv", index=False)
    pd.read_csv(OUT / "metrics_ee03a.csv").to_csv(FIG / "metrics_ee03a.csv", index=False)
    pd.read_csv(OUT / "fewshot_ee03a.csv").to_csv(FIG / "fewshot_ee03a.csv", index=False)
    print(json.dumps({"cal_rows": len(cal), "risk_rows": len(risk), "lead_rows": len(lead), "rep_rows": len(rows), "distances": cents}, indent=2))


if __name__ == "__main__":
    main()

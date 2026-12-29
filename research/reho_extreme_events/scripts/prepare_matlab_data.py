#!/usr/bin/env python3
"""Prepare frozen CSV inputs for the nine MATLAB figures (EE00/EE01 only)."""
from __future__ import annotations
import pathlib, json, sys
import numpy as np
import pandas as pd

sys.path.insert(0, str(pathlib.Path(__file__).resolve().parent))
import ee_common as ee

def es_curve(y, p):
    y = np.asarray(y, int); p = np.asarray(p, float)
    order = np.argsort(-p, kind="mergesort"); ys = y[order]; ps = p[order]
    tp = 0; fp = 0; total = int(ys.sum()); out = []
    for i in range(len(ys)):
        if i + 1 < len(ys) and ps[i + 1] == ps[i]: continue
        tp = int(ys[:i + 1].sum()); fp = (i + 1) - tp
        out.append({"precision": tp / (tp + fp), "recall": tp / total, "fpr": fp / max(len(ys) - total, 1)})
    out.append({"precision": 1.0, "recall": 1.0, "fpr": 1.0})
    out = pd.DataFrame(out).drop_duplicates(subset=["recall", "fpr"]).sort_values("recall")
    if len(out) > 150:
        out = out.iloc[np.linspace(0, len(out) - 1, 150).astype(int)]
    return out


def full_state(cfg, system, npz):
    sysc = cfg["systems"][system]; params = {k: float(v) for k, v in sysc["params"].items()}
    init = npz["sealed_ic"][0:1] if "sealed_ic" in npz else npz["reference_ic"][0:1]
    burn = int(sysc["burn_in_steps"]); n = int(sysc["n_obs"]); dt = float(sysc["dt"])
    x = init.copy(); t = 0.0; out = []
    for step in range(burn + n):
        x = ee.rk4_step(x, t, dt, system, params); t += dt
        if step >= burn:
            if system == "S01": out.append([x[0, 0], x[0, 1], x[0, 2], x[0, 2]])
            elif system == "S02": out.append([x[0, 0], x[0, 1], abs(x[0, 0]), abs(x[0, 0])])
            else: out.append([x[0, 0], x[0, 1], float(np.mean(x[0] ** 2)), float(np.mean(x[0] ** 2))])
    return np.asarray(out)


def main():
    cfg = ee.load_config(ee.ROOT / "configs/ee_v01.yaml"); root = ee.ROOT; res = root / cfg["paths"]["results"]
    data = root / cfg["paths"]["data"]; outdir = res / "matlab_data"; outdir.mkdir(exist_ok=True)
    thresholds = json.loads((data / "thresholds.json").read_text())
    base = pd.read_csv(res / "baselines_predictions.csv"); chron = pd.read_csv(res / "chronos_predictions_sealed.csv")
    h1 = json.loads((res / "h1_decision.json").read_text()); sel = json.loads((res / "baseline_selection.json").read_text())
    # Fig 1 phase space and typical series
    phase_rows = []; series_rows = []
    for s in ["S01", "S02", "S03"]:
        z = np.load(data / f"{s}.npz"); full = full_state(cfg, s, z)
        u = thresholds[s]["q99"]
        for i, row in enumerate(full):
            if i < 1500:
                phase_rows.append({"system": s, "i": i, "c1": row[0], "c2": row[1], "c3": row[2], "obs": row[3], "threshold": u, "extreme": int(row[3] > u)})
                series_rows.append({"system": s, "i": i, "t": i, "obs": row[3], "threshold": u, "extreme": int(row[3] > u)})
    pd.DataFrame(phase_rows).to_csv(outdir / "fig1_phase_space.csv", index=False)
    pd.DataFrame(series_rows).to_csv(outdir / "fig1_typical_series.csv", index=False)
    # Fig 2 event windows for S02 with model probabilities
    s2 = chron[chron.system == "S02"].copy(); bsel2 = h1["systems"]["S02"]["selected_baseline"]
    mb = base[(base.system == "S02") & (base.split == "SEALED")].rename(columns={bsel2: "selected_baseline"})
    s2 = s2.merge(mb[["trajectory", "start", "selected_baseline"]], on=["trajectory", "start"], how="left")
    events = s2[s2.label == 1].sort_values("C3_base_available_p", ascending=False).head(12)
    y2 = np.load(data / "S02.npz")["sealed_y"]
    rows = []
    for r in events.itertuples():
        fut = y2[int(r.trajectory), int(r.start):int(r.start) + 16]
        for j, val in enumerate(fut, 1):
            rows.append({"case_id": f"{int(r.trajectory)}_{int(r.start)}", "trajectory": int(r.trajectory), "start": int(r.start),
                         "h": j, "value": float(val), "threshold": thresholds["S02"]["q99"],
                         "chronos_p": float(r.C3_base_available_p), "baseline_p": float(r.selected_baseline)})
    pd.DataFrame(rows).to_csv(outdir / "fig2_event_windows.csv", index=False)
    # Fig 3 PR curves
    pr_rows = []
    for s in ["S01", "S02", "S03"]:
        best = h1["systems"][s]["selected_baseline"] if s in h1["systems"] else "B0"
        cb = chron[chron.system == s]; bb = base[(base.system == s) & (base.split == "SEALED")]
        for name, y, p in [(best, bb.label, bb[best]), ("C3_base_available", cb.label, cb.C3_base_available_p), ("B0", bb.label, bb.B0)]:
            pr = es_curve(y, p); pr["system"] = s; pr["model"] = name; pr_rows.extend(pr.to_dict("records"))
    pd.DataFrame(pr_rows).to_csv(outdir / "fig3_pr_curves.csv", index=False)
    # Fig 4 reliability and Brier skill
    rel_rows = []
    for s in ["S01", "S02", "S03"]:
        best = h1["systems"][s]["selected_baseline"] if s in h1["systems"] else "B0"
        cb = chron[chron.system == s]; bb = base[(base.system == s) & (base.split == "SEALED")]
        for name, y, p in [(best, bb.label.to_numpy(), bb[best].to_numpy()), ("C3_base_available", cb.label.to_numpy(), cb.C3_base_available_p.to_numpy())]:
            bins = np.linspace(0, 1, 11)
            for b in range(10):
                m = (p >= bins[b]) & (p < bins[b + 1] if b < 9 else p <= 1.0)
                if m.sum() == 0: continue
                rel_rows.append({"system": s, "model": name, "bin": f"{bins[b]:.1f}-{bins[b+1]:.1f}",
                                 "mean_pred": float(p[m].mean()), "observed": float(y[m].mean()), "count": int(m.sum())})
    pd.DataFrame(rel_rows).to_csv(outdir / "fig4_reliability.csv", index=False)
    bss_rows = []
    for s in ["S01", "S02", "S03"]:
        z = pd.read_csv(res / "evaluation_sealed_metrics.csv"); z = z[z.system == s].set_index("model")
        b0 = float(z.loc["B0", "brier"]); chron_b = float(z.loc["C3_base_available", "brier"])
        row = {"system": s, "chronos_brier": chron_b, "b0_brier": b0, "chronos_bss_vs_b0": 1 - chron_b / b0}
        if s in h1["systems"]:
            row["selected_baseline"] = h1["systems"][s]["selected_baseline"]; row["selected_brier"] = h1["systems"][s]["baseline_brier"]
            if "relative_brier_skill" in h1["systems"][s]:
                row["relative_skill"] = h1["systems"][s]["relative_brier_skill"]["point"]
                row["ci_low"] = h1["systems"][s]["relative_brier_skill"]["ci_low"]; row["ci_high"] = h1["systems"][s]["relative_brier_skill"]["ci_high"]
        bss_rows.append(row)
    pd.DataFrame(bss_rows).to_csv(outdir / "fig4_brier_skill.csv", index=False)
    # Fig 5 tail calibration data + summary
    tail_rows = []; tail_sum = []
    for s in ["S01", "S02", "S03"]:
        qd = np.load(res / f"chronos3_base_quantiles_{s}.npz"); levels = qd["levels"].tolist(); q = qd["quantiles"]
        cb = chron[chron.system == s].reset_index(drop=True); ymax = cb.future_max.to_numpy(float)
        i05 = levels.index(0.05); i95 = levels.index(0.95); i99 = levels.index(0.99)
        for j in range(len(cb)):
            tail_rows.append({"system": s, "future_max": float(ymax[j]), "q05": float(q[j, i05]), "q95": float(q[j, i95]), "q99": float(q[j, i99])})
        for nominal, idx in [(0.95, i95), (0.99, i99)]:
            cover = float(np.mean(ymax <= q[:, idx])); width = float(np.mean(q[:, idx] - q[:, i05]))
            tail_sum.append({"system": s, "nominal": nominal, "coverage": cover, "mean_width": width})
    pd.DataFrame(tail_rows).sample(n=min(900, len(tail_rows)), random_state=7).to_csv(outdir / "fig5_tail_scatter.csv", index=False)
    pd.DataFrame(tail_sum).to_csv(outdir / "fig5_tail_summary.csv", index=False)
    # Fig 6 HOLD design map
    rows = []
    for noise in [0.0, 0.1, 0.25, 0.5]:
        for h in [4, 16, 64]:
            rows.append({"noise": noise, "horizon": h, "status": "HOLD_EE05", "note": "not executed in EE00/EE01 first block"})
    pd.DataFrame(rows).to_csv(outdir / "fig6_noise_horizon.csv", index=False)
    # Fig 7 cross-system bars
    rows = []
    for s in ["S01", "S02", "S03"]:
        z = pd.read_csv(res / "evaluation_sealed_metrics.csv"); z = z[z.system == s].set_index("model")
        for model in ["B0", "B2", "B3", "C3_base_available"]:
            if model in z.index:
                rows.append({"system": s, "model": model, "brier": float(z.loc[model, "brier"]), "pr_auc": float(z.loc[model, "pr_auc"]),
                             "recall_fpr05": float(z.loc[model, "recall_at_fpr05"])})
    pd.DataFrame(rows).to_csv(outdir / "fig7_cross_system.csv", index=False)
    # Fig 8 risk-coverage
    rows = []
    for s in ["S01", "S02", "S03"]:
        cb = chron[chron.system == s]; best = h1["systems"][s]["selected_baseline"] if s in h1["systems"] else "B0"
        mb = base[(base.system == s) & (base.split == "SEALED")]
        for name, y, p in [(best, mb.label.to_numpy(), mb[best].to_numpy()), ("C3_base_available", cb.label.to_numpy(), cb.C3_base_available_p.to_numpy())]:
            conf = np.abs(p - 0.5)
            for th in np.quantile(conf, np.linspace(0, 0.95, 20)):
                m = conf >= th
                if m.sum() == 0: continue
                rows.append({"system": s, "model": name, "threshold": float(th), "coverage": float(m.mean()),
                             "risk_brier": float(np.mean((p[m] - y[m]) ** 2)), "n": int(m.sum()), "n_events": int(y[m].sum())})
    pd.DataFrame(rows).to_csv(outdir / "fig8_risk_coverage.csv", index=False)
    # Fig 9 representative correct/false-alarm/miss from S02
    y2 = np.load(data / "S02.npz")["sealed_y"]
    s2all = chron[chron.system == "S02"].copy()
    correct = s2all[s2all.label == 1].sort_values("C3_base_available_p", ascending=False).iloc[0]
    falsealarm = s2all[s2all.label == 0].sort_values("C3_base_available_p", ascending=False).iloc[0]
    miss = s2all[s2all.label == 1].sort_values("C3_base_available_p", ascending=True).iloc[0]
    rows = []
    for case, r in [("correct_warning", correct), ("false_alarm", falsealarm), ("miss", miss)]:
        fut = y2[int(r.trajectory), int(r.start):int(r.start) + 16]
        for j, val in enumerate(fut, 1):
            rows.append({"case_id": case, "trajectory": int(r.trajectory), "start": int(r.start), "h": j, "value": float(val),
                         "threshold": thresholds["S02"]["q99"], "probability": float(r.C3_base_available_p), "label": int(r.label)})
    pd.DataFrame(rows).to_csv(outdir / "fig9_examples.csv", index=False)
    print("matlab_data written", sorted(p.name for p in outdir.glob("*.csv")))


if __name__ == "__main__":
    main()

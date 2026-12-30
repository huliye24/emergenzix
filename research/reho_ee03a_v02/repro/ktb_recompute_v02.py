#!/usr/bin/env python3
"""Independent KTB recomputation of EE03-A v0.2 key labels, H1 metrics and H2 calibration contrasts."""
from __future__ import annotations
import json, pathlib, sys
import numpy as np
import pandas as pd
ROOT = pathlib.Path(__file__).resolve().parents[1]


def brier(y, p): return float(np.mean((np.asarray(p, float) - np.asarray(y, float)) ** 2))
def logloss(y, p):
    p = np.clip(np.asarray(p, float), 1e-12, 1 - 1e-12); y = np.asarray(y, float); return float(-np.mean(y * np.log(p) + (1 - y) * np.log(1 - p)))
def ap(y, p):
    y = np.asarray(y, int); p = np.asarray(p, float); o = np.argsort(-p, kind="mergesort"); ys = y[o]; ps = p[o]; total = int(ys.sum()); tp = fp = 0; out = 0.0; i = 0
    while i < len(ys):
        j = i
        while j + 1 < len(ys) and ps[j + 1] == ps[i]: j += 1
        t = int(ys[i:j + 1].sum()); n = j - i + 1; tp += t; fp += n - t; out += (tp / (tp + fp)) * (t / total); i = j + 1
    return float(out)


def main():
    data = ROOT / "data/frozen"; res = ROOT / "results"; th = json.loads((data / "thresholds.json").read_text())
    mismatches = {}; counts = {}
    for s in ["S01", "S02"]:
        d = np.load(data / f"{s}.npz"); clean = d["sealed_y"]; u = float(th[s]["q99"]); starts_all = np.arange(64, clean.shape[1] - 16 + 1, 16)
        pred = pd.read_csv(res / f"selection_ee03a_v02_{s}.csv")
        lab = []
        for r in pred.itertuples():
            fut = clean[int(r.trajectory), int(r.start):int(r.start) + 16]; lab.append(int(fut.max() > u))
        lab = np.asarray(lab); mismatches[s] = int(np.sum(lab != pred.label.to_numpy(int))); counts[s] = int(len(pred))
    s3 = np.load(data / "S03.npz"); u3 = float(th["S03"]["q99"]); pred3 = pd.read_csv(res / "predictions_ee03a_S03.csv")
    lab3 = np.asarray([int(s3["sealed_y"][int(r.trajectory), int(r.start):int(r.start) + 16].max() > u3) for r in pred3.itertuples()])
    mismatches["S03"] = int(np.sum(lab3 != pred3.label.to_numpy(int))); counts["S03"] = int(len(pred3))
    # independent H1 selection metric checks
    sm = pd.read_csv(res / "selection_metrics_ee03a_v02.csv"); recomputed = {}
    for s in ["S01", "S02"]:
        d = pd.read_csv(res / f"selection_ee03a_v02_{s}.csv"); y = d.label.to_numpy(int)
        for mode in ["V1", "V2", "V3", "V4", "V5"]:
            row = sm[(sm.system == s) & (sm.split == "sealed") & (sm.mode == mode)].iloc[0]
            p = d[mode + "_p"].to_numpy(float); a = p >= float(row.threshold); pos = int(y.sum()); neg = len(y) - pos
            vals = {"brier": brier(y, p), "log_loss": logloss(y, p), "missed": float(np.sum((~a) & (y == 1)) / pos),
                    "recall": float(np.sum(a & (y == 1)) / pos), "fpr": float(np.sum(a & (y == 0)) / neg)}
            errs = {k: abs(vals[k] - float(row[k])) for k in ["brier", "log_loss", "missed", "recall", "fpr"]}
            recomputed[f"{s}|{mode}"] = {"max_abs_error": max(errs.values()), "brier": vals["brier"], "missed": vals["missed"]}
    # H2 calibration checks
    cal = pd.read_csv(res / "calibration_predictions_1024_primary_ee03a_v02.csv"); cg = pd.read_csv(res / "calibration_groups_ee03a_v02.csv"); h2 = {}
    for src in ["S01", "S02"]:
        c1 = cal[(cal.source == src) & (cal.group == "C1")]; c4 = cal[(cal.source == src) & (cal.group == "C4")]; y = c1.label.to_numpy(int)
        b1, b4 = brier(y, c1.p_calibrated), brier(y, c4.p_calibrated); l1, l4 = logloss(y, c1.p_calibrated), logloss(y, c4.p_calibrated)
        h2[src] = {"brier_skill": 1 - b4 / b1, "logloss_skill": 1 - l4 / l1, "ap_C1": ap(y, c1.p_calibrated), "ap_C4": ap(y, c4.p_calibrated),
                   "brier_C1": b1, "brier_C4": b4, "logloss_C1": l1, "logloss_C4": l4}
    out = {"schema": "REHO-EE03A-V02-KTB-RECEIPT-v1", "host": "kairos-ktb-01", "status": "PASS" if all(v == 0 for v in mismatches.values()) else "FAIL",
           "label_rows": counts, "label_mismatches": mismatches, "h1_metric_checks": recomputed,
           "h1_max_abs_error": max(v["max_abs_error"] for v in recomputed.values()), "h2_calibration": h2,
           "note": "Independent KTB implementation; no GPU; v0.2 frozen artifacts only."}
    (ROOT / "repro/ktb_receipt.json").write_text(json.dumps(out, indent=2), encoding="utf-8")
    print(json.dumps({"status": out["status"], "mismatches": mismatches, "h1_max_abs_error": out["h1_max_abs_error"], "h2": h2}, indent=2))
    if out["status"] != "PASS": raise SystemExit(2)


if __name__ == "__main__": main()

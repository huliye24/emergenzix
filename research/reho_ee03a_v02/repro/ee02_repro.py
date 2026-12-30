#!/usr/bin/env python3
"""EE03-A0 independent CPU reproduction of EE02 primary metrics/labels from the Release ZIP."""
from __future__ import annotations
import io, json, pathlib, sys, zipfile, io as _io, time
import numpy as np
import pandas as pd
HERE = pathlib.Path(__file__).resolve(); REPRO = HERE.parent; ZIP = pathlib.Path(r"E:\emergenzix-reho-ee02\research\reho_extreme_events\ee02\REHO_EXTREME_EVENTS_EE02_v0.2.zip")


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
def recall_fpr(y, p, thr):
    y = np.asarray(y, int); al = np.asarray(p, float) >= thr; pos = int(y.sum())
    return (float(np.sum(al & (y == 1)) / pos) if pos else None, float(np.sum(al & (y == 0)) / max(len(y) - pos, 1)))


def main():
    t0 = time.time(); man = json.loads((REPRO / "ee02_manifest.json").read_text())
    assert man["status"] == "PASS"
    metrics = None; h = None; reports = {}
    with zipfile.ZipFile(ZIP) as z:
        names = set(z.namelist())
        if "ee02/results/metrics_ee02.csv" in names: metrics = pd.read_csv(z.open("ee02/results/metrics_ee02.csv"))
        if "ee02/results/h_decisions_ee02.json" in names: h = json.loads(z.read("ee02/results/h_decisions_ee02.json"))
        for s in ["S01", "S02", "S03"]:
            pred = pd.read_csv(z.open(f"ee02/results/predictions_ee02_{s}.csv"))
            se = pred[(pred.setting == "primary") & (pred.split == "sealed")].reset_index(drop=True)
            raw = np.load(io.BytesIO(z.read(f"ee02/data/frozen/{s}.npz")))
            y_raw = raw["sealed_y"]; th = json.loads(z.read("ee02/data/frozen/thresholds.json"))[s]; u = float(th["q99"])
            labels = np.asarray([int(np.max(y_raw[int(r.trajectory), int(r.start):int(r.start) + 16]) > u) for r in se.itertuples()])
            cur = np.asarray([float(y_raw[int(r.trajectory), int(r.start) - 1]) for r in se.itertuples()])
            assert np.array_equal(labels, se.label.to_numpy(int))
            assert np.allclose(cur, se.current.to_numpy(float))
            assert bool(np.all(cur <= u))
            rec = {"rows": int(len(se)), "events": int(labels.sum()), "coverage": 1.0, "metrics": {}}
            for arm in ["R1", "R3", "R4"]:
                col = f"{arm}_C1_S01" if s == "S03" else f"{arm}_C1"
                mq = metrics[(metrics.system == s) & (metrics.setting == "primary") & (metrics.arm == arm) & (metrics.calibration == "C1")]
                if s == "S03" and "source" in metrics.columns: mq = mq[mq.source == "S01"]
                row = mq.iloc[0]
                vals = {"brier": brier(labels, se[col]), "log_loss": logloss(labels, se[col]), "pr_auc": ap(labels, se[col])}
                rr, ff = recall_fpr(labels, se[col], float(row["threshold"]))
                vals.update({"recall": rr, "fpr": ff})
                errs = {k: abs(vals[k] - float(row[k])) for k in vals}
                assert max(errs.values()) < 1e-9, (s, arm, errs)
                rec["metrics"][arm] = {"recomputed": vals, "max_abs_error": max(errs.values())}
            reports[s] = rec
    rec = {"schema": "REHO-EE03A0-EE02-REPRO-v1", "created_utc": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()),
           "release_sha_verified": man["release_zip"]["match"], "zip_sha256": man["release_zip"]["sha256"],
           "labels_reconstructed": True, "primary_metrics": reports, "h_decisions_from_ee02": h,
           "tests_note": "EE02 tests run separately in the frozen EE02 worktree.", "wall_seconds": round(time.time() - t0, 3),
           "historical_gap": man["historical_gap"], "all_primary_metric_checks_pass": True,
           "note": "Independent CPU implementation; EE02 GPU inference not rerun (no approved new GPU window); EE02 A0 checks release/model/code hashes and primary metrics."}
    (REPRO / "ee02_repro.json").write_text(json.dumps(rec, indent=2), encoding="utf-8")
    print(json.dumps({"all_pass": True, "rows": {s: reports[s]["rows"] for s in reports}, "wall_s": rec["wall_seconds"]}, indent=2))


if __name__ == "__main__":
    main()

#!/usr/bin/env python3
"""EE02-0 independent Chronos-3-base inference recomputation on all 38,021 EE01 contexts."""
from __future__ import annotations
import argparse, csv, json, pathlib, sys, time, hashlib
import numpy as np

HERE = pathlib.Path(__file__).resolve(); PROJECT = HERE.parents[2]; OUT = HERE.parent
LEVELS = [0.01, 0.05, 0.10, 0.25, 0.50, 0.75, 0.90, 0.95, 0.99, 0.995, 0.999]


def qprob(qvals, u):
    q = np.asarray(qvals, float); lv = np.asarray(LEVELS, float)
    order = np.argsort(q); q = q[order]; lv = lv[order]; q = np.maximum.accumulate(q)
    if u <= q[0]: return 1 - lv[0] / 2, 1 - lv[0], 1.0, "below_qmin"
    if u >= q[-1]: return (1 - lv[-1]) / 2, 0.0, 1 - lv[-1], "above_qmax"
    j = max(0, min(int(np.searchsorted(q, u, side="right") - 1), len(q) - 2))
    f = lv[j] if q[j + 1] == q[j] else lv[j] + (lv[j + 1] - lv[j]) * (u - q[j]) / (q[j + 1] - q[j])
    return 1 - f, 1 - f, 1 - f, "interpolated"


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--max-origins", type=int, default=0)
    args = ap.parse_args()
    t0 = time.time()
    import torch
    from chronos import Chronos3Pipeline
    cache = pathlib.Path("/home/ubuntu/emergenzix-chronos-v3/hf-cache")
    snap = cache / "hub/models--amazon--chronos-3-base/snapshots/b65dbfd2bd25406babf520e5da5a13a5e94beca2"
    w = snap / "model.safetensors"; c = snap / "config.json"
    info = {"model_id": "amazon/chronos-3-base", "snapshot": snap.name, "torch": torch.__version__,
            "cuda_device": torch.cuda.get_device_name(0), "config_sha256": hashlib.sha256(c.read_bytes()).hexdigest(),
            "weights_sha256": hashlib.sha256(w.read_bytes()).hexdigest(), "weights_bytes": w.stat().st_size,
            "cuda_available": torch.cuda.is_available()}
    pipe = Chronos3Pipeline.from_pretrained(info["model_id"], device_map="cuda")
    thresholds = json.loads((PROJECT / "data/frozen/thresholds.json").read_text())
    results = []; per_system = {}
    for s in ["S01", "S02", "S03"]:
        d = np.load(PROJECT / f"data/frozen/contexts_{s}_sealed.npz")
        ctx = d["contexts"].astype("float32"); n0 = len(ctx)
        if args.max_origins: ctx = ctx[:args.max_origins]; n = len(ctx)
        else: n = n0
        u = float(thresholds[s]["q99"]); p = np.empty(n); lo = np.empty(n); hi = np.empty(n); status = []
        t_sys = time.time()
        for start in range(0, n, 64):
            x = ctx[start:start + 64][:, None, :]
            qs, _ = pipe.predict_quantiles(x, prediction_length=16, quantile_levels=LEVELS, aggregation="max",
                                           batch_size=len(x), context_length=256, cross_learning=False)
            if len(qs) != len(x): raise RuntimeError(f"unexpected qs length {len(qs)} vs {len(x)}")
            for i in range(len(x)):
                arr = qs[i].detach().cpu().numpy().reshape(-1)
                if arr.size != len(LEVELS): raise RuntimeError(f"unexpected quantile size {arr.size}")
                pp, ll, hh, st = qprob(arr, u)
                p[start + i] = pp; lo[start + i] = ll; hi[start + i] = hh; status.append(st)
        for j in range(n):
            results.append({"system": s, "trajectory": int(d["trajectory"][j]), "start": int(d["start"][j]),
                            "label": int(d["label"][j]), "repro_p": float(p[j]), "repro_lower": float(lo[j]),
                            "repro_upper": float(hi[j]), "repro_bound_status": status[j], "threshold_u99": u})
        per_system[s] = {"n": int(n), "source_rows": int(n0), "wall_seconds": round(time.time() - t_sys, 3)}
        print(s, per_system[s], flush=True)
    # compare against original
    import pandas as pd
    old = pd.read_csv(PROJECT / "results/chronos_predictions_sealed.csv")
    new = pd.DataFrame(results)
    m = new.merge(old[["system", "trajectory", "start", "label", "C3_base_available_p", "C3_base_available_lower", "C3_base_available_upper", "bound_status"]],
                  on=["system", "trajectory", "start", "label"], how="inner")
    for s in ["S01", "S02", "S03"]:
        z = m[m.system == s]
        diff = np.abs(z.repro_p.to_numpy(float) - z.C3_base_available_p.to_numpy(float))
        diff_lo = np.abs(z.repro_lower.to_numpy(float) - z.C3_base_available_lower.to_numpy(float))
        diff_hi = np.abs(z.repro_upper.to_numpy(float) - z.C3_base_available_upper.to_numpy(float))
        agree = float(np.mean(z.repro_bound_status.to_numpy() == z.bound_status.to_numpy()))
        per_system[s].update({"matched_rows": int(len(z)), "max_abs_p": float(diff.max()) if len(diff) else None,
                              "mean_abs_p": float(diff.mean()) if len(diff) else None, "max_abs_lower": float(diff_lo.max()) if len(diff_lo) else None,
                              "max_abs_upper": float(diff_hi.max()) if len(diff_hi) else None, "bound_status_agreement": agree,
                              "coverage_fraction": float(len(z) / max(len(new[new.system == s]), 1))})
    new.to_csv(OUT / "repro_chronos_predictions.csv", index=False)
    rec = {"schema": "REHO-EE02-0-INDEPENDENT-INFERENCE-v1", "created_utc": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()),
           "info": info, "levels": LEVELS, "batch_size": 64, "context_length": 256, "prediction_length": 16,
           "aggregation": "max", "cross_learning": False, "rows": len(new), "per_system": per_system,
           "wall_seconds": round(time.time() - t0, 3), "max_origins_arg": args.max_origins,
           "tolerance": {"mean_abs_p": 1e-6, "bound_status_agreement": 0.999},
           "all_within_tolerance": all(v.get("mean_abs_p", 1) <= 1e-6 and v.get("bound_status_agreement", 0) >= 0.999 for v in per_system.values())}
    (OUT / "repro_inference.json").write_text(json.dumps(rec, indent=2), encoding="utf-8")
    print(json.dumps({"all_within_tolerance": rec["all_within_tolerance"], "rows": len(new), "wall_s": rec["wall_seconds"],
                      "per_system": per_system}, indent=2))


if __name__ == "__main__":
    main()

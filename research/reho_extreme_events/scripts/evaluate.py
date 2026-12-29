#!/usr/bin/env python3
"""EE01 evaluation: baselines + available Chronos-3-base, H1/HOLDs, bootstrap."""
from __future__ import annotations
import argparse, json, pathlib, sys, time
import numpy as np
import pandas as pd

sys.path.insert(0, str(pathlib.Path(__file__).resolve().parent))
import ee_common as ee


def brier_vec(y, p): return np.mean((np.asarray(p, float) - np.asarray(y, float)) ** 2)
def logloss_vec(y, p):
    p = np.clip(np.asarray(p, float), 1e-12, 1 - 1e-12); y = np.asarray(y, float)
    return float(-np.mean(y * np.log(p) + (1 - y) * np.log(1 - p)))
def pr_auc_vec(y, p): return ee.pr_auc(y, p)
def recall_vec(y, p, budget=0.05): return ee.recall_at_fpr(y, p, budget)


def bootstrap_relative_skill(df, model_col, ref_col, seed, n_boot=1000, budget=0.05):
    """Trajectory-cluster paired bootstrap for relative Brier skill 1-BS_model/BS_ref."""
    traj = df["trajectory"].to_numpy()
    uniq = np.unique(traj)
    y = df["label"].to_numpy(float)
    pm = df[model_col].to_numpy(float); pr = df[ref_col].to_numpy(float)
    rng = np.random.default_rng(seed)
    out = []
    for _ in range(n_boot):
        pick = rng.choice(uniq, size=len(uniq), replace=True)
        idx = np.concatenate([np.flatnonzero(traj == t) for t in pick])
        bm = brier_vec(y[idx], pm[idx]); br = brier_vec(y[idx], pr[idx])
        out.append(1.0 - bm / br if br > 0 else np.nan)
    point = 1.0 - brier_vec(y, pm) / brier_vec(y, pr) if brier_vec(y, pr) > 0 else np.nan
    return {"point": float(point), "ci_low": float(np.nanquantile(out, 0.025)), "ci_high": float(np.nanquantile(out, 0.975)),
            "n_boot": n_boot, "trajectory_clusters": int(len(uniq))}


def main():
    ap = argparse.ArgumentParser(description="EE01 evaluate frozen sealed predictions")
    ap.add_argument("--config", required=True)
    ap.add_argument("--split", default="sealed", choices=["sealed", "valid"])
    args = ap.parse_args()
    cfg = ee.load_config(args.config); root = ee.ROOT; res = root / cfg["paths"]["results"]; data = root / cfg["paths"]["data"]
    u = json.loads((data / "thresholds.json").read_text())
    base = pd.read_csv(res / "baselines_predictions.csv")
    sel = json.loads((res / "baseline_selection.json").read_text())
    chron_path = res / "chronos_predictions_sealed.csv"
    chron = pd.read_csv(chron_path) if chron_path.exists() else None
    metrics_rows = []
    # baselines metrics
    for system in ["S01", "S02", "S03"]:
        for split, sname in [("VALID", "valid"), ("SEALED", "sealed")]:
            if split.lower() != args.split:
                continue
            d = base[(base.system == system) & (base.split == split)]
            if len(d) == 0:
                continue
            for model in ["B0", "B1", "B2", "B3"]:
                p = d[model].to_numpy(float); y = d.label.to_numpy(int); traj = d.trajectory.to_numpy()
                row = {"system": system, "split": split, "model": model, "n": int(len(d)), "events": int(y.sum()),
                       "base_rate": float(y.mean()), "brier": float(brier_vec(y, p)), "log_loss": logloss_vec(y, p),
                       "pr_auc": pr_auc_vec(y, p), "recall_at_fpr05": recall_vec(y, p, 0.05),
                       "bss_vs_b0": float(1.0 - brier_vec(y, p) / brier_vec(y, d["B0"].to_numpy(float))) if brier_vec(y, d["B0"].to_numpy(float)) > 0 else None,
                       "trajectory_clusters": int(len(np.unique(traj))),
                       "coverage_complete": True}
                metrics_rows.append(row)
        # validation baseline selection metrics even when sealed requested? write separately below
    # validation metrics for baseline selection report
    val_rows = []
    for system in ["S01", "S02"]:
        d = base[(base.system == system) & (base.split == "VALID")]
        for model in ["B0", "B1", "B2", "B3"]:
            p = d[model].to_numpy(float); y = d.label.to_numpy(int)
            val_rows.append({"system": system, "split": "VALID", "model": model, "n": len(d), "events": int(y.sum()),
                             "brier": float(brier_vec(y, p)), "log_loss": logloss_vec(y, p), "pr_auc": pr_auc_vec(y, p),
                             "recall_at_fpr05": recall_vec(y, p, 0.05)})
    # Chronos + matched baseline for H1
    h1 = {"schema": "REHO-EXTREME-EVENTS-H1-v1", "requested_exact_models": {"C0_chronos2": "HOLD", "C3_mini": "HOLD", "C1_finetune": "HOLD", "C2_frozen_head": "HOLD"},
          "available_chronos": "C3_base_available (amazon/chronos-3-base, zero-shot, max aggregation)", "systems": {}}
    if args.split == "sealed" and chron is not None:
        for system in ["S01", "S02", "S03"]:
            cb = chron[chron.system == system]
            bsel = sel["selection"][system]["strongest_traditional_baseline"] if system != "S03" else "B0"
            mb = base[(base.system == system) & (base.split == "SEALED")][["trajectory", "start", "label", "current", "future_max", bsel]].copy()
            mb = mb.rename(columns={bsel: "selected_baseline"})
            merged = cb.merge(mb, on=["trajectory", "start", "label", "current", "future_max"], how="inner")
            paired = len(merged) == len(cb) == len(mb)
            y = merged.label.to_numpy(int); pc = merged.C3_base_available_p.to_numpy(float); pb = merged.selected_baseline.to_numpy(float)
            row = {"system": system, "split": "SEALED", "model": "C3_base_available", "n": int(len(merged)), "events": int(y.sum()),
                   "base_rate": float(y.mean()), "brier": float(brier_vec(y, pc)), "log_loss": logloss_vec(y, pc),
                   "pr_auc": pr_auc_vec(y, pc), "recall_at_fpr05": recall_vec(y, pc, 0.05),
                   "bss_vs_b0": float(1.0 - brier_vec(y, pc) / brier_vec(y, base[(base.system == system) & (base.split == "SEALED")].B0.to_numpy(float))) if brier_vec(y, base[(base.system == system) & (base.split == "SEALED")].B0.to_numpy(float)) > 0 else None,
                   "trajectory_clusters": int(merged.trajectory.nunique()), "coverage_complete": bool(paired),
                   "selected_baseline": bsel, "bounds_below_qmin": int((cb.bound_status == "below_qmin").sum()),
                   "bounds_above_qmax": int((cb.bound_status == "above_qmax").sum()),
                   "bounds_interpolated": int((cb.bound_status == "interpolated").sum())}
            # tail pinball and 90% interval coverage of future max from saved quantile files if present
            qp = res / f"chronos3_base_quantiles_{system}.npz"
            if qp.exists():
                qd = np.load(qp); levels = qd["levels"].tolist(); q = qd["quantiles"]
                i95 = levels.index(0.95); i99 = levels.index(0.99); i05 = levels.index(0.05)
                # align saved quantile rows to merged by trajectory/start if needed (same order as chron rows)
                if len(q) == len(cb):
                    ymax = cb.future_max.to_numpy(float)
                    row["pinball_q95"] = float(np.mean(np.maximum(0.95 * (ymax - q[:, i95]), -0.05 * (ymax - q[:, i95]))))
                    row["pinball_q99"] = float(np.mean(np.maximum(0.99 * (ymax - q[:, i99]), -0.01 * (ymax - q[:, i99]))))
                    row["future_max_interval90_coverage"] = float(np.mean((ymax >= q[:, i05]) & (ymax <= q[:, i95])))
                    row["future_max_interval90_width"] = float(np.mean(q[:, i95] - q[:, i05]))
            metrics_rows.append(row)
            # bootstrap relative Brier skill vs selected baseline
            if system in ("S01", "S02"):
                boot = bootstrap_relative_skill(merged, "C3_base_available_p", "selected_baseline", int(cfg["evaluation"]["bootstrap_seed"]), int(cfg["evaluation"]["bootstrap_resamples"]), 0.05)
                h1["systems"][system] = {"n": int(len(merged)), "events": int(y.sum()), "selected_baseline": bsel,
                                         "chronos_brier": float(brier_vec(y, pc)), "baseline_brier": float(brier_vec(y, pb)),
                                         "relative_brier_skill": boot, "h1_supported_for_system": bool(boot["point"] >= 0.05 and boot["ci_low"] > 0),
                                         "paired_coverage": bool(paired)}
            else:
                h1["systems"][system] = {"n": int(len(merged)), "events": int(y.sum()), "selected_baseline": bsel,
                                         "chronos_brier": float(brier_vec(y, pc)), "baseline_brier": float(brier_vec(y, pb)),
                                         "note": "S03 exploratory zero-shot; no validation-selected baseline; H3 HOLD; B0 is descriptive reference", "paired_coverage": bool(paired)}
        h1["H1_supported_available_chronos"] = bool(all(h1["systems"][s]["h1_supported_for_system"] for s in ["S01", "S02"]))
        h1["H1_exact_requested_chronos3_mini"] = "HOLD"
        h1["note"] = "H1 is reported for the available official Chronos-3-base checkpoint. Exact requested chronos-3-mini and Chronos-2 are HOLD; H2/H3 are HOLD."
    else:
        h1["H1_supported_available_chronos"] = None
        h1["note"] = "Chronos predictions not present or split != sealed; H1 not evaluated in this call."
    # write tables
    pd.DataFrame(metrics_rows).to_csv(res / "evaluation_sealed_metrics.csv" if args.split == "sealed" else res / "evaluation_valid_metrics.csv", index=False)
    pd.DataFrame(val_rows).to_csv(res / "evaluation_valid_baseline_metrics.csv", index=False)
    h1_name = "h1_decision.json" if args.split == "sealed" else "h1_decision_valid.json"
    ee.write_json(res / h1_name, h1)
    ee.write_json(res / f"evaluation_{args.split}_receipt.json", {"utc": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()),
                                                    "split": args.split, "rows_metrics": len(metrics_rows),
                                                    "H1_available": h1["H1_supported_available_chronos"],
                                                    "H2": "HOLD", "H3": "HOLD",
                                                    "note": "No Chronos-2/Chronos-3-mini/fine-tune results; C3-base is an available Chronos-3 checkpoint, not the requested mini."})
    print(json.dumps({"split": args.split, "metrics_rows": len(metrics_rows), "H1": h1["H1_supported_available_chronos"],
                      "systems": h1["systems"]}, indent=2))


if __name__ == "__main__":
    main()

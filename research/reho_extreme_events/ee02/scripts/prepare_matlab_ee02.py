#!/usr/bin/env python3
"""Prepare frozen CSV inputs for eight EE02 MATLAB figures."""
from __future__ import annotations
import json, pathlib, sys
import numpy as np
import pandas as pd
HERE = pathlib.Path(__file__).resolve(); EE02 = HERE.parents[1]
sys.path.insert(0, str(HERE)); import ee02_common as ee


def main():
    cfg = ee.load_config(EE02 / "configs/ee02_v01.yaml"); data = EE02 / cfg["paths"]["data"]; res = EE02 / cfg["paths"]["results"]; out = res / "matlab_data"; out.mkdir(exist_ok=True)
    thresholds = json.loads((data / "thresholds.json").read_text())
    met = pd.read_csv(res / "metrics_ee02.csv"); rel = pd.read_csv(res / "reliability_ee02.csv")
    risk = pd.read_csv(res / "risk_coverage_ee02.csv"); lead = pd.read_csv(res / "lead_time_ee02.csv")
    # Fig1 delay phase space + typical series (observed only; no hidden state)
    ph = []; se = []
    for s in ["S01", "S02", "S03"]:
        y = np.load(data / f"{s}.npz")["sealed_y"][0]; u = thresholds[s]["q99"]
        for t in range(4, 1504):
            ph.append({"system": s, "t": t, "c1": float(y[t]), "c2": float(y[t - 4]), "obs": float(y[t]), "threshold": u, "extreme": int(y[t] > u)})
        for t in range(1504):
            se.append({"system": s, "t": t, "obs": float(y[t]), "threshold": u, "extreme": int(y[t] > u)})
    pd.DataFrame(ph).to_csv(out / "fig1_phase.csv", index=False); pd.DataFrame(se).to_csv(out / "fig1_series.csv", index=False)
    # Fig2 discrimination at C1, primary sealed
    z = met[(met.setting == "primary") & (met.calibration == "C1") & (met.system.isin(["S01", "S02"]))]
    z[z.arm.isin(["R0", "R1", "R2", "R3", "R4"])][["system", "arm", "pr_auc", "recall", "fpr", "process_recall"]].to_csv(out / "fig2_discrimination.csv", index=False)
    # Fig3 Brier and log loss all arms/calibrations primary
    z = met[(met.setting == "primary") & (met.system.isin(["S01", "S02"]))]
    z[["system", "arm", "calibration", "brier", "log_loss", "pr_auc", "recall", "fpr"]].to_csv(out / "fig3_brier_logloss.csv", index=False)
    # Fig4 reliability before/after for R1/R3
    z = rel[(rel.setting == "primary") & (rel.system.isin(["S01", "S02"])) & (rel.arm.isin(["R1", "R3"]))]
    z[["system", "arm", "cal", "bin", "count", "mean_pred", "observed"]].to_csv(out / "fig4_reliability.csv", index=False)
    # Fig5 window x representation heatmap (C1)
    z = met[(met.setting.isin(["L32", "primary", "L128"])) & (met.calibration == "C1") & (met.system.isin(["S01", "S02"])) & (met.arm.isin(["R0", "R1", "R2", "R3", "R4"]))]
    z[["system", "setting", "arm", "brier", "log_loss", "pr_auc"]].to_csv(out / "fig5_window_heatmap.csv", index=False)
    # Fig6 noise/mechanism boundary (C1, R1/R3)
    z = met[(met.setting.isin(["primary", "noise025", "noise050", "mech_mild", "mech_severe"])) & (met.calibration == "C1") & (met.system.isin(["S01", "S02"])) & (met.arm.isin(["R1", "R3"]))]
    z[["system", "setting", "arm", "brier", "log_loss", "pr_auc", "recall", "fpr"]].to_csv(out / "fig6_shift.csv", index=False)
    # Fig7 risk-coverage and lead time (primary, C1, R1/R3)
    z = risk[(risk.setting == "primary") & (risk.system.isin(["S01", "S02"])) & (risk.calibration == "C1") & (risk.arm.isin(["R1", "R3"]))]
    z.to_csv(out / "fig7_risk_coverage.csv", index=False)
    z = lead[(lead.calibration == "C1") & (lead.arm.isin(["R1", "R3"]))]
    z.to_csv(out / "fig7_lead_time.csv", index=False)
    # Fig8 cross-system transfer (S03, C1, all arms/sources)
    z = met[(met.system == "S03") & (met.calibration == "C1")]
    z[["source", "arm", "brier", "log_loss", "pr_auc", "recall", "fpr"]].to_csv(out / "fig8_transfer.csv", index=False)
    print("matlab_ee02_data", sorted(p.name for p in out.glob("*.csv")))


if __name__ == "__main__":
    main()

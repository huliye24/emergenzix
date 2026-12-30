#!/usr/bin/env python3
"""EE03-A v0.2 decisions: causal H1 selection, prior-corrected H2 calibration, H3 replication."""
from __future__ import annotations
import json, pathlib, sys
import numpy as np
import pandas as pd
HERE = pathlib.Path(__file__).resolve().parent; ROOT = HERE.parent; sys.path.insert(0, str(HERE)); import v02_core as c
OUT = ROOT / "results"


def boot_metric(y, p_fixed, p_ref, traj, kind, seed=20270402, nboot=2000):
    y = np.asarray(y, float); a = np.asarray(p_fixed, float); b = np.asarray(p_ref, float); tr = np.asarray(traj)
    def loss(p):
        p = np.clip(p, 1e-12, 1 - 1e-12)
        return (p - y) ** 2 if kind == "brier" else -(y * np.log(p) + (1 - y) * np.log(1 - p))
    la, lb = loss(a), loss(b); u = np.unique(tr); sa = np.empty(len(u)); sb = np.empty(len(u)); nn = np.empty(len(u))
    for i, t in enumerate(u):
        m = tr == t; nn[i] = m.sum(); sa[i] = la[m].sum(); sb[i] = lb[m].sum()
    rng = np.random.default_rng(seed); bs = np.empty(nboot)
    for k in range(nboot):
        q = rng.integers(0, len(u), len(u)); bs[k] = 1 - sa[q].sum() / nn[q].sum() / (sb[q].sum() / nn[q].sum())
    return {"point": float(1 - sa.sum() / sb.sum()), "ci_low": float(np.quantile(bs, .025)), "ci_high": float(np.quantile(bs, .975))}


def ap(y, p):
    y = np.asarray(y, int); p = np.asarray(p, float); o = np.argsort(-p, kind="mergesort"); ys = y[o]; ps = p[o]
    total = int(ys.sum()); tp = fp = 0; out = 0.0; i = 0
    while i < len(ys):
        j = i
        while j + 1 < len(ys) and ps[j + 1] == ps[i]: j += 1
        t = int(ys[i:j + 1].sum()); n = j - i + 1; tp += t; fp += n - t; out += (tp / (tp + fp)) * (t / total); i = j + 1
    return float(out)


def main():
    sel = pd.read_csv(OUT / "selection_metrics_ee03a_v02.csv")
    cal = pd.read_csv(OUT / "calibration_groups_ee03a_v02.csv")
    prim = pd.read_csv(OUT / "calibration_predictions_1024_primary_ee03a_v02.csv")
    decisions = {"schema": "REHO-EE03A-V02-DECISIONS-v1", "bootstrap_resamples": 2000, "bootstrap_seed": 20270402,
                 "hold": {"R2": "HOLD", "R3": "HOLD", "R5_chronos": "HOLD", "note": "CPU-only; no new GPU window; no preemption"}}
    # H1 per system
    h1 = {}
    for s in ["S01", "S02"]:
        d = pd.read_csv(OUT / f"selection_ee03a_v02_{s}.csv"); y = d.label.to_numpy(int); traj = d.trajectory.to_numpy(int)
        m = sel[(sel.system == s) & (sel.split == "sealed")].set_index("mode"); v4 = m.loc["V4"]
        comp = {}
        for ref in ["V2", "V3", "V5"]:
            b4 = boot_metric(y, d.V4_p, d[f"{ref}_p"], traj, "brier")
            l4 = boot_metric(y, d.V4_p, d[f"{ref}_p"], traj, "log_loss")
            missed_better = float(v4.missed) < float(m.loc[ref].missed)
            brier_guard = float(v4.brier) <= 1.05 * float(m.loc[ref].brier)
            logloss_guard = float(v4.log_loss) <= 1.05 * float(m.loc[ref].log_loss)
            comp[ref] = {"missed_V4": float(v4.missed), "missed_ref": float(m.loc[ref].missed), "missed_better": missed_better,
                         "brier_V4": float(v4.brier), "brier_ref": float(m.loc[ref].brier), "brier_guard": bool(brier_guard),
                         "logloss_V4": float(v4.log_loss), "logloss_ref": float(m.loc[ref].log_loss), "logloss_guard": bool(logloss_guard),
                         "brier_boot": b4, "logloss_boot": l4,
                         "pass": bool(missed_better and brier_guard and logloss_guard)}
        h1[s] = {"comparators": comp, "V4_review_fraction": float(v4.review_fraction), "V4_review_count": int(v4.review_count),
                 "pass": bool(all(x["pass"] for x in comp.values()))}
    decisions["H1"] = {"systems": h1, "supported": bool(h1["S01"]["pass"] and h1["S02"]["pass"]),
                       "decision": "SUPPORTED" if (h1["S01"]["pass"] and h1["S02"]["pass"]) else "NOT SUPPORTED",
                       "rule": "V4 missed < V2,V3,V5; full Brier and LogLoss no worse than 1.05x each comparator"}
    # H2 per source at 1024 primary seed; four-seed mean direction
    h2 = {}
    for src in ["S01", "S02"]:
        c1 = prim[(prim.source == src) & (prim.seed == 20270415) & (prim.group == "C1")].reset_index(drop=True)
        c4 = prim[(prim.source == src) & (prim.seed == 20270415) & (prim.group == "C4")].reset_index(drop=True)
        seal = pd.read_csv(OUT / "predictions_ee03a_S03.csv")
        y = c1.label.to_numpy(int); traj = seal.trajectory.to_numpy(int)
        b4 = boot_metric(y, c4.p_calibrated.to_numpy(float), c1.p_calibrated.to_numpy(float), traj, "brier")
        l4 = boot_metric(y, c4.p_calibrated.to_numpy(float), c1.p_calibrated.to_numpy(float), traj, "log_loss")
        cm = cal[(cal.source == src) & (cal.labels == 1024) & (cal.seed == 20270415)].set_index("group")
        ap1, ap4 = ap(y, c1.p_calibrated.to_numpy(float)), ap(y, c4.p_calibrated.to_numpy(float))
        rec1, rec4 = float(cm.loc["C1"].recall), float(cm.loc["C4"].recall)
        # four-seed mean improvement
        means = {}
        for grp in ["C1", "C4"]:
            q = cal[(cal.source == src) & (cal.labels == 1024) & (cal.status == "OK") & (cal.group == grp)]
            means[grp] = {"brier": float(q.brier.mean()), "log_loss": float(q.log_loss.mean())}
        mean_brier_imp = 1 - means["C4"]["brier"] / means["C1"]["brier"]; mean_ll_imp = 1 - means["C4"]["log_loss"] / means["C1"]["log_loss"]
        rec = {"brier_imp": b4["point"], "log_loss_imp": l4["point"], "brier_boot": b4, "log_loss_boot": l4,
               "ap_C1": ap1, "ap_C4": ap4, "recall_C1": rec1, "recall_C4": rec4,
               "ap_guard": bool(ap4 >= ap1 - 0.02), "recall_guard": bool(rec4 >= rec1 - 0.02),
               "mean_brier_imp_4seeds": float(mean_brier_imp), "mean_logloss_imp_4seeds": float(mean_ll_imp),
               "four_seed_means": means}
        rec["pass"] = bool(b4["point"] >= .05 and l4["point"] >= .05 and b4["ci_low"] > 0 and l4["ci_low"] > 0
                           and rec["ap_guard"] and rec["recall_guard"] and mean_brier_imp > 0 and mean_ll_imp > 0)
        h2[src] = rec
    decisions["H2"] = {"sources": h2, "supported": bool(h2["S01"]["pass"] and h2["S02"]["pass"]),
                       "decision": "SUPPORTED" if (h2["S01"]["pass"] and h2["S02"]["pass"]) else "NOT SUPPORTED",
                       "rule": "C4 vs C1 at 1024 labels, primary seed 20270415: Brier and LogLoss relative improvement >=5% with CI lower>0, AP/recall no worse by >0.02; four-seed mean direction positive; both sources required"}
    decisions["H3"] = {"supported": bool(decisions["H1"]["supported"] and decisions["H2"]["supported"]),
                       "decision": "SUPPORTED" if (decisions["H1"]["supported"] and decisions["H2"]["supported"]) else "NOT SUPPORTED",
                       "rule": "H1 selection holds in both S01/S02 AND H2 prior correction holds on S03 target (both sources)"}
    (OUT / "h_decisions_ee03a_v02.json").write_text(json.dumps(decisions, indent=2), encoding="utf-8")
    print(json.dumps({"H1": decisions["H1"]["decision"], "H2": decisions["H2"]["decision"], "H3": decisions["H3"]["decision"],
                      "H1_systems": {s: {r: {k: v[k] for k in ["missed_V4", "missed_ref", "brier_guard", "logloss_guard", "pass"]} for r, v in h1[s]["comparators"].items()} for s in h1},
                      "H2_sources": {s: {k: h2[s][k] for k in ["brier_imp", "log_loss_imp", "ap_C1", "ap_C4", "recall_C1", "recall_C4", "pass"]} for s in h2}}, indent=2))


if __name__ == "__main__": main()

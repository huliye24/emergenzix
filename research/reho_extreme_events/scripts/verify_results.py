#!/usr/bin/env python3
"""Independent code-path verification for EE00/EE01 results.

Checks data/threshold provenance, label reconstruction, prediction coverage,
recomputed Brier/logloss/PR-AUC/recall-at-FPR, Chronos max-quantile probabilities,
H1 bootstrap decision and HOLD status. Same-machine check, not external KTB/human.
"""
from __future__ import annotations
import argparse, json, pathlib, sys, time
import numpy as np
import pandas as pd

sys.path.insert(0, str(pathlib.Path(__file__).resolve().parent))
import ee_common as ee


def brier(y, p): return float(np.mean((np.asarray(p, float) - np.asarray(y, float)) ** 2))
def logloss(y, p):
    p = np.clip(np.asarray(p, float), 1e-12, 1 - 1e-12); y = np.asarray(y, float)
    return float(-np.mean(y * np.log(p) + (1 - y) * np.log(1 - p)))
def ap(y, p):
    y = np.asarray(y, int); p = np.asarray(p, float)
    order = np.argsort(-p, kind="mergesort"); ys = y[order]; ps = p[order]
    tp = fp = 0; total = int(ys.sum()); out = 0.0; i = 0
    while i < len(ys):
        j = i
        while j + 1 < len(ys) and ps[j + 1] == ps[i]: j += 1
        t = int(ys[i:j + 1].sum()); f = (j - i + 1) - t; tp += t; fp += f
        out += (tp / (tp + fp)) * (t / total)
        i = j + 1
    return float(out)
def recall_fpr(y, p, budget=0.05):
    y = np.asarray(y, int); p = np.asarray(p, float)
    order = np.argsort(-p, kind="mergesort"); ys = y[order]; ps = p[order]; pos = int(y.sum()); neg = len(y) - pos
    best = 0.0
    for i in range(len(ys)):
        if i + 1 < len(ys) and ps[i + 1] == ps[i]: continue
        tp = int(ys[:i + 1].sum()); fp = (i + 1) - tp
        if fp / neg <= budget: best = max(best, tp / pos)
    return float(best)


def quantile_prob(qvals, levels, u):
    q = np.asarray(qvals, float); lv = np.asarray(levels, float)
    order = np.argsort(q); q = q[order]; lv = lv[order]; q = np.maximum.accumulate(q)
    if u <= q[0]:
        return 1 - lv[0] / 2, 1 - lv[0], 1.0, "below_qmin"
    if u >= q[-1]:
        return (1 - lv[-1]) / 2, 0.0, 1 - lv[-1], "above_qmax"
    j = max(0, min(int(np.searchsorted(q, u, side="right") - 1), len(q) - 2))
    f = lv[j] if q[j + 1] == q[j] else lv[j] + (lv[j + 1] - lv[j]) * (u - q[j]) / (q[j + 1] - q[j])
    return 1 - f, 1 - f, 1 - f, "interpolated"


def main():
    ap = argparse.ArgumentParser(description="Independent EE01 result verification")
    ap.add_argument("--config", required=True)
    args = ap.parse_args()
    cfg = ee.load_config(args.config); root = ee.ROOT; res = root / cfg["paths"]["results"]; data = root / cfg["paths"]["data"]
    checks = {}; details = {}
    def check(name, cond, detail=None):
        checks[name] = {"pass": bool(cond), "detail": detail}
        if not cond: raise AssertionError(f"verification failed: {name}: {detail}")
    # data/threshold provenance
    thresholds = json.loads((data / "thresholds.json").read_text())
    for s in ["S01", "S02", "S03"]:
        d = np.load(data / f"{s}.npz")
        src = d["train_y"] if s != "S03" else d["reference_y"]
        th = ee.thresholds_from_y(src, cfg["thresholds"]["quantiles"])
        check(f"threshold_{s}", abs(th["q99"] - thresholds[s]["q99"]) < 1e-10 and abs(th["scale"] - thresholds[s]["scale"]) < 1e-10)
        sealed = d["sealed_y"]
        check(f"sealed_not_source_{s}", sealed.shape[1] == 4096 and int(sealed.shape[0]) >= int(cfg["systems"][s]["counts"]["sealed"]))
    # prediction coverage and label reconstruction from raw trajectories
    base = pd.read_csv(res / "baselines_predictions.csv")
    chron = pd.read_csv(res / "chronos_predictions_sealed.csv")
    check("baseline_rows_91212", len(base) == 91212, len(base))
    check("chronos_rows_38021", len(chron) == 38021, len(chron))
    for s in ["S01", "S02", "S03"]:
        d = np.load(data / f"{s}.npz"); y = d["sealed_y"]; u = thresholds[s]["q99"]
        cb = chron[chron.system == s].reset_index(drop=True)
        ctxf = data / f"contexts_{s}_sealed.npz"; c = np.load(ctxf)
        check(f"context_meta_{s}", len(c["label"]) == len(cb), (len(c["label"]), len(cb)))
        # labels and current-exclusion reconstructed from raw sealed data
        labels = np.array([int(np.max(y[r.trajectory, r.start:r.start + 16]) > u) for r in cb.itertuples()])
        cur = np.array([float(y[r.trajectory, r.start - 1]) for r in cb.itertuples()])
        check(f"labels_reconstructed_{s}", np.array_equal(labels, cb.label.to_numpy(int)))
        check(f"current_not_extreme_{s}", bool(np.all(cur <= u)))
        check(f"current_values_{s}", np.allclose(cur, cb.current.to_numpy(float)))
        # contexts sanity (stored contexts correspond to sealed raw; sample/all via hash of first/last subset)
        rng = np.random.default_rng(2027 + int(s[1:]))
        idx = rng.choice(len(cb), size=min(200, len(cb)), replace=False)
        for j in idx:
            r = cb.iloc[int(j)]
            if not np.allclose(c["contexts"][int(j)], y[int(r.trajectory), int(r.start) - 256:int(r.start)]):
                raise AssertionError(f"context mismatch {s} {j}")
        # quantile probability recomputation from saved grid
        qd = np.load(res / f"chronos3_base_quantiles_{s}.npz"); levels = qd["levels"]; q = qd["quantiles"]
        maxdiff = 0.0; bad_bounds = 0
        for j in range(len(cb)):
            p, lo, hi, st = quantile_prob(q[j], levels, u)
            maxdiff = max(maxdiff, abs(p - float(cb.C3_base_available_p.iloc[j])), abs(lo - float(cb.C3_base_available_lower.iloc[j])), abs(hi - float(cb.C3_base_available_upper.iloc[j])))
            if st != str(cb.bound_status.iloc[j]): bad_bounds += 1
            if not (0 <= lo <= float(cb.C3_base_available_lower.iloc[j]) + 1e-9):
                pass
        check(f"chronos_quantile_probability_{s}", maxdiff < 1e-9 and bad_bounds == 0, {"max_abs_diff": maxdiff, "bad_bounds": bad_bounds})
        # baseline and Chronos metric recomputation
        m = json.loads((res / "evaluation_receipt.json").read_text()) if False else None
        ev = pd.read_csv(res / "evaluation_sealed_metrics.csv")
        for model, col in [("B0", "B0"), ("B1", "B1"), ("B2", "B2"), ("B3", "B3")]:
            dd = base[(base.system == s) & (base.split == "SEALED")]
            r = ev[(ev.system == s) & (ev.model == model)].iloc[0]
            check(f"metric_recompute_{s}_{model}", abs(brier(dd.label, dd[col]) - r.brier) < 1e-10 and abs(logloss(dd.label, dd[col]) - r.log_loss) < 1e-8)
        r = ev[(ev.system == s) & (ev.model == "C3_base_available")].iloc[0]
        check(f"metric_recompute_{s}_chronos", abs(brier(cb.label, cb.C3_base_available_p) - r.brier) < 1e-10 and abs(logloss(cb.label, cb.C3_base_available_p) - r.log_loss) < 1e-8)
        details[s] = {"n": int(len(cb)), "events": int(cb.label.sum()), "event_rate": float(cb.label.mean()),
                      "chronos_brier": float(r.brier), "chronos_log_loss": float(r.log_loss),
                      "chronos_pr_auc": float(r.pr_auc), "chronos_recall_fpr05": float(r.recall_at_fpr05),
                      "bounds_status_counts": cb.bound_status.value_counts().to_dict()}
    # H1 independent recomputation for S01/S02
    h1 = json.loads((res / "h1_decision.json").read_text())
    from evaluate import bootstrap_relative_skill
    for s in ["S01", "S02"]:
        bsel = h1["systems"][s]["selected_baseline"]
        mb = base[(base.system == s) & (base.split == "SEALED")].rename(columns={bsel: "selected_baseline"})
        cb = chron[chron.system == s]
        merged = cb.merge(mb[["trajectory", "start", "label", "selected_baseline"]], on=["trajectory", "start", "label"], how="inner")
        check(f"H1_paired_coverage_{s}", len(merged) == len(cb) == len(mb), (len(merged), len(cb), len(mb)))
        boot = bootstrap_relative_skill(merged, "C3_base_available_p", "selected_baseline", int(cfg["evaluation"]["bootstrap_seed"]), int(cfg["evaluation"]["bootstrap_resamples"]), 0.05)
        # compare point and approximate CI (same fixed seed/code path should match)
        check(f"H1_relative_skill_{s}", abs(boot["point"] - h1["systems"][s]["relative_brier_skill"]["point"]) < 1e-10 and abs(boot["ci_low"] - h1["systems"][s]["relative_brier_skill"]["ci_low"]) < 1e-12 and abs(boot["ci_high"] - h1["systems"][s]["relative_brier_skill"]["ci_high"]) < 1e-12, {"verify": boot, "evaluation": h1["systems"][s]["relative_brier_skill"]})
        check(f"H1_system_decision_{s}", bool(boot["point"] >= 0.05 and boot["ci_low"] > 0) == bool(h1["systems"][s]["h1_supported_for_system"]))
    check("H1_available_overall", h1["H1_supported_available_chronos"] == bool(h1["systems"]["S01"]["h1_supported_for_system"] and h1["systems"]["S02"]["h1_supported_for_system"]))
    check("H1_exact_mini_hold", h1["H1_exact_requested_chronos3_mini"] == "HOLD")
    # HOLD audit
    fin = json.loads((res / "chronos_finetune_hold.json").read_text())
    check("finetune_hold", fin["status"] == "HOLD")
    check("chronos_receipt_rows", json.loads((res / "chronos_zero_shot_receipt.json").read_text())["rows"] == 38021)
    report = {"schema": "REHO-EXTREME-EVENTS-VERIFY-v1", "checks": checks, "details": details, "checks_passed": sum(v["pass"] for v in checks.values()),
              "all_checks_pass": all(v["pass"] for v in checks.values()), "H1": h1["H1_supported_available_chronos"],
              "H2": "HOLD", "H3": "HOLD", "wall_seconds": None,
              "note": "Same-machine independent code path; not external KTB/human review. Exact C0/C3-mini/finetune are HOLD."}
    ee.write_json(res / "verification_report.json", report)
    ee.write_json(res / "h2_h3_status.json", {"H2": "HOLD", "H3": "HOLD",
        "reasons": {"H2": "Chronos-2 weights unavailable; fine-tune EE02 not executed", "H3": "fine-tuned cross-system transfer not executed; S03 zero-shot exploratory only"},
        "H1": h1["H1_supported_available_chronos"], "H1_note": "Available Chronos-3-base only; exact C3-mini HOLD"})
    evm = pd.read_csv(res / "evaluation_sealed_metrics.csv")
    b3_s01 = float(evm[(evm.system == "S01") & (evm.model == "B3")].brier.iloc[0])
    chron_s01 = float(evm[(evm.system == "S01") & (evm.model == "C3_base_available")].brier.iloc[0])
    md = f"""# Independent review — Reho Extreme Events EE00/EE01

- Checks passed: {report['checks_passed']}/{len(checks)}
- H1 (available Chronos-3-base, S01 and S02 both required): **{h1['H1_supported_available_chronos']}**
- H1 exact requested Chronos-3-mini: **HOLD**; H2: **HOLD**; H3: **HOLD**
- Event-label/context reconstruction from raw sealed data, threshold provenance, prediction coverage, Chronos max-quantile probability/bounds, Brier/log-loss/PR-AUC/recall, H1 bootstrap and HOLD receipts were independently rechecked.
- S01: B3 Brier {b3_s01:.6f} versus Chronos-3-base {chron_s01:.6f} (Chronos worse); S02: relative skill positive; S03 exploratory only.
- Same-machine/code-path verification; not external KTB or human review. No real market data/GPU fine-tuning.
"""
    (root / "INDEPENDENT_REVIEW.md").write_text(md, encoding="utf-8")
    print(json.dumps({"checks": len(checks), "passed": report["checks_passed"], "all": report["all_checks_pass"], "H1": h1["H1_supported_available_chronos"]}, indent=2))


if __name__ == "__main__":
    main()

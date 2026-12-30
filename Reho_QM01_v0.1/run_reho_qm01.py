#!/usr/bin/env python3
"""Reho QM01 v0.1 — State64 + Reho HMM/duration unified model, synthetic research only."""
from __future__ import annotations
import argparse, hashlib, json, pathlib, sys, time
import numpy as np
import pandas as pd
ROOT = pathlib.Path(__file__).resolve().parent
sys.path.insert(0, str(ROOT / "python"))
import qm01_core as qc
OUT = ROOT
H02 = ROOT.parent / "research" / "reho_s64_hybrid"
D01 = ROOT.parent / "Reho_BTC_Financial_Validation_v0.1" / "d01" / "rights_clearance.json"


def now(): return time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime())
def wj(p, x): pathlib.Path(p).parent.mkdir(parents=True, exist_ok=True); pathlib.Path(p).write_text(json.dumps(x, indent=2), encoding="utf-8")
def sha(p): return hashlib.sha256(pathlib.Path(p).read_bytes()).hexdigest()


def preflight():
    receipts = {}
    for n in ["01_version_reuse.json", "02_sn8_clocks.json", "03_chronos_marginal_vs_joint.json", "04_sn50_mask0_decision.json"]:
        p = ROOT.parent / "Reho_S64_H02_v0.1" / "independent_verification" / "preflight_receipts" / n
        receipts[n] = json.loads(p.read_text()).get("status") if p.exists() else "MISSING"
    rights = json.loads(D01.read_text()).get("status") if D01.exists() else "HOLD"
    out = {"schema": "REHO-QM01-PREFLIGHT-v1", "created_utc": now(), "h02_preflight_receipts": receipts,
           "h02_preflight_pass": all(v == "PASS" for v in receipts.values()), "data_rights": rights,
           "real_btc_allowed": rights == "CLEARED", "groups": {"A0": "SYNTHETIC", "A1": "SYNTHETIC", "B": "SYNTHETIC_HMM", "C": "SYNTHETIC_DURATION", "D": "HOLD_CHRONOS", "E": "HOLD_CHRONOS", "F": "SYNTHETIC_KNN", "C0": "CASH_REFERENCE"},
           "status": "READY_SYNTHETIC_ONLY" if all(v == "PASS" for v in receipts.values()) else "HOLD"}
    wj(OUT / "PRE_RUN_MANIFEST.json", {"schema": "REHO-QM01-PRE-RUN-v1", "created_utc": now(), "base": "#1582 fab6e7ef; H02 #1584", "plan": "256 new QM01 synthetic worlds (4 classes x 64); 64 Monte Carlo worlds", "groups": out["groups"], "real_btc": "HOLD_D01", "no_gpu": True, "no_live": True})
    wj(ROOT / "independent_verification" / "preflight.json", out); print(json.dumps({k: out[k] for k in ["status", "data_rights", "real_btc_allowed"]}, indent=2)); return out


def freeze():
    plan = qc.plan(64, 1200000, "Q"); wj(OUT / "synthetic" / "world_plan.json", plan)
    wj(OUT / "reference_vectors" / "python_reference_vectors.json", qc.reference_vectors())
    out = {"schema": "REHO-QM01-FREEZE-v1", "created_utc": now(), "synthetic_worlds": 256, "per_class": 64,
           "splits": {"train": 32, "cal": 16, "valid": 8, "sealed": 8}, "semantics": "daily / 4h half", "groups": ["A0", "A1", "B", "C", "D", "E", "F", "C0"],
           "HOLD": ["D", "E", "historical real BTC"], "preflight": "4/4 H02 receipts + D01 HOLD", "budget_hours": 24,
           "note": "H01/H02 sealed results are not reused as QM01 independent tests; QM01 synthetic has new seeds."}
    wj(OUT / "synthetic" / "freeze.json", out); print(json.dumps({"stage": "freeze", "worlds": 64}, indent=2)); return out


def _evaluate(specs, model, lib, tag, ledger_sample=False):
    rows = []; events = []; summaries = []
    for s in specs:
        w = qc.world(s)
        for g in ["A0", "A1", "B", "C", "F", "C0"]:
            met, sig, prob, f = qc.run_group(w, g, model, lib)
            row = {"world_id": s["world_id"], "class": s["class"], "semantic": s["semantic"], "split": s["split"], "seed": s["seed"], "group": g, **met}
            rows.append(row)
    df = pd.DataFrame(rows)
    if tag == "synthetic": df.to_csv(OUT / "synthetic" / "qm01_synthetic_results.csv", index=False)
    elif tag == "monte_carlo": df.to_csv(OUT / "monte_carlo" / "mc_results.csv", index=False)
    else: df.to_csv(OUT / f"{tag}_results.csv", index=False)
    # sample event ledgers: 2 sealed worlds per class, groups A1/B/C/F
    if ledger_sample:
        for s in specs:
            if s["split"] != "sealed" or s["world_id"].split("_")[-1] not in ("14", "15"): continue
            w = qc.world(s)
            for g in ["A1", "B", "C", "F"]:
                met, sig, prob, f = qc.run_group(w, g, model, lib); rep = qc.replay(w, sig)
                for e in rep["events"]:
                    events.append({"world_id": s["world_id"], "class": s["class"], "semantic": s["semantic"], "group": g, **e})
    if events: pd.DataFrame(events).to_csv(OUT / "event_ledgers" / f"{tag}_event_ledger_sample.csv", index=False)
    return df


def synthetic(resume=False):
    if resume and (OUT / "synthetic" / "qm01_synthetic_results.csv").exists() and (OUT / "synthetic" / "qm01_synthetic_summary.json").exists():
        print("resume: synthetic checkpoint already complete"); return pd.read_csv(OUT / "synthetic" / "qm01_synthetic_results.csv")
    plan = json.loads((OUT / "synthetic" / "world_plan.json").read_text())
    worlds = [qc.world(s) for s in plan]
    train_worlds = [w for s, w in zip(plan, worlds) if s["split"] == "train"]
    model, lib = qc.train_models(train_worlds)
    wj(OUT / "synthetic" / "hmm_model.json", {"A": model["A"].tolist(), "mu": model["mu"].tolist(), "sd": model["sd"].tolist(), "hazard": model["hazard"].tolist(), "note": "fit on QM01 TRAIN only; synthetic latent labels; not real-market calibration"})
    df = _evaluate(plan, model, lib, "synthetic", ledger_sample=True)
    sealed = df[df.split == "sealed"]; summary = {}
    for g in ["A0", "A1", "B", "C", "F", "C0"]:
        d = sealed[sealed.group == g]
        summary[g] = {k: float(d[k].mean()) for k in ["brier", "ece", "accuracy", "trend_retention", "wrong_exit", "final_wealth", "max_drawdown", "turnover", "fills", "rejects", "halted"]}
    wj(OUT / "synthetic" / "qm01_synthetic_summary.json", {"schema": "REHO-QM01-SYNTHETIC-v1", "created_utc": now(), "rows": len(df), "worlds": len(plan), "sealed_groups": summary, "D": "HOLD_CHRONOS", "E": "HOLD_CHRONOS", "note": "QM01 new seeds; H01/H02 sealed not reused; synthetic only"})
    print(json.dumps({"stage": "synthetic", "rows": len(df), "sealed_groups": list(summary)}, indent=2)); return df


def historical():
    out = {"schema": "REHO-QM01-HISTORICAL-v1", "created_utc": now(), "status": "HOLD", "reason": "D01-A data rights HOLD; no rights-cleared frozen real BTC historical data; no real OOS replay executed",
           "D01": json.loads(D01.read_text()).get("status") if D01.exists() else "HOLD", "C/D": "HOLD_CHRONOS_GPU_NOT_AUTHORIZED"}
    wj(OUT / "historical" / "historical_hold.json", out); print(json.dumps({"stage": "historical", "status": "HOLD"}, indent=2)); return out


def monte_carlo(resume=False):
    if resume and (OUT / "monte_carlo" / "mc_results.csv").exists() and (OUT / "monte_carlo" / "mc_summary.json").exists():
        print("resume: monte-carlo checkpoint already complete"); return pd.read_csv(OUT / "monte_carlo" / "mc_results.csv")
    plan = qc.plan(16, 1500000, "MC"); worlds = [qc.world(s) for s in plan]
    train = [w for s, w in zip(json.loads((OUT / "synthetic" / "world_plan.json").read_text()), [qc.world(s) for s in json.loads((OUT / "synthetic" / "world_plan.json").read_text())]) if s["split"] == "train"]
    model, lib = qc.train_models(train)
    df = _evaluate(plan, model, lib, "monte_carlo", ledger_sample=False)
    # normalize tag path; _evaluate writes root/monte_carlo_results.csv; move
    p = OUT / "monte_carlo_results.csv"
    if p.exists(): p.replace(OUT / "monte_carlo" / "mc_results.csv")
    summary = {}
    for g in ["A0", "A1", "B", "C", "F", "C0"]:
        d = df[df.group == g]
        summary[g] = {"n": int(len(d)), "terminal_mean": float(d.final_wealth.mean()), "terminal_p05": float(d.final_wealth.quantile(.05)),
                      "terminal_p95": float(d.final_wealth.quantile(.95)), "risk_breach_rate": float(((d.max_drawdown > .2) | d.halted).mean()),
                      "mean_max_dd": float(d.max_drawdown.mean())}
    wj(OUT / "monte_carlo" / "mc_summary.json", {"schema": "REHO-QM01-MC-v1", "created_utc": now(), "worlds": len(plan), "groups": summary, "note": "synthetic Monte Carlo; not new independent market samples"})
    print(json.dumps({"stage": "monte-carlo", "worlds": len(plan), "rows": len(df)}, indent=2)); return df


def verify():
    ref_py = json.loads((OUT / "reference_vectors" / "python_reference_vectors.json").read_text()) if (OUT / "reference_vectors" / "python_reference_vectors.json").exists() else {}
    ref_m = json.loads((OUT / "reference_vectors" / "matlab_reference_vectors.json").read_text()) if (OUT / "reference_vectors" / "matlab_reference_vectors.json").exists() else {}
    match = bool(ref_py and ref_m and np.allclose(ref_py["probability"]["posterior"], ref_m["probability"]["posterior"], atol=1e-9) and abs(ref_py["ledger"]["final_wealth"] - ref_m["ledger"]["final_wealth"]) < 1e-9 and ref_py["ledger"]["remaining_risk"] == ref_m["ledger"]["remaining_risk"])
    k = json.loads((OUT / "independent_verification" / "ktb_qm01_receipt.json").read_text()) if (OUT / "independent_verification" / "ktb_qm01_receipt.json").exists() else {"status": "MISSING"}
    syn = (OUT / "synthetic" / "qm01_synthetic_summary.json").exists(); mc = (OUT / "monte_carlo" / "mc_summary.json").exists()
    out = {"schema": "REHO-QM01-VERIFY-v1", "created_utc": now(), "reference_vectors_python_matlab_match": match, "ktb": k,
           "synthetic": syn, "monte_carlo": mc, "historical": "HOLD", "D_E": "HOLD", "status": "PASS_SYNTHETIC_ONLY" if match and k.get("status") == "PASS" and syn and mc else "HOLD"}
    wj(OUT / "independent_verification" / "verification.json", out); print(json.dumps(out, indent=2)); return out


def report():
    out = {"schema": "REHO-QM01-REPORT-v1", "created_utc": now(), "status": "SYNTHETIC_ONLY", "historical": "HOLD_D01_A", "D_E": "HOLD_CHRONOS_GPU_NOT_AUTHORIZED",
           "answer": {"information": "QM01 synthetic HMM/duration/kNN groups compared on new seeds; no real-market claim.",
                      "survival": "event-ledger drawdown/turnover and Monte Carlo synthetic; SN8 real fine-grained trajectory HOLD.",
                      "economic": "synthetic event-ledger net wealth; no real cost/OOS; no promotion."}}
    wj(OUT / "report_state.json", out); print(json.dumps({"status": out["status"]}, indent=2)); return out


def main():
    ap = argparse.ArgumentParser(); ap.add_argument("--stage", choices=["preflight", "freeze", "synthetic", "historical", "monte-carlo", "verify", "report"], required=True); ap.add_argument("--resume", action="store_true"); a = ap.parse_args()
    if a.stage == "preflight": return preflight()
    if a.stage == "freeze": return freeze()
    if a.stage == "synthetic": return synthetic(a.resume)
    if a.stage == "historical": return historical()
    if a.stage == "monte-carlo": return monte_carlo(a.resume)
    if a.stage == "verify": return verify()
    if a.stage == "report": return report()


if __name__ == "__main__":
    main()

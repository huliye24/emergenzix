#!/usr/bin/env python3
"""Reho S64-H01 v0.1 isolated hybrid temporal intelligence runner.

No real BTC data, exchange, account, live executor or production config change.
C (Chronos) and D (Reho+Chronos) are HOLD unless an explicit H01 GPU allocation
is present; E08/E09/JL_CUDA active jobs are never displaced.
"""
from __future__ import annotations
import argparse, hashlib, json, os, pathlib, sys, time
import numpy as np
import pandas as pd
HERE = pathlib.Path(__file__).resolve().parent
sys.path.insert(0, str(HERE))
import h01_core as core
OUT = HERE / "h01"
OUT.mkdir(parents=True, exist_ok=True)
DATA_RIGHTS = HERE.parents[1] / "Reho_BTC_Financial_Validation_v0.1/d01/rights_clearance.json"
S64 = HERE.parent / "reho_s64" / "s64"


def now(): return time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime())
def wj(p, x): pathlib.Path(p).parent.mkdir(parents=True, exist_ok=True); pathlib.Path(p).write_text(json.dumps(x, indent=2), encoding="utf-8")
def sha(p): return hashlib.sha256(pathlib.Path(p).read_bytes()).hexdigest()


def preflight():
    rights = json.loads(DATA_RIGHTS.read_text()) if DATA_RIGHTS.exists() else {"status": "HOLD"}
    s64 = json.loads((S64 / "preflight.json").read_text()) if (S64 / "preflight.json").exists() else {}
    out = {"schema": "REHO-S64-H01-PREFLIGHT-v1", "created_utc": now(), "data_rights": rights.get("status", "HOLD"),
           "real_btc_allowed": rights.get("status") == "CLEARED", "s64_preflight": s64.get("status", "MISSING"),
           "chronos": core.CHRONOS_AUDIT, "reho": core.REHO_AUDIT,
           "groups": {"A0": "RUN_SYNTHETIC", "A1": "RUN_SYNTHETIC", "B": "RUN_SYNTHETIC_H01_REHO_PROXY",
                      "C": "HOLD_CHRONOS_GPU_NOT_AUTHORIZED", "D": "HOLD_CHRONOS_GPU_NOT_AUTHORIZED", "E": "RUN_SYNTHETIC_KNN"},
           "live_executor_started": False, "exchange_or_account_access": False, "gpu_launched": False,
           "status": "READY_SYNTHETIC_ONLY"}
    wj(OUT / "preflight.json", out)
    print(json.dumps({k: out[k] for k in ["status", "data_rights", "real_btc_allowed", "groups"]}, indent=2)); return out


def ledger():
    df, out = core.ledger_fixtures(); df.to_csv(OUT / "h01_0_ledger_fixtures.csv", index=False); wj(OUT / "h01_0_ledger_fixtures.json", out)
    print(json.dumps({"stage": "ledger-fixtures", "rows": out["rows"], "max_A0_minus_A1": out["max_A0_minus_A1"], "status": out["status"]}, indent=2)); return out


def freeze():
    plan = core.build_world_plan(); wj(OUT / "world_plan.json", plan)
    files = {}
    for p in [HERE / "run_s64_hybrid.py", HERE / "h01_core.py", HERE / "S64_H01_PREREGISTRATION.md"]:
        if p.exists(): files[str(p.relative_to(HERE))] = {"sha256": sha(p), "bytes": p.stat().st_size}
    manifest = {"schema": "REHO-S64-H01-PRE-RUN-v1", "created_utc": now(), "plan_sha256": sha(OUT / "world_plan.json"),
                "pilot_n": plan["pilot_n"], "final_n": plan["final_n"], "groups": ["A0", "A1", "B", "C", "D", "E"],
                "C_D_STATE": "HOLD_CHRONOS_GPU_NOT_AUTHORIZED", "disallowed": ["real BTC", "exchange", "account", "live executor", "adjust approval/leverage/risk"],
                "files": files}
    wj(OUT / "PRE_RUN_MANIFEST.json", manifest); print(json.dumps({"stage": "freeze", "pilot_n": plan["pilot_n"], "final_n": plan["final_n"]}, indent=2)); return manifest


def _libraries(train_worlds):
    return {sem: core._build_library(train_worlds, sem) for sem in ["daily", "4h"]}


def _run_sets(plan_key, out_name, max_hours=24.0, resume=False):
    plan = json.loads((OUT / "world_plan.json").read_text()); specs = plan[plan_key]
    library_worlds = [core.generate_world(s["seed"], s["class"], s["semantic"], s["world_id"], s["split"]) for s in plan["pilot"] if s["split"] == "train"]
    libs = _libraries(library_worlds)
    rows = []
    ck = OUT / f"{out_name}_state.json"; done = set()
    if resume and ck.exists(): done = set(json.loads(ck.read_text()).get("done", []))
    t0 = time.time()
    for s in specs:
        if s["world_id"] in done: continue
        if (time.time() - t0) / 3600.0 > max_hours: break
        w = core.generate_world(s["seed"], s["class"], s["semantic"], s["world_id"], s["split"])
        res = core.run_world(w, libs)
        for g in ["A0", "A1", "B", "E"]:
            if res.get(g): rows.append({"world_id": s["world_id"], "class": s["class"], "semantic": s["semantic"], "split": s["split"], "seed": s["seed"], "group": g, **res[g]})
        done.add(s["world_id"]); wj(ck, {"done": sorted(done), "updated_utc": now(), "out_name": out_name})
        if len(rows) % 16 == 0: print(f"{out_name} {len(done)}/{len(specs)} worlds", flush=True)
    df = pd.DataFrame(rows)
    if (OUT / f"{out_name}_results.csv").exists():
        old = pd.read_csv(OUT / f"{out_name}_results.csv"); df = pd.concat([old, df], ignore_index=True).drop_duplicates(["world_id", "group"])
    df.to_csv(OUT / f"{out_name}_results.csv", index=False)
    print(json.dumps({"set": out_name, "worlds": len(done), "rows": len(df), "elapsed_hours": round((time.time() - t0) / 3600, 4)}, indent=2)); return df


def pilot(resume=False, max_hours=24.0):
    return _run_sets("pilot", "pilot", max_hours=max_hours, resume=resume)


def experiment(resume=False, max_hours=24.0):
    return _run_sets("final_sealed", "final", max_hours=max_hours, resume=resume)


def _summary(df, name):
    if df is None or df.empty: return {}
    metrics = ["brier", "logloss", "ece", "coverage", "tail_miss", "tail_false", "trend_retention", "wrong_exit", "transition_delay", "fill_count", "net_wealth", "max_drawdown", "tail_loss", "turnover"]
    out = {"schema": "REHO-S64-H01-SUMMARY-v1", "set": name, "groups": {}, "paired": {}}
    for g in ["A0", "A1", "B", "E"]:
        d = df[df.group == g]
        if d.empty: continue
        out["groups"][g] = {m: float(d[m].mean()) for m in metrics if m in d}
    for g in ["A0", "B", "E"]:
        if g in out["groups"] and "A1" in out["groups"]:
            for metric in ["brier", "net_wealth", "tail_loss", "trend_retention", "turnover", "max_drawdown"]:
                d = df.pivot_table(index="world_id", columns="group", values=[metric])
                if (metric, g) in d and (metric, "A1") in d:
                    a = d[(metric, "A1")].dropna(); b = d[(metric, g)].dropna(); ix = a.index.intersection(b.index)
                    out["paired"][f"{metric}_{g}_minus_A1"] = {"mean": float((b[ix] - a[ix]).mean()), "ci95": core.bootstrap_ci(a[ix].to_numpy(), b[ix].to_numpy())}
    return out


def verify():
    ktb = json.loads((OUT / "ktb_h01_receipt.json").read_text()) if (OUT / "ktb_h01_receipt.json").exists() else {"status": "MISSING"}
    led = json.loads((OUT / "h01_0_ledger_fixtures.json").read_text()) if (OUT / "h01_0_ledger_fixtures.json").exists() else {}
    pilot_ok = (OUT / "pilot_results.csv").exists(); final_ok = (OUT / "final_results.csv").exists()
    out = {"schema": "REHO-S64-H01-VERIFY-v1", "created_utc": now(), "ledger_status": led.get("status", "MISSING"),
           "pilot_results": pilot_ok, "final_results": final_ok, "ktb": ktb,
           "groups": {"A0": "SYNTHETIC_PASS" if pilot_ok else "MISSING", "A1": "SYNTHETIC_PASS" if pilot_ok else "MISSING",
                      "B": "SYNTHETIC_PROXY_PASS" if pilot_ok else "MISSING", "C": "HOLD_CHRONOS_GPU_NOT_AUTHORIZED", "D": "HOLD_CHRONOS_GPU_NOT_AUTHORIZED", "E": "SYNTHETIC_PASS" if pilot_ok else "MISSING"},
           "status": "PASS_SYNTHETIC_ONLY" if pilot_ok and ktb.get("status") == "PASS" else "HOLD",
           "real_btc_started": False, "live_executor_started": False, "gpu_launched": False}
    wj(OUT / "verification.json", out); print(json.dumps(out, indent=2)); return out


def report():
    dfs = []
    for p in ["pilot_results.csv", "final_results.csv"]:
        if (OUT / p).exists(): dfs.append(pd.read_csv(OUT / p))
    df = pd.concat(dfs, ignore_index=True) if dfs else pd.DataFrame()
    out = {"schema": "REHO-S64-H01-REPORT-STATE-v1", "created_utc": now(), "status": "PILOT_SYNTHETIC_ONLY",
           "pilot": _summary(pd.read_csv(OUT / "pilot_results.csv") if (OUT / "pilot_results.csv").exists() else pd.DataFrame(), "pilot"),
           "final": _summary(pd.read_csv(OUT / "final_results.csv") if (OUT / "final_results.csv").exists() else pd.DataFrame(), "final"),
           "C": "HOLD_CHRONOS_GPU_NOT_AUTHORIZED", "D": "HOLD_CHRONOS_GPU_NOT_AUTHORIZED",
           "real_btc": "HOLD_D01_RIGHTS", "joint_claim": "NOT_SUPPORTED_WITHOUT_C_D"}
    wj(OUT / "report_state.json", out); print(json.dumps({"status": out["status"], "C": out["C"], "D": out["D"], "joint_claim": out["joint_claim"]}, indent=2)); return out


def main():
    ap = argparse.ArgumentParser(); ap.add_argument("--stage", choices=["preflight", "ledger-fixtures", "pilot", "freeze", "experiment", "verify", "report"]); ap.add_argument("--resume", action="store_true"); ap.add_argument("--max-hours", type=float, default=24.0)
    a = ap.parse_args()
    if a.stage == "preflight": return preflight()
    if a.stage == "ledger-fixtures": return ledger()
    if a.stage == "pilot": return pilot(resume=a.resume, max_hours=a.max_hours)
    if a.stage == "freeze": return freeze()
    if a.stage == "experiment": return experiment(resume=a.resume, max_hours=a.max_hours)
    if a.stage == "verify": return verify()
    if a.stage == "report": return report()
    ap.error("provide --stage")


if __name__ == "__main__":
    main()

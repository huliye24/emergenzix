#!/usr/bin/env python3
"""Reho BTC Financial Validation v0.1 orchestrator.

This is a thin stage runner, not a new research framework. It audits the existing
Go/Python/MATLAB research contracts and the rights/replay gates before any real
BTC replay. On a failed key gate it stops at HOLD and never fabricates ledgers.
"""
from __future__ import annotations
import argparse, datetime as dt, hashlib, json, os, pathlib, platform, shutil, subprocess, sys
ROOT = pathlib.Path(__file__).resolve().parent
DEFAULT_DATA = pathlib.Path(os.environ.get("RHEO_BTC_4H_PARQUET", r"E:\emergenzix\.deploy\emergenzix-docs-v16-cointegration\public\research\tsmom-path-distribution-v1\frozen-btcusdt-4h.parquet"))
EXPECTED_SHA = "7e5c8e94547f2b1c4c74473e3c1fca22ad50846b72ac5d09bfcf9ebcad76632f"


def now(): return dt.datetime.now(dt.timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ")
def sha(p): return hashlib.sha256(pathlib.Path(p).read_bytes()).hexdigest()
def load(p, default=None):
    try: return json.loads(pathlib.Path(p).read_text(encoding="utf-8"))
    except Exception: return default
def write_json(p, x):
    pathlib.Path(p).parent.mkdir(parents=True, exist_ok=True); pathlib.Path(p).write_text(json.dumps(x, indent=2), encoding="utf-8")


def preflight():
    report = {"schema": "REHO-BTC-FINANCIAL-PREFLIGHT-v1", "created_utc": now(), "status": "HOLD", "checks": {}}
    # 1. rights and replay permissions are explicit gate receipts, not inferred from public availability
    rights = load(ROOT / "audit/rights_clearance.json")
    replay = load(ROOT / "audit/replay_license.json")
    report["checks"]["data_rights"] = {"status": "PASS" if rights and rights.get("status") == "CLEARED" and rights.get("data_sha256") == EXPECTED_SHA else "HOLD",
        "detail": "No data_sha256-bound rights clearance receipt exists; Binance public-archive provenance is not a rights clearance."}
    report["checks"]["real_market_replay_license"] = {"status": "PASS" if replay and replay.get("status") == "CLEARED" and replay.get("data_sha256") == EXPECTED_SHA else "HOLD",
        "detail": "No real-market replay license receipt exists. #1140 latest review records replay license/actual availability/forward replay/fees-risk gates unmet."}
    # 2. existing issue/reference audit is recorded from gh-backed evidence snapshot
    ref = load(ROOT / "audit/reference_audit.json", {})
    report["checks"]["referenced_gates"] = {"status": "HOLD" if ref.get("any_open_data_gate") else "PASS", "detail": ref.get("summary", "reference audit missing")}
    # 3. local artifact integrity (read-only audit; no model/ledger execution)
    data = DEFAULT_DATA
    dq = {"path": str(data), "exists": data.exists()}
    if data.exists():
        dq["bytes"] = data.stat().st_size; dq["sha256"] = sha(data); dq["sha_match"] = dq["sha256"] == EXPECTED_SHA
        try:
            import pandas as pd
            df = pd.read_parquet(data)
            dq.update({"rows": int(len(df)), "first_utc": str(df.timestamp.min()), "last_utc": str(df.timestamp.max()),
                       "duplicates": int(df.timestamp.duplicated().sum()), "closed_true": int(df.is_closed.sum()),
                       "imputed_true": int(df.is_imputed.sum()), "timeframe_hours": 4,
                       "required_columns": sorted(df.columns.tolist())})
            diff = df.timestamp.diff().dropna(); dq["gaps_gt_4h"] = int((diff > pd.Timedelta(hours=4)).sum()); dq["gaps_lt_4h"] = int((diff < pd.Timedelta(hours=4)).sum())
            dq["available_after_close"] = int((df.available_at > df.close_time).sum())
            dq["ohlc_incoherent"] = int(((df.high < df[["open", "close"]].max(axis=1)) | (df.low > df[["open", "close"]].min(axis=1))).sum())
            dq["nonpositive_price"] = int((df[["open", "high", "low", "close"]] <= 0).any(axis=1).sum())
            dq["status"] = "PASS_WITH_DECLARED_GAPS" if (dq["sha_match"] and dq["duplicates"] == 0 and dq["closed_true"] == len(df) and dq["imputed_true"] == 0 and dq["gaps_lt_4h"] == 0 and dq["ohlc_incoherent"] == 0 and dq["nonpositive_price"] == 0) else "HOLD"
        except Exception as e:
            dq["error"] = repr(e); dq["status"] = "HOLD"
    else: dq["status"] = "HOLD"
    report["checks"]["data_integrity"] = dq
    # 4. existing code/toolchain audit
    go = shutil.which("go"); py = sys.version.split()[0]
    report["checks"]["toolchain"] = {"status": "PASS" if go and py.startswith("3.") else "HOLD", "go": go, "go_version": (subprocess.run([go, "version"], capture_output=True, text=True).stdout.strip() if go else None), "python": py}
    files = {}
    for rel in ["platform/core/historical/rheo_trend_baseline.go", "platform/core/historical/rheo_trend_baseline_test.go",
                "platform/core/historical/btc_readiness.go", "platform/core/historical/btc_readiness_test.go",
                "platform/core/historical/rheo_belief.go", "platform/core/historical/rheo_belief_test.go",
                "platform/core/historical/trend_persistence_benchmark.go"]:
        p = ROOT.parent / rel
        files[rel] = {"exists": p.exists(), "sha256": sha(p) if p.exists() else None}
    report["checks"]["existing_modules"] = {"status": "PASS_WITH_HOLD" if files["platform/core/historical/rheo_trend_baseline.go"]["exists"] and files["platform/core/historical/btc_readiness.go"]["exists"] else "HOLD", "files": files,
        "note": "#83 readiness and #1140 trend baseline contracts exist; #1463 benchmark was not found on this base. Existing code is not a real-data replay."}
    # 5. safety/space
    report["checks"]["safety"] = {"status": "PASS", "detail": "offline only; no account, order, deployment or production mutation performed"}
    try:
        usage = shutil.disk_usage(ROOT); report["checks"]["disk"] = {"free_gb": round(usage.free / 1e9, 2), "status": "PASS" if usage.free > 5e9 else "HOLD"}
    except Exception as e: report["checks"]["disk"] = {"status": "HOLD", "error": repr(e)}
    keys = ["data_rights", "real_market_replay_license", "referenced_gates", "data_integrity", "toolchain", "existing_modules", "safety", "disk"]
    report["status"] = "PASS" if all(report["checks"][k]["status"] == "PASS" for k in keys) else "HOLD"
    report["blocking"] = [k for k in keys if report["checks"][k]["status"] != "PASS"]
    report["decision"] = "HOLD at preflight; F01 is not executed, F02-F04 are not started. No ledger or financial figure is produced."
    write_json(ROOT / "audit/preflight_report.json", report)
    (ROOT / "audit").mkdir(exist_ok=True)
    print(json.dumps({"stage": "preflight", "status": report["status"], "blocking": report["blocking"], "decision": report["decision"]}, indent=2))
    return 0 if report["status"] == "PASS" else 2


def load_preflight():
    p = ROOT / "audit/preflight_report.json"
    return load(p) if p.exists() else None


def freeze():
    pre = load_preflight()
    if not pre or pre.get("status") != "PASS":
        print(json.dumps({"stage": "freeze", "status": "HOLD", "reason": "preflight not PASS; PRE_RUN_MANIFEST not created"}, indent=2)); return 2
    # Only reached after all gates pass; this implementation intentionally refuses to bypass rights.
    print(json.dumps({"stage": "freeze", "status": "HOLD", "reason": "not implemented for a non-HOLD run in this HOLD package"}, indent=2)); return 2


def run(args):
    pre = load_preflight()
    if not pre or pre.get("status") != "PASS":
        print(json.dumps({"stage": "run", "status": "HOLD", "reason": "preflight not PASS; no F01-F04 execution", "resume": bool(args.resume), "max_hours": args.max_hours}, indent=2)); return 2
    print(json.dumps({"stage": "run", "status": "HOLD", "reason": "no rights-cleared run; no ledger created"}, indent=2)); return 2


def verify():
    print(json.dumps({"stage": "verify", "status": "HOLD", "reason": "no run or ledger exists"}, indent=2)); return 2


def report():
    pre = load_preflight()
    if not pre:
        print(json.dumps({"stage": "report", "status": "HOLD", "reason": "run preflight first"}, indent=2)); return 2
    out = {"schema": "REHO-BTC-FINANCIAL-REPORT-v1", "created_utc": now(), "status": "HOLD" if pre.get("status") != "PASS" else "UNKNOWN",
           "preflight": pre, "answer": "Cannot determine whether using Reho is better than not using Reho: F01-F04 were not run because the data-rights/replay-license gate is HOLD.",
           "next_minimal_experiment": "Obtain a data_sha256-bound rights clearance and a real-market replay license for a frozen BTC dataset; then run F01 baseline/ledger reproduction and KHS/KTB verification before F02."}
    write_json(ROOT / "audit/report_state.json", out)
    print(json.dumps({"stage": "report", "status": out["status"], "answer": out["answer"]}, indent=2)); return 0


def main():
    ap = argparse.ArgumentParser(); ap.add_argument("--stage", choices=["preflight", "freeze", "run", "verify", "report"], required=True)
    ap.add_argument("--resume", action="store_true"); ap.add_argument("--max-hours", type=float, default=24.0); a = ap.parse_args()
    return {"preflight": preflight, "freeze": freeze, "run": lambda: run(a), "verify": verify, "report": report}[a.stage]()


if __name__ == "__main__":
    raise SystemExit(main())

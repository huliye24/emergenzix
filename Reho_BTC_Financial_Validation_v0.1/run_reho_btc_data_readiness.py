#!/usr/bin/env python3
"""Reho BTC-D01 data-rights, temporal-integrity and synthetic-gap audit.

Thin extension of the existing BTC-F01 runner. No new data is downloaded; no
real-market model/live replay is run. D01-A rights HOLD blocks D01-D/F01.
"""
from __future__ import annotations
import argparse, datetime as dt, hashlib, json, os, pathlib, subprocess, sys
import pandas as pd
D01 = pathlib.Path(__file__).resolve().parent / "d01"
AUDIT = D01 / "audit"; AUDIT.mkdir(parents=True, exist_ok=True)
DATA = pathlib.Path(os.environ.get("RHEO_BTC_4H_PARQUET", r"E:\emergenzix\.deploy\emergenzix-docs-v16-cointegration\public\research\tsmom-path-distribution-v1\frozen-btcusdt-4h.parquet"))


def now(): return dt.datetime.now(dt.timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ")
def sha(p): return hashlib.sha256(pathlib.Path(p).read_bytes()).hexdigest()
def wj(p, x): pathlib.Path(p).parent.mkdir(parents=True, exist_ok=True); pathlib.Path(p).write_text(json.dumps(x, indent=2), encoding="utf-8")


def inventory():
    snap = json.loads((D01 / "inventory_snapshot.json").read_text(encoding="utf-8"))
    local = snap["local"][0]; p = pathlib.Path(local["path"])
    checks = {"local_artifact_exists": p.exists()}
    if p.exists():
        checks.update({"local_sha_match": sha(p) == local["sha256"], "local_bytes": p.stat().st_size})
    out = {"schema": "REHO-BTC-D01-INVENTORY-v1", "created_utc": now(), "snapshot": snap, "local_checks": checks,
           "status": "PASS" if checks.get("local_sha_match") else "HOLD",
           "note": "Read-only inventory; no download, no mixing; KHS/KIL paths and hashes are audit metadata only."}
    wj(AUDIT / "inventory.json", out)
    print(json.dumps({"stage": "inventory", "status": out["status"], "local_sha_match": checks.get("local_sha_match"),
                      "KHS_assets": len(snap["KHS"]["assets"]), "KIL_assets": len(snap["KIL"]["assets"])}, indent=2))
    return out


def rights_audit():
    inv = json.loads((D01 / "inventory_snapshot.json").read_text(encoding="utf-8"))
    rows = []
    for x in inv["local"]:
        if x.get("rows") is not None:
            rows.append({"asset_id": x["asset_id"], "host": x["host"], "path": x["path"], "format": x["format"], "rows": x["rows"],
                         "first_utc": x["first_utc"], "last_utc": x["last_utc"], "timeframe": x["timeframe"], "bytes": x["bytes"],
                         "sha256": x["sha256"], "version": x["version"], "actual_use": x["actual_use"], "source_claim": x["source_claim"],
                         "source_evidence": x["source_evidence"], "license_status": x["license_claim"], "rights_evidence": x["rights_evidence"],
                         "authorization_artifact": x["authorization_artifact"], "limitations": x["limitations"],
                         "research_permission": "HOLD_NO_RIGHTS_CLEARANCE", "model_training_permission": "HOLD",
                         "automated_trading_permission": "HOLD", "commercial_permission": "HOLD", "overall": "HOLD"})
    for x in inv["KHS"]["assets"]:
        rows.append({"asset_id": x["asset_id"], "host": inv["KHS"]["host"], "path": x["path"], "format": x["format"], "rows": x["rows"],
                     "first_utc": x["first_utc"], "last_utc": x["last_utc"], "timeframe": x["timeframe"], "bytes": x["bytes"],
                     "sha256": json.dumps(x["sha256"]) if isinstance(x["sha256"], dict) else x["sha256"], "version": x["version"],
                     "actual_use": x["actual_use"], "source_claim": x["source_claim"], "source_evidence": x["source_evidence"],
                     "license_status": x["license_claim"], "rights_evidence": x["rights_evidence"], "authorization_artifact": x["authorization_artifact"],
                     "limitations": x["limitations"], "research_permission": "HOLD_NO_RIGHTS_CLEARANCE", "model_training_permission": "HOLD",
                     "automated_trading_permission": "HOLD", "commercial_permission": "HOLD", "overall": "HOLD"})
    rows.append({"asset_id": "KIL-BTC-DATA-NONE", "host": inv["KIL"]["host"], "path": "/data/kairos-lab/kil; /home/ubuntu/reho-offline", "format": "none",
                 "rows": 0, "first_utc": None, "last_utc": None, "timeframe": None, "bytes": 0, "sha256": None, "version": None,
                 "actual_use": "No BTC raw market data found; governance docs only", "source_claim": "none", "source_evidence": inv["KIL"]["finding"],
                 "license_status": "N/A_NO_DATASET", "rights_evidence": "DATA_RIGHTS_POLICY.md / KIL_DAP_RIGHTS_DELIVERY.md are templates, not a data authorization",
                 "authorization_artifact": None, "limitations": "No BTC dataset to evaluate; cannot be used for training/replay",
                 "research_permission": "N/A", "model_training_permission": "N/A", "automated_trading_permission": "N/A", "commercial_permission": "N/A", "overall": "NO_DATA"})
    rights = {"schema": "REHO-BTC-D01-RIGHTS-CLEARANCE-v1", "created_utc": now(), "status": "HOLD",
              "valid_credentials": [], "can_research": False, "can_model_train": False, "can_automated_trade": False, "can_commercial": False,
              "can_publish": False, "decision": "HOLD: no dataset has a dataset-bound rights clearance or real-market replay authorization.",
              "assets": rows,
              "required_evidence": ["dataset_sha256-bound rights/license receipt", "owner/legal review reference and effective interval",
                                    "permission class for research/training/automated trading/commercial use", "KHS and KTB independent same-hash replay receipt",
                                    "actual point-in-time availability and gap-aware data contract", "cost/funding evidence and unknown conditions"]}
    (D01 / "rights_clearance.json").write_text(json.dumps(rights, indent=2), encoding="utf-8")
    # Excel rights matrix
    from openpyxl import Workbook
    from openpyxl.styles import Font, PatternFill
    from openpyxl.utils import get_column_letter
    wb = Workbook(); wb.remove(wb.active)
    def add(name, df):
        ws = wb.create_sheet(name); ws.append(list(df.columns))
        for c in range(1, len(df.columns) + 1): ws.cell(1, c).font = Font(bold=True); ws.cell(1, c).fill = PatternFill("solid", fgColor="D9EAF7")
        for r in df.itertuples(index=False): ws.append(list(r))
        ws.freeze_panes = "A2"; ws.auto_filter.ref = ws.dimensions
        for i, c in enumerate(df.columns, 1): ws.column_dimensions[get_column_letter(i)].width = min(max(12, len(str(c)) + 2), 45)
    readme = [["Reho BTC-D01-A", "Data rights and provenance clearance"], ["Status", "HOLD"],
              ["Conclusion", "No dataset-bound rights clearance/replay license; no training or real replay"],
              ["Sources", "local 20,108 4h candidate; KHS btc-second-wave 4h/1h/1d; KIL no raw BTC dataset"],
              ["Policy", "Public download is not authorization; research/internal use is not commercial or automated-trading permission"],
              ["Rule", "Separate research / model training / automated trading / commercial use; any missing credential -> HOLD"]]
    ws = wb.create_sheet("Summary")
    for r in readme: ws.append(r)
    ws.column_dimensions["A"].width = 18; ws.column_dimensions["B"].width = 115; ws["A1"].font = Font(bold=True, size=14); ws["A3"].fill = PatternFill("solid", fgColor="FFF2CC")
    add("RightsMatrix", pd.DataFrame(rows))
    add("Inventory", pd.DataFrame([{"asset_id": r["asset_id"], "host": r["host"], "rows": r["rows"], "first_utc": r["first_utc"], "last_utc": r["last_utc"], "timeframe": r["timeframe"], "sha256": r["sha256"]} for r in rows]))
    wb.save(D01 / "data_rights_matrix.xlsx")
    print(json.dumps({"stage": "rights-audit", "status": "HOLD", "assets": len(rows), "decision": rights["decision"]}, indent=2))
    return rights


def temporal_audit():
    if not DATA.exists():
        wj(AUDIT / "temporal_audit.json", {"status": "HOLD", "reason": "candidate metadata artifact missing"}); print("HOLD missing data"); return None
    df = pd.read_parquet(DATA, columns=["timestamp", "close_time", "available_at", "is_closed", "is_imputed"])
    df = df.sort_values("timestamp").reset_index(drop=True)
    step = pd.Timedelta(hours=4); diff = df.timestamp.diff(); gaps = df.index[diff > step].tolist()
    seg = []; start = 0
    for g in gaps + [len(df)]:
        if g > start:
            seg.append(df.iloc[start:g].copy()); start = g
    warmup, h = 220, 1
    segrows = []; gapsrows = []; allmeta = []
    for i, part in enumerate(seg, 1):
        n = len(part); elig = max(0, n - warmup - h); mature = max(0, n - warmup - h)
        segrows.append({"segment_id": i, "start_open_utc": str(part.timestamp.iloc[0]), "end_close_utc": str(part.close_time.iloc[-1]),
                        "bars": n, "expected_bars_at_4h": int(round((part.timestamp.iloc[-1] - part.timestamp.iloc[0]).total_seconds() / 14400)) + 1,
                        "warmup_bars": warmup, "label_horizon_bars": h, "eligible_observations": elig, "mature_labels": mature,
                        "sealed_candidate_note": "sealed boundary is proposed metadata only; not frozen because rights HOLD"})
    for j, (idx, row) in enumerate(df.iterrows()):
        if j == 0: continue
        d = row.timestamp - df.timestamp.iloc[j - 1]
        if d > step:
            gapsrows.append({"gap_id": len(gapsrows) + 1, "previous_open_utc": str(df.timestamp.iloc[j - 1]), "previous_close_utc": str(df.close_time.iloc[j - 1]),
                             "next_open_utc": str(row.timestamp), "next_close_utc": str(row.close_time), "gap_hours": float(d / pd.Timedelta(hours=1)),
                             "missing_4h_slots": int(round(d / pd.Timedelta(hours=4))) - 1})
    late = df[df.available_at > df.close_time].copy()
    late_rows = [{"open_utc": str(r.timestamp), "close_utc": str(r.close_time), "available_utc": str(r.available_at),
                  "delay_hours": float((r.available_at - r.close_time) / pd.Timedelta(hours=1))} for r in late.itertuples()]
    # metadata only: observation / close / actual availability / decision time
    meta = pd.DataFrame({"observation_open_utc": df.timestamp.astype(str), "close_utc": df.close_time.astype(str),
                         "available_utc": df.available_at.astype(str), "decision_utc": df.close_time.astype(str),
                         "is_closed": df.is_closed.astype(int), "is_imputed": df.is_imputed.astype(int)})
    meta.to_csv(AUDIT / "temporal_metadata.csv", index=False)
    pd.DataFrame(segrows).to_csv(AUDIT / "temporal_segments.csv", index=False)
    pd.DataFrame(gapsrows).to_csv(AUDIT / "gap_events.csv", index=False)
    pd.DataFrame(late_rows).to_csv(AUDIT / "late_events.csv", index=False)
    # proposed chronological partition at segment boundaries; no overlapping windows
    total = sum(s["bars"] for s in segrows); cum = 0; bounds = {"train": [], "validation": [], "sealed": []}
    for s in segrows:
        cum += s["bars"]; frac = cum / total
        part = "train" if frac <= 0.60 else ("validation" if frac <= 0.80 else "sealed")
        s["proposed_partition"] = part
    for p in ["train", "validation", "sealed"]:
        ss = [s for s in segrows if s["proposed_partition"] == p]
        bounds[p] = {"segments": [s["segment_id"] for s in ss], "start_open_utc": ss[0]["start_open_utc"] if ss else None,
                     "end_close_utc": ss[-1]["end_close_utc"] if ss else None, "bars": sum(s["bars"] for s in ss),
                     "eligible_observations": sum(s["eligible_observations"] for s in ss)}
    part = {"schema": "REHO-BTC-D01-PARTITION-PROPOSAL-v1", "status": "PROPOSED_NOT_FROZEN_RIGHTS_HOLD",
            "warmup_bars": warmup, "label_horizon_bars": h, "purge_bars": warmup + h, "embargo_bars": 0,
            "rule": "chronological segment-boundary proposal; no window crosses a declared gap or partition; metadata only; no model access",
            "partitions": bounds, "total_bars": int(len(df)), "segments": len(segrows),
            "note": "D01-D/F01 must not freeze or use these partitions until D01-A rights PASS and KHS/KTB same-hash verification PASS."}
    summary = {"schema": "REHO-BTC-D01-TEMPORAL-v1", "created_utc": now(), "candidate_sha256": sha(DATA), "rows": int(len(df)),
               "segments": len(segrows), "gaps_gt_4h": len(gapsrows), "late_available_after_close": int(len(late)),
               "duplicates": int(df.timestamp.duplicated().sum()), "closed_true": int(df.is_closed.sum()), "imputed_true": int(df.is_imputed.sum()),
               "warmup_bars": warmup, "label_horizon_bars": h, "eligible_observations": int(sum(s["eligible_observations"] for s in segrows)),
               "mature_labels": int(sum(s["mature_labels"] for s in segrows)), "max_gap_hours": float(max([g["gap_hours"] for g in gapsrows], default=0)),
               "status": "AUDIT_ONLY_WITH_DECLARED_GAPS", "price_values_exported": False,
               "note": "Only timestamp/availability metadata used; no training, no real replay; rights HOLD blocks D01-D/F01."}
    (AUDIT / "temporal_audit.json").write_text(json.dumps(summary, indent=2), encoding="utf-8")
    (AUDIT / "partition_proposal.json").write_text(json.dumps(part, indent=2), encoding="utf-8")
    pd.DataFrame(segrows).to_csv(AUDIT / "temporal_segments.csv", index=False)
    print(json.dumps({k: summary[k] for k in ["status", "rows", "segments", "gaps_gt_4h", "late_available_after_close", "eligible_observations", "max_gap_hours"]}, indent=2))
    return summary


def synthetic():
    import d01_synthetic
    return d01_synthetic.main(str(AUDIT))


def verify():
    rights = json.loads((D01 / "rights_clearance.json").read_text()) if (D01 / "rights_clearance.json").exists() else {"status": "HOLD"}
    temporal = json.loads((AUDIT / "temporal_audit.json").read_text()) if (AUDIT / "temporal_audit.json").exists() else {"status": "HOLD"}
    p = subprocess.run([sys.executable, str(pathlib.Path(__file__).parent / "run_reho_btc_financial.py"), "--stage", "preflight"], capture_output=True, text=True)
    out = {"schema": "REHO-BTC-D01-VERIFICATION-v1", "created_utc": now(),
           "D01_A_rights": rights.get("status", "HOLD"), "D01_B_temporal": temporal.get("status", "HOLD"),
           "D01_C_synthetic": "SYNTHETIC_ONLY", "D01_D_independent_verify": "HOLD", "KHS_KTB_same_hash_verify": "NOT_RUN",
           "F01_preflight_returncode": p.returncode, "F01_started": False,
           "status": "HOLD", "reason": "D01-A rights/license HOLD; no independent KHS/KTB real-data verification; F01 remains HOLD."}
    wj(AUDIT / "verification.json", out)
    print(json.dumps(out, indent=2)); return out


def report():
    state = {"schema": "REHO-BTC-D01-REPORT-STATE-v1", "created_utc": now(), "status": "HOLD",
             "question": "Can a rights-clear, leak-free, independently reproducible BTC dataset be built?",
             "answer": "No dataset currently has a dataset_bound rights clearance and real-market replay authorization; D01 stands HOLD.",
             "passed": ["D01-A inventory completed", "D01-B temporal metadata audit completed", "D01-C synthetic-only invariants completed"],
             "hold": ["D01-A rights clearance", "D01-D KHS/KTB same-hash verification", "F01 real-data preflight"],
             "next_evidence": ["dataset_sha256-bound rights/license receipt", "owner/legal approval", "KHS and KTB same-hash replay receipt", "frozen cost/funding/unknown conditions"]}
    wj(D01 / "reports" / "report_state.json", state)
    print(json.dumps(state, indent=2)); return state


def main():
    ap = argparse.ArgumentParser(); ap.add_argument("--stage", choices=["inventory", "rights-audit", "temporal-audit", "synthetic-gap-test", "verify", "report"], required=True); a = ap.parse_args()
    return {"inventory": inventory, "rights-audit": rights_audit, "temporal-audit": temporal_audit,
            "synthetic-gap-test": synthetic, "verify": verify, "report": report}[a.stage]()


if __name__ == "__main__":
    raise SystemExit(0 if main() is not None else 1)

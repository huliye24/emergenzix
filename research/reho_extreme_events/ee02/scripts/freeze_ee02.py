#!/usr/bin/env python3
"""Freeze EE02 protocol/data before any EE02-1 model fitting or sealed evaluation."""
from __future__ import annotations
import argparse, json, pathlib, sys, time, hashlib
HERE = pathlib.Path(__file__).resolve(); EE02 = HERE.parents[1]
sys.path.insert(0, str(HERE)); import ee02_common as ee


def main():
    ap = argparse.ArgumentParser(); ap.add_argument("--config", required=True); args = ap.parse_args()
    cfg = ee.load_config(args.config); cfg_path = pathlib.Path(args.config).resolve(); data = EE02 / cfg["paths"]["data"]; now = time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime())
    files = {}
    for p in [EE02 / "PREREGISTRATION_EE02-0.md", EE02 / "PREREGISTRATION_EE02.md", cfg_path]:
        files[str(p.relative_to(EE02))] = {"sha256": ee.sha256_file(p), "bytes": p.stat().st_size}
    for p in sorted(data.glob("*")):
        if p.is_file():
            files[str(p.relative_to(EE02))] = {"sha256": ee.sha256_file(p), "bytes": p.stat().st_size}
    repro_dir = EE02 / "repro"
    for p in sorted(repro_dir.glob("*")):
        if p.is_file():
            files[str(p.relative_to(EE02))] = {"sha256": ee.sha256_file(p), "bytes": p.stat().st_size}
    code = {}
    for p in sorted((EE02 / "scripts").glob("*.py")):
        code["scripts/" + p.name] = {"sha256": ee.sha256_file(p), "bytes": p.stat().st_size}
    for p in sorted((EE02 / "tests").glob("*.py")):
        code["tests/" + p.name] = {"sha256": ee.sha256_file(p), "bytes": p.stat().st_size}
    for p in [EE02 / "matlab/reproduce_all_ee02.m"]:
        if p.exists(): code["matlab/" + p.name] = {"sha256": ee.sha256_file(p), "bytes": p.stat().st_size}
    event_stats = json.loads((data / "event_stats.json").read_text())
    checks = {"S01_processes>=30": event_stats["S01"]["primary_processes"]["processes"] >= 30,
              "S02_processes>=30": event_stats["S02"]["primary_processes"]["processes"] >= 30,
              "S03_processes>=30": event_stats["S03"]["primary_processes"]["processes"] >= 30}
    rec = {"schema": "REHO-EE02-FREEZE-v1", "created_utc": now, "seed": int(cfg["seed"]), "config": args.config,
           "preregistration": ["PREREGISTRATION_EE02-0.md", "PREREGISTRATION_EE02.md"],
           "files": files, "code_sha256": code, "event_counts": {s: event_stats[s]["primary"] for s in ["S01", "S02", "S03"]},
           "sample_adequacy": checks, "data_and_protocol_frozen_before_model_outcomes": True,
           "note": "EE02-1 data and pre-registration frozen exactly once before model inference/fitting; no sample expansion after sealed results. Code hashes are extended in final CODE_MANIFEST after implementation; this freeze binds protocol/data.",
           "status": "FROZEN" if all(checks.values()) else "UNKNOWN_INSUFFICIENT_EVENTS"}
    (EE02 / "freeze_manifest.json").write_text(json.dumps(rec, indent=2), encoding="utf-8")
    print(json.dumps({"status": rec["status"], "event_counts": rec["event_counts"], "files": len(files), "code": len(code)}, indent=2))
    if rec["status"] != "FROZEN":
        raise SystemExit(2)


if __name__ == "__main__":
    main()

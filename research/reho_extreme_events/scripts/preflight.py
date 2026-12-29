#!/usr/bin/env python3
"""EE00 preflight: environment, config, data availability and HOLD audit."""
from __future__ import annotations
import argparse, importlib.util, json, pathlib, platform, subprocess, sys, time
sys.path.insert(0, str(pathlib.Path(__file__).resolve().parent))
import ee_common as ee


def main():
    ap = argparse.ArgumentParser(description="Reho Extreme Events preflight")
    ap.add_argument("--config", required=True)
    args = ap.parse_args()
    cfg = ee.load_config(args.config)
    root = ee.ROOT
    checks = {}
    checks["config_loaded"] = True
    checks["yaml_available"] = bool(importlib.util.find_spec("yaml"))
    checks["numpy_available"] = bool(importlib.util.find_spec("numpy"))
    checks["torch_available"] = bool(importlib.util.find_spec("torch"))
    checks["chronos_local_available"] = bool(importlib.util.find_spec("chronos"))
    checks["pandas_available"] = bool(importlib.util.find_spec("pandas"))
    try:
        git_sha = subprocess.check_output(["git", "rev-parse", "HEAD"], cwd=str(root), text=True).strip()
    except Exception as e:
        git_sha = None
    model_status = {k: v.get("status") for k, v in cfg["chronos"]["models"].items()}
    files = {}
    for p in [root / "PREREGISTRATION.md", root / "configs/ee_v01.yaml", root / "data/frozen/thresholds.json",
              root / "data/frozen/event_stats.json", root / "data/frozen/simulation_verification.json"]:
        files[str(p.relative_to(root))] = {"exists": p.exists(), "sha256": ee.sha256_file(p) if p.exists() else None}
    report = {
        "schema": "REHO-EXTREME-EVENTS-PREFLIGHT-v1", "utc": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()),
        "study": cfg["study"], "seed": int(cfg["seed"]), "git_sha": git_sha, "platform": platform.platform(),
        "python": sys.version.split()[0], "checks": checks, "model_status": model_status,
        "chronos_note": "Local Windows host lacks chronos; official Chronos-3.0.0 package and cached Chronos-3-base/large + A10G are on kairos-r1. Chronos-2 and chronos-3-mini are HOLD (no weights, no network).",
        "files": files, "preflight_pass": bool(checks["config_loaded"] and checks["yaml_available"] and checks["numpy_available"]),
        "note": "Preflight confirms environment/contract; it does not create results or choose models on sealed data.",
    }
    ee.write_json(root / "results/preflight.json", report)
    print(json.dumps(report, indent=2))
    if not report["preflight_pass"]:
        raise SystemExit(2)


if __name__ == "__main__":
    main()

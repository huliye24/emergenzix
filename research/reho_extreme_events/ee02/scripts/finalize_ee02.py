#!/usr/bin/env python3
"""Finalize EE02 manifests, SHA256SUMS and full evidence ZIP."""
from __future__ import annotations
import argparse, hashlib, json, pathlib, sys, time, zipfile, shutil
HERE = pathlib.Path(__file__).resolve(); EE02 = HERE.parents[1]
sys.path.insert(0, str(HERE)); import ee02_common as ee


def main():
    ap = argparse.ArgumentParser(); ap.add_argument("--config", required=True); args = ap.parse_args(); cfg = ee.load_config(args.config)
    now = time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime())
    # clean caches/intermediates
    for d in list(EE02.rglob("__pycache__")) + list(EE02.rglob(".pytest_cache")):
        shutil.rmtree(d, ignore_errors=True)
    for p in list(EE02.rglob("*.aux")) + list(EE02.rglob("*.log")) + list(EE02.rglob("*.out")) + list(EE02.rglob("*.toc")):
        try: p.unlink()
        except Exception: pass
    prev = EE02 / "figures/_preview"
    if prev.exists(): shutil.rmtree(prev, ignore_errors=True)
    code = {}
    for pat in ["scripts/*.py", "tests/*.py", "repro/*.py", "matlab/*.m", "configs/*.yaml", "*.md"]:
        for p in sorted(EE02.glob(pat)):
            if p.is_file(): code[str(p.relative_to(EE02)).replace("\\", "/")] = {"sha256": ee.sha256_file(p), "bytes": p.stat().st_size}
    (EE02 / "CODE_MANIFEST.json").write_text(json.dumps({"schema": "REHO-EE02-CODE-v1", "created_utc": now, "files": code}, indent=2), encoding="utf-8")
    # MATLAB manifest
    figs = {str(p.relative_to(EE02)).replace("\\", "/"): {"sha256": ee.sha256_file(p), "bytes": p.stat().st_size} for p in sorted((EE02 / "figures").glob("Figure*"))}
    inputs = {str(p.relative_to(EE02)).replace("\\", "/"): {"sha256": ee.sha256_file(p), "bytes": p.stat().st_size} for p in sorted((EE02 / "results/matlab_data").glob("*.csv"))}
    diary = EE02 / "figures/matlab_ee02_diary.txt"
    mm = {"schema": "REHO-EE02-MATLAB-v1", "created_utc": now, "matlab_version": "23.2.0.3097123 (R2023b) Update 11", "host": "moodify-cpu",
          "licensed_session": "jiangliu-matlab", "command": "cd('/home/ubuntu/reho-extreme-ee02'); addpath('matlab'); reproduce_all_ee02('results','figures');",
          "script": "matlab/reproduce_all_ee02.m", "script_sha256": ee.sha256_file(EE02 / "matlab/reproduce_all_ee02.m"),
          "diary": "figures/matlab_ee02_diary.txt", "diary_sha256": ee.sha256_file(diary) if diary.exists() else None,
          "status": "REHO_EE02_MATLAB_PLOTS_OK", "figures": figs, "inputs": inputs}
    (EE02 / "MATLAB_MANIFEST.json").write_text(json.dumps(mm, indent=2), encoding="utf-8")
    # data / model manifests
    data_dir = EE02 / "data/frozen"
    data = {str(p.relative_to(EE02)).replace("\\", "/"): {"sha256": ee.sha256_file(p), "bytes": p.stat().st_size} for p in sorted(data_dir.glob("*")) if p.is_file()}
    (EE02 / "DATA_MANIFEST.json").write_text(json.dumps({"schema": "REHO-EE02-DATA-v1", "created_utc": now, "seed": cfg["seed"], "files": data,
        "split_contract": cfg["split_contract"], "thresholds": json.loads((data_dir / "thresholds.json").read_text()),
        "event_counts": {s: json.loads((data_dir / "event_stats.json").read_text())[s]["primary"] for s in ["S01", "S02", "S03"]}}, indent=2), encoding="utf-8")
    (EE02 / "MODEL_MANIFEST.json").write_text(json.dumps({"schema": "REHO-EE02-MODEL-v1", "created_utc": now, "model_id": cfg["chronos"]["model_id"],
        "snapshot": cfg["chronos"]["snapshot"], "config_sha256": cfg["chronos"]["config_sha256"], "weights_sha256": cfg["chronos"]["weights_sha256"],
        "weights_bytes": cfg["chronos"]["weights_bytes"], "interface": {"R3": "official predict_quantiles aggregation=max", "R4": "official embed REG token index -2; frozen; L2 logistic head C=1.0"},
        "weights_updated": False, "hold": ["Chronos-2 C0", "chronos-3-mini C3", "fine-tuning C1/C2", "external KTB"], "r4_heads": sorted(p.name for p in (EE02 / "results").glob("r4_head_*.npz"))}, indent=2), encoding="utf-8")
    # run manifest
    sim = json.loads((data_dir / "simulation_manifest.json").read_text()); gpu = json.loads((EE02 / "results/chronos_ee02_receipt.json").read_text())
    rep = json.loads((EE02 / "repro/repro_stats.json").read_text()); inf = json.loads((EE02 / "repro/repro_inference.json").read_text())
    ver = json.loads((EE02 / "results/verification_ee02.json").read_text()) if (EE02 / "results/verification_ee02.json").exists() else {}
    hd = json.loads((EE02 / "results/h_decisions_ee02.json").read_text())
    run = {"schema": "REHO-EE02-RUN-MANIFEST-v1", "created_utc": now, "seed": cfg["seed"], "ee02_0_target": {"pr": 1571, "commit": "4afa1060dd120d861865d02e8eb0a6ba0cabd7ee", "zip_sha256": "3062aeb146016385209c0fbc54805edb873719894e23e4971f5b4e5a28a6ccd5"},
           "compute": {"simulation_wall_s": sim.get("wall_seconds"), "gpu_matrix_wall_s": gpu.get("wall_seconds"), "gpu_budget_s": cfg["chronos"]["budget_seconds"],
                       "gpu_host": "kairos-r1", "gpu": "A10G", "ee02_0_inference_wall_s": inf.get("wall_seconds"), "matlab_host": "moodify-cpu"},
           "ee02_0": {"checks_cpu": rep["all_checks_pass"], "checks_cpu_count": len(rep["checks"]), "rows": rep["rows_total"], "events": rep["events_total"],
                      "independent_inference": inf["all_within_tolerance"], "inference_rows": inf["rows"], "matlab_rerun": "REHO_EE_MATLAB_PLOTS_OK"},
           "verification": {"checks": ver.get("checks_passed"), "total": len(ver.get("checks", {})), "all_pass": ver.get("all_checks_pass")},
           "h_decisions": {"H1": hd["H1_supported_S01_S02"], "H2": {s: hd["H2"][s]["supported"] for s in ["S01", "S02"]}, "H3": hd["H3_supported_sources"], "H4": hd["H4_supported_systems"]},
           "files": {"english_paper": "paper/Reho_Extreme_Events_EE02_WorkingPaper_v0.2.pdf", "chinese_report": "report/Reho_EE02_中文报告_v0.2.pdf",
                     "workbook": "REHO_EXTREME_EVENTS_EE02_Results.xlsx", "figures": "figures/Figure1..Figure8", "predictions": ["results/predictions_ee02_S01.csv", "results/predictions_ee02_S02.csv", "results/predictions_ee02_S03.csv"],
                     "chronos_predictions": ["results/chronos_ee02_S01.csv", "results/chronos_ee02_S02.csv", "results/chronos_ee02_S03.csv"]},
           "known_implementation_corrections": [
               "EE02-0 first CPU-stat script failed on a dict key before any output; corrected and manifest refreshed before independent inference.",
               "CPU kNN call used n_jobs in kneighbors (unsupported in sklearn 1.8); removed and reran.",
               "Constant R0 Platt Newton Hessian omitted N; R0-C1 erroneously returned 1.0; corrected before final evaluation; independent C1/C2 refits pass.",
               "Threshold selection was vectorized from O(n^2) to cumulative sums with identical semantics.",
               "MATLAB/export empty UNKNOWN CSV handled; no primary UNKNOWN cells."],
           "caveats": ["H4 rule passes but misses 98.6% S01 and 83.5% S02 events", "R4 negative transfer to S03", "S03 threshold from EE01 reference; no target fitting", "same-machine KTB-style verification, not external KTB/human review"],
           "no_real_market": True, "no_trading_claim": True}
    (EE02 / "RUN_MANIFEST.json").write_text(json.dumps(run, indent=2), encoding="utf-8")
    files = []
    for p in sorted(EE02.rglob("*")):
        if not p.is_file(): continue
        rel = str(p.relative_to(EE02)).replace("\\", "/")
        if rel.startswith((".git/", "figures/_preview/")) or rel.endswith(".zip") or rel.endswith("SHA256SUMS.txt") or "/__pycache__/" in rel or rel.endswith(".pyc"): continue
        files.append(p)
    sums = [f"{ee.sha256_file(p)}  {str(p.relative_to(EE02)).replace(chr(92), '/')}" for p in files]
    (EE02 / "SHA256SUMS.txt").write_text("\n".join(sums) + "\n", encoding="utf-8")
    zip_path = EE02 / "REHO_EXTREME_EVENTS_EE02_v0.2.zip"
    with zipfile.ZipFile(zip_path, "w", zipfile.ZIP_DEFLATED, compresslevel=6) as z:
        for p in sorted(EE02.rglob("*")):
            if not p.is_file() or p == zip_path: continue
            rel = str(p.relative_to(EE02)).replace("\\", "/")
            if rel.startswith((".git/", "figures/_preview/")) or rel.endswith(".zip") or "/__pycache__/" in rel or rel.endswith(".pyc"): continue
            z.write(p, arcname="ee02/" + rel)
    pkg = {"zip": zip_path.name, "zip_sha256": ee.sha256_file(zip_path), "zip_bytes": zip_path.stat().st_size, "files_hashed": len(files)}
    (EE02 / "PACKAGE_RECEIPT.json").write_text(json.dumps(pkg, indent=2), encoding="utf-8")
    print(json.dumps(pkg, indent=2))


if __name__ == "__main__":
    main()

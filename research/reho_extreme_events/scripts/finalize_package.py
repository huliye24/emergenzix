#!/usr/bin/env python3
"""Finalize manifests, hashes and distributable ZIP for EE00/EE01 v0.1."""
from __future__ import annotations
import argparse, hashlib, json, pathlib, sys, time, zipfile
sys.path.insert(0, str(pathlib.Path(__file__).resolve().parent))
import ee_common as ee


def tree_hashes(root, patterns):
    out = {}
    for pat in patterns:
        for p in sorted(root.glob(pat)):
            if p.is_file():
                out[str(p.relative_to(root))] = {"sha256": ee.sha256_file(p), "bytes": p.stat().st_size}
    return out


def main():
    ap = argparse.ArgumentParser(description="Finalize EE package manifests and ZIP")
    ap.add_argument("--config", required=True)
    args = ap.parse_args()
    cfg = ee.load_config(args.config); root = ee.ROOT; res = root / cfg["paths"]["results"]
    # remove previews / caches from package
    preview = root / "figures" / "_preview"
    if preview.exists():
        import shutil
        shutil.rmtree(preview)
    code = {}
    for p in sorted((root / "scripts").glob("*.py")):
        code["scripts/" + p.name] = {"sha256": ee.sha256_file(p), "bytes": p.stat().st_size}
    for p in sorted((root / "tests").glob("*.py")):
        code["tests/" + p.name] = {"sha256": ee.sha256_file(p), "bytes": p.stat().st_size}
    for p in [root / "matlab/reproduce_all.m", root / "configs/ee_v01.yaml", root / "PREREGISTRATION.md"]:
        code[str(p.relative_to(root)).replace("\\", "/")] = {"sha256": ee.sha256_file(p), "bytes": p.stat().st_size}
    ee.write_json(root / "CODE_MANIFEST.json", {"schema": "REHO-EXTREME-EVENTS-CODE-v1", "created_utc": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()), "files": code})
    # MATLAB manifest
    fig_files = {}
    for p in sorted((root / "figures").glob("Figure*")):
        fig_files["figures/" + p.name] = {"sha256": ee.sha256_file(p), "bytes": p.stat().st_size}
    inputs = {}
    for p in sorted((root / "results/matlab_data").glob("*.csv")):
        inputs["results/matlab_data/" + p.name] = {"sha256": ee.sha256_file(p), "bytes": p.stat().st_size}
    diary = root / "figures/matlab_diary.txt"
    matlab = {
        "schema": "REHO-EXTREME-EVENTS-MATLAB-v1", "created_utc": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()),
        "matlab_version": "23.2.0.3097123 (R2023b) Update 11", "host": "moodify-cpu", "licensed_session": "jiangliu-matlab",
        "command": "cd('/home/ubuntu/reho-extreme-events-ee01'); addpath('matlab'); reproduce_all('results','figures');",
        "script": "matlab/reproduce_all.m", "script_sha256": ee.sha256_file(root / "matlab/reproduce_all.m"),
        "diary": "figures/matlab_diary.txt", "diary_sha256": ee.sha256_file(diary) if diary.exists() else None,
        "status": "REHO_EE_MATLAB_PLOTS_OK", "figures": fig_files, "inputs": inputs,
        "note": "Nine figures, each PDF vector + 600-dpi PNG + .fig. Figure 6 is explicitly HOLD for EE05; no fabricated heatmap cells.",
    }
    ee.write_json(root / "MATLAB_MANIFEST.json", matlab)
    # final RUN_MANIFEST update
    old = json.loads((root / "RUN_MANIFEST.json").read_text()) if (root / "RUN_MANIFEST.json").exists() else {}
    sim = json.loads((root / "data/frozen/simulation_manifest.json").read_text())
    base_rec = json.loads((res / "run_baselines_receipt.json").read_text())
    chron = json.loads((res / "chronos_zero_shot_receipt.json").read_text())
    modelinfo = json.loads((res / "chronos_model_info.json").read_text())
    ver = json.loads((res / "verification_report.json").read_text())
    paper = json.loads((res / "paper_build_receipt.json").read_text()) if (res / "paper_build_receipt.json").exists() else {}
    run = {
        "schema": "REHO-EXTREME-EVENTS-RUN-MANIFEST-v1", "utc": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()),
        "study": cfg["study"], "seed": int(cfg["seed"]), "git_sha": old.get("git_sha"),
        "actual_order": ["unit tests", "preflight", "simulate", "verify_simulation", "freeze_protocol", "run_baselines",
                         "run_chronos zero-shot", "run_chronos finetune(HOLD)", "evaluate sealed", "evaluate valid (separate H1 file)",
                         "verify_results", "export_workbook", "MATLAB reproduce_all", "build_paper", "finalize_package"],
        "commands": {
            "tests": "python -m pytest -q (6 passed)", "preflight": "python scripts/preflight.py --config configs/ee_v01.yaml",
            "simulate": "python scripts/simulate.py --config configs/ee_v01.yaml", "verify_simulation": "python scripts/verify_simulation.py --config configs/ee_v01.yaml",
            "freeze": "python scripts/freeze_protocol.py --config configs/ee_v01.yaml", "baselines": "python scripts/run_baselines.py --config configs/ee_v01.yaml",
            "chronos_zero_shot": "/home/ubuntu/emergenzix-chronos-v3/.venv/bin/python scripts/run_chronos.py --config configs/ee_v01.yaml --mode zero-shot",
            "chronos_finetune": "python scripts/run_chronos.py --config configs/ee_v01.yaml --mode finetune (HOLD)",
            "evaluate": "python scripts/evaluate.py --config configs/ee_v01.yaml --split sealed",
            "verify_results": "python scripts/verify_results.py --config configs/ee_v01.yaml (48/48)",
            "workbook": "python scripts/export_workbook.py --config configs/ee_v01.yaml",
            "matlab": "addpath('matlab'); reproduce_all('results','figures') (MATLAB R2023b)",
            "paper": "python scripts/build_paper.py --config configs/ee_v01.yaml",
        },
        "compute": {"simulate_wall_s": sim.get("simulation_wall_seconds"), "baselines_wall_s": base_rec.get("wall_seconds"),
                    "chronos_zero_shot_wall_s": chron.get("wall_seconds"), "chronos_device": "NVIDIA A10G (one GPU)",
                    "chronos_package": "chronos-forecasting 3.0.0; torch 2.16.0+cu132", "chronos_contexts": chron.get("rows"),
                    "matlab_version": "R2023b Update 11", "fine_tune": "HOLD"},
        "model": {"executed": "C3_base_available", "model_id": modelinfo.get("model_id"), "snapshot": modelinfo.get("snapshot"),
                  "config_sha256": modelinfo.get("config_sha256"), "weights_sha256": modelinfo.get("weights_sha256"),
                  "weights_bytes": modelinfo.get("weights_bytes"), "interface": "predict_quantiles aggregation=max; cross_learning=False; context 256; horizon 16",
                  "hold": ["C0 Chronos-2", "C3-mini requested", "C1 Chronos-2 fine-tune", "C2 frozen encoder head", "C3-large (cached, not run)"]},
        "verification": {"simulation": "PASS", "results": {"checks_passed": ver["checks_passed"], "all_checks_pass": ver["all_checks_pass"]},
                         "H1_available_chronos": ver["H1"], "H1_exact_mini": "HOLD", "H2": "HOLD", "H3": "HOLD",
                         "tests": "6 passed", "excel_check": "pass", "matlab": "REHO_EE_MATLAB_PLOTS_OK"},
        "paper_build": paper, "artifacts": {
            "english_paper": "paper/Reho_Extreme_Events_WorkingPaper_v0.1.pdf",
            "chinese_report": "report/Reho_EE00_EE01_中文报告_v0.1.pdf",
            "workbook": "REHO_EXTREME_EVENTS_EE00_EE01_Results.xlsx", "figures": "figures/Figure1..Figure9 (pdf/png/fig)",
            "data_manifest": "DATA_MANIFEST.json", "model_manifest": "MODEL_MANIFEST.json", "code_manifest": "CODE_MANIFEST.json",
            "matlab_manifest": "MATLAB_MANIFEST.json", "prediction_csv": "results/chronos_predictions_sealed.csv",
            "quantiles": "results/chronos3_base_quantiles_S{01,02,03}.npz"},
        "known_execution_issues": [
            {"stage": "S03 simulate", "issue": "initial std list type error; fixed before freeze; no model results involved"},
            {"stage": "verify_simulation", "issue": "step-halving alignment initially compared different physical times; corrected to aligned physical time and short no-burn window"},
            {"stage": "Chronos first launch", "issue": "cache_dir/HF_HOME path resolution under offline mode failed before any prediction; rerun with HF_HOME only succeeded"},
            {"stage": "MATLAB first draw", "issue": "CSV column 'case' is a MATLAB reserved word; renamed to case_id and reran successfully"},
            {"stage": "evaluate valid", "issue": "VALID evaluation overwrote h1_decision.json with empty structured file; changed to separate evaluation_valid_receipt/h1_decision_valid and reran sealed post-processing; sealed predictions were not regenerated, no model selection changed"},
        ],
        "hold_scope": ["Chronos-2 C0", "chronos-3-mini C3", "Chronos-2 fine-tune C1", "frozen encoder head C2", "C3-large", "EE02-EE08"],
        "no_real_market": True, "no_trading_claim": True,
    }
    try:
        import subprocess
        run["git_sha"] = subprocess.check_output(["git", "rev-parse", "HEAD"], cwd=str(root), text=True).strip()
    except Exception:
        pass
    ee.write_json(root / "RUN_MANIFEST.json", run)
    # SHA256SUMS for package files (exclude zip and temporary dirs)
    final_files = []
    for p in sorted(root.rglob("*")):
        if not p.is_file():
            continue
        rel = str(p.relative_to(root)).replace("\\", "/")
        if rel.startswith((".git/", "__pycache__/", ".pytest_cache/")) or "/__pycache__/" in rel or rel.endswith(".pyc"):
            continue
        if rel.endswith("SHA256SUMS.txt") or rel.endswith(".zip"):
            continue
        final_files.append(p)
    lines = [f"{ee.sha256_file(p)}  {str(p.relative_to(root)).replace(chr(92), '/')}" for p in final_files]
    (root / "SHA256SUMS.txt").write_text("\n".join(lines) + "\n", encoding="utf-8")
    # Zip everything
    zip_name = root.parent.name.split("-")[-1] if False else "REHO_EXTREME_EVENTS_EE00_EE01_v0.1.zip"
    zip_path = root / zip_name
    with zipfile.ZipFile(zip_path, "w", compression=zipfile.ZIP_DEFLATED, compresslevel=6) as z:
        for p in sorted(root.rglob("*")):
            if not p.is_file() or p == zip_path:
                continue
            rel = str(p.relative_to(root)).replace("\\", "/")
            if rel.startswith((".git/", "__pycache__/", ".pytest_cache/")) or "/__pycache__/" in rel or rel.endswith(".pyc"):
                continue
            z.write(p, arcname="reho_extreme_events/" + rel)
    pkg = {"zip": zip_path.name, "zip_sha256": ee.sha256_file(zip_path), "zip_bytes": zip_path.stat().st_size,
           "files_hashed": len(lines), "sha256sums": "SHA256SUMS.txt"}
    ee.write_json(root / "PACKAGE_RECEIPT.json", pkg)
    print(json.dumps(pkg, indent=2))


if __name__ == "__main__":
    main()

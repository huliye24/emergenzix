#!/usr/bin/env python3
"""EE00 freeze: preregistration, data manifest and model HOLD contract."""
from __future__ import annotations
import argparse, json, pathlib, sys, time
sys.path.insert(0, str(pathlib.Path(__file__).resolve().parent))
import ee_common as ee


def main():
    ap = argparse.ArgumentParser(description="Freeze Reho Extreme Events protocol/data before model outcomes")
    ap.add_argument("--config", required=True)
    args = ap.parse_args()
    cfg = ee.load_config(args.config)
    root = ee.ROOT
    pre = root / "PREREGISTRATION.md"
    if not pre.exists():
        raise FileNotFoundError("PREREGISTRATION.md missing; write preregistration before freeze")
    data_dir = root / cfg["paths"]["data"]
    needed = ["S01.npz", "S02.npz", "S03.npz", "thresholds.json", "event_stats.json", "simulation_manifest.json", "simulation_verification.json"]
    for n in needed:
        if not (data_dir / n).exists():
            raise FileNotFoundError(f"missing EE00 artifact: {n}")
    ver = json.loads((data_dir / "simulation_verification.json").read_text())
    if not ver.get("all_checks_pass"):
        raise RuntimeError("simulation verification did not pass")
    thresholds = json.loads((data_dir / "thresholds.json").read_text())
    event_stats = json.loads((data_dir / "event_stats.json").read_text())
    files = {}
    for p in [root / "PREREGISTRATION.md", root / "configs/ee_v01.yaml", root / "docs/MATH_MODEL.md", root / "docs/literature_review.md"]:
        files[str(p.relative_to(root))] = {"sha256": ee.sha256_file(p), "bytes": p.stat().st_size}
    for s in ["S01", "S02", "S03"]:
        p = data_dir / f"{s}.npz"
        files[str(p.relative_to(root))] = {"sha256": ee.sha256_file(p), "bytes": p.stat().st_size}
    for n in ["thresholds.json", "event_stats.json", "simulation_manifest.json", "simulation_verification.json"]:
        p = data_dir / n
        files[str(p.relative_to(root))] = {"sha256": ee.sha256_file(p), "bytes": p.stat().st_size}
    code = {}
    for p in sorted((root / "scripts").glob("*.py")):
        code[p.name] = ee.sha256_file(p)
    data_manifest = {
        "schema": "REHO-EXTREME-EVENTS-DATA-MANIFEST-v1", "study": cfg["study"], "seed": int(cfg["seed"]),
        "created_utc": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()),
        "systems": {s: {"name": cfg["systems"][s]["name"], "params": cfg["systems"][s]["params"],
                         "observable": cfg["systems"][s]["observable"], "dt": cfg["systems"][s]["dt"],
                         "burn_in_steps": cfg["systems"][s]["burn_in_steps"], "n_obs": cfg["systems"][s]["n_obs"],
                         "sealed_trajectories": event_stats[s]["sealed_trajectories"],
                         "event_processes_q99": event_stats[s]["event_processes_q99"],
                         "event_trajectories_q99": event_stats[s]["event_trajectories_q99"],
                         "primary_evaluation": event_stats[s]["primary_evaluation"],
                         "expansion": event_stats[s]["expansion"], "thresholds": thresholds[s]} for s in ["S01", "S02", "S03"]},
        "events": "E=1[max future h > u]; primary L=256,h=16,u99,noise=0; non-overlap future windows; current-extreme excluded; event process gap=16",
        "split_contract": cfg["split_contract"], "noise_contract": cfg["noise"],
        "leakage_contract": "TRAIN/reference only for thresholds/scales/model fitting; VALID only for baseline selection; SEALED untouched until EE01 evaluation; S03 never trains/fine-tunes.",
        "files": files, "simulation_verification_all_pass": True,
    }
    ee.write_json(root / "DATA_MANIFEST.json", data_manifest)
    model_manifest = {
        "schema": "REHO-EXTREME-EVENTS-MODEL-MANIFEST-v1", "created_utc": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()),
        "chronos_package": "chronos-forecasting 3.0.0 on kairos-r1 venv; torch 2.16.0+cu132; CUDA A10G",
        "models": cfg["chronos"]["models"], "cache_dir": cfg["chronos"]["cache_dir"],
        "hold_note": "C0 Chronos-2, C3-mini, C1/C2 fine-tuning and C3-large are HOLD/NOT_RUN for EE01; C3-base is the only available Chronos checkpoint executed. No substitute is presented as an exact requested model.",
        "interface": {"aggregation": cfg["chronos"]["aggregation"], "cross_learning": cfg["chronos"]["cross_learning"],
                       "context_length": cfg["chronos"]["context_length"], "prediction_length": cfg["chronos"]["prediction_length"],
                       "quantile_levels": cfg["chronos"]["quantile_levels"]},
    }
    ee.write_json(root / "MODEL_MANIFEST.json", model_manifest)
    freeze = {
        "schema": "REHO-EXTREME-EVENTS-FREEZE-v1", "study": cfg["study"], "seed": int(cfg["seed"]),
        "created_utc": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()),
        "preregistration_sha256": ee.sha256_file(pre), "config_sha256": ee.sha256_file(root / "configs/ee_v01.yaml"),
        "code_sha256": code, "data_files": files, "data_manifest_sha256": ee.sha256_file(root / "DATA_MANIFEST.json"),
        "model_manifest_sha256": ee.sha256_file(root / "MODEL_MANIFEST.json"),
        "hold": ["C0 Chronos-2 zero-shot", "C3_mini requested", "C1 Chronos-2 fine-tune", "C2 frozen encoder + head", "C3_large available not run"],
        "available_chronos": ["C3_base_available"],
        "sealed_evaluated": False,
        "note": "Frozen after EE00 simulation/validation and before baseline/Chronos/sealed evaluation. Expansion was triggered only by event-count thresholds (S02 and S03 once).",
    }
    ee.write_json(root / "results/freeze_manifest.json", freeze)
    print(json.dumps({"frozen": True, "prereg_sha256": freeze["preregistration_sha256"],
                      "data_manifest_sha256": freeze["data_manifest_sha256"], "code_files": len(code),
                      "hold_models": len(freeze["hold"])}, indent=2))


if __name__ == "__main__":
    main()

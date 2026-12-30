#!/usr/bin/env python3
"""EE03-A new independent worlds with history-only noise and mechanism shifts."""
from __future__ import annotations
import argparse, copy, json, pathlib, sys, time, hashlib
import numpy as np
HERE = pathlib.Path(__file__).resolve(); EE = HERE.parents[1]
sys.path.insert(0, str(HERE)); import ee03a_common as ee

CODES = {"train": 0, "tune": 3, "calibration": 4, "sealed": 2, "dev": 5}


def make_origins(y, u, L=64, h=16):
    rows = ee.evaluation_origins(y, u, L, h, True)
    elig = [r for r in rows if r["eligible"]]
    return {"origins": len(rows), "eligible": len(elig), "events": int(sum(r["label"] for r in elig)),
            "event_rate": float(np.mean([r["label"] for r in elig])) if elig else None}


def main():
    ap = argparse.ArgumentParser(); ap.add_argument("--config", required=True); args = ap.parse_args()
    cfg = ee.load_config(args.config); data = EE / cfg["paths"]["data"]; data.mkdir(parents=True, exist_ok=True)
    t0 = time.time(); thresholds = {}; stats = {}
    for system in ["S01", "S02"]:
        y = {}
        for split in ["train", "tune", "calibration", "sealed"]:
            n = int(cfg["split_contract"][system][split]); print(f"[{system}] {split} n={n}", flush=True)
            arr, _, _ = ee.simulate_split(cfg, system, n, CODES[split], seed=int(cfg["seed"]), indices=list(range(n)))
            y[f"{split}_y"] = arr
        th = ee.thresholds_from_y(y["train_y"], (0.95, 0.99)); thresholds[system] = th
        # history-noise variants: noisy full series for context construction; labels always use clean series
        for level in cfg["noise"]["levels"][1:]:
            rngs = [ee.rng_for(int(cfg["seed"]), ee.SYSTEM_CODES[system], int(cfg["noise"]["tag"]), int(round(level * 100)), ti)
                    for ti in range(y["sealed_y"].shape[0])]
            y[f"noise_{int(round(level*100)):03d}_sealed_y"] = y["sealed_y"] + np.asarray(
                [r.normal(0.0, level * th["scale"], y["sealed_y"].shape[1]) for r in rngs])
        for sev in ["mild", "severe"]:
            c = copy.deepcopy(cfg); c["systems"][system]["params"].update(cfg["mechanism"][system][sev])
            arr, _, _ = ee.simulate_split(c, system, int(cfg["split_contract"][system]["sealed"]), CODES["sealed"],
                                          seed=int(cfg["seed"]), indices=list(range(int(cfg["split_contract"][system]["sealed"]))))
            y[f"mech_{sev}_sealed_y"] = arr
        proc = ee.count_event_processes(y["sealed_y"], th["q99"], int(cfg["evaluation"]["event_process_gap_steps"]))
        stats[system] = {"thresholds": th, "primary": make_origins(y["sealed_y"], th["q99"]),
                         "sealed_processes": proc["processes"], "sealed_event_trajectories": proc["trajectories_with_event"],
                         "tune": make_origins(y["tune_y"], th["q99"]), "calibration": make_origins(y["calibration_y"], th["q99"]),
                         "mechanism": {sev: make_origins(y[f"mech_{sev}_sealed_y"], th["q99"]) for sev in ["mild", "severe"]},
                         "sealed_trajectories": {k: int(y[f"{k}_y"].shape[0]) for k in ["train", "tune", "calibration", "sealed"]}}
        np.savez_compressed(data / f"{system}.npz", **y)
        print(f"{system} processes={proc['processes']} events={stats[system]['primary']['events']} mech={ {k: stats[system]['mechanism'][k]['events'] for k in ['mild','severe']} }", flush=True)
    # S03 dev and sealed, fixed EE01/EE02 physical threshold
    s3 = cfg["thresholds"]["s03"]; th3 = {"q95": s3["u95"], "q99": s3["u99"], "scale": s3["scale"]}; thresholds["S03"] = th3
    y3 = {}
    for split in ["dev", "sealed"]:
        n = int(cfg["split_contract"]["S03"][split]); print(f"[S03] {split} n={n}", flush=True)
        arr, _, _ = ee.simulate_split(cfg, "S03", n, CODES[split], seed=int(cfg["seed"]), indices=list(range(n)))
        y3[f"{split}_y"] = arr
    np.savez_compressed(data / "S03.npz", **y3)
    proc3 = ee.count_event_processes(y3["sealed_y"], th3["q99"], 16)
    stats["S03"] = {"thresholds": th3, "primary": make_origins(y3["sealed_y"], th3["q99"]),
                    "dev": make_origins(y3["dev_y"], th3["q99"]), "sealed_processes": proc3["processes"],
                    "sealed_event_trajectories": proc3["trajectories_with_event"], "sealed_trajectories": {"dev": 128, "sealed": 128}}
    (data / "thresholds.json").write_text(json.dumps(thresholds, indent=2), encoding="utf-8")
    (data / "event_stats.json").write_text(json.dumps(stats, indent=2), encoding="utf-8")
    files = {p.name: {"sha256": hashlib.sha256(p.read_bytes()).hexdigest(), "bytes": p.stat().st_size} for p in sorted(data.glob("*.npz"))}
    (data / "simulation_manifest.json").write_text(json.dumps({"schema": "REHO-EE03A-DATA-v1", "seed": int(cfg["seed"]),
        "config_sha256": hashlib.sha256(pathlib.Path(args.config).read_bytes()).hexdigest(), "files": files,
        "thresholds": thresholds, "event_stats": stats, "wall_seconds": round(time.time() - t0, 3),
        "noise_note": "noise series stored for context construction; future labels/threshold/origins from clean sealed world"}, indent=2), encoding="utf-8")
    print(json.dumps({"wall_s": round(time.time() - t0, 1), "S01": stats["S01"]["primary"], "S02": stats["S02"]["primary"],
                      "S03": stats["S03"]["primary"], "processes": {s: stats[s]["sealed_processes"] for s in ["S01", "S02", "S03"]}}, indent=2))


if __name__ == "__main__":
    main()

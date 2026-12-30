#!/usr/bin/env python3
"""EE02 new independent trajectory simulation (nominal + one-factor shifts)."""
from __future__ import annotations
import argparse, copy, json, pathlib, sys, time
import numpy as np

HERE = pathlib.Path(__file__).resolve(); EE02 = HERE.parents[1]
sys.path.insert(0, str(HERE))
import ee02_common as ee

SPLIT_CODE = {"train": 0, "tune": 3, "calibration": 4, "sealed": 2}


def event_summary(cfg, y, u, L, h):
    rows = ee.evaluation_origins(y, u, L, h, True)
    elig = [r for r in rows if r["eligible"]]
    return {"n_origins": len(rows), "n_eligible": len(elig), "n_events": int(sum(r["label"] for r in elig)),
            "event_rate": float(np.mean([r["label"] for r in elig])) if elig else None,
            "event_trajectories": int(len({r["trajectory"] for r in elig if r["label"] == 1}))}


def main():
    ap = argparse.ArgumentParser(); ap.add_argument("--config", required=True); args = ap.parse_args()
    cfg = ee.load_config(args.config); data_dir = EE02 / cfg["paths"]["data"]; data_dir.mkdir(parents=True, exist_ok=True)
    t0 = time.time(); thresholds = {}; event_stats = {}; arrays_by_system = {}
    for system in ["S01", "S02"]:
        sy = cfg["systems"][system]; seed = int(cfg["seed"]); y = {}
        for split in ["train", "tune", "calibration", "sealed"]:
            n = int(cfg["split_contract"][system][split])
            print(f"[{system}] nominal {split} n={n}", flush=True)
            arr, _, _ = ee.simulate_split(cfg, system, n, SPLIT_CODE[split], seed=seed,
                                          indices=list(range(n)))
            y[split] = arr
        y["train_y"] = y.pop("train"); y["tune_y"] = y.pop("tune"); y["calibration_y"] = y.pop("calibration"); y["sealed_y"] = y.pop("sealed")
        src = y["train_y"]; th = ee.thresholds_from_y(src, (0.95, 0.99))
        thresholds[system] = th
        # mechanism shifted sealed (same seed stream/index; nominal threshold)
        for sev in ["mild", "severe"]:
            c = copy.deepcopy(cfg); c["systems"][system]["params"].update(cfg["mechanism"][system][sev])
            arr, _, _ = ee.simulate_split(c, system, int(cfg["split_contract"][system]["sealed"]), SPLIT_CODE["sealed"],
                                          seed=seed, indices=list(range(int(cfg["split_contract"][system]["sealed"]))))
            y[f"mech_{sev}_sealed_y"] = arr
        # noise shifted sealed (nominal threshold/scale; deterministic noise)
        scale = th["scale"]
        for level in cfg["noise"]["shifted"]:
            rngs = [ee.rng_for(seed, ee.SYSTEM_CODES[system], int(cfg["noise"]["tag"]), int(round(level * 100)), ti)
                    for ti in range(y["sealed_y"].shape[0])]
            y[f"noise_{int(round(level*100)):03d}_sealed_y"] = y["sealed_y"] + np.asarray(
                [r.normal(0, level * scale, y["sealed_y"].shape[1]) for r in rngs])
        # primary event statistics and all nominal L/h counts
        es = {"thresholds": th, "primary": event_summary(cfg, y["sealed_y"], th["q99"], 64, 16),
              "primary_processes": ee.count_event_processes(y["sealed_y"], th["q99"], int(cfg["evaluation"]["event_process_gap_steps"])),
              "tune_primary": event_summary(cfg, y["tune_y"], th["q99"], 64, 16),
              "calibration_primary": event_summary(cfg, y["calibration_y"], th["q99"], 64, 16),
              "extra": {}}
        for name, st in cfg["evaluation"]["settings"].items():
            if st.get("shift"): continue
            es["extra"][name] = {"sealed": event_summary(cfg, y["sealed_y"], th["q99"], int(st["L"]), int(st["h"])),
                                 "calibration": event_summary(cfg, y["calibration_y"], th["q99"], int(st["L"]), int(st["h"])),
                                 "tune": event_summary(cfg, y["tune_y"], th["q99"], int(st["L"]), int(st["h"]))}
        classes = {sl: int(y[f"{sl}_y"].shape[0]) for sl in ["train", "tune", "calibration", "sealed"]}
        es["sealed_trajectories"] = classes
        event_stats[system] = es
        arrays_by_system[system] = y
    # S03: 128 independent sealed only; threshold from frozen EE01 reference
    system = "S03"; n = int(cfg["split_contract"]["S03"]["sealed"])
    print(f"[S03] sealed n={n}", flush=True)
    arr, local, _ = ee.simulate_split(cfg, system, n, SPLIT_CODE["sealed"], seed=int(cfg["seed"]), indices=list(range(n)))
    s3 = cfg["thresholds"]["s03"]; th = {"q95": s3["u95"], "q99": s3["u99"], "scale": s3["scale"]}
    thresholds["S03"] = th; arrays_by_system["S03"] = {"sealed_y": arr, "sealed_local": local}
    event_stats["S03"] = {"thresholds": th, "primary": event_summary(cfg, arr, th["q99"], 64, 16),
                          "primary_processes": ee.count_event_processes(arr, th["q99"], int(cfg["evaluation"]["event_process_gap_steps"])),
                          "sealed_trajectories": {"sealed": n}, "note": "threshold from EE01 isolated reference; no S03 target fitting"}
    for system in ["S01", "S02", "S03"]:
        np.savez_compressed(data_dir / f"{system}.npz", **arrays_by_system[system])
    (data_dir / "thresholds.json").write_text(json.dumps(thresholds, indent=2), encoding="utf-8")
    (data_dir / "event_stats.json").write_text(json.dumps(event_stats, indent=2), encoding="utf-8")
    # minimal data manifest
    import hashlib
    files = {}
    for system in ["S01", "S02", "S03"]:
        p = data_dir / f"{system}.npz"; files[p.name] = {"sha256": hashlib.sha256(p.read_bytes()).hexdigest(), "bytes": p.stat().st_size}
    manifest = {"schema": "REHO-EE02-DATA-MANIFEST-v1", "seed": int(cfg["seed"]), "config": str(pathlib.Path(args.config)),
                "config_sha256": hashlib.sha256(pathlib.Path(args.config).read_bytes()).hexdigest(),
                "created_utc": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()), "files": files,
                "thresholds": thresholds, "event_stats": event_stats, "wall_seconds": round(time.time() - t0, 3)}
    (data_dir / "simulation_manifest.json").write_text(json.dumps(manifest, indent=2), encoding="utf-8")
    print(json.dumps({"wall_s": manifest["wall_seconds"], "S01": event_stats["S01"]["primary"], "S02": event_stats["S02"]["primary"],
                      "S03": event_stats["S03"]["primary"], "S01_processes": event_stats["S01"]["primary_processes"]["processes"],
                      "S02_processes": event_stats["S02"]["primary_processes"]["processes"], "S03_processes": event_stats["S03"]["primary_processes"]["processes"]}, indent=2))


if __name__ == "__main__":
    main()

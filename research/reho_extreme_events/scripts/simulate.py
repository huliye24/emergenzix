#!/usr/bin/env python3
"""EE00: simulate and freeze the nonlinear dynamical-system laboratory data.

Inputs: configs/ee_v01.yaml.  Outputs: data/frozen/{S01,S02,S03}.npz,
thresholds.json, event_stats.json, simulation_manifest.json.
No model fitting or model results are performed here.
"""
from __future__ import annotations
import argparse, json, time, pathlib, sys
import numpy as np

sys.path.insert(0, str(pathlib.Path(__file__).resolve().parent))
import ee_common as ee


def make_system_data(cfg: dict, system: str, t_start: float):
    sysc = cfg["systems"][system]
    seed = int(cfg["seed"])
    counts = sysc["counts"]
    out = {}
    ic = {}
    # standard splits
    if system in ("S01", "S02"):
        for split, key in [("train", "train_y"), ("valid", "valid_y"), ("sealed", "sealed_y")]:
            n = int(counts[split]); print(f"[{system}] simulate {split} n={n}", flush=True)
            y, loc, ini = ee.simulate_split(cfg, system, n, ee.SPLIT_CODES[split])
            out[key] = y; ic[f"{split}_ic"] = ini
            if loc is not None: out[f"{split}_local"] = loc
        out.update(ic)
        threshold_source = out["train_y"]
        threshold_split = "train"
    else:
        n_ref = int(counts["reference"])
        print(f"[{system}] simulate reference n={n_ref}", flush=True)
        y_ref, loc_ref, ini_ref = ee.simulate_split(cfg, system, n_ref, ee.SPLIT_CODES["reference"])
        out["reference_y"] = y_ref; out["reference_ic"] = ini_ref
        if loc_ref is not None: out["reference_local"] = loc_ref
        n = int(counts["sealed"])
        print(f"[{system}] simulate sealed n={n}", flush=True)
        y_s, loc_s, ini_s = ee.simulate_split(cfg, system, n, ee.SPLIT_CODES["sealed"], indices=list(range(n)))
        out["sealed_y"] = y_s; out["sealed_ic"] = ini_s
        if loc_s is not None: out["sealed_local"] = loc_s
        threshold_source = out["reference_y"]
        threshold_split = "reference"
    thresholds = ee.thresholds_from_y(threshold_source, cfg["thresholds"]["quantiles"])
    u99 = thresholds["q99"]; gap = int(cfg["evaluation"]["event_process_gap_steps"])
    # pre-registered event-count-only sealed expansion
    expansion = {"triggered": False, "batches": 0, "initial_sealed": int(out["sealed_y"].shape[0]), "final_sealed": int(out["sealed_y"].shape[0])}
    if system in ("S01", "S02"):
        initial_indices = list(range(int(counts["sealed"])))
        current_n = int(counts["sealed"])
    else:
        initial_indices = list(range(int(counts["sealed"])))
        current_n = int(counts["sealed"])
    ev = ee.count_event_processes(out["sealed_y"], u99, gap)
    def _peval():
        return ee.primary_eval_table(cfg, system, out["sealed_y"], u99)
    pev = _peval()
    max_sealed = int(cfg["evaluation"]["max_sealed_trajectories"])
    batch = int(cfg["evaluation"]["expansion_batch_trajectories"])
    while (ev["processes"] < int(cfg["evaluation"]["min_event_processes"])
           or ev["trajectories_with_event"] < int(cfg["evaluation"]["min_event_trajectories"])
           or pev["n_events_eligible"] < int(cfg["evaluation"]["min_primary_eligible_events"])
           or pev["n_event_trajectories_eligible"] < int(cfg["evaluation"]["min_primary_event_trajectories"])) and current_n < max_sealed:
        add = min(batch, max_sealed - current_n)
        idxs = list(range(current_n, current_n + add))
        print(f"[{system}] event count low; expansion batch indices {idxs[0]}..{idxs[-1]}", flush=True)
        y_add, loc_add, ini_add = ee.simulate_split(cfg, system, add, ee.SPLIT_CODES["sealed"], indices=idxs)
        out["sealed_y"] = np.concatenate([out["sealed_y"], y_add], axis=0)
        out["sealed_ic"] = np.concatenate([out["sealed_ic"], ini_add], axis=0)
        if loc_add is not None:
            out["sealed_local"] = np.concatenate([out["sealed_local"], loc_add], axis=0)
        current_n += add
        expansion["triggered"] = True; expansion["batches"] += 1
        ev = ee.count_event_processes(out["sealed_y"], u99, gap)
        pev = _peval()
    expansion["final_sealed"] = int(out["sealed_y"].shape[0])
    expansion["event_processes"] = ev["processes"]
    expansion["trajectories_with_event"] = ev["trajectories_with_event"]
    expansion["primary_eligible_events"] = pev["n_events_eligible"]
    expansion["primary_event_trajectories"] = pev["n_event_trajectories_eligible"]
    # noise variants for sealed test only (future EE05; clean primary untouched)
    noise = {}
    for level in cfg["noise"]["sealed_variants"]:
        key = f"sealed_noise_{level}"
        rngs = [ee.rng_for(seed, ee.SYSTEM_CODES[system], 910, int(round(float(level) * 100)), ti) for ti in range(out["sealed_y"].shape[0])]
        noise[key] = out["sealed_y"] + np.asarray([r.normal(0.0, float(level) * thresholds["scale"], out["sealed_y"].shape[1]) for r in rngs])
    out.update(noise)
    # clean-primary event/evaluation summaries
    primary = cfg["evaluation"]["primary"]
    eval_stats = ee.primary_eval_table(cfg, system, out["sealed_y"], u99)
    ev95 = ee.count_event_processes(out["sealed_y"], thresholds["q95"], gap)
    diagnostics = {
        "system": system, "name": sysc["name"], "threshold_source": threshold_split, "thresholds": thresholds,
        "sealed_trajectories": int(out["sealed_y"].shape[0]), "sealed_observations": int(out["sealed_y"].size),
        "event_processes_q99": ev["processes"], "event_trajectories_q99": ev["trajectories_with_event"],
        "event_processes_q95": ev95["processes"], "event_trajectories_q95": ev95["trajectories_with_event"],
        "expansion": expansion, "primary_evaluation": {k: v for k, v in eval_stats.items() if k != "origins"},
        "threshold_quantile": float(cfg["thresholds"]["primary_quantile"]),
        "observable": sysc["observable"], "observable_description": sysc["observable_description"],
        "sealed_local_observable_present": "sealed_local" in out,
    }
    print(json.dumps({k: diagnostics[k] for k in ["system", "sealed_trajectories", "sealed_observations",
                                                  "event_processes_q99", "event_trajectories_q99",
                                                  "event_processes_q95", "event_trajectories_q95", "expansion"]}, indent=2), flush=True)
    out["thresholds"] = np.array([thresholds["q95"], thresholds["q99"], thresholds["scale"]], dtype=float)
    return out, diagnostics, thresholds, eval_stats


def main():
    ap = argparse.ArgumentParser(description="EE00 simulate S01/S02/S03 and freeze raw data")
    ap.add_argument("--config", required=True)
    ap.add_argument("--out", default=None)
    ap.add_argument("--only", default=None, help="comma-separated systems for smoke/debug")
    ap.add_argument("--seed", type=int, default=None)
    args = ap.parse_args()
    cfg = ee.load_config(args.config)
    if args.seed is not None: cfg["seed"] = int(args.seed)
    if args.out:
        # out is optional directory override; default config data path
        ee.ROOT = pathlib.Path.cwd()
        outdir = pathlib.Path(args.out)
    else:
        outdir = ee.ROOT / cfg["paths"]["data"]
    outdir.mkdir(parents=True, exist_ok=True)
    systems = ["S01", "S02", "S03"] if not args.only else [s.strip() for s in args.only.split(",")]
    t0 = time.time()
    all_stats = {}; all_thresholds = {}
    for system in systems:
        y, diagnostics, thresholds, eval_stats = make_system_data(cfg, system, t0)
        np.savez_compressed(outdir / f"{system}.npz", **y)
        all_stats[system] = diagnostics; all_thresholds[system] = thresholds
    ee.write_json(outdir / "event_stats.json", all_stats)
    ee.write_json(outdir / "thresholds.json", all_thresholds)
    # hashes and manifest
    files = {}
    for system in systems:
        p = outdir / f"{system}.npz"
        files[p.name] = {"sha256": ee.sha256_file(p), "bytes": p.stat().st_size}
    manifest = {
        "schema": "REHO-EXTREME-EVENTS-DATA-MANIFEST-v1", "study": cfg["study"], "seed": int(cfg["seed"]),
        "config_sha256": ee.sha256_file(args.config), "created_utc": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()),
        "systems": systems, "files": files, "thresholds_file": "thresholds.json", "event_stats_file": "event_stats.json",
        "event_stats": all_stats, "thresholds": all_thresholds,
        "simulation_wall_seconds": round(time.time() - t0, 3),
        "note": "S01/S02 TRAIN64/VALID32/SEALED32; S03 REFERENCE32/SEALED32; clean primary; sealed noise variants stored; event-count-only expansion recorded in event_stats; no model outcomes used for simulation/expansion.",
    }
    ee.write_json(outdir / "simulation_manifest.json", manifest)
    print(f"EE00 simulation done in {time.time()-t0:.1f}s; files={list(files)}")


if __name__ == "__main__":
    main()

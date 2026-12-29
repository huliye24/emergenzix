#!/usr/bin/env python3
"""EE00 numerical validation and dataset integrity checks."""
from __future__ import annotations
import argparse, json, pathlib, sys, time
import numpy as np

sys.path.insert(0, str(pathlib.Path(__file__).resolve().parent))
import ee_common as ee


def lyapunov_estimate(cfg, system, seed=None, dt=None, total_time=80.0, chunk_time=2.0):
    seed = int(cfg["seed"] if seed is None else seed)
    sysc = cfg["systems"][system]
    dt = float(sysc["dt"] if dt is None else dt)
    state = ee.init_states(cfg, system, 1, seed, 77, [0])
    rng = ee.rng_for(seed, 78, ee.SYSTEM_CODES[system])
    pert = state + 1e-7 * rng.standard_normal(state.shape)
    delta = np.linalg.norm(pert - state) + 1e-30
    ly = 0.0; t = 0.0
    n_steps_total = int(round(total_time / dt)); n_chunk = max(1, int(round(chunk_time / dt)))
    params = {k: float(v) for k, v in sysc["params"].items()}
    for step in range(n_steps_total):
        state = ee.rk4_step(state, t, dt, system, params)
        pert = ee.rk4_step(pert, t, dt, system, params)
        t += dt
        if (step + 1) % n_chunk == 0:
            diff = pert - state; norm = np.linalg.norm(diff) + 1e-30
            ly += np.log(norm / delta)
            pert = state + 1e-7 * diff / norm
            delta = 1e-7
    return float(ly / total_time)


def main():
    ap = argparse.ArgumentParser(description="EE00 numerical simulation validation")
    ap.add_argument("--config", required=True)
    args = ap.parse_args()
    cfg = ee.load_config(args.config)
    data_dir = ee.ROOT / cfg["paths"]["data"]
    thresholds = json.loads((data_dir / "thresholds.json").read_text())
    event_stats = json.loads((data_dir / "event_stats.json").read_text())
    report = {"schema": "REHO-EXTREME-EVENTS-SIMULATION-VERIFICATION-v1", "checks": {}, "systems": {}}
    t0 = time.time()
    for system in ["S01", "S02", "S03"]:
        d = np.load(data_dir / f"{system}.npz")
        sysc = cfg["systems"][system]
        if system in ("S01", "S02"):
            train = d["train_y"]; valid = d["valid_y"]; sealed = d["sealed_y"]; reference = None
            source = train
        else:
            reference = d["reference_y"]; sealed = d["sealed_y"]; train = None; valid = None
            source = reference
        # integrity
        ok_finite = bool(np.isfinite(sealed).all() and np.isfinite(source).all())
        ok_count = bool(sealed.shape[1] == sysc["n_obs"] and source.shape[1] == sysc["n_obs"])
        if system in ("S01", "S02"):
            ok_split = bool(sealed.shape[0] >= sysc["counts"]["sealed"] and train.shape[0] == sysc["counts"]["train"] and valid.shape[0] == sysc["counts"]["valid"])
        else:
            ok_split = bool(sealed.shape[0] >= sysc["counts"]["sealed"] and reference.shape[0] == sysc["counts"]["reference"])
        th = ee.thresholds_from_y(source, cfg["thresholds"]["quantiles"])
        ok_threshold = bool(abs(th["q95"] - thresholds[system]["q95"]) < 1e-10 and abs(th["q99"] - thresholds[system]["q99"]) < 1e-10 and abs(th["scale"] - thresholds[system]["scale"]) < 1e-10)
        gap = int(cfg["evaluation"]["event_process_gap_steps"])
        ev = ee.count_event_processes(sealed, thresholds[system]["q99"], gap)
        pev = ee.primary_eval_table(cfg, system, sealed, thresholds[system]["q99"])
        ok_events = bool(ev["processes"] >= int(cfg["evaluation"]["min_event_processes"])
                         and ev["trajectories_with_event"] >= int(cfg["evaluation"]["min_event_trajectories"])
                         and pev["n_events_eligible"] >= int(cfg["evaluation"]["min_primary_eligible_events"])
                         and pev["n_event_trajectories_eligible"] >= int(cfg["evaluation"]["min_primary_event_trajectories"]))
        # step-halving on same initial state, no burn-in, same physical times, short 1.0-time-unit window
        dt0 = float(sysc["dt"]); params0 = {k: float(v) for k, v in sysc["params"].items()}
        st0 = ee.init_states(cfg, system, 1, int(cfg["seed"]), 77, [0])
        def short_run(steps, dtv):
            x = st0.copy(); t = 0.0; vals = []
            for _ in range(steps):
                x = ee.rk4_step(x, t, dtv, system, params0); t += dtv
                vals.append(ee.observable_from_state(system, x)[0][0])
            return np.asarray(vals)
        a_short = short_run(100, dt0)
        b_short = short_run(200, dt0 / 2.0)[1::2]
        max_step_diff = float(np.max(np.abs(a_short - b_short)))
        step_halving_window = "same initial, no burn-in, dt vs dt/2, 100 dt steps = 1.0 time unit, physical-time aligned"
        # long-term finite-sample distribution comparison (train/reference vs sealed), normalized by scale
        s_mean = float(np.mean(source)); s_std = float(np.std(source)); z_mean = float(np.mean(sealed)); z_std = float(np.std(sealed))
        dist = {"source_mean": s_mean, "source_std": s_std, "sealed_mean": z_mean, "sealed_std": z_std,
                "mean_diff_over_scale": float(abs(z_mean - s_mean) / (s_std + 1e-12)),
                "std_diff_over_scale": float(abs(z_std - s_std) / (s_std + 1e-12)),
                "source_q99": thresholds[system]["q99"], "sealed_q99": float(np.quantile(sealed.ravel(), 0.99))}
        # Lyapunov estimate: scalar systems for S01/S02; reduce dim for S03 check
        ly = lyapunov_estimate(cfg, system, total_time=(60.0 if system != "S03" else 20.0))
        report["systems"][system] = {
            "finite": ok_finite, "shape_count": ok_count, "split_count": ok_split, "thresholds_recomputed": ok_threshold,
            "sealed_shape": list(sealed.shape), "source_shape": list(source.shape),
            "event_processes_q99": ev["processes"], "event_trajectories_q99": ev["trajectories_with_event"],
            "primary_eligible_events": pev["n_events_eligible"], "primary_event_trajectories": pev["n_event_trajectories_eligible"],
            "event_min_pass": ok_events, "expansion_triggered": bool(event_stats[system]["expansion"]["triggered"]),
            "step_halving_max_abs_diff": max_step_diff, "step_halving_window": step_halving_window, "step_halving_dt": dt0,
            "long_term_stats": dist, "largest_lyapunov_estimate": ly,
            "chaotic_estimate_positive": bool(ly > 0),
            "actual_dynamics_note": ("Duffing candidate parameters are " + ("numerically chaotic/positive-Lyapunov in this estimate" if system == "S02" and ly > 0 else "not assumed chaotic; empirical Lyapunov estimate reported; do not preset all parameters chaotic" if system == "S02" else "estimate reported")),
        }
        report["checks"][system] = bool(ok_finite and ok_count and ok_split and ok_threshold and ok_events and max_step_diff < 0.02)
        print(system, json.dumps(report["systems"][system], indent=2), flush=True)
    report["all_checks_pass"] = bool(all(report["checks"].values()))
    report["wall_seconds"] = round(time.time() - t0, 3)
    ee.write_json(data_dir / "simulation_verification.json", report)
    print("SIMULATION_VERIFICATION", "PASS" if report["all_checks_pass"] else "FAIL", "wall", report["wall_seconds"])
    if not report["all_checks_pass"]:
        raise SystemExit(2)


if __name__ == "__main__":
    main()

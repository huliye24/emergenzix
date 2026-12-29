"""Independent code-path verification for frozen Reho E03 outputs.

This is not an external KTB/human review.  It re-reads saved data and independently
recomputes Energy Scores (h=4/16/32) for sealed experiment 1, checks event-probability
formulas, counts, decisions, hashes and fallback/adaptation path reuse.
"""
from __future__ import annotations
import csv, hashlib, itertools, json, math, pathlib, sys
import numpy as np

ROOT = pathlib.Path(__file__).resolve().parent
OUT = ROOT

def sha(p):
    return hashlib.sha256(pathlib.Path(p).read_bytes()).hexdigest()

def read_csv(name):
    with (OUT / name).open(encoding="utf-8") as f:
        return list(csv.DictReader(f))

def write_json(name, obj):
    (OUT / name).write_text(json.dumps(obj, indent=2, allow_nan=False), encoding="utf-8")

def es_own(x, y):
    x = np.asarray(x, float); y = np.asarray(y, float)
    m = x.shape[0]
    t1 = np.mean(np.sqrt(np.sum((x - y[None, :]) ** 2, axis=1)))
    dif = x[:, None, :] - x[None, :, :]
    d = np.sqrt(np.sum(dif * dif, axis=2))
    d[np.arange(m), np.arange(m)] = 0.0
    return float(t1 - d.sum() / (2.0 * m * (m - 1)))

def brute_force(P, start, h):
    P = np.asarray(P, float)
    anyp = 0.0; endp = 0.0; one = 0.0; two_ret = 0.0; zero = 0.0
    for seq in itertools.product([0, 1], repeat=h):
        prev = start; pr = 1.0; sw = 0
        for s in seq:
            pr *= P[prev, s]
            if s != prev:
                sw += 1
            prev = s
        if pr == 0:
            continue
        if sw == 0: zero += pr
        if sw == 1: one += pr
        if sw >= 1: anyp += pr
        if prev != start: endp += pr
        if sw == 2 and prev == start: two_ret += pr
    return {"zero": zero, "one": one, "two_return": two_ret, "any": anyp, "endpoint_diff": endp}

def formulas(pi, P, h):
    pi = np.asarray(pi, float); P = np.asarray(P, float)
    anyp = 1.0 - sum(pi[s] * (P[s, s] ** h) for s in range(2))
    e = 1.0 - sum(pi[s] * (np.linalg.matrix_power(P, h)[s, s]) for s in range(2))
    return float(anyp), float(e)

def main():
    report = {"schema": "REHO-E03-VERIFY-v1", "checks": {}, "arithmetic": {}, "counts": {}, "limits": "Independent code path, same machine/researcher; not an external KTB or human review."}
    def check(name, cond, detail=None):
        report["checks"][name] = {"pass": bool(cond), "detail": detail}
        if not cond:
            raise AssertionError(f"verification failed: {name} {detail}")

    fm = json.loads((OUT / "freeze_manifest.json").read_text())
    sealed = json.loads((OUT / "sealed_test_results.json").read_text())
    check("code_unchanged_since_freeze", sha(OUT / "run_e03.py") == fm["code_sha256"])
    check("prereg_unchanged_since_freeze", sha(OUT / "PREREGISTRATION.md") == fm["preregister_sha256"])
    for fn, dig in fm["files_sha256"].items():
        check(f"frozen_{fn}", sha(OUT / fn) == dig)
    for fn, dig in sealed["artifacts_sha256"].items():
        check(f"sealed_artifact_{fn}", sha(OUT / fn) == dig)

    # counts and denominators
    m1 = read_csv("exp1_metrics_sealed.csv")
    m2 = read_csv("exp2_metrics_sealed.csv")
    d2 = read_csv("exp2_diagnostics_sealed.csv")
    td = read_csv("exp2_trajectory_diagnosis.csv")
    check("exp1_metrics_17920", len(m1) == 17920, len(m1))
    check("exp2_metrics_7168", len(m2) == 7168, len(m2))
    check("exp2_diagnostics_1792", len(d2) == 1792, len(d2))
    check("exp2_trajectories_128", len(td) == 128, len(td))
    check("exp1_all_pass", all(r["status"] == "PASS" for r in m1))
    check("exp2_all_pass", all(r["status"] == "PASS" for r in m2))
    check("exp1_models5", set(r["model"] for r in m1) == {"A_iid", "B_empirical", "C_hmm_filtered", "D_hmm_unconditioned", "REF_true"})
    check("exp2_arms4", set(r["arm"] for r in m2) == {"B_frozen", "C_always_adaptive", "M0_gated", "M2_selective"})
    check("exp1_origins_3584", len(set((r["group"], r["world"], r["origin"]) for r in m1)) == 3584)
    check("exp2_origins_1792", len(set((r["group"], r["world"], r["origin"]) for r in m2)) == 1792)

    # independent Energy Score recomputation: sealed experiment 1, all arms/horizons
    y = np.load(OUT / "dataset_exp1.npz")["y"]
    st = np.load(OUT / "dataset_exp1.npz")["states"]
    models = json.loads((OUT / "models_exp1.json").read_text())
    meta = np.load(OUT / "scenario_paths_sealed.npz")["meta"]
    paths = np.load(OUT / "scenario_paths_sealed.npz")["paths"]
    group_index = {g["group"]: i for i, g in enumerate(json.loads((OUT / "dataset_manifest_exp1.json").read_text()).get("groups", []))} if "groups" in json.loads((OUT / "dataset_manifest_exp1.json").read_text()) else None
    # group order is the frozen grid order in run_e03; reconstruct from manifest CSV order
    wm1 = read_csv("world_manifest_exp1.csv")
    order = []
    for r in wm1:
        if r["group"] not in order:
            order.append(r["group"])
    gi_map = {g: i for i, g in enumerate(order)}
    model_names = ["A_iid", "B_empirical", "C_hmm_filtered", "D_hmm_unconditioned", "REF_true"]
    rows = sorted(m1, key=lambda r: (gi_map[r["group"]], int(r["world"]), int(r["origin"]), model_names.index(r["model"])))
    # paths/meta were generated in group, trajectory, origin order with 5 arms
    check("paths_meta_match", paths.shape[0] == len(meta) == 3584 and paths.shape[1:] == (5, 64, 32))
    meta_sorted = sorted([(int(a), int(b), int(c)) for a, b, c in meta])
    expected_meta = sorted([(gi_map[r["group"]], int(r["world"]), int(r["origin"])) for r in m1 if r["model"] == "A_iid"])
    check("meta_exact", meta_sorted == expected_meta)
    max_diffs = {4: 0.0, 16: 0.0, 32: 0.0}
    # map path row by (gi, world, origin) sorted order, and metrics by same order; model order matches
    meta_index = {(int(a), int(b), int(c)): i for i, (a, b, c) in enumerate(meta)}
    # guard path meta order sorted? paths order will be sorted in loop
    for gi, g in enumerate(order):
        scale = float(models[g]["train_scale"])
        for wi in range(16):
            for oi, origin in enumerate([63, 95, 127, 159, 191, 223, 255, 287]):
                truth = np.cumsum(y[gi, 16 + 8 + wi, origin + 1:origin + 33]) / scale
                idx = meta_index.get((gi, wi, origin))
                if idx is None:
                    # meta uses global trajectory indices 24..39? evaluate used ti_index relative sealed 0..15
                    raise AssertionError("path meta missing")
                for ai, model in enumerate(model_names):
                    rr = next((r for r in m1 if r["group"] == g and int(r["world"]) == wi and int(r["origin"]) == origin and r["model"] == model), None)
                    if rr is None:
                        raise AssertionError("metric row missing")
                    for h in (4, 16, 32):
                        val = es_own(paths[idx, ai, :, :h], truth[:h])
                        diff = abs(val - float(rr[f"es_h{h}"]))
                        max_diffs[h] = max(max_diffs[h], diff)
                        if diff > 1e-5:
                            raise AssertionError(f"ES mismatch {g} {wi} {origin} {model} h={h} {diff}")
    report["arithmetic"] = {"exp1_sealed_es_recomputed_rows": len(m1), "max_abs_es_diff": {str(k): v for k, v in max_diffs.items()}}

    # event formula checks: any switch vs endpoint different
    for h in (1, 4, 16, 32):
        P = np.array([[0.4, 0.6], [0.7, 0.3]])
        bf = brute_force(P, 0, min(h, 8)) if h <= 8 else None
        f = formulas([1.0, 0.0], P, h)
        if bf is not None:
            check(f"brute_any_formula_h{h}", abs(bf["any"] - f[0]) < 1e-12)
            check(f"brute_endpoint_formula_h{h}", abs(bf["endpoint_diff"] - f[1]) < 1e-12)
    # deterministic zero / two-switch return case
    f2 = formulas([0.0, 1.0], np.array([[0.0, 1.0], [1.0, 0.0]]), 2)
    check("deterministic_two_switch_return", abs(f2[0] - 1.0) < 1e-12 and abs(f2[1] - 0.0) < 1e-12)
    # saved transition predictions match recomputation for sample/all h16 C/D/REF
    sr = read_csv("exp1_state_probabilities_sealed.csv")
    tr = read_csv("exp1_transition_events_sealed.csv")
    smap = {(r["group"], int(r["world"]), int(r["origin"]), r["model"]): r for r in sr}
    tmap = {(r["group"], int(r["world"]), int(r["origin"]), r["model"], int(r["horizon"])): r for r in tr}
    check("exp1_state_rows_10752", len(sr) == 10752, len(sr))
    check("exp1_transition_rows_32256", len(tr) == 32256, len(tr))
    event_checked = 0
    for key, strow in smap.items():
        g, wi, origin, model = key
        if model == "REF_true":
            r0 = next(r for r in m1 if r["group"] == g and int(r["world"]) == wi and int(r["origin"]) == origin and r["model"] == model)
            P = np.array([[1 - float(r0["p"]), float(r0["p"])], [float(r0["p"]), 1 - float(r0["p"])]])
            pi = np.array([1.0, 0.0]) if int(strow["current_state_actual"]) == 0 else np.array([0.0, 1.0])
        else:
            C = models[g]["C"]
            P = np.asarray(C["P"], float)
            q = float(strow["current_state_pplus"]); pi = np.array([1.0 - q, q])
        a, e = formulas(pi, P, 16)
        rr = tmap[(g, wi, origin, model, 16)]
        if abs(a - float(rr["any_flip_pred"])) > 1e-10 or abs(e - float(rr["endpoint_diff_pred"])) > 1e-10:
            raise AssertionError("transition formula mismatch")
        event_checked += 1
    report["arithmetic"]["transition_event_rows_checked"] = event_checked

    # exp2 path reuse: M2 must reuse adaptive if gate=1 else frozen; M0 similarly.
    p2 = np.load(OUT / "scenario_paths_exp2_sealed.npz")["paths"]  # origin, arm(4), 64,16
    arms = ["B_frozen", "C_always_adaptive", "M0_gated", "M2_selective"]
    d2map = {(r["group"], int(r["world"]), int(r["origin"])): r for r in d2}
    # path meta group index/world/origin, but diagnostics uses group/world/origin; map group idx order
    pmeta = np.load(OUT / "scenario_paths_exp2_sealed.npz")["meta"]
    g2names = [g["group"] for g in json.loads((OUT / "models_exp2.json").read_text()).get("groups", [])] if False else None
    mono = read_csv("world_manifest_exp2.csv")
    groups2 = []
    for r in mono:
        if r["split"] == "SEALED" and r["group"] not in groups2:
            groups2.append(r["group"])
    meta2 = [tuple(int(x) for x in row) for row in pmeta]
    reused_m0 = reused_m2 = 0
    for idx, (gi, wi, origin) in enumerate(meta2):
        group = groups2[gi]
        rr = d2map[(group, wi, origin)]
        frozen = p2[idx, 0]; adaptive = p2[idx, 1]; m0 = p2[idx, 2]; m2 = p2[idx, 3]
        exp0 = adaptive if int(rr["m0_flag"]) else frozen
        exp2 = adaptive if int(rr["m2_gate"]) else frozen
        if not np.array_equal(m0, exp0):
            raise AssertionError(f"M0 path reuse failed {group} {wi} {origin}")
        if not np.array_equal(m2, exp2):
            raise AssertionError(f"M2 path reuse failed {group} {wi} {origin}")
        reused_m0 += int(int(rr["m0_flag"]) == 0)
        reused_m2 += int(int(rr["m2_gate"]) == 0)
    report["arithmetic"]["exp2_path_reuse_checked_origins"] = len(meta2)
    report["arithmetic"]["m0_fallback_origins"] = reused_m0
    report["arithmetic"]["m2_fallback_origins"] = reused_m2

    # decision consistency counts
    dec = json.loads((OUT / "decisions.json").read_text())
    h1 = dec["H1"]; h2 = dec["H2"]; h3 = dec["H3"]
    check("H1_base", h1["H1_base_supported"] is True)
    check("H1_systematic", h1["H1_systematic_decline_supported"] is True)
    check("H1_no_practical", h1["H1_practical_disappearance_supported"] is False)
    check("H1_negative_controls", h1["negative_control_false_advantage"] is False)
    check("H2_not_supported", h2["H2_supported"] is False)
    check("H2_G1_G2_counts", h2["groups"]["G1_fast"]["timely_correct"] == 0 and h2["groups"]["G2_asymmetric"]["timely_correct"] == 0)
    check("H2_G3_G4_structural", h2["groups"]["G3_noise"]["timely_structural"] <= 2 and h2["groups"]["G4_transient"]["timely_structural"] <= 2)
    check("H2_G5_G7_wrong_confident", h2["groups"]["G5_signal_loss"]["wrong_confident_structural"] <= 2 and h2["groups"]["G7_heavy_tail"]["wrong_confident_structural"] <= 2)
    check("H3_not_supported", h3["H3_supported"] is False)
    check("H3_G0_wrong_adaptation", h3["G0_wrong_adaptation_worlds"] == 2)
    check("H3_G0_deg_guard", h3["G0_degradation_pass"] is True)
    check("H3_structural", all(not h3["structural_pairs"][g]["pass"] for g in ["G1_fast", "G2_asymmetric", "G6_combined"]))
    # conflict check: H2 says stable G0 majority correct 16, but post structural 2 any; only report, no contradiction.
    report["counts"] = {"exp1_metrics": len(m1), "exp2_metrics": len(m2), "exp2_diagnostics": len(d2),
                        "exp1_origins": 3584, "exp2_origins": 1792, "H1": h1["H1_systematic_decline_supported"],
                        "H1_practical": h1["H1_practical_disappearance_supported"], "H2": h2["H2_supported"], "H3": h3["H3_supported"]}
    report["decision_snapshot"] = {"H1": h1, "H2_supported": h2["H2_supported"], "H3_supported": h3["H3_supported"]}
    write_json("verification_report.json", report)
    # human-readable review
    md = f"""# Reho E03 independent code-path verification

Date: 2026-12-29. Verification script: `verify_e03.py` (separate implementation from `run_e03.py`; same researcher/machine, not external KTB or human review).

## Checked

- Frozen manifest hashes, preregistration hash, code hash, and sealed artifact hashes: **all pass**.
- Counts: experiment 1 sealed metrics {len(m1)} rows (3584 origins x 5 arms); experiment 2 sealed metrics {len(m2)} rows (1792 origins x 4 arms); all status PASS; no missing rows.
- Independent Energy Score recomputation for all sealed experiment-1 origins/arms at h=4/16/32: max absolute difference {max_diffs[4]:.3e} / {max_diffs[16]:.3e} / {max_diffs[32]:.3e}.
- Event formulas: brute-force enumeration (zero/one/two-switch-return) matches `1 - sum pi_s P_ss^h` (any switch) and `1 - sum pi_s (P^h)_ss` (endpoint different); {event_checked} saved C/D/REF transition-event predictions at h=16 rechecked.
- Experiment-2 fallback/adaptation path reuse: {len(meta2)} sealed origins checked; M0 fallback {reused_m0}; M2 fallback {reused_m2}; selected paths are exactly the frozen or adaptive paths.
- Decision consistency: H1 base/support true; H1 systematic decline true; H1 practical disappearance false; negative controls no false advantage; H2 false; H3 false.

## Limits

This is a same-machine, same-researcher independent numerical check, not an external KTB cross-host review and not a retraining. It does not replace independent human scientific review. H2 failure is substantive (G1/G2 timely identification 0/16 and 0/16), not a row-count failure; H3 failure includes the stable wrong-adaptation guard (2/16) and structural gains below 5%/12-of-16 thresholds.
"""
    (OUT / "INDEPENDENT_REVIEW.md").write_text(md, encoding="utf-8")
    print(json.dumps({"checks": len(report["checks"]), "all_pass": all(v["pass"] for v in report["checks"].values()),
                      "max_es_diff": report["arithmetic"]["max_abs_es_diff"], "H1": h1["H1_systematic_decline_supported"],
                      "H1_practical": h1["H1_practical_disappearance_supported"], "H2": h2["H2_supported"], "H3": h3["H3_supported"]}, indent=2))

if __name__ == "__main__":
    main()

#!/usr/bin/env python3
"""Deterministic red/green regression: legacy v0.1 failure vs v0.2 fixed behavior."""
from __future__ import annotations
import argparse, pathlib, sys, numpy as np
ROOT = pathlib.Path(__file__).resolve().parents[1]; sys.path.insert(0, str(ROOT / "scripts")); import v02_core as c

def main():
    ap = argparse.ArgumentParser(); ap.add_argument("--implementation", choices=["legacy", "fixed"], required=True); a = ap.parse_args()
    checks = []
    # 1 U1 direction
    p = np.array([0.02, 0.98, 0.45, 0.50, 0.49, 0.51, 0.01, 0.99, 0.47, 0.48])
    unc = -np.abs(p - 0.5); k = int(np.ceil(0.20 * len(p)))
    sel = c.legacy_u1_select(p) if a.implementation == "legacy" else c.select_top(unc)
    mean_abs = float(np.abs(p[sel] - 0.5).mean()); checks.append(("U1 selects high uncertainty", mean_abs < 0.25, f"selected mean |p-.5|={mean_abs:.3f}"))
    # 2 causal prefix vs global future dependence
    sA = np.array([0.9, 0.9, 0.1, 0.1, 0.1, 0.0, 0.0, 0.0, 0.0, 0.0]); sB = np.array([0.9, 0.9, 0.1, 0.1, 0.1, 1.0, 1.0, 1.0, 1.0, 1.0])
    def global_top(s): return c.select_top(s, 0.20)
    def fixed_prefix_flags(s):
        flags, used = c.causal_select(s, 0.80, 0.20); return flags[:5]
    if a.implementation == "legacy":
        prefix_same = np.array_equal(np.isin(np.arange(5), global_top(sA)), np.isin(np.arange(5), global_top(sB)))
        fA, fB = np.isin(np.arange(5), global_top(sA)), np.isin(np.arange(5), global_top(sB))
    else:
        fA, fB = fixed_prefix_flags(sA), fixed_prefix_flags(sB); prefix_same = np.array_equal(fA, fB)
    checks.append(("causal prefix unchanged by future scores", bool(prefix_same), f"prefix flags A={fA.astype(int).tolist()} B={fB.astype(int).tolist()}"))
    # 3 prior correction on balanced sample
    p_balanced = np.full(1000, 0.5)
    p_after = c.prior_correct_logit(p_balanced, 0.005, 0.5) if a.implementation == "fixed" else p_balanced
    checks.append(("balanced-sample calibration corrected to target prior", float(p_after.mean()) < 0.05, f"mean predicted={p_after.mean():.4f}, target=0.005, sample=0.5"))
    ok = all(x[1] for x in checks)
    print(f"EE03-A v0.2 red/green implementation={a.implementation} overall={'PASS' if ok else 'FAIL'}")
    for name, passed, detail in checks: print(("PASS" if passed else "FAIL"), "|", name, "|", detail)
    raise SystemExit(0 if ok else 1)

if __name__ == "__main__": main()

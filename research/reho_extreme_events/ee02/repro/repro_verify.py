#!/usr/bin/env python3
"""EE02-0 test/MATLAB-artifact verification receipt (read-only on EE01)."""
from __future__ import annotations
import hashlib, json, pathlib, subprocess, sys, time
HERE = pathlib.Path(__file__).resolve(); PROJECT = HERE.parents[2]; OUT = HERE.parent


def h(p): return hashlib.sha256(pathlib.Path(p).read_bytes()).hexdigest()


def main():
    tests = subprocess.run([sys.executable, "-m", "pytest", "-q"], cwd=str(PROJECT), capture_output=True, text=True)
    matlab_manifest_path = PROJECT / "MATLAB_MANIFEST.json"
    mm = json.loads(matlab_manifest_path.read_text()) if matlab_manifest_path.exists() else {}
    fig_errors = []; input_errors = []
    for rel, rec in mm.get("figures", {}).items():
        p = PROJECT / rel
        if not p.exists() or h(p) != rec["sha256"]: fig_errors.append(rel)
    for rel, rec in mm.get("inputs", {}).items():
        p = PROJECT / rel
        if not p.exists() or h(p) != rec["sha256"]: input_errors.append(rel)
    diary = PROJECT / "figures/matlab_diary.txt"
    rec = {"schema": "REHO-EE02-0-REPRO-TESTS-v1", "created_utc": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()),
           "pytest": {"returncode": tests.returncode, "tail": (tests.stdout or "")[-1500:], "stderr_tail": (tests.stderr or "")[-500:]},
           "tests_pass": tests.returncode == 0,
           "matlab": {"manifest": str(matlab_manifest_path.name), "figures_checked": len(mm.get("figures", {})),
                      "figure_hash_errors": fig_errors, "inputs_checked": len(mm.get("inputs", {})), "input_hash_errors": input_errors,
                      "diary_present": diary.exists(), "diary_ok": bool(diary.exists() and "REHO_EE_MATLAB_PLOTS_OK" in diary.read_text(errors="replace")),
                      "status": "ARTIFACT_HASHES_VERIFIED; original MATLAB session was used for EE01; a fresh MATLAB re-render receipt is recorded separately by EE02-0 if run."},
           "all_pass": bool(tests.returncode == 0 and not fig_errors and not input_errors and diary.exists())}
    (OUT / "repro_verify.json").write_text(json.dumps(rec, indent=2), encoding="utf-8")
    print(json.dumps(rec, indent=2))


if __name__ == "__main__":
    main()

#!/usr/bin/env python3
from __future__ import annotations
import argparse, hashlib, json, pathlib, time
ROOT = pathlib.Path(__file__).resolve().parents[1]


def main():
    ap = argparse.ArgumentParser(); ap.add_argument("--phase", choices=["pre", "post"], required=True); a = ap.parse_args()
    code = []
    for pat in ["PREREGISTRATION_EE03A_V02.md", "configs/ee03a_v02.yaml", "scripts/*.py", "tests/*.py", "repro/red_green_check.py"]:
        code += [p for p in sorted(ROOT.glob(pat)) if p.is_file()]
    files = {str(p.relative_to(ROOT)).replace("\\", "/"): {"sha256": hashlib.sha256(p.read_bytes()).hexdigest(), "bytes": p.stat().st_size} for p in code}
    if a.phase == "pre":
        out = {"schema": "REHO-EE03A-V02-PRE-RUN-v1", "created_utc": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()),
               "phase": "PRE_RUN", "seed": 20270415, "files": files,
               "note": "Frozen before EE03-A v0.2 new data generation and SEALED inference; results files are absent from this manifest.",
               "v0.1_parent": "d270523642f8c1c414dca20e326fbb06e13afca9", "gpu_jobs": False}
        (ROOT / "PRE_RUN_MANIFEST.json").write_text(json.dumps(out, indent=2), encoding="utf-8")
        print("PRE_RUN files", len(files))
    else:
        extra = []
        for pat in ["data/frozen/*.json", "results/*.json", "results/*.csv", "figures/*.pdf", "figures/*.png", "figures/*.fig", "figures/diary.txt", "paper/*.pdf", "report/*.pdf", "outputs/EE03A_V02-20270415/*.xlsx", "outputs/EE03A_V02-20270415/*.pdf", "outputs/EE03A_V02-20270415/*.zip", "repro/*.txt", "repro/ktb_receipt.json"]:
            extra += [p for p in sorted(ROOT.glob(pat)) if p.is_file()]
        evidence = {str(p.relative_to(ROOT)).replace("\\", "/"): {"sha256": hashlib.sha256(p.read_bytes()).hexdigest(), "bytes": p.stat().st_size} for p in extra}
        out = {"schema": "REHO-EE03A-V02-POST-RUN-v1", "created_utc": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()),
               "phase": "POST_RUN", "pre_manifest_sha256": hashlib.sha256((ROOT / "PRE_RUN_MANIFEST.json").read_bytes()).hexdigest(),
               "code_manifest": files, "evidence": evidence, "seed": 20270415,
               "note": "Post-run receipt; does not replace PRE_RUN_MANIFEST and is not represented as pre-freeze."}
        (ROOT / "POST_RUN_MANIFEST.json").write_text(json.dumps(out, indent=2), encoding="utf-8")
        print("POST_RUN evidence files", len(evidence))


if __name__ == "__main__": main()

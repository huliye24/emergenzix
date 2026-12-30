#!/usr/bin/env python3
"""EE02-0: freeze the exact PR #1571 EE01 artifacts before reproduction."""
from __future__ import annotations
import datetime as dt, hashlib, json, pathlib, subprocess, sys, zipfile

HERE = pathlib.Path(__file__).resolve()
PROJECT = HERE.parents[2]
REPO = HERE.parents[4]
OUT = HERE.parent
TARGET_COMMIT = "4afa1060dd120d861865d02e8eb0a6ba0cabd7ee"
PR = 1571
EXPECTED_ZIP_SHA = "3062aeb146016385209c0fbc54805edb873719894e23e4971f5b4e5a28a6ccd5"
MODEL = {
    "model_id": "amazon/chronos-3-base",
    "snapshot": "b65dbfd2bd25406babf520e5da5a13a5e94beca2",
    "config_sha256": "1ddbfda3e4cdd21e7c00868d15e23a2d4ae7ec2c6afef832cd487518b246322b",
    "weights_sha256": "ff8ec0605f8fa6114fa8b9a379a016babb547c7dada91c007ac9bea7643a8ccc",
    "weights_bytes": 946782092,
}


def git_blob_sha(path: str) -> bytes:
    return subprocess.check_output(["git", "-C", str(REPO), "show", f"{TARGET_COMMIT}:{path}"])


def sha_bytes(b: bytes) -> str:
    return hashlib.sha256(b).hexdigest()


def main():
    now = dt.datetime.now(dt.timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ")
    names = [x.decode("utf-8") for x in subprocess.check_output(["git", "-C", str(REPO), "ls-tree", "-r", "-z", "--name-only", TARGET_COMMIT, "research/reho_extreme_events"]).split(b"\0") if x]
    git_files = {}
    working_mismatches = []
    for path in names:
        b = git_blob_sha(path)
        rel = path.replace("research/reho_extreme_events/", "")
        git_files[rel] = {"sha256": sha_bytes(b), "bytes": len(b)}
        work = PROJECT / rel
        if not work.exists() or sha_bytes(work.read_bytes()) != sha_bytes(b):
            working_mismatches.append(rel)
    zip_path = PROJECT / "REHO_EXTREME_EVENTS_EE00_EE01_v0.1.zip"
    zip_sha = hashlib.sha256(zip_path.read_bytes()).hexdigest() if zip_path.exists() else None
    zip_test = None; zentries = 0
    zip_files = {}; zip_sums_errors = []; zip_sums_count = 0
    if zip_path.exists():
        with zipfile.ZipFile(zip_path) as z:
            zip_test = z.testzip(); zentries = len(z.namelist())
            for name in z.namelist():
                if name.endswith("/"):
                    continue
                rel = name[len("reho_extreme_events/"):]
                if name.startswith("reho_extreme_events/") and rel:
                    b = z.read(name); zip_files[rel] = {"sha256": sha_bytes(b), "bytes": len(b)}
            if "reho_extreme_events/SHA256SUMS.txt" in z.namelist():
                for line in z.read("reho_extreme_events/SHA256SUMS.txt").decode("utf-8").splitlines():
                    if not line.strip(): continue
                    h, rel = line.split("  ", 1); zip_sums_count += 1
                    if rel not in zip_files or zip_files[rel]["sha256"] != h:
                        zip_sums_errors.append(rel)
    # working-tree copy may differ from git blobs due CRLF checkout; ZIP is the authoritative PR artifact
    sums_path = PROJECT / "SHA256SUMS.txt"
    code = {}
    for p in sorted((OUT).glob("*.py")):
        code[p.name] = {"sha256": sha_bytes(p.read_bytes()), "bytes": p.stat().st_size}
    for name in ["PREREGISTRATION_EE02-0.md", "PREREGISTRATION_EE02.md"]:
        p = PROJECT / "ee02" / name
        code[name] = {"sha256": sha_bytes(p.read_bytes()), "bytes": p.stat().st_size}
    status_ok = bool(zip_sha == EXPECTED_ZIP_SHA and zip_test is None and not zip_sums_errors)
    manifest = {
        "schema": "REHO-EE02-0-FREEZE-v1", "created_utc": now, "pr": PR, "target_commit": TARGET_COMMIT,
        "target_path": "research/reho_extreme_events", "new_protocol_note": "This is a new post-hoc reproduction freeze; it does not change EE01's original freeze and does not claim EE01 scripts were frozen as EE02-0.",
        "ee01_file_count": len(zip_files), "ee01_files_zip_authoritative": zip_files,
        "git_blob_files": git_files, "working_tree_hash_mismatches_due_to_checkout": working_mismatches,
        "zip": {"name": zip_path.name, "sha256": zip_sha, "expected_sha256": EXPECTED_ZIP_SHA,
                 "match": zip_sha == EXPECTED_ZIP_SHA, "testzip": zip_test, "entries": zentries},
        "sha256sums_in_zip": {"entries": zip_sums_count, "missing_or_mismatch": zip_sums_errors},
        "model": MODEL, "repro_scripts": code,
        "status": "FROZEN_BEFORE_REPRO_EXECUTION" if status_ok else "HOLD_OR_FAIL",
    }
    out = OUT / "ee01_frozen_manifest.json"
    out.write_text(json.dumps(manifest, indent=2, ensure_ascii=False), encoding="utf-8")
    print(json.dumps({"status": manifest["status"], "ee01_zip_files": len(zip_files), "working_tree_hash_mismatches": len(working_mismatches),
                      "zip_match": manifest["zip"]["match"], "zip_test": zip_test, "zip_sums_entries": zip_sums_count, "zip_sums_errors": len(zip_sums_errors),
                      "output": str(out)}, indent=2))
    if manifest["status"] != "FROZEN_BEFORE_REPRO_EXECUTION":
        raise SystemExit(2)


if __name__ == "__main__":
    main()

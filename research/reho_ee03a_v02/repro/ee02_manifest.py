#!/usr/bin/env python3
"""EE03-A0: verify and enumerate the EE02 release before reproduction."""
from __future__ import annotations
import hashlib, json, pathlib, sys, zipfile, datetime as dt
HERE = pathlib.Path(__file__).resolve(); REPRO = HERE.parent; ROOT = HERE.parents[2]
ZIP = pathlib.Path(r"E:\emergenzix-reho-ee02\research\reho_extreme_events\ee02\REHO_EXTREME_EVENTS_EE02_v0.2.zip")
EXPECTED = "3f119d73b7e9c49beaf82cc6cbb54bccdc114f2c237896e6a9ec97bbb5f76532"
MODEL = {"model_id": "amazon/chronos-3-base", "snapshot": "b65dbfd2bd25406babf520e5da5a13a5e94beca2",
         "config_sha256": "1ddbfda3e4cdd21e7c00868d15e23a2d4ae7ec2c6afef832cd487518b246322b",
         "weights_sha256": "ff8ec0605f8fa6114fa8b9a379a016babb547c7dada91c007ac9bea7643a8ccc", "weights_bytes": 946782092}


def main():
    zip_sha = hashlib.sha256(ZIP.read_bytes()).hexdigest()
    files = {}; sums = {}; sums_errors = []
    with zipfile.ZipFile(ZIP) as z:
        test = z.testzip()
        for name in z.namelist():
            if name.endswith("/"): continue
            b = z.read(name); rel = name[len("ee02/"):] if name.startswith("ee02/") else name
            files[rel] = {"sha256": hashlib.sha256(b).hexdigest(), "bytes": len(b)}
        sum_name = "ee02/SHA256SUMS.txt" if "ee02/SHA256SUMS.txt" in z.namelist() else "SHA256SUMS.txt"
        if sum_name in z.namelist():
            for line in z.read(sum_name).decode("utf-8").splitlines():
                if not line.strip(): continue
                h, rel = line.split("  ", 1); sums[rel] = h
                if files.get(rel, {}).get("sha256") != h: sums_errors.append(rel)
    freeze = json.loads((REPRO / ".." / ".." / ".." / "research" / "reho_extreme_events" / "ee02" / "freeze_manifest.json").read_text()) if False else None
    # use ZIP freeze_manifest and CODE_MANIFEST
    with zipfile.ZipFile(ZIP) as z:
        fz = json.loads(z.read("ee02/freeze_manifest.json"))
        cm = json.loads(z.read("ee02/CODE_MANIFEST.json"))
        pkg = json.loads(z.read("ee02/PACKAGE_RECEIPT.json")) if "ee02/PACKAGE_RECEIPT.json" in z.namelist() else (json.loads((ZIP.parent / "PACKAGE_RECEIPT.json").read_text()) if (ZIP.parent / "PACKAGE_RECEIPT.json").exists() else {"note": "not included in ZIP"})
        mm = json.loads(z.read("ee02/MODEL_MANIFEST.json"))
    out = {
        "schema": "REHO-EE03A0-EE02-MANIFEST-v1", "created_utc": dt.datetime.now(dt.timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ"),
        "release_zip": {"path": str(ZIP), "sha256": zip_sha, "expected_sha256": EXPECTED, "match": zip_sha == EXPECTED,
                        "testzip": test, "entries": len(files), "bytes": ZIP.stat().st_size},
        "sha256sums": {"entries": len(sums), "missing_or_mismatch": sums_errors},
        "files": files, "historical_gap": {"freeze_manifest_code_count": len(fz.get("code_sha256", {})),
                                           "final_code_manifest_count": len(cm.get("files", {})),
                                           "freeze_code_names": list(fz.get("code_sha256", {}).keys()),
                                           "note": "EE02's pre-freeze code list had only 4 files; final code manifest has 22. This is recorded, not retroactively relabeled."},
        "model": {**MODEL, "manifest_model": mm}, "package_receipt": pkg,
        "raw_embedding_cache_present_in_release": any("embedding" in k.lower() for k in files),
        "status": "PASS" if zip_sha == EXPECTED and test is None and not sums_errors else "FAIL",
    }
    (REPRO / "ee02_manifest.json").write_text(json.dumps(out, indent=2), encoding="utf-8")
    print(json.dumps({"status": out["status"], "zip_match": out["release_zip"]["match"], "entries": len(files),
                      "sums_errors": len(sums_errors), "freeze_codes": len(fz.get("code_sha256", {})),
                      "final_codes": len(cm.get("files", {}))}, indent=2))
    if out["status"] != "PASS": raise SystemExit(2)


if __name__ == "__main__":
    main()

#!/usr/bin/env python3
"""Poll finished GPU seeds and audit their immutable artifacts on the CPU node."""

from __future__ import annotations

import argparse
import json
import os
import subprocess
from pathlib import Path

from audit_deep_market_sequence_long import audit, check_data, sha256
from run_deep_market_long_campaign import SEEDS

REMOTE = "ubuntu@43.192.236.139"
KEY = "/home/ubuntu/.ssh/emergenzix-evidence-ed25519"
GPU_ROOT = "/home/ubuntu/emergenzix-training-runs/20261112-deep-long-v2"
SNAPSHOT = Path("/home/ubuntu/emergenzix-training-runs/20261112-long-market-snapshot-v1")
SSH = ["ssh", "-i", KEY, "-o", "BatchMode=yes", "-o", "StrictHostKeyChecking=yes"]


def completed_seeds(state: dict) -> list[int]:
    seeds = state.get("completed_seeds", [])
    if (state.get("protocol") != "emergenzix-deep-market-long-campaign-v1" or
            seeds != list(SEEDS[:len(seeds)]) or
            len(seeds) > len(SEEDS) or
            state.get("test_accessed") is not False or
            state.get("order_permission") is not False):
        raise ValueError("GPU campaign status contract failed")
    return seeds


def remote_read(path: str) -> str:
    return subprocess.run(SSH + [REMOTE, "cat", path], check=True,
                          capture_output=True, text=True, timeout=30).stdout


def audit_seed(seed: int, root: Path, manifest: dict) -> Path:
    destination = root / f"seed-{seed}"
    receipt_path = destination / "cpu-audit.json"
    if receipt_path.exists():
        saved = json.loads(receipt_path.read_text(encoding="utf-8"))
        if (saved.get("seed") != seed or
                saved.get("source_collection_sha256") != manifest["collection_sha256"] or
                saved.get("model_sha256") != sha256(destination / "model.pt") or
                saved.get("report_file_sha256") != sha256(destination / "report.json")):
            raise ValueError("existing CPU receipt or artifact changed")
        return receipt_path
    source = (f"{GPU_ROOT}/run-seed-{seed}" if seed == SEEDS[0]
              else f"{GPU_ROOT}/campaign-v1/seed-{seed}")
    destination.mkdir(parents=True, exist_ok=True)
    for name in ("report.json", "model.pt"):
        subprocess.run(["rsync", "--ignore-existing", "-e", " ".join(SSH),
                        f"{REMOTE}:{source}/{name}", str(destination / name)],
                       check=True, timeout=300, capture_output=True, text=True)
    report_path = destination / "report.json"
    model_path = destination / "model.pt"
    report = json.loads(report_path.read_text(encoding="utf-8"))
    if report.get("seed") != seed:
        raise ValueError("GPU seed identity mismatch")
    receipt = audit(manifest, report, sha256(model_path))
    receipt["seed"] = seed
    receipt["manifest_file_sha256"] = sha256(SNAPSHOT / "manifest.json")
    receipt["report_file_sha256"] = sha256(report_path)
    temp = receipt_path.with_suffix(".tmp")
    temp.write_text(json.dumps(receipt, indent=2) + "\n", encoding="utf-8")
    os.replace(temp, receipt_path)
    return receipt_path


def run(output: Path) -> dict:
    manifest = json.loads((SNAPSHOT / "manifest.json").read_text(encoding="utf-8"))
    check_data(SNAPSHOT, manifest)
    state = json.loads(remote_read(f"{GPU_ROOT}/campaign-v1/status.json"))
    seeds = completed_seeds(state)
    output.mkdir(parents=True, exist_ok=True)
    receipts = [audit_seed(seed, output, manifest) for seed in seeds]
    summary = {"protocol": "emergenzix-deep-market-long-cpu-audit-loop-v1",
               "gpu_status": state["status"], "completed_seeds": seeds,
               "audited_seeds": [seed for seed, receipt in zip(seeds, receipts)
                                 if receipt.exists()],
               "source_collection_sha256": manifest["collection_sha256"],
               "test_accessed": False, "automatic_promotion": False,
               "order_permission": False}
    temporary = output / "summary.json.tmp"
    temporary.write_text(json.dumps(summary, indent=2) + "\n", encoding="utf-8")
    os.replace(temporary, output / "summary.json")
    return summary


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--output", type=Path, required=True)
    print(json.dumps(run(parser.parse_args().output), indent=2))


if __name__ == "__main__":
    main()

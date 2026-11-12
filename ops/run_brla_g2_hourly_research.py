#!/usr/bin/env python3
"""CPU-supervised hourly TRAIN holdout research on the GPU; never promotes a policy."""

from __future__ import annotations

import argparse
import hashlib
import json
import math
import os
import shlex
import subprocess
from pathlib import Path


def digest(path: Path) -> str:
    result = hashlib.sha256()
    with path.open("rb") as stream:
        for chunk in iter(lambda: stream.read(1024 * 1024), b""):
            result.update(chunk)
    return result.hexdigest()


def candidates(plan: dict) -> list[dict]:
    if plan.get("mode") != "PAPER" or plan.get("partition") != "TRAIN":
        raise ValueError("only PAPER TRAIN campaigns are allowed")
    if plan.get("automatic_promotion") is not False or plan.get("order_permission") is not False:
        raise ValueError("campaign cannot grant promotion or orders")
    if type(plan.get("timesteps")) is not int or not 1 <= plan["timesteps"] <= 20_000:
        raise ValueError("timesteps exceed the per-candidate budget")
    if not isinstance(plan.get("seeds"), list) or not 1 <= len(plan["seeds"]) <= 2:
        raise ValueError("one or two seeds are required")
    if (any(type(seed) is not int or seed <= 0 for seed in plan["seeds"])
            or len(set(plan["seeds"])) != len(plan["seeds"])):
        raise ValueError("seeds must be distinct positive integers")
    recipes = plan.get("recipes")
    if not isinstance(recipes, list) or not 1 <= len(recipes) <= 3:
        raise ValueError("one to three bounded recipes are required")
    for recipe in recipes:
        if (type(recipe.get("anchor_interval")) is not int or
                type(recipe.get("anchor_epochs")) is not int or
                not 500 <= recipe["anchor_interval"] <= plan["timesteps"] or
                not 1 <= recipe["anchor_epochs"] <= 5 or
                not isinstance(recipe.get("entry_order_gap_threshold"), (int, float)) or
                isinstance(recipe["entry_order_gap_threshold"], bool) or
                not math.isfinite(recipe["entry_order_gap_threshold"]) or
                not -.5 <= recipe["entry_order_gap_threshold"] <= 0):
            raise ValueError("recipe exceeds bounded TRAIN search space")
    rows = []
    for recipe_index, recipe in enumerate(recipes):
        for seed in plan["seeds"]:
            for fold in range(4):
                rows.append({"id": f"r{recipe_index}-s{seed}-f{fold}",
                             "seed": seed, "fold": fold, **recipe})
    if len(rows) > 24:
        raise ValueError("campaign exceeds 24 candidates")
    return rows


def validate_report(report: dict, plan: dict, candidate: dict) -> dict:
    stability = report.get("holdout_stability") or {}
    fit = report.get("fit_path_sha256") or []
    held = report.get("holdout_path_sha256") or []
    if (report.get("mode") != "PAPER" or
            report.get("evaluation_partition") != "TRAIN_PATH_HOLDOUT" or
            report.get("development_episode_count") != 0 or
            report.get("sealed_test_accessed") is not False or
            report.get("automatic_promotion") is not False or
            report.get("order_permission") is not False or
            report.get("position_permission") is not False or
            report.get("dataset_sha256") != plan["dataset_sha256"] or
            report.get("seed") != candidate["seed"] or
            report.get("timesteps") != plan["timesteps"] or
            report.get("train_holdout_fold") != candidate["fold"] or
            report.get("behavior_anchor_interval") != candidate["anchor_interval"] or
            report.get("behavior_anchor_epochs") != candidate["anchor_epochs"] or
            report.get("entry_order_gap_threshold") != candidate["entry_order_gap_threshold"] or
            len(fit) != 18 or len(held) != 6 or set(fit) & set(held) or
            stability.get("episode_count") != 6 or
            len(stability.get("episodes", [])) != 6):
        raise ValueError("GPU report failed independent CPU isolation audit")
    return {"id": candidate["id"], "seed": candidate["seed"],
            "fold": candidate["fold"], "recipe": {key: candidate[key] for key in
            ("anchor_interval", "anchor_epochs", "entry_order_gap_threshold")},
            "decision": stability["decision"],
            "holdout_mean_return": stability["mean_return"],
            "holdout_maximum_drawdown": stability["maximum_drawdown"],
            "holdout_probe_coverage": stability["probe_episode_coverage"],
            "holdout_exposure_fraction": stability["exposure_fraction"],
            "development_accessed": False, "sealed_test_accessed": False,
            "automatic_promotion": False, "order_permission": False}


def run_once(plan: dict, root: Path, key: Path) -> dict:
    rows = candidates(plan)
    if not key.is_file():
        raise FileNotFoundError("CPU-to-GPU SSH identity missing")
    root.mkdir(parents=True, exist_ok=True)
    pending = next((row for row in rows if not (root / row["id"] / "receipt.json").exists()), None)
    if pending is None:
        return {"status": "COMPLETE_WAITING_FOR_NEW_IMMUTABLE_BATCH", "completed": len(rows)}
    local = root / pending["id"]
    if local.exists():
        raise FileExistsError("incomplete candidate requires manual audit before retry")
    ssh = ["ssh", "-i", str(key), "-o", "BatchMode=yes", "-o", "StrictHostKeyChecking=yes",
           "-o", "ConnectTimeout=15", plan["gpu_host"]]
    scp = ["scp", "-i", str(key), "-o", "BatchMode=yes",
           "-o", "StrictHostKeyChecking=yes"]
    paths = {key: plan[key] for key in ("trainer", "dataset_manifest", "encoder",
                                       "initial_policy", "initial_policy_report")}
    expected = {key: plan[key + "_sha256"] for key in paths}
    check = subprocess.run(ssh + ["sha256sum " + " ".join(shlex.quote(path)
        for path in paths.values())], capture_output=True, text=True, check=True, timeout=90)
    actual = [line.split()[0] for line in check.stdout.splitlines()]
    if actual != list(expected.values()):
        raise ValueError("frozen GPU inputs changed")
    remote = f"{plan['gpu_output_root']}/{pending['id']}"
    command = ["env", f"PYTHONPATH={plan['sb3_runtime']}", plan["python"],
               plan["trainer"], "--dataset", plan["dataset"],
               "--encoder", plan["encoder"], "--initial-policy", plan["initial_policy"],
               "--initial-policy-report", plan["initial_policy_report"],
               "--output", remote, "--timesteps", str(plan["timesteps"]),
               "--seed", str(pending["seed"]), "--behavior-anchor-interval",
               str(pending["anchor_interval"]), "--behavior-anchor-epochs",
               str(pending["anchor_epochs"]), "--entry-order-gap-threshold",
               str(pending["entry_order_gap_threshold"]), "--train-holdout-fold",
               str(pending["fold"]), "--train-only-stability-audit"]
    local.mkdir()
    (local / "candidate.json").write_text(json.dumps(pending, indent=2) + "\n")
    with (local / "training.log").open("x", encoding="utf-8") as log:
        subprocess.run(ssh + [shlex.join(command)], stdout=log,
                       stderr=subprocess.STDOUT, check=True, timeout=3300)
    for name in ("report.json", "model.zip"):
        subprocess.run(scp + [f"{plan['gpu_host']}:{remote}/{name}", str(local / name)],
                       check=True, timeout=120)
    hashes = subprocess.run(ssh + ["sha256sum " + " ".join(shlex.quote(f"{remote}/{name}")
        for name in ("report.json", "model.zip"))], capture_output=True,
        text=True, check=True, timeout=90)
    remote_hashes = [line.split()[0] for line in hashes.stdout.splitlines()]
    if remote_hashes != [digest(local / name) for name in ("report.json", "model.zip")]:
        raise ValueError("CPU copies differ from GPU artifacts")
    result = validate_report(json.loads((local / "report.json").read_text()), plan, pending)
    result["report_file_sha256"], result["model_file_sha256"] = remote_hashes
    temp = local / "receipt.json.tmp"
    temp.write_text(json.dumps(result, indent=2) + "\n", encoding="utf-8")
    os.replace(temp, local / "receipt.json")
    receipts = [json.loads((root / row["id"] / "receipt.json").read_text())
                for row in rows if (root / row["id"] / "receipt.json").exists()]
    for receipt in receipts:
        receipt["comparison_eligible"] = (
            receipt["holdout_probe_coverage"] >= .5 and
            receipt["holdout_exposure_fraction"] >= .05)
    leaderboard = {"protocol": "emergenzix-brla-g2-hourly-train-research-v1",
                   "mode": "PAPER", "partition": "TRAIN_PATH_HOLDOUT",
                   "completed": len(receipts), "planned": len(rows),
                   "comparison_eligible_count": sum(row["comparison_eligible"]
                                                    for row in receipts),
                   "dataset_manifest_sha256": plan["dataset_manifest_sha256"],
                   "ranking_is_research_only": True, "automatic_promotion": False,
                   "order_permission": False,
                   "results": sorted(receipts, key=lambda row: (
                       row["comparison_eligible"], row["holdout_mean_return"],
                       -row["holdout_maximum_drawdown"]), reverse=True)}
    temp = root / "leaderboard.json.tmp"
    temp.write_text(json.dumps(leaderboard, indent=2) + "\n", encoding="utf-8")
    os.replace(temp, root / "leaderboard.json")
    return {"status": "AUDITED", **result}


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--plan", type=Path, required=True)
    parser.add_argument("--output-root", type=Path, required=True)
    parser.add_argument("--ssh-key", type=Path, required=True)
    args = parser.parse_args()
    plan = json.loads(args.plan.read_text(encoding="utf-8"))
    print(json.dumps(run_once(plan, args.output_root, args.ssh_key), indent=2))


if __name__ == "__main__":
    main()

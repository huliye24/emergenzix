import importlib.util
from pathlib import Path

import pytest


SCRIPT = Path(__file__).resolve().parents[2] / "ops" / "run_brla_g2_hourly_research.py"
spec = importlib.util.spec_from_file_location("run_brla_g2_hourly_research", SCRIPT)
module = importlib.util.module_from_spec(spec)
spec.loader.exec_module(module)


def plan():
    return {"mode": "PAPER", "partition": "TRAIN", "automatic_promotion": False,
            "order_permission": False, "timesteps": 10000, "seeds": [7, 8],
            "dataset_sha256": "dataset", "recipes": [
                {"anchor_interval": 1000, "anchor_epochs": 5,
                 "entry_order_gap_threshold": -0.15}]}


def report():
    return {"mode": "PAPER", "evaluation_partition": "TRAIN_PATH_HOLDOUT",
            "development_episode_count": 0, "sealed_test_accessed": False,
            "automatic_promotion": False, "order_permission": False,
            "position_permission": False, "dataset_sha256": "dataset",
            "seed": 7, "timesteps": 10000, "train_holdout_fold": 0,
            "behavior_anchor_interval": 1000, "behavior_anchor_epochs": 5,
            "entry_order_gap_threshold": -0.15,
            "fit_path_sha256": [f"fit-{i}" for i in range(18)],
            "holdout_path_sha256": [f"held-{i}" for i in range(6)],
            "holdout_stability": {"episode_count": 6, "episodes": [{}] * 6,
                "decision": "NOT_READY", "mean_return": 0.0,
                "maximum_drawdown": 0.0, "probe_episode_coverage": 0.0,
                "exposure_fraction": 0.0}}


def test_campaign_is_bounded_and_train_only():
    rows = module.candidates(plan())
    assert len(rows) == 8
    assert {row["fold"] for row in rows} == {0, 1, 2, 3}
    for field, value in (("mode", "LIVE"), ("partition", "DEVELOPMENT"),
                         ("automatic_promotion", True), ("order_permission", True),
                         ("timesteps", 20001), ("seeds", [7, 7])):
        changed = {**plan(), field: value}
        with pytest.raises(ValueError):
            module.candidates(changed)


def test_cpu_audit_rejects_leakage_and_order_permission():
    candidate = module.candidates(plan())[0]
    assert module.validate_report(report(), plan(), candidate)["decision"] == "NOT_READY"
    for field, value in (("development_episode_count", 1),
                         ("sealed_test_accessed", True),
                         ("order_permission", True),
                         ("train_holdout_fold", 1)):
        changed = {**report(), field: value}
        with pytest.raises(ValueError):
            module.validate_report(changed, plan(), candidate)


def test_cpu_audit_rejects_fit_holdout_overlap():
    candidate = module.candidates(plan())[0]
    changed = report()
    changed["holdout_path_sha256"][0] = changed["fit_path_sha256"][0]
    with pytest.raises(ValueError):
        module.validate_report(changed, plan(), candidate)

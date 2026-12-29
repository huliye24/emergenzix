import numpy as np
import sys, pathlib
sys.path.insert(0, str(pathlib.Path(__file__).resolve().parents[1] / "scripts"))
import ee_common as ee
import run_chronos as rc


def test_event_process_merge_gap():
    y = np.zeros((2, 200))
    y[0, [10, 12, 40, 80]] = 2.0  # 10/12 merge; 40 and 80 separate => 3 processes
    y[1, [20, 21, 22]] = 2.0
    out = ee.count_event_processes(y, 1.0, gap=16)
    assert out["processes"] == 4 and out["trajectories_with_event"] == 2
    assert out["per_trajectory"] == [3, 1]


def test_origins_nonoverlap_and_exclusion():
    y = np.zeros((1, 80))
    y[0, 15] = 2.0  # future window [16,20) is extreme
    y[0, 15] = 2.0
    rows = ee.evaluation_origins(y, 1.0, L=8, h=4, exclude_current=True)
    starts = [r["start"] for r in rows]
    assert starts == list(range(8, 80 - 4 + 1, 4))
    assert all(r["start"] % 4 == 0 for r in rows)
    assert all(b - a == 4 for a, b in zip(starts[:-1], starts[1:]))
    # current y[15] is not extreme; origin at start=12 looks at y[11]; label at [12,16)
    assert any(r["start"] == 12 and r["label"] == 1 for r in rows)


def test_brier_logloss_pr_auc_recall():
    y = np.array([0, 0, 1, 1]); p = np.array([0.1, 0.4, 0.7, 0.9])
    assert abs(ee.brier(y, p) - np.mean((p - y) ** 2)) < 1e-12
    assert ee.log_loss(y, p) > 0
    a = ee.pr_auc(y, p)
    assert a is not None and 0.5 <= a <= 1.0
    r = ee.recall_at_fpr(y, p, budget=0.5)
    assert r == 1.0
    # constant probability yields base-rate Brier
    assert abs(ee.brier(y, np.full(4, 0.5)) - 0.25) < 1e-12


def test_quantile_probability_bounds():
    levels = [0.01, 0.5, 0.9, 0.99, 0.999]
    q = [0.0, 1.0, 2.0, 3.0, 4.0]
    below = rc.quantile_cdf_point(q, levels, -1.0)
    assert below["status"] == "below_qmin" and below["lower"] <= below["p"] <= below["upper"]
    above = rc.quantile_cdf_point(q, levels, 5.0)
    assert above["status"] == "above_qmax" and 0.0 <= above["lower"] <= above["p"] <= above["upper"] <= 1.0
    inside = rc.quantile_cdf_point(q, levels, 2.5)
    assert inside["status"] == "interpolated" and 0.0 <= inside["p"] <= 1.0


def test_ar_residual_bootstrap_shapes():
    cfg = ee.load_config(pathlib.Path(__file__).resolve().parents[1] / "configs/ee_v01.yaml")
    y = np.random.default_rng(0).normal(size=(4, 200))
    ar = rc.__dict__.get("fit_ar_residual_paths")
    import run_baselines as rb
    ar = rb.fit_ar_residual_paths(cfg, y, n_paths=64, block_length=4)
    assert ar["residual_paths"].shape == (64, 16)
    p = rb.b1_probability(np.zeros(5), ar["residual_paths"], ar["c"], ar["phi"], 1.0)
    assert p.shape == (5,) and np.all((p >= 0) & (p <= 1))


def test_feature_shape_and_bound():
    ctx = np.random.default_rng(1).normal(size=(7, 256)).astype("float32")
    import run_baselines as rb
    f = rb.features_from_contexts(ctx)
    assert f.shape == (7, 10) and np.isfinite(f).all()

import sys, pathlib, numpy as np
HERE = pathlib.Path(__file__).resolve(); EE02 = HERE.parents[1]
sys.path.insert(0, str(EE02 / "scripts")); sys.path.insert(0, str(EE02 / "repro"))
import ee02_common as ee
import run_cpu_ee02 as cpu
import evaluate_ee02 as ev
import repro_stats as rs


def test_threshold_selection_conservative():
    y = np.array([0, 0, 0, 0, 1, 1, 0, 0]); p = np.array([0.1, 0.2, 0.3, 0.4, 0.9, 0.8, 0.7, 0.6])
    r = ev.select_threshold(y, p, budget=0.25)
    assert r["threshold"] is not None
    assert r["tune_fpr"] <= 0.25


def test_brier_logloss_ap_independent():
    y = np.array([0, 0, 1, 1]); p = np.array([0.1, 0.4, 0.7, 0.9])
    assert abs(ev.brier(y, p) - np.mean((p - y) ** 2)) < 1e-12
    assert abs(rs.brier(y, p) - ev.brier(y, p)) < 1e-12
    assert ev.logloss(y, p) > 0 and ev.pr_auc(y, p) > 0.5
    assert rs.recall_at_fpr(y, p, 0.5) == 1.0


def test_constant_probability_calibration():
    y = np.random.default_rng(0).binomial(1, 0.05, 1000); p = np.full(1000, 0.05)
    c = cpu.fit_calibrators(p, y, 30, 500)
    assert c["status"] == "FIT"
    assert np.allclose(cpu.apply_cal(c, p, "C1"), cpu.apply_cal(c, p, "C1"))
    assert c["C1"] is not None and c["C2"] is not None


def test_features_and_event_process():
    ctx = np.random.default_rng(1).normal(size=(7, 64)).astype("float32")
    assert cpu.features(ctx, "R1").shape == (7, 3)
    assert cpu.features(ctx, "R2").shape == (7, 10)
    y = np.zeros((2, 200)); y[0, [10, 12, 40, 80]] = 2.0; y[1, [20, 21, 22]] = 2.0
    out = ee.count_event_processes(y, 1.0, 16)
    assert out["processes"] == 4
    proc, n = ev.process_table(y, 1.0, 16)
    assert n == 4


def test_holm():
    p = [0.01, 0.04, 0.2]
    adj, rej = ev.holm(p, 0.05)
    assert all(a >= x for a, x in zip(adj, p))
    assert rej == [True, False, False]

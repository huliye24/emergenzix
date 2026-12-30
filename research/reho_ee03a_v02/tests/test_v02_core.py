import pathlib, sys
import numpy as np
ROOT = pathlib.Path(__file__).resolve().parents[1]; sys.path.insert(0, str(ROOT / "scripts"))
import v02_core as c


def test_u1_direction_fixed():
    p = np.array([0.02, 0.98, 0.45, 0.50, 0.49, 0.51, 0.01, 0.99, 0.47, 0.48])
    sel = c.select_top(-np.abs(p - 0.5), 0.20)
    assert np.abs(p[sel] - 0.5).mean() < 0.05
    legacy = c.legacy_u1_select(p, 0.20)
    assert np.abs(p[legacy] - 0.5).mean() > 0.4


def test_causal_prefix_does_not_read_future():
    sA = np.array([0.9, 0.9, 0.1, 0.1, 0.1, 0.0, 0.0, 0.0, 0.0, 0.0])
    sB = np.array([0.9, 0.9, 0.1, 0.1, 0.1, 1.0, 1.0, 1.0, 1.0, 1.0])
    fa, _ = c.causal_select(sA, 0.8, 0.20); fb, _ = c.causal_select(sB, 0.8, 0.20)
    assert np.array_equal(fa[:5], fb[:5])


def test_prior_correction_balanced_sample():
    p = c.prior_correct_logit(np.full(1000, 0.5), 0.005, 0.5)
    assert 0.004 < p.mean() < 0.006
    assert c.prior_correct_logit(np.array([0.5]), 0.47, 0.50)[0] > 0.4


def test_causal_budget_cap():
    score = np.ones(1000); f, used = c.causal_select(score, 0.0, 0.20)
    assert used <= 200 and f.sum() == used

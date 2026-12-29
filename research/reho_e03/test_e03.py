"""Focused unit tests for Reho E03 (deterministic math, seeds, metrics)."""
import itertools
import math

import numpy as np
import pytest

import run_e03 as e


def brute_force_switch_stats(P, start, h):
    """Enumerate state paths; return probability sums by switch count and endpoint."""
    P = np.asarray(P, float)
    probs = {0: 0.0, 1: 0.0, 2: 0.0, "endpoint_diff": 0.0, "any": 0.0}
    for seq in itertools.product([0, 1], repeat=h):
        prev = start
        prob = 1.0
        switches = 0
        for s in seq:
            prob *= P[prev, s]
            if s != prev:
                switches += 1
            prev = s
        if prob == 0:
            continue
        probs[switches] = probs.get(switches, 0.0) + prob
        if switches >= 1:
            probs["any"] += prob
        if prev != start:
            probs["endpoint_diff"] += prob
    return probs


def test_energy_score_basics():
    rng = np.random.default_rng(1)
    paths = rng.normal(size=(64, 16))
    truth = paths[0].copy()
    es = e.energy_score(paths, truth)
    batch = e.energy_scores_batch(paths[None, :, :], truth[None, :], hs=(4, 16))
    assert math.isfinite(es) and es >= 0
    assert abs(batch[16][0] - es) < 1e-10
    # constant scenario fan: pairwise term zero, ES equals distance
    const = np.full((64, 4), 2.0)
    assert abs(e.energy_score(const, np.full(4, 5.0)) - 6.0) < 1e-12
    assert abs(e.energy_score(const, np.full(4, 2.0))) < 1e-12


def test_markov_any_vs_endpoint_are_distinct():
    # P=[[0,1],[1,0]] flips every step: h=2 always has switches, endpoint returns.
    P = np.array([[0.0, 1.0], [1.0, 0.0]])
    probs = e.markov_event_probs(np.array([1.0, 0.0]), P, [1, 2, 3])
    assert abs(probs[1]["any_switch"] - 1.0) < 1e-12
    assert abs(probs[1]["endpoint_diff"] - 1.0) < 1e-12
    assert abs(probs[2]["any_switch"] - 1.0) < 1e-12
    assert abs(probs[2]["endpoint_diff"] - 0.0) < 1e-12
    assert abs(probs[3]["endpoint_diff"] - 1.0) < 1e-12


def test_zero_switch_identity():
    P = np.eye(2)
    probs = e.markov_event_probs(np.array([0.3, 0.7]), P, [1, 4, 16])
    for h in (1, 4, 16):
        assert probs[h]["any_switch"] == 0.0
        assert probs[h]["endpoint_diff"] == 0.0


def test_one_two_switch_enumeration_and_brier():
    # Includes zero, exactly one, and two-switch paths; test formulas against enumeration.
    P = np.array([[0.4, 0.6], [0.7, 0.3]])
    start = 0
    for h in (1, 2, 4, 6):
        brute = brute_force_switch_stats(P, start, h)
        probs = e.markov_event_probs(np.array([1.0, 0.0]), P, [h])[h]
        assert abs(probs["any_switch"] - brute["any"]) < 1e-12
        assert abs(probs["endpoint_diff"] - brute["endpoint_diff"]) < 1e-12
    # Explicit deterministic sequence: zero switch; one switch endpoint different; two switch return.
    st = np.array([0, 0, 1, 1, 0], dtype=int)
    assert e.transition_truth(st, 0, 1) == (0, 0)       # future [0]
    assert e.transition_truth(st, 0, 2) == (1, 1)       # future [0,1]
    assert e.transition_truth(st, 0, 3) == (1, 1)       # future [0,1,1]
    assert e.transition_truth(st, 0, 4) == (1, 0)       # future [0,1,1,0] two switches, return
    # Brier scoring for deterministic events.
    assert e.state_brier(0.0, 0) == 0.0
    assert e.state_brier(1.0, 0) == 1.0
    assert abs(e.state_brier(0.25, 1) - 0.5625) < 1e-12


def test_energy_score_brute_force_unbiased():
    rng = np.random.default_rng(7)
    for _ in range(5):
        p = rng.normal(size=(8, 5))
        y = rng.normal(size=5)
        m = p.shape[0]
        t1 = np.linalg.norm(p - y, axis=1).mean()
        pair = 0.0
        for i in range(m):
            for j in range(m):
                if i != j:
                    pair += np.linalg.norm(p[i] - p[j])
        expected = t1 - pair / (2.0 * m * (m - 1))
        assert abs(e.energy_score(p, y) - expected) < 1e-12


def test_constants_and_denominators():
    assert len(e.GRID_META) == 25 and len(e.NEG_META) == 3 and len(e.GROUPS1) == 28
    assert e.N_GROUPS1 * (e.N_TRAIN + e.N_VALID + e.N_SEALED) == 1120
    assert e.N_GROUPS1 * (e.N_TRAIN + e.N_VALID + e.N_SEALED) * e.T == 358400
    assert e.N_GROUPS1 * e.N_SEALED * len(e.ORIGINS1) == 3584
    assert e.ORIGINS1 == [63, 95, 127, 159, 191, 223, 255, 287]
    assert e.ORIGINS2 == [95, 111, 127, 143, 159, 175, 191, 207, 223, 239, 255, 271, 287, 303]
    assert e.N_GROUPS2 * e.N_SEALED2 == 128
    assert e.CTX1 == 64 and e.CTX2 == 96 and e.H2 == 16


def test_seed_streams_are_distinct_and_reproducible():
    a = e._draw_exp2_trajectory(e.BASE_SEED, 2, 0, 0)
    b = e._draw_exp2_trajectory(e.BASE_SEED, 2, 0, 0)
    c = e._draw_exp2_trajectory(e.BASE_SEED, 2, 0, 1)
    assert np.array_equal(a[0], b[0]) and np.array_equal(a[1], b[1])
    assert not np.array_equal(a[0], c[0])
    d = e._draw_exp2_trajectory(e.BASE_SEED, 0, 0, 0)
    assert not np.array_equal(a[0], d[0])


def test_exp2_injected_parameters_at_origins():
    # Stable pre-160 for G1; sustained changes after 160; transient resolves at 176.
    assert e.exp2_config(1, 159)[:4] == (0.025, 0.025, 0.8, 1.0)
    assert e.exp2_config(1, 160)[:4] == (0.20, 0.20, 0.8, 1.0)
    assert e.exp2_config(2, 160)[:2] == (0.15, 0.01)
    assert e.exp2_config(3, 160)[3] == 3.0
    assert e.exp2_config(4, 160)[3] == 5.0
    assert e.exp2_config(4, 175)[3] == 5.0
    assert e.exp2_config(4, 176)[3] == 1.0
    assert e.exp2_config(5, 160)[2] == 0.0
    assert e.exp2_config(6, 160)[:4] == (0.20, 0.20, 0.8, 3.0)
    assert e.exp2_config(7, 160)[4] == "t3"
    assert e.exp2_config(7, 159)[4] == "normal"


def test_recent_features_and_majority_label():
    x = np.array([1.0, -1.0, 1.0, -1.0] * 8)
    f = e.recent_features(x, window=32)
    assert f["recent_n"] == 32 and f["recent_var"] > 0
    assert abs(f["recent_mean"]) < 1e-12
    assert e.majority_label(["FAST", "FAST", "STABLE"]) == "FAST"
    assert e.majority_label(["FAST", "STABLE"]) == "UNKNOWN"
    assert e.majority_label([]) == "UNKNOWN"


def test_classifier_priority_and_unknown():
    thr = {"p_thr": 0.1, "asym_thr": 0.1, "sigma_thr": 1.2, "mu_thr": 0.5, "kurt_thr": 2.0,
           "var_w_thr": 2.0, "absmean_w_thr": 0.1, "kurt_w_thr": 3.0}
    base = {"p_mean": 0.03, "asym": 0.02, "sigma_hat": 1.0, "mu_hat": 0.8, "kurtosis_resid": 0.1,
            "recent_absmean": 0.6, "recent_var": 1.5, "recent_kurt": 0.0}
    def cls(**kw):
        x = dict(base); x.update(kw); return e.classify_mechanism(x, thr)["label"]
    assert cls() == "STABLE"
    assert cls(recent_var=3.0) == "NOISE"
    assert cls(recent_kurt=4.0) == "HEAVY_TAIL"
    assert cls(p_mean=0.2) == "FAST"
    assert cls(asym=0.2) == "ASYM"
    assert cls(p_mean=0.2, recent_var=3.0) == "COMBINED"
    assert cls(asym=0.2, recent_var=3.0) == "COMBINED"
    assert cls(p_mean=0.2, recent_kurt=4.0) == "UNKNOWN"
    assert cls(recent_absmean=0.01) == "SIGNAL_LOSS"


def test_hmm_fit_and_filter_finite():
    rng = np.random.default_rng(123)
    x = rng.normal(0.0, 1.0, size=(4, 80))
    h, cands = e.fit_hmm([r for r in x])
    assert len(cands) == 4
    assert np.isfinite(h["loglik"]) and np.all(np.isfinite(h["P"])) and np.all(np.isfinite(h["means"]))
    q = e.filter_hmm(x[0][:64], np.asarray(h["P"]), np.asarray(h["means"]), h["variance"])
    assert abs(q.sum() - 1.0) < 1e-10 and np.all(q >= 0)
    q2 = e.filter_hmm(x[0][:64], np.asarray(h["P"]), np.asarray(h["means"]), h["variance"])
    assert np.array_equal(q, q2)


def test_full_datasets_shapes_and_finite():
    y, st = e.generate_exp1_dataset(777)
    assert y.shape == (28, 40, 320) and st.shape == (28, 40, 320)
    assert np.isfinite(y).all() and set(np.unique(st)).issubset({-1, 1})
    # negative controls have zero state signal in expectation
    assert abs(float(y[25:].mean())) < 0.06
    train_y, train_s, valid_y, valid_s, sealed_y, sealed_s = e.generate_exp2_dataset(777)
    assert train_y.shape == (24, 320) and valid_y.shape == (16, 320) and sealed_y.shape == (8, 16, 320)
    assert sealed_s.shape == (8, 16, 320) and np.isfinite(sealed_y).all()
    # G3 sustained noise variance should be clearly larger post-160 than pre-160.
    assert float(np.var(sealed_y[3, :, 160:])) > 2.5 * float(np.var(sealed_y[3, :, :160]))
    # G4 resolves after 176.
    assert float(np.var(sealed_y[4, :, 160:176])) > 2.5 * float(np.var(sealed_y[4, :, 176:]))

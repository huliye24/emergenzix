"""Focused tests for Reho E01 synthetic experiment implementation."""
import math
import unittest
from pathlib import Path

import numpy as np

import reho_e01


class TestRehoE01(unittest.TestCase):
    def test_preregistration_hash_is_frozen(self):
        prereg = Path(__file__).resolve().parents[2] / "docs" / "research" / "REHO_E01_PREREGISTRATION.md"
        self.assertEqual(reho_e01.file_sha256(prereg), reho_e01.PREREG_SHA256)

    def test_dataset_shapes_splits_and_seed_contract(self):
        ds = reho_e01.generate_dataset()
        self.assertEqual(len(ds["worlds"]), 6)
        for wi, world in enumerate(ds["worlds"]):
            self.assertEqual(len(world["trajectories"]), 32)
            for ti, tr in enumerate(world["trajectories"]):
                self.assertEqual(len(tr["observations"]), 256)
                self.assertEqual(len(tr["states"]), 256)
                self.assertEqual(tr["seed"], 2026123000 + 100 * wi + ti)
                self.assertTrue(all(s in (-1, 1) for s in tr["states"]))
                self.assertTrue(all(math.isfinite(v) for v in tr["observations"]))
                expected = "train" if ti < 16 else ("validation" if ti < 24 else "sealed_test")
                self.assertEqual(tr["split"], expected)
        self.assertEqual(len(reho_e01.ORIGINS), 12)
        self.assertEqual(reho_e01.ORIGINS[0], 64)
        self.assertEqual(reho_e01.ORIGINS[-1], 240)

    def test_logsumexp_matches_direct(self):
        a = np.array([-2.0, 0.0, 1.0])
        got = reho_e01.logsumexp(a, axis=0)
        expected = math.log(sum(math.exp(v) for v in a))
        self.assertAlmostEqual(float(got), expected, places=12)
        mat = np.array([[1.0, 2.0], [3.0, 4.0]])
        got2 = reho_e01.logsumexp(mat, axis=1)
        self.assertAlmostEqual(float(got2[0]), math.log(math.exp(1) + math.exp(2)), places=12)
        self.assertAlmostEqual(float(got2[1]), math.log(math.exp(3) + math.exp(4)), places=12)

    def test_energy_score_and_interval_metrics(self):
        truth = np.linspace(0.0, 1.5, 16)
        perfect = np.tile(truth, (64, 1))
        self.assertAlmostEqual(reho_e01.energy_score(perfect, truth), 0.0, places=12)
        scen = perfect + 0.1
        self.assertGreater(reho_e01.energy_score(scen, truth), 0.0)
        cov, width = reho_e01.interval_metrics(perfect, truth)
        self.assertAlmostEqual(cov, 1.0)
        self.assertAlmostEqual(width, 0.0)

    def test_hmm_fit_is_causal_unsupervised_and_normalized(self):
        rng = np.random.default_rng(123)
        seqs = []
        for _ in range(4):
            state = 1 if rng.random() < 0.5 else -1
            x = []
            for _ in range(180):
                if rng.random() < 0.05:
                    state = -state
                x.append(state * 1.5 + rng.normal(0, 0.5))
            seqs.append(np.asarray(x))
        fitted, candidates = reho_e01.fit_hmm(seqs)
        self.assertEqual(len(candidates), 6)
        self.assertLessEqual(fitted["iterations"], 500)
        self.assertTrue(math.isfinite(fitted["loglik"]))
        self.assertGreaterEqual(fitted["means"][1], fitted["means"][0])
        np.testing.assert_allclose(fitted["P"].sum(axis=1), np.ones(2), atol=1e-12)
        np.testing.assert_allclose(fitted["pi"].sum(), 1.0, atol=1e-12)
        self.assertGreater(fitted["variance"], 0.0)
        post = reho_e01.filter_hmm(np.asarray([0.2, 1.2, 0.8, 1.5, 0.7]), fitted["P"], fitted["means"], fitted["variance"])
        self.assertAlmostEqual(float(post.sum()), 1.0, places=12)
        self.assertTrue(bool(np.all(post >= 0.0)))

    def test_scenario_generation_shape_and_ordering(self):
        rng = np.random.default_rng(7)
        P = np.array([[0.9, 0.1], [0.1, 0.9]])
        post = np.array([0.4, 0.6])
        scen = reho_e01.simulate_scenarios(rng, post, P, np.array([-1.0, 1.0]), 0.5)
        self.assertEqual(scen.shape, (64, 16))
        self.assertTrue(bool(np.all(np.isfinite(scen))))
        cov, width = reho_e01.interval_metrics(scen, scen[0])
        self.assertGreaterEqual(cov, 0.0)
        self.assertLessEqual(cov, 1.0)
        self.assertGreaterEqual(width, 0.0)

    def test_primary_decision_thresholds(self):
        def agg(gain, wins):
            return {
                "E01-A": {"splits": {"sealed_test": {
                    "relative_gain_C_vs_B": gain, "sealed_trajectory_wins": wins,
                    "sealed_trajectory_count": 8}}},
                "NEG-NP": {"splits": {"sealed_test": {
                    "relative_gain_C_vs_B": 0.01, "sealed_trajectory_wins": 3,
                    "sealed_trajectory_count": 8}}},
                "NEG-NSI": {"splits": {"sealed_test": {
                    "relative_gain_C_vs_B": 0.0, "sealed_trajectory_wins": 4,
                    "sealed_trajectory_count": 8}}},
            }
        self.assertTrue(reho_e01.primary_decision(agg(0.05, 6))["primary_hypothesis"])
        self.assertFalse(reho_e01.primary_decision(agg(0.049, 6))["primary_hypothesis"])
        self.assertFalse(reho_e01.primary_decision(agg(0.05, 5))["primary_hypothesis"])
        bad = agg(0.05, 6)
        bad["NEG-NSI"]["splits"]["sealed_test"]["relative_gain_C_vs_B"] = 0.06
        bad["NEG-NSI"]["splits"]["sealed_test"]["sealed_trajectory_wins"] = 7
        self.assertTrue(reho_e01.primary_decision(bad)["negative_controls"]["NEG-NSI"]["stable_false_advantage"])


if __name__ == "__main__":
    unittest.main()

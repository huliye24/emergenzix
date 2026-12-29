import unittest

import reho_r02 as model


class StateFilterTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.params = model.estimate()

    def test_future_invariance(self):
        xs = [x for x, _ in model.trajectory(440000)]
        estimate = lambda data: list(model.filter_online(data, self.params))
        self.assertEqual(estimate(xs)[:100], estimate(xs[:100] + [123.] * 156)[:100])

    def test_no_prior_information(self):
        first = next(model.filter_online([1.5], self.params))
        self.assertAlmostEqual(first[0], first[1])

    def test_probability_and_state(self):
        for row in self.params[1]:
            self.assertAlmostEqual(sum(row), 1.)
        for a, b, sign, state in model.filter_online([-1, 1] * 100, self.params):
            self.assertTrue(0 <= a <= 1 and 0 <= b <= 1)
            self.assertIn(sign, (0, 1))
            self.assertIn(state, range(4))

    def test_invalid_observations_and_shards(self):
        with self.assertRaises(ValueError):
            next(model.filter_online([float("nan")], self.params))
        with self.assertRaises(ValueError):
            model.shard(5)

    def test_history_changes_estimate_for_same_last_observation(self):
        plus, minus = [list(model.filter_online([x] * 32 + [0.], self.params))[-1]
                       for x in (1., -1.)]
        self.assertGreater(plus[0], minus[0])
        self.assertEqual(plus[1], minus[1])

import unittest

import numpy as np
import reho_r01 as r


class PilotTest(unittest.TestCase):
    def test_prefix_and_future(self):
        prefix = r.path(640, 512)
        full = r.path(640, 524)
        self.assertEqual(prefix, full[:512])
        with self.assertRaises(ValueError):
            r.features(np.array([full]), (16,))
        full[-1] += 10000
        np.testing.assert_array_equal(r.features(np.array([prefix]), (4, 16, 64)),
                                      r.features(np.array([full[:512]]), (4, 16, 64)))

    def test_test_context_does_not_leak_to_other_forecasts(self):
        rng = np.random.default_rng(17)
        x = rng.normal(size=(768, 512))
        y = rng.normal(size=640)
        pred, _ = r.ridge(x, y, (4, 16, 64))
        x[-1] *= 1000
        changed, _ = r.ridge(x, y, (4, 16, 64))
        np.testing.assert_allclose(pred[:-1], changed[:-1])

    def test_pinball_and_interval(self):
        loss, metrics = r.score(np.array([1.]), np.array([[0., 1., 2.]]))
        self.assertAlmostEqual(loss[0], .2 / 3)
        self.assertEqual(metrics["coverage"], 1.)
        self.assertEqual(metrics["width"], 2.)

    def test_reject_invalid(self):
        for q in ([[0., 2., 1.]], [[0., np.nan, 1.]], [[1.]]):
            with self.assertRaises(ValueError):
                r.score(np.array([0.]), np.array(q))

    def test_scale(self):
        z = r.features(np.array([np.arange(512)]), (4, 16, 64))
        np.testing.assert_array_equal(z, [[1., 0., 1., 0., 1., 0.]])

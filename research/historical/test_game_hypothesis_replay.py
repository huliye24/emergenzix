import unittest

from game_hypothesis_replay import FORWARD_BARS, _features, replay


def bars(n: int = 80):
    return [
        {"close_ms": i, "open": 100 + i * 0.2, "high": 101 + i * 0.2,
         "low": 99 + i * 0.2, "close": 100 + i * 0.2}
        for i in range(n)
    ]


class ReplayTests(unittest.TestCase):
    def test_features_are_not_created_for_warmup(self) -> None:
        f = _features(bars())
        self.assertIsNone(f[49])
        self.assertIsNotNone(f[50])

    def test_replay_contains_every_hypothesis(self) -> None:
        report = replay({"TEST": (bars(), bars())})
        self.assertEqual(set(report["hypotheses"]), {
            "late_entrant_fragility", "smart_exit_before_unwind", "shock_regime_amplification",
        })
        self.assertEqual(FORWARD_BARS, 12)
        for item in report["hypotheses"].values():
            self.assertIn("observations", item)
            self.assertIn("support_rate", item)


if __name__ == "__main__":
    unittest.main()

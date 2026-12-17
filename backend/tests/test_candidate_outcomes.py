import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from emx_kernel.longterm.outcomes import OutcomeConfig, evaluate_candidate, summarize  # noqa: E402

H4 = 4 * 3600 * 1000


def bar(i, o, h, l, c):
    return {"t": i * H4, "open": o, "high": h, "low": l, "close": c}


class OutcomeTests(unittest.TestCase):
    def test_long_target_before_stop(self):
        cand = {"candidate_id": "X", "symbol": "BTCUSDT", "side": "LONG",
                "signal_ts": 0, "stop_distance": 5.0}
        bars = [bar(0, 100, 101, 99, 100), bar(1, 100, 112, 99, 111),
                bar(2, 111, 113, 110, 112)]
        o = evaluate_candidate(cand, bars)
        self.assertEqual(o["exit_reason"], "target")
        self.assertEqual(o["entry"], 100.0)
        self.assertAlmostEqual(o["gross_r"], 2.0)
        self.assertGreater(o["fees_r"], 0.0)
        self.assertAlmostEqual(o["net_r"], 2.0 - o["fees_r"])

    def test_stop_wins_if_both_touched_same_bar(self):
        cand = {"candidate_id": "X", "symbol": "BTCUSDT", "side": "LONG",
                "signal_ts": 0, "stop_distance": 5.0}
        bars = [bar(0, 100, 101, 99, 100), bar(1, 100, 112, 94, 100)]
        o = evaluate_candidate(cand, bars)
        self.assertEqual(o["exit_reason"], "stop")
        self.assertLess(o["net_r"], 0)

    def test_short_support(self):
        cand = {"candidate_id": "X", "symbol": "BTCUSDT", "side": "SHORT",
                "signal_ts": 0, "stop_distance": 5.0}
        bars = [bar(0, 100, 101, 99, 100), bar(1, 100, 100, 88, 90)]
        o = evaluate_candidate(cand, bars)
        self.assertEqual(o["exit_reason"], "target")
        self.assertAlmostEqual(o["gross_r"], 2.0)

    def test_timeout_and_summary(self):
        cand = {"candidate_id": "X", "symbol": "BTCUSDT", "side": "LONG",
                "signal_ts": 0, "stop_distance": 5.0}
        bars = [bar(0, 100, 101, 99, 100), bar(1, 100, 101, 99, 100),
                bar(2, 100, 101, 99, 100)]
        o = evaluate_candidate(cand, bars, OutcomeConfig(horizon_bars=2, fee_bps=0))
        self.assertEqual(o["exit_reason"], "timeout")
        s = summarize([o])
        self.assertEqual(s["candidates"], 1)
        self.assertEqual(s["timeouts"], 1)
        self.assertIn("eer_ci95", s)


if __name__ == "__main__":
    unittest.main()

import json
import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from emx_kernel.analyst import compact_context, run_deep_review  # noqa: E402

ANALYST = {"market_thesis": "short trend", "evidence_for": ["lh"], "evidence_against": ["rebound"],
           "main_risk": "squeeze", "black_swan_scenario": "short squeeze gap",
           "agreement": "DISAGREE", "risk_stance": "REDUCE", "confidence": 0.7,
           "missing_information": ["funding"], "what_would_change_mind": "reclaim level"}
CRITIC = {"fatal_flaw": "declining open interest", "counter_scenario": "V reversal",
          "final_risk_stance": "BLOCK", "confidence": 0.7, "what_would_change_mind": "trend reclaim"}


def fake(responses):
    calls = []
    def call(url, model, system, prompt, timeout=30, max_tokens=512, temperature=0.1):
        calls.append(prompt)
        return {"content": json.dumps(responses[len(calls) - 1])}
    return call, calls


class AnalystTests(unittest.TestCase):
    def test_two_pass_and_stance_most_restrictive(self):
        call, calls = fake([ANALYST, CRITIC])
        ctx = {"window": "d", "bars": [{"ts": i} for i in range(10)], "signals": []}
        r = run_deep_review(ctx, call_brain=call)
        self.assertTrue(r["valid"])
        self.assertEqual(len(calls), 2)
        self.assertEqual(r["final_risk_stance"], "BLOCK")
        self.assertEqual(r["analyst"]["risk_stance"], "REDUCE")
        self.assertTrue(r["advisory_only"])

    def test_critic_normal_cannot_upgrade_analyst_reduce(self):
        call, _ = fake([ANALYST, {**CRITIC, "final_risk_stance": "NORMAL"}])
        r = run_deep_review({"bars": []}, call_brain=call)
        self.assertEqual(r["final_risk_stance"], "REDUCE")

    def test_invalid_analyst_fails_safe(self):
        call, _ = fake([{"bad": "json"}])
        r = run_deep_review({"bars": []}, call_brain=call)
        self.assertFalse(r["valid"])
        self.assertEqual(r["final_risk_stance"], "NORMAL")

    def test_context_is_bounded(self):
        ctx = {"window": "x", "bars": [{"i": i} for i in range(100)],
               "signals": [{"i": i} for i in range(100)], "huge": "x" * 10000}
        c = compact_context(ctx)
        self.assertEqual(len(c["bars"]), 8)
        self.assertEqual(len(c["signals"]), 5)
        self.assertNotIn("huge", c)


if __name__ == "__main__":
    unittest.main()

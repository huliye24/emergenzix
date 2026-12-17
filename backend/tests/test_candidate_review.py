import json
import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from emx_kernel.candidate_review import (  # noqa: E402
    build_candidate_context, evaluate_candidate_gate, make_candidate, run_candidate_review,
)

CID = "C-test-1"


def respondent(stance="REDUCE", cid=CID, kind="analyst"):
    if kind == "analyst":
        return {"candidate_id": cid, "side": "SHORT", "thesis": "short",
                "evidence_for": ["trend down"], "evidence_against": ["rebound"],
                "invalidation": "close above 101", "risk_reward_comment": "1R=1",
                "agreement": "UNCERTAIN", "risk_stance": stance, "confidence": 0.7,
                "what_would_change_mind": "reclaim"}
    return {"candidate_id": cid, "fatal_flaw": "none", "counter_scenario": "squeeze",
            "final_risk_stance": stance, "confidence": 0.7, "what_would_change_mind": "reclaim"}


def fake(cid=CID, a_stance="REDUCE", c_stance="REDUCE"):
    calls = []
    def call(url, model, system, prompt, timeout=90, max_tokens=512, temperature=0.1):
        calls.append(prompt)
        kind = "analyst" if len(calls) == 1 else "critic"
        return {"content": json.dumps(respondent(c_stance if kind == "critic" else a_stance, cid, kind))}
    return call, calls


def candidate():
    return {"candidate_id": CID, "symbol": "BTCUSDT", "side": "SHORT",
            "entry_reference": 100.0, "stop": 101.0, "r_distance": 1.0,
            "planned_qty": 0.1, "planned_risk_usdt": 20.0, "planned_risk_pct": 2.0,
            "trend_4h": "down", "atr": 0.67, "setup": "SHORT_ENTRY_SETUP",
            "tp_levels": {"tp1": 99.0, "tp2": 98.0, "tp4": 96.0},
            "reference_ts": 1000, "invalidation": "close above 101"}


class CandidateReviewTests(unittest.TestCase):
    def test_candidate_context_is_bound_and_prompt_has_exact_trade(self):
        ctx = build_candidate_context(candidate(), bars=[{"ts": 1}], state={"equity": 1000})
        call, calls = fake()
        r = run_candidate_review(ctx, call_brain=call)
        self.assertTrue(r["valid"])
        self.assertEqual(r["candidate_id"], CID)
        self.assertEqual(len(calls), 2)
        for prompt in calls:
            self.assertIn(CID, prompt)
            self.assertIn("100.0", prompt)
            self.assertIn("101.0", prompt)
        self.assertTrue(r["advisory_only"])

    def test_candidate_id_mismatch_fails_closed(self):
        ctx = build_candidate_context(candidate())
        call, calls = fake(cid="C-other")
        r = run_candidate_review(ctx, call_brain=call)
        self.assertFalse(r["valid"])
        self.assertEqual(r["final_risk_stance"], "BLOCK")
        self.assertEqual(len(calls), 1)
        g = evaluate_candidate_gate(r, CID)
        self.assertFalse(g.allow_new_entries)
        self.assertEqual(g.model_action, "HIGH_RISK")

    def test_gate_only_accepts_same_candidate(self):
        ctx = build_candidate_context(candidate())
        call, _ = fake(a_stance="REDUCE", c_stance="BLOCK")
        r = run_candidate_review(ctx, call_brain=call)
        self.assertTrue(r["valid"])
        self.assertEqual(r["final_risk_stance"], "BLOCK")
        self.assertFalse(evaluate_candidate_gate(r, CID).allow_new_entries)
        self.assertFalse(evaluate_candidate_gate(r, "C-other").allow_new_entries)
        self.assertEqual(evaluate_candidate_gate(r, CID).model_action, "HIGH_RISK")

    def test_normal_maps_to_no_brake(self):
        ctx = build_candidate_context(candidate())
        call, _ = fake(a_stance="NORMAL", c_stance="NORMAL")
        g = evaluate_candidate_gate(run_candidate_review(ctx, call_brain=call), CID)
        self.assertTrue(g.allow_new_entries)
        self.assertIsNone(g.model_action)
        self.assertEqual(g.risk_fraction, 1.0)

    def test_missing_candidate_id_fails_closed(self):
        r = run_candidate_review({"candidate": {}}, call_brain=fake()[0])
        self.assertFalse(r["valid"])


if __name__ == "__main__":
    unittest.main()

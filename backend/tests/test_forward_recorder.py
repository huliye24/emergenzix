import sys
import tempfile
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from emx_kernel.ledger import EventLedger  # noqa: E402
from emx_kernel.longterm.forward import (  # noqa: E402
    CANDIDATE_KIND, OUTCOME_KIND, record_candidates, record_outcomes,
)
from emx_kernel.longterm.outcomes import OutcomeConfig  # noqa: E402

H4 = 4 * 3600 * 1000
MIN = 60 * 1000


def snap(ts, oi):
    return {"symbol": "BTCUSDT", "ts": ts, "open_interest": {"openInterest": oi}}


def candidate(ts=H4, side="LONG"):
    return {"candidate_id": f"R-BTCUSDT-{side}-{ts}", "symbol": "BTCUSDT",
            "side": side, "signal_ts": ts, "stop_distance": 5.0,
            "reference_price": 100.0}


class ForwardRecorderTests(unittest.TestCase):
    def test_candidate_is_recorded_once_with_oi_fields(self):
        with tempfile.TemporaryDirectory() as d:
            ledger = EventLedger(Path(d) / "f.jsonl")
            snaps = [snap(i * MIN, 100 + i) for i in range(4)]
            recs = record_candidates(ledger, [candidate()], snaps, since_ts=0,
                                     now_ts=2 * H4)
            self.assertEqual(len(recs), 1)
            self.assertTrue(recs[0]["oi_confirmed"])
            self.assertAlmostEqual(recs[0]["oi_change_pct"], 3.0)
            again = record_candidates(ledger, [candidate()], snaps, since_ts=0,
                                      now_ts=2 * H4)
            self.assertEqual(again, [])
            self.assertEqual(sum(e.kind == CANDIDATE_KIND for e in ledger.events), 1)

    def test_pending_outcome_is_not_recorded_until_resolved(self):
        with tempfile.TemporaryDirectory() as d:
            ledger = EventLedger(Path(d) / "f.jsonl")
            snaps = [snap(i * MIN, 100 + i) for i in range(4)]
            record_candidates(ledger, [candidate()], snaps, since_ts=0, now_ts=2 * H4)
            # data only has entry bar; no outcome yet
            h4 = [{"t": 0, "open": 100, "high": 101, "low": 99, "close": 100},
                  {"t": H4, "open": 100, "high": 101, "low": 99, "close": 100}]
            out = record_outcomes(ledger, {"BTCUSDT": h4})
            self.assertEqual(out, [])
            # target reached on the next bar
            h4.append({"t": 2 * H4, "open": 100, "high": 112, "low": 99, "close": 111})
            out = record_outcomes(ledger, {"BTCUSDT": h4})
            self.assertEqual(len(out), 1)
            self.assertEqual(out[0]["exit_reason"], "target")
            self.assertEqual(out[0]["oi_confirmed"], True)
            again = record_outcomes(ledger, {"BTCUSDT": h4})
            self.assertEqual(again, [])
            self.assertEqual(sum(e.kind == OUTCOME_KIND for e in ledger.events), 1)


if __name__ == "__main__":
    unittest.main()

import json
import sys
import tempfile
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from emx_kernel.ledger import EventLedger  # noqa: E402
from emx_kernel.watch_state import count_reviews, open_ledger, state_and_risk  # noqa: E402


class ForwardWatchTests(unittest.TestCase):
    def test_forward_ledger_opens_flat_and_review_count(self):
        with tempfile.TemporaryDirectory() as d:
            ledger = Path(d) / "forward.jsonl"
            log = Path(d) / "watch.jsonl"
            open_ledger(ledger, "BTCUSDT", 1550.78)
            state, position, gov = state_and_risk(ledger, "BTCUSDT")
            self.assertEqual(state["equity"], 1550.78)
            self.assertIsNone(position["side"])
            self.assertEqual(gov["state"], "NORMAL")
            # event log counting is per UTC day
            log.write_text("\n".join([
                json.dumps({"ts": "2026-12-17T14:00:00+00:00", "event": "FORWARD_DEEP_REVIEW"}),
                json.dumps({"ts": "2026-12-17T15:00:00+00:00", "event": "STOP_BREACH_ALERT"}),
                json.dumps({"ts": "2026-12-18T00:00:00+00:00", "event": "FORWARD_DEEP_REVIEW"}),
            ]) + "\n", encoding="utf-8")
            self.assertEqual(count_reviews(log, "2026-12-17"), 1)
            self.assertEqual(count_reviews(log, "2026-12-18"), 1)
            # replay remains one seed event; opening is idempotent for a non-empty ledger
            open_ledger(ledger, "BTCUSDT", 999.0)
            self.assertEqual(len(EventLedger(ledger).events), 1)


if __name__ == "__main__":
    unittest.main()

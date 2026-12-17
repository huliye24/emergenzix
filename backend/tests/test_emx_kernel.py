import sys
import tempfile
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from emergenzix_api.decision_grammar import Module, Permission  # noqa: E402
from emergenzix_api.risk_kernel import Side, TradeSignal  # noqa: E402
from emx_kernel import EventLedger, LedgerError, PaperEngine  # noqa: E402


def _bars():
    return [
        {"ts": 1000, "open": 100.0, "high": 101.0, "low": 99.0, "close": 100.0},
        {"ts": 2000, "open": 100.0, "high": 101.0, "low": 99.0, "close": 100.0},
        {"ts": 3000, "open": 100.0, "high": 104.0, "low": 99.0, "close": 103.0},
        {"ts": 4000, "open": 103.0, "high": 104.0, "low": 102.0, "close": 102.0},
    ]


def _signal(**kw):
    base = dict(symbol="BTCUSDT", module=Module.SWING_4H, permission=Permission.SHORT_ONLY,
                side=Side.SHORT, reference_price=100.0, stop_distance=3.5)
    base.update(kw)
    return TradeSignal(**base)


class KernelTests(unittest.TestCase):
    def test_deterministic_run_and_replay(self):
        with tempfile.TemporaryDirectory() as d:
            p = Path(d) / "ledger.jsonl"
            ledger = EventLedger(p)
            engine = PaperEngine(ledger, initial_equity=1000.0, start_ts=0)
            bars = _bars()
            engine.on_bar(bars[0], signal=_signal())
            engine.on_bar(bars[1])
            engine.on_bar(bars[2])
            engine.on_bar(bars[3])
            self.assertEqual(engine.state.qty, 0.0)  # stopped by 103.5
            self.assertLess(engine.state.equity, 1000.0)
            original_hash = ledger.last_hash

            # same input -> same ledger hash and state
            p2 = Path(d) / "ledger2.jsonl"
            l2 = EventLedger(p2)
            e2 = PaperEngine(l2, initial_equity=1000.0, start_ts=0)
            e2.on_bar(bars[0], signal=_signal())
            for b in bars[1:]:
                e2.on_bar(b)
            self.assertEqual(original_hash, l2.last_hash)
            self.assertEqual((engine.state.realized, engine.state.equity), (e2.state.realized, e2.state.equity))

            # restart from ledger reconstructs same state
            e3 = PaperEngine(EventLedger(p), initial_equity=999.0)
            self.assertEqual(e3.ledger.last_hash, original_hash)
            self.assertEqual((e3.state.equity, e3.state.qty), (engine.state.equity, engine.state.qty))

    def test_risk_denial_no_fill(self):
        with tempfile.TemporaryDirectory() as d:
            engine = PaperEngine(EventLedger(Path(d) / "l.jsonl"), initial_equity=1000.0)
            bars = _bars()
            engine.on_bar(bars[0], signal=_signal(), model_action="EXIT", model_confidence=0.8)
            engine.on_bar(bars[1])
            self.assertEqual(engine.state.qty, 0.0)
            self.assertFalse(any(e.kind == "ENTRY_FILLED" for e in engine.ledger.events))
            self.assertTrue(any(e.kind == "RISK_DECISION" and not e.payload["allowed"] for e in engine.ledger.events))

    def test_kill_switch_blocks_new_signal(self):
        with tempfile.TemporaryDirectory() as d:
            engine = PaperEngine(EventLedger(Path(d) / "l.jsonl"), initial_equity=1000.0, start_ts=0)
            engine.kill(500, "operator kill")
            engine.on_bar(_bars()[0], signal=_signal())
            self.assertTrue(engine.state.halted)
            self.assertFalse(any(e.kind == "SIGNAL" for e in engine.ledger.events))

    def test_tampered_ledger_rejected(self):
        with tempfile.TemporaryDirectory() as d:
            p = Path(d) / "l.jsonl"
            engine = PaperEngine(EventLedger(p), initial_equity=1000.0)
            engine.on_bar(_bars()[0])
            text = p.read_text(encoding="utf-8")
            p.write_text(text.replace('"equity":1000.0', '"equity":1001.0'), encoding="utf-8")
            with self.assertRaises(LedgerError):
                EventLedger(p)

    def test_risk_kernel_tail_cap_in_event(self):
        with tempfile.TemporaryDirectory() as d:
            engine = PaperEngine(EventLedger(Path(d) / "l.jsonl"), initial_equity=1000.0)
            engine.on_bar(_bars()[0], signal=_signal())
            risk = [e for e in engine.ledger.events if e.kind == "RISK_DECISION"][-1]
            self.assertTrue(risk.payload["allowed"])
            self.assertTrue(risk.payload["tail_capped"])
            self.assertLessEqual(risk.payload["notional"], 833.33 + 0.01)

    def test_fee_in_entry_state(self):
        with tempfile.TemporaryDirectory() as d:
            engine = PaperEngine(EventLedger(Path(d) / "l.jsonl"), initial_equity=1000.0)
            engine.on_bar(_bars()[0], signal=_signal())
            engine.on_bar(_bars()[1])
            fill = [e for e in engine.ledger.events if e.kind == "ENTRY_FILLED"][-1]
            self.assertGreater(fill.payload["fee"], 0)
            self.assertAlmostEqual(engine.state.realized, -fill.payload["fee"], places=8)

    def test_tp1_tp2_trailing_and_replay(self):
        bars = [
            {"ts": 1000, "open": 100.0, "high": 100.5, "low": 99.5, "close": 100.0, "atr": 0.0},
            {"ts": 2000, "open": 100.0, "high": 100.5, "low": 99.5, "close": 100.0, "atr": 0.0},
            {"ts": 3000, "open": 100.0, "high": 100.5, "low": 92.5, "close": 93.0, "atr": 0.0},
            {"ts": 4000, "open": 93.0, "high": 94.0, "low": 88.0, "close": 89.0, "atr": 1.0},
            {"ts": 5000, "open": 90.0, "high": 91.0, "low": 89.0, "close": 90.0, "atr": 1.0},
        ]
        with tempfile.TemporaryDirectory() as d:
            p = Path(d) / "l.jsonl"
            ledger = EventLedger(p)
            engine = PaperEngine(ledger, initial_equity=1000.0, start_ts=0)
            engine.on_bar(bars[0], signal=_signal())
            for b in bars[1:]:
                engine.on_bar(b)
            kinds = [e.kind for e in ledger.events]
            self.assertEqual(kinds.count("PARTIAL_EXIT"), 2)
            self.assertTrue(any(e.payload.get("reason") == "TP1" for e in ledger.events if e.kind == "PARTIAL_EXIT"))
            self.assertTrue(any(e.payload.get("reason") == "TP2" for e in ledger.events if e.kind == "PARTIAL_EXIT"))
            self.assertTrue(any(e.kind == "TRAIL_STOP" for e in ledger.events))
            self.assertTrue(any(e.kind == "STOP_FILLED" for e in ledger.events))
            self.assertEqual(engine.state.qty, 0.0)
            self.assertGreater(engine.state.realized, 0.0)
            # restart replay equivalence after TP/trail/stop
            e2 = PaperEngine(EventLedger(p), initial_equity=1.0)
            self.assertEqual(e2.ledger.last_hash, ledger.last_hash)
            self.assertEqual(e2.state.realized, engine.state.realized)
            self.assertEqual(e2.state.equity, engine.state.equity)

    def test_pyramid_add_event_sourced(self):
        H = 3600 * 1000
        bars = [
            {"ts": 0, "open": 100.0, "high": 100.5, "low": 99.5, "close": 100.0, "atr": 0.0},
            {"ts": H, "open": 100.0, "high": 100.5, "low": 99.5, "close": 100.0, "atr": 0.0},
            {"ts": 26 * H, "open": 100.0, "high": 100.5, "low": 96.0, "close": 96.5, "atr": 0.0},
            {"ts": 27 * H, "open": 96.5, "high": 97.0, "low": 95.0, "close": 96.0, "atr": 0.0},
        ]
        with tempfile.TemporaryDirectory() as d:
            p = Path(d) / "l.jsonl"
            engine = PaperEngine(EventLedger(p), initial_equity=1000.0, start_ts=0)
            engine.on_bar(bars[0], signal=_signal(), model_action="HOLD", model_confidence=0.8)
            engine.on_bar(bars[1], model_action="HOLD", model_confidence=0.8)
            qty_before = engine.state.qty
            engine.on_bar(bars[2], signal=_signal(), model_action="HOLD", model_confidence=0.8)
            engine.on_bar(bars[3])
            add_decisions = [e for e in engine.ledger.events if e.kind == "ADD_DECISION"]
            self.assertTrue(add_decisions and add_decisions[-1].payload["allowed"])
            self.assertEqual(engine.state.batches, 2)
            self.assertGreater(engine.state.qty, qty_before)
            self.assertLess(engine.state.avg, 100.0)
            self.assertTrue(any(e.kind == "ADD_FILLED" for e in engine.ledger.events))
            # replay from ledger preserves the pyramid state
            replay = PaperEngine(EventLedger(p), initial_equity=1.0)
            self.assertEqual(replay.state.qty, engine.state.qty)
            self.assertEqual(replay.state.avg, engine.state.avg)
            self.assertEqual(replay.state.batches, engine.state.batches)


if __name__ == "__main__":
    unittest.main()

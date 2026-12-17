import sys
import tempfile
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from emergenzix_api.decision_grammar import Module, Permission  # noqa: E402
from emergenzix_api.risk_kernel import Side, TradeSignal  # noqa: E402
from emx_kernel import EventLedger  # noqa: E402
from emx_kernel.scalp15 import Scalp15Engine  # noqa: E402


def _sig(**kw):
    base = dict(symbol="BTCUSDT", module=Module.SCALP_15M, permission=Permission.SHORT_ONLY,
                side=Side.SHORT, reference_price=100.0, stop_distance=1.0)
    base.update(kw)
    return TradeSignal(**base)


class Scalp15Tests(unittest.TestCase):
    def test_entry_tp4_and_replay(self):
        bars = [
            {"ts": 0, "open": 100.0, "high": 100.5, "low": 99.5, "close": 100.0, "atr": 0.5, "trend_4h": "down"},
            {"ts": 900000, "open": 100.0, "high": 100.5, "low": 99.5, "close": 100.0, "atr": 0.5, "trend_4h": "down"},
            {"ts": 1800000, "open": 100.0, "high": 100.2, "low": 95.5, "close": 96.0, "atr": 0.5, "trend_4h": "down"},
            {"ts": 2700000, "open": 96.0, "high": 97.0, "low": 95.0, "close": 96.0, "atr": 0.5, "trend_4h": "down"},
        ]
        with tempfile.TemporaryDirectory() as d:
            p = Path(d) / "s15.jsonl"
            e = Scalp15Engine(EventLedger(p), initial_equity=1000.0, start_ts=0)
            e.on_bar(bars[0], signal=_sig(), model_action="HOLD", model_confidence=0.8)
            for b in bars[1:]:
                e.on_bar(b)
            self.assertTrue(any(x.kind == "S15_TP4" for x in e.ledger.events))
            self.assertGreater(e.state.realized, 0.0)
            replay = Scalp15Engine(EventLedger(p), initial_equity=1.0)
            self.assertEqual(replay.state.qty, e.state.qty)
            self.assertEqual(replay.state.realized, e.state.realized)

    def test_pyramid_add_and_batches(self):
        bars = [
            {"ts": 0, "open": 100.0, "high": 100.5, "low": 99.5, "close": 100.0, "atr": 0.5, "trend_4h": "down"},
            {"ts": 900000, "open": 100.0, "high": 100.5, "low": 99.5, "close": 100.0, "atr": 0.5, "trend_4h": "down"},
            {"ts": 1800000, "open": 99.0, "high": 99.5, "low": 98.0, "close": 98.5, "atr": 0.5, "trend_4h": "down"},
            {"ts": 2700000, "open": 98.5, "high": 99.0, "low": 98.0, "close": 98.5, "atr": 0.5, "trend_4h": "down"},
            {"ts": 3600000, "open": 98.5, "high": 99.0, "low": 98.0, "close": 98.5, "atr": 0.5, "trend_4h": "down"},
        ]
        with tempfile.TemporaryDirectory() as d:
            e = Scalp15Engine(EventLedger(Path(d) / "s15.jsonl"), initial_equity=1000.0, start_ts=0)
            e.on_bar(bars[0], signal=_sig(), model_action="HOLD", model_confidence=0.8)
            e.on_bar(bars[1])
            qty0 = e.state.qty
            e.on_bar(bars[2], signal=_sig(), model_action="HOLD", model_confidence=0.8)
            e.on_bar(bars[3])
            self.assertEqual(e.state.batches, 2)
            self.assertGreater(e.state.qty, qty0)

    def test_model_exit_blocks_entry(self):
        bars = [
            {"ts": 0, "open": 100.0, "high": 100.5, "low": 99.5, "close": 100.0, "atr": 0.5, "trend_4h": "down"},
            {"ts": 900000, "open": 100.0, "high": 100.5, "low": 99.5, "close": 100.0, "atr": 0.5, "trend_4h": "down"},
        ]
        with tempfile.TemporaryDirectory() as d:
            e = Scalp15Engine(EventLedger(Path(d) / "s15.jsonl"), initial_equity=1000.0, start_ts=0)
            e.on_bar(bars[0], signal=_sig(), model_action="EXIT", model_confidence=0.8)
            e.on_bar(bars[1])
            self.assertEqual(e.state.qty, 0.0)
            self.assertFalse(any(x.kind == "S15_ENTRY_FILLED" for x in e.ledger.events))

    def test_time_stop_96(self):
        with tempfile.TemporaryDirectory() as d:
            e = Scalp15Engine(EventLedger(Path(d) / "s15.jsonl"), initial_equity=1000.0, start_ts=0)
            base = 0
            e.on_bar({"ts": base, "open": 100.0, "high": 100.5, "low": 99.5, "close": 100.0,
                      "atr": 0.5, "trend_4h": "down"}, signal=_sig(), model_action="HOLD", model_confidence=0.8)
            for i in range(1, 98):
                e.on_bar({"ts": base + i * 900000, "open": 100.0, "high": 100.5, "low": 99.5,
                          "close": 100.0, "atr": 0.5, "trend_4h": "down"})
            self.assertEqual(e.state.qty, 0.0)
            self.assertTrue(any(x.kind == "S15_STOP" and x.payload.get("reason") == "time_stop_96"
                                for x in e.ledger.events))

    def test_trend_flip_exit(self):
        bars = [
            {"ts": 0, "open": 100.0, "high": 100.5, "low": 99.5, "close": 100.0, "atr": 0.5, "trend_4h": "down"},
            {"ts": 900000, "open": 100.0, "high": 100.5, "low": 99.5, "close": 100.0, "atr": 0.5, "trend_4h": "down"},
            {"ts": 1800000, "open": 100.0, "high": 100.2, "low": 99.5, "close": 100.0, "atr": 0.5, "trend_4h": "up"},
        ]
        with tempfile.TemporaryDirectory() as d:
            e = Scalp15Engine(EventLedger(Path(d) / "s15.jsonl"), initial_equity=1000.0, start_ts=0)
            e.on_bar(bars[0], signal=_sig(), model_action="HOLD", model_confidence=0.8)
            e.on_bar(bars[1])
            e.on_bar(bars[2])
            self.assertEqual(e.state.qty, 0.0)
            self.assertTrue(any(x.kind == "S15_STOP" and x.payload.get("reason") == "4h_trend_flip" for x in e.ledger.events))


if __name__ == "__main__":
    unittest.main()

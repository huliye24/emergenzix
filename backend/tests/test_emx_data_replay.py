import json
import sys
import tempfile
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from emx_kernel.data import Bar, read_bars, read_signals  # noqa: E402
from emx_kernel.replay import replay, replay_files  # noqa: E402


class DataReplayTests(unittest.TestCase):
    def _files(self, d: str):
        bars = [
            {"ts": 0, "open": 100.0, "high": 100.5, "low": 99.5, "close": 100.0, "atr": 0.0},
            {"ts": 1000, "open": 100.0, "high": 100.5, "low": 99.5, "close": 100.0, "atr": 0.0},
            {"ts": 2000, "open": 100.0, "high": 100.5, "low": 92.5, "close": 93.0, "atr": 0.0},
            {"ts": 3000, "open": 93.0, "high": 94.0, "low": 88.0, "close": 89.0, "atr": 1.0},
        ]
        sigs = [{"ts": 0, "symbol": "BTCUSDT", "module": "4H_V3", "permission": "SHORT_ONLY",
                 "side": "SHORT", "reference_price": 100.0, "stop_distance": 3.5}]
        bp = Path(d) / "bars.jsonl"
        sp = Path(d) / "signals.jsonl"
        bp.write_text("\n".join(json.dumps(x) for x in bars), encoding="utf-8")
        sp.write_text("\n".join(json.dumps(x) for x in sigs), encoding="utf-8")
        return bp, sp

    def test_backtest_and_paper_ledger_hash_equal(self):
        with tempfile.TemporaryDirectory() as d:
            bp, sp = self._files(d)
            b = replay_files(bp, sp, Path(d) / "bt.jsonl", mode="BACKTEST")
            p = replay_files(bp, sp, Path(d) / "paper.jsonl", mode="PAPER")
            self.assertEqual(b.last_hash, p.last_hash)
            self.assertEqual(b.events, p.events)
            self.assertEqual(b.equity, p.equity)
            self.assertNotEqual(b.mode, p.mode)

    def test_bar_validation(self):
        with self.assertRaises(ValueError):
            Bar(1, 100, 99, 98, 100)  # high below open
        with self.assertRaises(ValueError):
            Bar(1, 100, 101, 99, 100, atr=-1)

    def test_readers_and_duplicate_signal(self):
        with tempfile.TemporaryDirectory() as d:
            bp, sp = self._files(d)
            self.assertEqual(len(read_bars(bp)), 4)
            self.assertEqual(read_signals(sp)[0].side.value, "SHORT")
            sp.write_text(sp.read_text(encoding="utf-8") + "\n" + sp.read_text(encoding="utf-8"), encoding="utf-8")
            with self.assertRaises(ValueError):
                read_signals(sp)


if __name__ == "__main__":
    unittest.main()

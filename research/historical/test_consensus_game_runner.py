import json
import tempfile
import unittest
from pathlib import Path

from consensus_game_runner import HYPOTHESES, run


class RunnerTests(unittest.TestCase):
    def test_seeded_run_is_deterministic(self) -> None:
        with tempfile.TemporaryDirectory() as a, tempfile.TemporaryDirectory() as b:
            m1 = run(7, 30, 120, a)
            m2 = run(7, 30, 120, b)
            self.assertEqual(m1["result_hash"], m2["result_hash"])
            r1 = json.loads((Path(a) / "run-7.json").read_text())["result"]
            r2 = json.loads((Path(b) / "run-7.json").read_text())["result"]
            self.assertEqual(r1, r2)

    def test_hypotheses_and_manifest_written(self) -> None:
        with tempfile.TemporaryDirectory() as td:
            manifest = run(3, 30, 120, td)
            self.assertTrue(manifest["hypotheses"])
            self.assertTrue((Path(td) / "manifest.json").is_file())
            self.assertTrue((Path(td) / "hypotheses-3.json").is_file())
            self.assertGreaterEqual(len(HYPOTHESES), 1)
            self.assertFalse(manifest["live_trading"])

    def test_invalid_parameters(self) -> None:
        with tempfile.TemporaryDirectory() as td:
            with self.assertRaises(ValueError):
                run(1, 0, 120, td)


if __name__ == "__main__":
    unittest.main()

import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from emergenzix_api.stxx_partial_stop import target_reduced, next_reduction  # noqa: E402


class StxxPartialStopTests(unittest.TestCase):
    def test_levels(self):
        self.assertEqual(target_reduced(570.0, 0.02), 0.0)
        self.assertEqual(target_reduced(563.0, 0.02), 0.01)
        self.assertEqual(target_reduced(546.0, 0.02), 0.02)
        self.assertEqual(target_reduced(530.0, 0.02), 0.02)

    def test_two_step_reduction(self):
        self.assertEqual(next_reduction(563.0, 0.02, 0.0, 0.02), 0.01)
        self.assertEqual(next_reduction(546.0, 0.02, 0.01, 0.01), 0.01)
        self.assertEqual(next_reduction(546.0, 0.02, 0.02, 0.0), 0.0)


if __name__ == "__main__":
    unittest.main()

import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from emergenzix_api.wdc_partial_stop import target_reduced, next_reduction  # noqa: E402


class WdcPartialStopTests(unittest.TestCase):
    def test_levels_are_cumulative(self):
        self.assertEqual(target_reduced(350.0, 0.05), 0.0)
        self.assertEqual(target_reduced(346.0, 0.05), 0.01)
        self.assertEqual(target_reduced(337.0, 0.05), 0.03)
        self.assertEqual(target_reduced(331.0, 0.05), 0.04)
        self.assertEqual(target_reduced(295.0, 0.05), 0.04)

    def test_next_reduction_is_delta_and_keeps_tail(self):
        self.assertEqual(next_reduction(346.0, 0.05, 0.0, 0.05), 0.01)
        self.assertEqual(next_reduction(337.0, 0.05, 0.01, 0.04), 0.02)
        self.assertEqual(next_reduction(337.0, 0.05, 0.03, 0.02), 0.0)
        self.assertEqual(next_reduction(331.0, 0.05, 0.03, 0.02), 0.01)
        self.assertEqual(next_reduction(300.0, 0.05, 0.04, 0.01), 0.0)


if __name__ == "__main__":
    unittest.main()

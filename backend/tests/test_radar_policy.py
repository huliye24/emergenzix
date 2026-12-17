import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from emx_kernel.longterm.radar_policy import (  # noqa: E402
    RadarPolicy, RadarState, next_radar_state, VIEW_FRAMES,
)

MIN = 60 * 1000


class RadarPolicyTests(unittest.TestCase):
    def test_no_target_wide_slow_scan(self):
        s = next_radar_state(RadarState(), 0, target_present=False)
        self.assertEqual(s.view, "WIDE")
        self.assertEqual(s.next_scan_ts, 240 * MIN)
        self.assertEqual(VIEW_FRAMES[s.view], ("1D", "4H"))

    def test_target_zooms_in_and_tracks_side(self):
        s = next_radar_state(RadarState(), 0, target_present=True, target_side="LONG")
        self.assertEqual(s.view, "CLOSE")
        self.assertEqual(s.active_side, "LONG")
        self.assertEqual(s.next_scan_ts, 15 * MIN)
        self.assertIn("5M", VIEW_FRAMES[s.view])

    def test_target_lost_returns_to_wide(self):
        s = next_radar_state(RadarState(view="CLOSE", active_side="SHORT"), 1000,
                             target_present=False, target_side="SHORT")
        self.assertEqual(s.view, "WIDE")
        self.assertIsNone(s.active_side)
        self.assertEqual(s.next_scan_ts, 1000 + 240 * MIN)

    def test_uncertainty_zooms_in_observation_only(self):
        s = next_radar_state(RadarState(), 0, target_present=False, uncertainty=0.9)
        self.assertEqual(s.view, "CLOSE")

    def test_manual_view_overrides_automatic(self):
        p = RadarPolicy(manual_view="WIDE")
        s = next_radar_state(RadarState(), 0, target_present=True,
                             target_side="LONG", policy=p)
        self.assertEqual(s.view, "WIDE")
        self.assertEqual(s.active_side, "LONG")
        self.assertEqual(s.next_scan_ts, 240 * MIN)


if __name__ == "__main__":
    unittest.main()

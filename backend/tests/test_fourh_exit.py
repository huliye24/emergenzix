import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from emergenzix_api.fourh_exit import tp_targets, trailing_stop_4h  # noqa: E402


class FourHExitTests(unittest.TestCase):
    def test_tp_targets_short(self):
        t = tp_targets("short", 63094.9, 65303.22)
        self.assertEqual(t["tp1"], 60886.58)
        self.assertEqual(t["tp2"], 58678.26)
        self.assertEqual(t["tp4"], 54261.62)

    def test_tp_targets_long(self):
        t = tp_targets("long", 100.0, 96.0)
        self.assertEqual(t["tp1"], 104.0)
        self.assertEqual(t["tp2"], 108.0)
        self.assertEqual(t["tp4"], 116.0)

    def test_trailing_short_only_tightens(self):
        out = trailing_stop_4h(side="short", current_stop=63094.9,
                               extreme_price=55126.7, atr4h=1600.0, tp2_done=True)
        self.assertTrue(out["changed"])
        self.assertLess(out["new_stop"], 63094.9)
        self.assertEqual(out["new_stop"], 59126.7)

    def test_trailing_long_only_tightens(self):
        out = trailing_stop_4h(side="long", current_stop=96.0,
                               extreme_price=110.0, atr4h=2.0, tp2_done=True)
        self.assertTrue(out["changed"])
        self.assertGreater(out["new_stop"], 96.0)
        self.assertEqual(out["new_stop"], 105.0)

    def test_trailing_does_not_loosen(self):
        out = trailing_stop_4h(side="short", current_stop=50000.0,
                               extreme_price=55000.0, atr4h=1000.0, tp2_done=True)
        self.assertFalse(out["changed"])
        self.assertEqual(out["new_stop"], 50000.0)

    def test_trailing_inactive_before_tp2(self):
        out = trailing_stop_4h(side="short", current_stop=63094.9,
                               extreme_price=55126.7, atr4h=1600.0, tp2_done=False)
        self.assertFalse(out["changed"])
        self.assertEqual(out["new_stop"], 63094.9)


if __name__ == "__main__":
    unittest.main()

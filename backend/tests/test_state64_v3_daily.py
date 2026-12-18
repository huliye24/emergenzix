import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from emergenzix_api.state64_v3_daily import BIT_NAMES, encode_state  # noqa: E402


class State64V3DailyTests(unittest.TestCase):
    def test_encoding(self):
        self.assertEqual(BIT_NAMES, ("1d_trend", "mid_trend", "momentum", "volume", "close_location", "volatility"))
        self.assertEqual(encode_state([1, 0, 1, 1, 0, 1])["label"], "101101")


if __name__ == "__main__":
    unittest.main()

import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from emergenzix_api.state64_v2 import BIT_NAMES, encode_state  # noqa: E402


class State64V2Tests(unittest.TestCase):
    def test_bit_names_and_encoding(self):
        self.assertEqual(BIT_NAMES[4], "close_location")
        self.assertEqual(encode_state([1, 0, 1, 1, 0, 1])["label"], "101101")
        self.assertEqual(encode_state([0, 0, 0, 0, 1, 0])["bits"]["close_location"], 1)


if __name__ == "__main__":
    unittest.main()

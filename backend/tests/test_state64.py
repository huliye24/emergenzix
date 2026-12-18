import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from emergenzix_api.state64 import BIT_NAMES, decode_state, encode_state  # noqa: E402


class State64Tests(unittest.TestCase):
    def test_encode_decode_roundtrip(self):
        s = encode_state([1, 0, 1, 1, 0, 1])
        self.assertEqual(s["label"], "101101")
        self.assertEqual(s["state"], 45)
        self.assertEqual(decode_state(45)["label"], "101101")
        self.assertEqual(len(BIT_NAMES), 6)

    def test_all_64_states_exist(self):
        labels = {encode_state([(v >> (5 - i)) & 1 for i in range(6)])["label"] for v in range(64)}
        self.assertEqual(len(labels), 64)


if __name__ == "__main__":
    unittest.main()

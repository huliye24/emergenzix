import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from emx_kernel.longterm.confirmation import (  # noqa: E402
    TakerFlowConfig, confirmed_candidate, taker_buy_share,
)

H4 = 4 * 3600 * 1000


def bar(share):
    return {"t": 0, "quote_volume": 100.0, "taker_buy_quote": share * 100.0}


class ConfirmationTests(unittest.TestCase):
    def test_buy_share(self):
        self.assertAlmostEqual(taker_buy_share(bar(0.6)), 0.6)

    def test_long_and_short_thresholds(self):
        cand_long = {"signal_ts": H4, "side": "LONG"}
        cand_short = {"signal_ts": H4, "side": "SHORT"}
        self.assertTrue(confirmed_candidate(cand_long, [bar(0.56)]))
        self.assertFalse(confirmed_candidate(cand_long, [bar(0.54)]))
        self.assertTrue(confirmed_candidate(cand_short, [bar(0.44)]))
        self.assertFalse(confirmed_candidate(cand_short, [bar(0.46)]))
        self.assertTrue(confirmed_candidate(cand_long, [bar(0.55)],
                                            TakerFlowConfig(threshold=0.05)))

    def test_missing_volume_not_confirmed(self):
        self.assertFalse(confirmed_candidate({"signal_ts": H4, "side": "LONG"},
                                             [{"t": 0, "quote_volume": 0.0}]))


if __name__ == "__main__":
    unittest.main()

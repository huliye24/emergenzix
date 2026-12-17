import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from emx_kernel.sim_runtime import ensure_paper_config  # noqa: E402


class SimConfigTests(unittest.TestCase):
    def test_valid_paper_config(self):
        ensure_paper_config({"mode": "PAPER", "live_enabled": False,
                             "exchange_orders": False, "withdrawal_enabled": False,
                             "symbol": "BTCUSDT"})

    def test_live_is_rejected(self):
        with self.assertRaises(ValueError):
            ensure_paper_config({"mode": "LIVE", "live_enabled": True,
                                 "exchange_orders": False, "withdrawal_enabled": False,
                                 "symbol": "BTCUSDT"})

    def test_missing_or_enabled_live_flag_is_rejected(self):
        for key, value in (("exchange_orders", True), ("withdrawal_enabled", True)):
            cfg = {"mode": "PAPER", "live_enabled": False,
                   "exchange_orders": False, "withdrawal_enabled": False,
                   "symbol": "BTCUSDT"}
            cfg[key] = value
            with self.assertRaises(ValueError):
                ensure_paper_config(cfg)


if __name__ == "__main__":
    unittest.main()

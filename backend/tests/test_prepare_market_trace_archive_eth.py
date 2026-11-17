import importlib.util
import sys
from pathlib import Path

import pytest
from urllib.error import URLError


ROOT = Path(__file__).resolve().parents[2] / "ops"
sys.path.insert(0, str(ROOT))
SPEC = importlib.util.spec_from_file_location("prepare_market_trace_archive_eth",
                                              ROOT / "prepare_market_trace_archive_eth.py")
MODULE = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(MODULE)


def test_start_labeled_oi_moves_to_period_end():
    row = {"symbol": "ETHUSDT", "create_time": "2026-07-01 00:10:00",
           "sum_open_interest": "200"}
    end = 1782864900000  # 2026-07-01 00:15 UTC
    result = MODULE.oi_period_ends([("hash", [row])], end - MODULE.STEP, end)
    assert result == [{"timestamp": end, "sumOpenInterest": "200.0"}]


def test_archive_conflict_is_rejected():
    row = {"symbol": "ETHUSDT", "create_time": "2026-07-01 00:10:00",
           "sum_open_interest": "200"}
    changed = {**row, "sum_open_interest": "201"}
    end = 1782864900000
    with pytest.raises(ValueError, match="conflicting"):
        MODULE.oi_period_ends([("a", [row]), ("b", [changed])],
                              end - MODULE.STEP, end)


def test_period_end_semantics_does_not_shift_prechange_label():
    row = {"symbol": "ETHUSDT", "create_time": "2026-05-06 00:15:00",
           "sum_open_interest": "200"}
    end = 1778026500000
    result = MODULE.oi_period_ends([("hash", [row])], end - MODULE.STEP, end,
                                   label_semantics="period-end")
    assert result == [{"timestamp": end, "sumOpenInterest": "200.0"}]


def test_archive_read_retries_transient_transport_error(monkeypatch):
    class Response:
        def __enter__(self):
            return self

        def __exit__(self, *_):
            return None

        def read(self):
            return b"verified"

    class Opener:
        calls = 0

        def open(self, *_args, **_kwargs):
            self.calls += 1
            if self.calls == 1:
                raise URLError("temporary TLS failure")
            return Response()

    opener = Opener()
    monkeypatch.setattr(MODULE.time, "sleep", lambda _: None)
    assert MODULE.read_url(opener, "https://example.invalid") == b"verified"
    assert opener.calls == 2

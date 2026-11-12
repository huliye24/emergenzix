import sys
from pathlib import Path

import pytest

sys.path.insert(0, str(Path(__file__).resolve().parents[2] / "ops"))
from run_deep_market_long_cpu_audit import completed_seeds  # noqa: E402


def test_cpu_loop_accepts_only_prefix_of_planned_completed_seeds():
    base = {"protocol": "emergenzix-deep-market-long-campaign-v1",
            "test_accessed": False, "order_permission": False}
    assert completed_seeds({**base, "completed_seeds": []}) == []
    assert completed_seeds({**base, "completed_seeds": [2026111216, 2026111217]}) == [
        2026111216, 2026111217]
    with pytest.raises(ValueError, match="contract"):
        completed_seeds({**base, "completed_seeds": [2026111217]})
    with pytest.raises(ValueError, match="contract"):
        completed_seeds({**base, "completed_seeds": [], "order_permission": True})

from datetime import datetime

from emergenzix_api.fixed_regime_benchmark import (
    EVALUATION_BARS, PROFILES, WARMUP_BARS, generate_fixed_suite,
)


def test_fixed_suite_has_six_deterministic_continuous_3000_bar_markets():
    first, second = generate_fixed_suite(), generate_fixed_suite()
    assert first == second
    assert [item["profile"] for item in first] == list(PROFILES)
    assert len({item["episode_sha256"] for item in first}) == 6
    for episode in first:
        assert len(episode["bars"]) == 3000
        assert episode["warmup_bars"] == WARMUP_BARS
        assert episode["evaluation_bars"] == EVALUATION_BARS
        timestamps = [datetime.fromisoformat(item["timestamp"]) for item in episode["bars"]]
        assert all((right - left).total_seconds() == 4 * 3600 for left, right in zip(timestamps, timestamps[1:]))

from __future__ import annotations

from emergenzix_api.synthetic_market import PROFILES, generate_episode


def test_episode_is_reproducible_and_ohlcv_is_valid():
    first = generate_episode(episode_index=5, seed=12345)
    second = generate_episode(episode_index=5, seed=12345)
    assert first == second
    assert len(first["bars"]) == 246
    assert first["profile"] == PROFILES[5]
    for bar in first["bars"]:
        assert bar["low"] <= min(bar["open"], bar["close"])
        assert bar["high"] >= max(bar["open"], bar["close"])
        assert bar["low"] > 0
        assert bar["volume"] > 0


def test_profile_cycle_covers_extreme_and_disorder_conditions():
    episodes = [generate_episode(episode_index=index, seed=9000 + index) for index in range(len(PROFILES))]
    assert {episode["profile"] for episode in episodes} == set(PROFILES)
    crash = next(episode for episode in episodes if episode["profile"] == "CRASH")
    squeeze = next(episode for episode in episodes if episode["profile"] == "SQUEEZE")
    assert "CRASH" in crash["state_counts"]
    assert "SQUEEZE" in squeeze["state_counts"]

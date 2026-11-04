from __future__ import annotations

import gzip
import json

import pytest

from emergenzix_api.synthetic_benchmark_store import (
    SyntheticBenchmarkError, SyntheticBenchmarkStore,
)
from emergenzix_api.synthetic_market import generate_episode


def _batch(path, count=9):
    with gzip.open(path, "wt", encoding="utf-8", newline="\n") as stream:
        for index in range(count):
            stream.write(json.dumps(generate_episode(
                episode_index=index, seed=8000 + index,
            ), separators=(",", ":")) + "\n")


def test_import_is_idempotent_and_sampling_is_deterministic(tmp_path):
    source = tmp_path / "episodes.jsonl.gz"
    _batch(source)
    store = SyntheticBenchmarkStore(tmp_path / "benchmarks.sqlite3")
    first = store.import_jsonl_gzip(source, batch_id="s1")
    second = store.import_jsonl_gzip(source, batch_id="s1")
    assert first["source_sha256"] == second["source_sha256"]
    assert store.stats()["unique_episodes"] == 9
    sample_a = store.sample(count=4, random_seed=42)
    sample_b = store.sample(count=4, random_seed=42)
    assert sample_a == sample_b
    assert len(set(sample_a["episode_sha256"])) == 4
    assert store.stats()["samples"] == 1


def test_profile_filter_and_immutability(tmp_path):
    source = tmp_path / "episodes.jsonl.gz"
    _batch(source)
    store = SyntheticBenchmarkStore(tmp_path / "benchmarks.sqlite3")
    store.import_jsonl_gzip(source, batch_id="s1")
    sample = store.sample(count=1, random_seed=7, profiles=["CRASH"])
    assert sample["episodes"][0]["profile"] == "CRASH"
    with store._connection() as connection:
        with pytest.raises(Exception, match="immutable"):
            connection.execute("UPDATE synthetic_episodes SET profile='X'")
        with pytest.raises(Exception, match="immutable"):
            connection.execute("DELETE FROM synthetic_samples")


def test_rejects_tampered_episode(tmp_path):
    source = tmp_path / "tampered.jsonl.gz"
    episode = generate_episode(episode_index=0, seed=1)
    episode["bars"][0]["close"] += 1
    with gzip.open(source, "wt", encoding="utf-8") as stream:
        stream.write(json.dumps(episode) + "\n")
    store = SyntheticBenchmarkStore(tmp_path / "benchmarks.sqlite3")
    with pytest.raises(SyntheticBenchmarkError, match="SHA-256"):
        store.import_jsonl_gzip(source, batch_id="bad")

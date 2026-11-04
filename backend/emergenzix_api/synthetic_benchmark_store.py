"""Append-only SQLite library for reusable synthetic market episodes."""

from __future__ import annotations

import gzip
import hashlib
import json
import random
import sqlite3
import zlib
from datetime import datetime, timezone
from pathlib import Path
from typing import Any, Iterable


class SyntheticBenchmarkError(ValueError):
    pass


def _canonical(value: Any) -> bytes:
    return json.dumps(
        value, sort_keys=True, separators=(",", ":"), allow_nan=False,
    ).encode("utf-8")


def _file_sha256(path: Path) -> str:
    digest = hashlib.sha256()
    with path.open("rb") as stream:
        for chunk in iter(lambda: stream.read(1024 * 1024), b""):
            digest.update(chunk)
    return digest.hexdigest()


def _episode_sha256(episode: dict[str, Any]) -> str:
    payload = dict(episode)
    supplied = str(payload.pop("episode_sha256", ""))
    calculated = hashlib.sha256(_canonical(payload)).hexdigest()
    if supplied != calculated:
        raise SyntheticBenchmarkError("episode SHA-256 does not match canonical content")
    return calculated


class SyntheticBenchmarkStore:
    """Store each market once and retrieve deterministic random samples."""

    def __init__(self, database_path: Path) -> None:
        self.database_path = Path(database_path)

    def initialize(self) -> None:
        self.database_path.parent.mkdir(parents=True, exist_ok=True)
        with self._connection() as connection:
            connection.executescript(
                """
                CREATE TABLE IF NOT EXISTS synthetic_batches (
                    batch_id TEXT PRIMARY KEY,
                    source_sha256 TEXT NOT NULL UNIQUE CHECK(length(source_sha256)=64),
                    protocol TEXT NOT NULL,
                    episode_count INTEGER NOT NULL CHECK(episode_count > 0),
                    imported_at TEXT NOT NULL
                );
                CREATE TABLE IF NOT EXISTS synthetic_episodes (
                    episode_sha256 TEXT PRIMARY KEY CHECK(length(episode_sha256)=64),
                    protocol TEXT NOT NULL,
                    seed INTEGER NOT NULL,
                    profile TEXT NOT NULL,
                    warmup_bars INTEGER NOT NULL CHECK(warmup_bars > 0),
                    evaluation_bars INTEGER NOT NULL CHECK(evaluation_bars > 0),
                    bar_count INTEGER NOT NULL CHECK(bar_count > 0),
                    payload_zlib BLOB NOT NULL,
                    registered_at TEXT NOT NULL
                );
                CREATE TABLE IF NOT EXISTS synthetic_batch_episodes (
                    batch_id TEXT NOT NULL REFERENCES synthetic_batches(batch_id),
                    position INTEGER NOT NULL CHECK(position >= 0),
                    episode_sha256 TEXT NOT NULL REFERENCES synthetic_episodes(episode_sha256),
                    PRIMARY KEY(batch_id, position),
                    UNIQUE(batch_id, episode_sha256)
                );
                CREATE INDEX IF NOT EXISTS synthetic_episodes_profile_idx
                    ON synthetic_episodes(profile, episode_sha256);
                CREATE TABLE IF NOT EXISTS synthetic_samples (
                    sample_sha256 TEXT PRIMARY KEY CHECK(length(sample_sha256)=64),
                    random_seed INTEGER NOT NULL,
                    profiles_json TEXT NOT NULL,
                    episode_count INTEGER NOT NULL CHECK(episode_count > 0),
                    episode_sha256_json TEXT NOT NULL,
                    sampled_at TEXT NOT NULL
                );
                CREATE TRIGGER IF NOT EXISTS synthetic_batches_no_update
                BEFORE UPDATE ON synthetic_batches BEGIN
                    SELECT RAISE(ABORT, 'synthetic batches are immutable');
                END;
                CREATE TRIGGER IF NOT EXISTS synthetic_batches_no_delete
                BEFORE DELETE ON synthetic_batches BEGIN
                    SELECT RAISE(ABORT, 'synthetic batches are immutable');
                END;
                CREATE TRIGGER IF NOT EXISTS synthetic_episodes_no_update
                BEFORE UPDATE ON synthetic_episodes BEGIN
                    SELECT RAISE(ABORT, 'synthetic episodes are immutable');
                END;
                CREATE TRIGGER IF NOT EXISTS synthetic_episodes_no_delete
                BEFORE DELETE ON synthetic_episodes BEGIN
                    SELECT RAISE(ABORT, 'synthetic episodes are immutable');
                END;
                CREATE TRIGGER IF NOT EXISTS synthetic_batch_episodes_no_update
                BEFORE UPDATE ON synthetic_batch_episodes BEGIN
                    SELECT RAISE(ABORT, 'synthetic batch membership is immutable');
                END;
                CREATE TRIGGER IF NOT EXISTS synthetic_batch_episodes_no_delete
                BEFORE DELETE ON synthetic_batch_episodes BEGIN
                    SELECT RAISE(ABORT, 'synthetic batch membership is immutable');
                END;
                CREATE TRIGGER IF NOT EXISTS synthetic_samples_no_update
                BEFORE UPDATE ON synthetic_samples BEGIN
                    SELECT RAISE(ABORT, 'synthetic samples are immutable');
                END;
                CREATE TRIGGER IF NOT EXISTS synthetic_samples_no_delete
                BEFORE DELETE ON synthetic_samples BEGIN
                    SELECT RAISE(ABORT, 'synthetic samples are immutable');
                END;
                """
            )

    def _connection(self) -> sqlite3.Connection:
        connection = sqlite3.connect(self.database_path)
        connection.row_factory = sqlite3.Row
        connection.execute("PRAGMA foreign_keys=ON")
        connection.execute("PRAGMA journal_mode=WAL")
        return connection

    def import_jsonl_gzip(self, source: Path, *, batch_id: str) -> dict[str, Any]:
        """Verify and atomically import one immutable gzip JSONL batch."""
        self.initialize()
        if not batch_id or not all(character.isalnum() or character in "-_." for character in batch_id):
            raise SyntheticBenchmarkError("batch_id contains unsafe characters")
        source = Path(source)
        source_sha = _file_sha256(source)
        episodes: list[tuple[str, dict[str, Any], bytes]] = []
        with gzip.open(source, "rt", encoding="utf-8") as stream:
            for line_number, line in enumerate(stream, start=1):
                episode = json.loads(line)
                if not isinstance(episode, dict) or not isinstance(episode.get("bars"), list):
                    raise SyntheticBenchmarkError(f"line {line_number} is not a synthetic episode")
                episode_sha = _episode_sha256(episode)
                canonical = _canonical(episode)
                episodes.append((episode_sha, episode, zlib.compress(canonical, level=9)))
        if not episodes:
            raise SyntheticBenchmarkError("synthetic batch is empty")
        if len({item[0] for item in episodes}) != len(episodes):
            raise SyntheticBenchmarkError("synthetic batch contains duplicate episodes")
        protocols = {str(item[1].get("protocol", "")) for item in episodes}
        if len(protocols) != 1 or not next(iter(protocols)):
            raise SyntheticBenchmarkError("synthetic batch must have one non-empty protocol")
        imported_at = datetime.now(timezone.utc).isoformat()
        with self._connection() as connection:
            existing = connection.execute(
                "SELECT * FROM synthetic_batches WHERE batch_id=?", (batch_id,),
            ).fetchone()
            if existing is not None:
                if existing["source_sha256"] != source_sha or existing["episode_count"] != len(episodes):
                    raise SyntheticBenchmarkError("batch_id already identifies different content")
                return self.get_batch(batch_id)
            connection.execute(
                "INSERT INTO synthetic_batches VALUES (?, ?, ?, ?, ?)",
                (batch_id, source_sha, next(iter(protocols)), len(episodes), imported_at),
            )
            for position, (episode_sha, episode, compressed) in enumerate(episodes):
                existing_episode = connection.execute(
                    "SELECT payload_zlib FROM synthetic_episodes WHERE episode_sha256=?",
                    (episode_sha,),
                ).fetchone()
                if existing_episode is not None:
                    if bytes(existing_episode["payload_zlib"]) != compressed:
                        raise SyntheticBenchmarkError("episode hash collision or content conflict")
                else:
                    connection.execute(
                        """INSERT INTO synthetic_episodes
                           VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)""",
                        (
                            episode_sha, episode["protocol"], int(episode["seed"]),
                            str(episode["profile"]), int(episode["warmup_bars"]),
                            int(episode["evaluation_bars"]), len(episode["bars"]),
                            compressed, imported_at,
                        ),
                    )
                connection.execute(
                    "INSERT INTO synthetic_batch_episodes VALUES (?, ?, ?)",
                    (batch_id, position, episode_sha),
                )
        return self.get_batch(batch_id)

    def get_batch(self, batch_id: str) -> dict[str, Any]:
        self.initialize()
        with self._connection() as connection:
            row = connection.execute(
                "SELECT * FROM synthetic_batches WHERE batch_id=?", (batch_id,),
            ).fetchone()
        if row is None:
            raise SyntheticBenchmarkError("synthetic batch is not registered")
        return dict(row)

    def stats(self) -> dict[str, Any]:
        self.initialize()
        with self._connection() as connection:
            batches = connection.execute("SELECT COUNT(*) FROM synthetic_batches").fetchone()[0]
            episodes = connection.execute("SELECT COUNT(*) FROM synthetic_episodes").fetchone()[0]
            samples = connection.execute("SELECT COUNT(*) FROM synthetic_samples").fetchone()[0]
            rows = connection.execute(
                "SELECT profile, COUNT(*) AS count FROM synthetic_episodes GROUP BY profile ORDER BY profile"
            ).fetchall()
        return {
            "batches": batches, "unique_episodes": episodes, "samples": samples,
            "profiles": {row["profile"]: row["count"] for row in rows},
        }

    def sample(
        self, *, count: int, random_seed: int,
        profiles: Iterable[str] | None = None,
    ) -> dict[str, Any]:
        """Return a reproducible sample without replacement from stored episodes."""
        self.initialize()
        requested_profiles = sorted(set(profiles or []))
        query = "SELECT episode_sha256, payload_zlib FROM synthetic_episodes"
        parameters: list[Any] = []
        if requested_profiles:
            placeholders = ",".join("?" for _ in requested_profiles)
            query += f" WHERE profile IN ({placeholders})"
            parameters.extend(requested_profiles)
        query += " ORDER BY episode_sha256"
        with self._connection() as connection:
            candidates = connection.execute(query, parameters).fetchall()
        if count < 1 or count > len(candidates):
            raise SyntheticBenchmarkError("sample count must be within available candidates")
        selected = random.Random(random_seed).sample(list(candidates), count)
        episodes = [json.loads(zlib.decompress(row["payload_zlib"])) for row in selected]
        episode_ids = [episode["episode_sha256"] for episode in episodes]
        sample_sha = hashlib.sha256(_canonical({
            "random_seed": random_seed, "profiles": requested_profiles,
            "episode_sha256": episode_ids,
        })).hexdigest()
        sampled_at = datetime.now(timezone.utc).isoformat()
        with self._connection() as connection:
            existing = connection.execute(
                "SELECT sampled_at FROM synthetic_samples WHERE sample_sha256=?",
                (sample_sha,),
            ).fetchone()
            if existing is None:
                connection.execute(
                    "INSERT INTO synthetic_samples VALUES (?, ?, ?, ?, ?, ?)",
                    (
                        sample_sha, random_seed,
                        json.dumps(requested_profiles, separators=(",", ":")),
                        count, json.dumps(episode_ids, separators=(",", ":")),
                        sampled_at,
                    ),
                )
            else:
                sampled_at = str(existing["sampled_at"])
        return {
            "random_seed": random_seed, "profiles": requested_profiles,
            "count": count, "sample_sha256": sample_sha, "sampled_at": sampled_at,
            "episode_sha256": episode_ids, "episodes": episodes,
        }

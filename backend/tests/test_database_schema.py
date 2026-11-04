from __future__ import annotations

import json
import sqlite3

import pytest

from emergenzix_api.database import Database


def _insert_gate_result(database: Database) -> None:
    with database.connection() as connection:
        connection.execute(
            """
            INSERT INTO strategies
                (id, name, symbol, strategy_type, fast_window, slow_window,
                 status, created_at, updated_at)
            VALUES ('strategy-1', 'Turtle', 'BTCUSDT', 'turtle_breakout', 10, 20,
                    'candidate', '2026-01-01', '2026-01-01')
            """
        )
        connection.execute(
            """
            INSERT INTO strategy_versions
                (id, strategy_id, version, strategy_type, fast_window,
                 slow_window, parameters_json, parameters_sha256, created_at)
            VALUES ('version-1', 'strategy-1', 1, 'turtle_breakout', 10, 20,
                    '{}', ?, '2026-01-01')
            """,
            ("a" * 64,),
        )
        connection.execute(
            """
            INSERT INTO market_datasets
                (id, content_sha256, source, exchange, symbol, timeframe,
                 start_at, end_at, bars_count, bars_json, created_at)
            VALUES ('dataset-1', ?, 'synthetic', NULL, 'BTCUSDT', '4h',
                    '2026-01-01', '2026-02-01', 120, '[]', '2026-02-01')
            """,
            ("b" * 64,),
        )
        connection.execute(
            """
            INSERT INTO strategy_validations
                (id, strategy_id, strategy_version_id, dataset_id,
                 train_fraction, split_index, initial_cash, fee_bps,
                 slippage_bps, result_json, created_at)
            VALUES ('validation-1', 'strategy-1', 'version-1', 'dataset-1',
                    0.7, 84, 10000, 10, 5, '{}', '2026-02-01')
            """
        )
        connection.execute(
            """
            INSERT INTO strategy_gate_results
                (id, strategy_id, strategy_version_id, validation_id,
                 dataset_id, gate_config_version, gate_config_sha256,
                 inputs_sha256, verdict, fitness, failure_reason, checks_json,
                 metrics_json, evaluated_at)
            SELECT 'gate-1', 'strategy-1', 'version-1', 'validation-1',
                   'dataset-1', version, config_sha256, ?, 'PASS', 0.75,
                   NULL, '[]', '{}', '2026-02-02'
            FROM gate_configs WHERE version = 'gate-v1'
            """,
            ("c" * 64,),
        )


def test_initialize_is_idempotent_and_seeds_gate_v1(tmp_path):
    path = tmp_path / "schema.db"
    database = Database(str(path))
    database.initialize()

    with database.connection() as connection:
        tables = {
            row["name"]
            for row in connection.execute(
                "SELECT name FROM sqlite_master WHERE type = 'table'"
            )
        }
        assert {
            "gate_configs",
            "strategy_gate_results",
            "strategy_briefings",
            "evolution_runs",
            "strategy_neighborhood_runs",
        } <= tables
        columns = {
            row["name"]
            for row in connection.execute("PRAGMA table_info(strategies)")
        }
        assert {
            "origin",
            "generation",
            "parent_strategy_ids_json",
            "genome_json",
            "retired_at",
            "retire_reason",
        } <= columns
        configs = connection.execute(
            "SELECT * FROM gate_configs WHERE version = 'gate-v1'"
        ).fetchall()
        assert len(configs) == 1
        assert len(configs[0]["config_sha256"]) == 64
        assert json.loads(configs[0]["config_json"])["version"] == "gate-v1"


def test_gate_results_are_immutable_and_visible_through_latest_view(tmp_path):
    database = Database(str(tmp_path / "immutable.db"))
    _insert_gate_result(database)

    with database.connection() as connection:
        latest = connection.execute(
            "SELECT id FROM strategy_latest_gate WHERE strategy_id = 'strategy-1'"
        ).fetchone()
        assert latest["id"] == "gate-1"

    with pytest.raises(sqlite3.IntegrityError, match="gate results are immutable"):
        with database.connection() as connection:
            connection.execute(
                "UPDATE strategy_gate_results SET fitness = 0.5 WHERE id = 'gate-1'"
            )

    with pytest.raises(sqlite3.IntegrityError, match="gate results are immutable"):
        with database.connection() as connection:
            connection.execute("DELETE FROM strategy_gate_results WHERE id = 'gate-1'")

from __future__ import annotations

import pytest

from emergenzix_api.database import Database
from emergenzix_api.strategy_gate_api import apply_gate_to_strategy


def _strategy(database: Database, *, status: str = "candidate") -> None:
    with database.connection() as connection:
        connection.execute(
            """
            INSERT INTO strategies
                (id, name, symbol, strategy_type, fast_window, slow_window,
                 status, created_at, updated_at)
            VALUES ('strategy-1', 'Turtle', 'BTCUSDT', 'turtle_breakout',
                    10, 20, ?, '2026-01-01', '2026-01-01')
            """,
            (status,),
        )


def _gate(verdict: str, *, evaluated_at: str = "2026-02-01") -> dict[str, object]:
    return {
        "id": "gate-1",
        "strategy_id": "strategy-1",
        "verdict": verdict,
        "failure_reason": None if verdict == "PASS" else "TEST_FAILURE",
        "evaluated_at": evaluated_at,
    }


@pytest.mark.parametrize(
    ("verdict", "expected_status", "expected_reason"),
    [
        ("PASS", "validated", None),
        ("FAIL", "retired", "TEST_FAILURE"),
        ("INCONCLUSIVE", "candidate", None),
    ],
)
def test_gate_applies_expected_strategy_transition(
    tmp_path, verdict, expected_status, expected_reason
):
    database = Database(str(tmp_path / f"{verdict}.db"))
    _strategy(database)

    with database.connection() as connection:
        apply_gate_to_strategy(connection, _gate(verdict))

    with database.connection() as connection:
        strategy = connection.execute(
            "SELECT * FROM strategies WHERE id = 'strategy-1'"
        ).fetchone()
    assert strategy["status"] == expected_status
    assert strategy["retire_reason"] == expected_reason
    assert (strategy["retired_at"] is not None) is (verdict == "FAIL")


def test_strictly_newer_gate_prevents_stale_status_overwrite(tmp_path):
    database = Database(str(tmp_path / "newer.db"))
    _strategy(database, status="validated")
    with database.connection() as connection:
        connection.execute("PRAGMA foreign_keys = OFF")
        connection.execute(
            """
            INSERT INTO strategy_gate_results
                (id, strategy_id, strategy_version_id, validation_id,
                 dataset_id, gate_config_version, gate_config_sha256,
                 inputs_sha256, verdict, fitness, failure_reason, checks_json,
                 metrics_json, evaluated_at)
            VALUES ('newer', 'strategy-1', 'version', 'validation', 'dataset',
                    'gate-v1', ?, ?, 'PASS', 1.0, NULL, '[]', '{}',
                    '2026-03-01')
            """,
            ("a" * 64, "b" * 64),
        )
        apply_gate_to_strategy(
            connection,
            _gate("FAIL", evaluated_at="2026-02-01"),
        )

    with database.connection() as connection:
        strategy = connection.execute(
            "SELECT status, retire_reason FROM strategies WHERE id = 'strategy-1'"
        ).fetchone()
    assert dict(strategy) == {"status": "validated", "retire_reason": None}


def test_gate_insert_and_status_update_share_one_transaction(client, monkeypatch):
    from emergenzix_api import strategy_gate_api
    from tests.test_strategy_gate_api import _validation

    validation = _validation(client)

    def fail_after_insert(connection, gate):
        raise RuntimeError("injected transition failure")

    monkeypatch.setattr(strategy_gate_api, "apply_gate_to_strategy", fail_after_insert)
    with pytest.raises(RuntimeError, match="injected transition failure"):
        client.post(
            "/api/v1/strategy-gates",
            json={
                "validation_id": validation["id"],
                "gate_config_version": "gate-v1",
            },
        )

    with client.app.state.database.connection() as connection:
        count = connection.execute(
            "SELECT count(*) FROM strategy_gate_results"
        ).fetchone()[0]
    assert count == 0

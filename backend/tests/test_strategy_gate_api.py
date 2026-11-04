from __future__ import annotations

from datetime import datetime, timedelta, timezone


def _bars(count: int) -> list[dict[str, object]]:
    start = datetime(2025, 1, 1, tzinfo=timezone.utc)
    bars = []
    for index in range(count):
        close = 100.0 + (index % 20) * 1.5 - (index % 7)
        bars.append(
            {
                "timestamp": (start + timedelta(hours=4 * index)).isoformat(),
                "open": close,
                "high": close + 1.0,
                "low": close - 1.0,
                "close": close,
                "volume": 100.0,
            }
        )
    return bars


def _validation(client) -> dict[str, object]:
    strategy_response = client.post(
        "/api/v1/strategies",
        json={
            "name": "Gate Turtle",
            "symbol": "BTCUSDT",
            "strategy_type": "turtle_breakout",
            "fast_window": 10,
            "slow_window": 20,
        },
    )
    assert strategy_response.status_code == 201, strategy_response.text
    strategy = strategy_response.json()
    dataset_response = client.post(
        "/api/v1/datasets",
        json={"symbol": "BTCUSDT", "timeframe": "4h", "bars": _bars(260)},
    )
    assert dataset_response.status_code == 201, dataset_response.text
    validation_response = client.post(
        "/api/v1/strategy-validations",
        json={
            "strategy_id": strategy["id"],
            "strategy_version_id": strategy["current_version_id"],
            "dataset_id": dataset_response.json()["id"],
            "train_fraction": 0.5,
            "fee_bps": 10,
            "slippage_bps": 5,
        },
    )
    assert validation_response.status_code == 201, validation_response.text
    return validation_response.json()


def test_gate_recomputes_cost_stress_and_is_idempotent(client):
    validation = _validation(client)
    payload = {
        "validation_id": validation["id"],
        "gate_config_version": "gate-v1",
    }

    first = client.post("/api/v1/strategy-gates", json=payload)
    second = client.post("/api/v1/strategy-gates", json=payload)

    assert first.status_code == 201, first.text
    assert second.status_code == 200, second.text
    assert second.json() == first.json()
    result = first.json()
    assert result["inputs_sha256"] == second.json()["inputs_sha256"]
    assert result["metrics"]["cost_stress_fee_bps"] == 20.0
    assert result["metrics"]["cost_stress"]["bars_count"] == 130
    with client.app.state.database.connection() as connection:
        count = connection.execute(
            "SELECT COUNT(*) FROM strategy_gate_results WHERE validation_id = ?",
            (validation["id"],),
        ).fetchone()[0]
    assert count == 1


def test_gate_rejects_client_supplied_fitness(client):
    validation = _validation(client)

    response = client.post(
        "/api/v1/strategy-gates",
        json={
            "validation_id": validation["id"],
            "gate_config_version": "gate-v1",
            "fitness": 1.0,
        },
    )

    assert response.status_code == 422

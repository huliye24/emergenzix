"""Server-authoritative API for immutable strategy gate evaluations."""

from __future__ import annotations

import hashlib
import json
import sqlite3
import uuid
from typing import Any

from fastapi import APIRouter, HTTPException, Request, Response, status
from pydantic import Field

from .api_common import _now
from .backtesting import run_sma_crossover, run_turtle_breakout
from .database import Database
from .schemas import Bar, StrictModel
from .strategy_gate import evaluate_gate


router = APIRouter()


class StrategyGateCreate(StrictModel):
    validation_id: str = Field(min_length=1, max_length=64)
    gate_config_version: str = Field(min_length=1, max_length=64)


def _canonical_json(value: Any) -> str:
    return json.dumps(value, sort_keys=True, separators=(",", ":"), allow_nan=False)


def _compact_metrics(run: dict[str, Any]) -> dict[str, Any]:
    return {
        "bars_count": run["bars_count"],
        "initial_cash": run["initial_cash"],
        "final_equity": run["final_equity"],
        "total_return_pct": run["total_return_pct"],
        "max_drawdown_pct": run["max_drawdown_pct"],
        "number_of_trades": run["number_of_trades"],
        "win_rate_pct": run["win_rate_pct"],
        "benchmark_return_pct": run["benchmark_return_pct"],
    }


def _gate_result(row: sqlite3.Row) -> dict[str, Any]:
    return {
        "id": row["id"],
        "strategy_id": row["strategy_id"],
        "strategy_version_id": row["strategy_version_id"],
        "validation_id": row["validation_id"],
        "dataset_id": row["dataset_id"],
        "gate_config_version": row["gate_config_version"],
        "gate_config_sha256": row["gate_config_sha256"],
        "inputs_sha256": row["inputs_sha256"],
        "verdict": row["verdict"],
        "fitness": row["fitness"],
        "failure_reason": row["failure_reason"],
        "checks": json.loads(row["checks_json"]),
        "metrics": json.loads(row["metrics_json"]),
        "evaluated_at": row["evaluated_at"],
    }


def _run_cost_stress(
    *,
    version: sqlite3.Row,
    bars: list[Bar],
    split_index: int,
    initial_cash: float,
    fee_bps: float,
    slippage_bps: float,
) -> dict[str, Any]:
    common = {
        "initial_cash": initial_cash,
        "fee_bps": fee_bps,
        "slippage_bps": slippage_bps,
        "evaluation_start_index": split_index,
    }
    if version["strategy_type"] == "turtle_breakout":
        return run_turtle_breakout(
            bars,
            entry_window=int(version["slow_window"]),
            exit_window=int(version["fast_window"]),
            **common,
        )
    if version["strategy_type"] == "sma_crossover":
        return run_sma_crossover(
            bars,
            fast_window=int(version["fast_window"]),
            slow_window=int(version["slow_window"]),
            **common,
        )
    raise ValueError("The selected strategy type is not supported by the gate engine")


def apply_gate_to_strategy(
    connection: sqlite3.Connection, gate: dict[str, Any]
) -> None:
    """Apply a newly inserted gate unless a strictly newer result exists."""

    newer = connection.execute(
        """
        SELECT 1
        FROM strategy_gate_results
        WHERE strategy_id = ? AND evaluated_at > ?
        LIMIT 1
        """,
        (gate["strategy_id"], gate["evaluated_at"]),
    ).fetchone()
    if newer is not None or gate["verdict"] == "INCONCLUSIVE":
        return

    if gate["verdict"] == "PASS":
        connection.execute(
            """
            UPDATE strategies
            SET status = 'validated', retired_at = NULL, retire_reason = NULL,
                updated_at = ?
            WHERE id = ?
            """,
            (gate["evaluated_at"], gate["strategy_id"]),
        )
        return

    if gate["verdict"] == "FAIL":
        connection.execute(
            """
            UPDATE strategies
            SET status = 'retired', retired_at = ?, retire_reason = ?,
                updated_at = ?
            WHERE id = ?
            """,
            (
                gate["evaluated_at"],
                gate["failure_reason"],
                gate["evaluated_at"],
                gate["strategy_id"],
            ),
        )
        return

    raise ValueError(f"Unsupported gate verdict: {gate['verdict']}")


@router.post("/api/v1/strategy-gates", status_code=status.HTTP_201_CREATED)
def create_strategy_gate(
    payload: StrategyGateCreate, request: Request, response: Response
) -> dict[str, Any]:
    db: Database = request.app.state.database
    with db.connection() as connection:
        validation = connection.execute(
            "SELECT * FROM strategy_validations WHERE id = ?",
            (payload.validation_id,),
        ).fetchone()
        config_row = connection.execute(
            "SELECT * FROM gate_configs WHERE version = ?",
            (payload.gate_config_version,),
        ).fetchone()
        if validation is None:
            raise HTTPException(status_code=404, detail="Strategy validation not found")
        if config_row is None:
            raise HTTPException(status_code=404, detail="Gate config not found")
        existing = connection.execute(
            """
            SELECT * FROM strategy_gate_results
            WHERE strategy_version_id = ? AND validation_id = ?
              AND gate_config_version = ?
            """,
            (
                validation["strategy_version_id"],
                validation["id"],
                config_row["version"],
            ),
        ).fetchone()
        if existing is not None:
            response.status_code = status.HTTP_200_OK
            return _gate_result(existing)
        version = connection.execute(
            "SELECT * FROM strategy_versions WHERE id = ?",
            (validation["strategy_version_id"],),
        ).fetchone()
        dataset = connection.execute(
            "SELECT * FROM market_datasets WHERE id = ?",
            (validation["dataset_id"],),
        ).fetchone()

    if version is None or dataset is None:
        raise HTTPException(
            status_code=409,
            detail="Validation provenance is incomplete",
        )

    validation_result = json.loads(validation["result_json"])
    config = json.loads(config_row["config_json"])
    bars = [Bar.model_validate(item) for item in json.loads(dataset["bars_json"])]
    stress_fee_bps = float(validation["fee_bps"]) * float(
        config["checks"]["cost_stress_multiplier"]
    )
    try:
        stress_run = _run_cost_stress(
            version=version,
            bars=bars,
            split_index=int(validation["split_index"]),
            initial_cash=float(validation["initial_cash"]),
            fee_bps=stress_fee_bps,
            slippage_bps=float(validation["slippage_bps"]),
        )
    except ValueError as exc:
        raise HTTPException(status_code=422, detail=str(exc)) from exc

    metrics = {
        "in_sample": validation_result["in_sample"],
        "out_of_sample": validation_result["out_of_sample"],
        "cost_stress": _compact_metrics(stress_run),
        "cost_stress_fee_bps": stress_fee_bps,
    }
    evaluation = evaluate_gate(
        metrics["in_sample"],
        metrics["out_of_sample"],
        metrics["cost_stress"],
        config,
    )
    inputs = {
        "validation_id": validation["id"],
        "strategy_version_id": version["id"],
        "dataset_id": dataset["id"],
        "dataset_sha256": dataset["content_sha256"],
        "gate_config_sha256": config_row["config_sha256"],
        "metrics": metrics,
    }
    inputs_sha256 = hashlib.sha256(_canonical_json(inputs).encode("utf-8")).hexdigest()
    gate_id = str(uuid.uuid4())
    evaluated_at = _now()

    with db.connection() as connection:
        try:
            connection.execute(
                """
                INSERT INTO strategy_gate_results
                    (id, strategy_id, strategy_version_id, validation_id,
                     dataset_id, gate_config_version, gate_config_sha256,
                     inputs_sha256, verdict, fitness, failure_reason,
                     checks_json, metrics_json, evaluated_at)
                VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
                """,
                (
                    gate_id,
                    validation["strategy_id"],
                    version["id"],
                    validation["id"],
                    dataset["id"],
                    config_row["version"],
                    config_row["config_sha256"],
                    inputs_sha256,
                    evaluation["verdict"],
                    evaluation["fitness"],
                    evaluation["failure_reason"],
                    _canonical_json(evaluation["checks"]),
                    _canonical_json(metrics),
                    evaluated_at,
                ),
            )
            apply_gate_to_strategy(
                connection,
                {
                    "id": gate_id,
                    "strategy_id": validation["strategy_id"],
                    "verdict": evaluation["verdict"],
                    "failure_reason": evaluation["failure_reason"],
                    "evaluated_at": evaluated_at,
                },
            )
        except sqlite3.IntegrityError:
            existing = connection.execute(
                """
                SELECT * FROM strategy_gate_results
                WHERE strategy_version_id = ? AND validation_id = ?
                  AND gate_config_version = ?
                """,
                (version["id"], validation["id"], config_row["version"]),
            ).fetchone()
            if existing is None:
                raise
            response.status_code = status.HTTP_200_OK
            return _gate_result(existing)
        row = connection.execute(
            "SELECT * FROM strategy_gate_results WHERE id = ?", (gate_id,)
        ).fetchone()
    return _gate_result(row)

"""Read-only Binance USD-M candles for human-directed PAPER risk plans."""

from __future__ import annotations

from dataclasses import dataclass
from datetime import datetime, timedelta, timezone
from typing import Any

import httpx
from pydantic import ValidationError

from .completed_bar_stop import (
    CompletedBarStopEvidence, plan_with_completed_bar_stop,
)
from .human_direction_plan import HumanDirectionPlan, HumanDirectionRequest, SYMBOLS
from .schemas import Bar


BASE_URL = "https://fapi.binance.com"
FOUR_HOURS_MS = 4 * 60 * 60 * 1000
SOURCE = "BINANCE_USDM_PUBLIC_KLINE"


class PublicFuturesDataError(RuntimeError):
    """Sanitized public-data failure; provider response bodies are never surfaced."""

    def __init__(self, code: str) -> None:
        self.code = code
        super().__init__(code)


@dataclass(frozen=True, slots=True)
class PublicFuturesBars:
    symbol: str
    as_of: datetime
    bars: tuple[Bar, ...]
    source: str = SOURCE


def _utc_now() -> datetime:
    return datetime.now(timezone.utc)


def _timestamp_ms(value: Any) -> int:
    if isinstance(value, bool) or not isinstance(value, int) or value <= 0:
        raise PublicFuturesDataError("INVALID_TIMESTAMP")
    return value


def _fetch(client: httpx.Client, symbol: str) -> PublicFuturesBars:
    try:
        observed_before = _utc_now()
        time_response = client.get(f"{BASE_URL}/fapi/v1/time")
        time_response.raise_for_status()
        server_time = time_response.json()
        if not isinstance(server_time, dict):
            raise PublicFuturesDataError("INVALID_SERVER_TIME")
        as_of_ms = _timestamp_ms(server_time.get("serverTime"))
        as_of = datetime.fromtimestamp(as_of_ms / 1000, tz=timezone.utc)
        if not observed_before - timedelta(seconds=60) <= as_of <= _utc_now() + timedelta(seconds=60):
            raise PublicFuturesDataError("SERVER_CLOCK_SKEW")

        kline_response = client.get(f"{BASE_URL}/fapi/v1/klines", params={
            "symbol": symbol, "interval": "4h", "limit": 32,
        })
        kline_response.raise_for_status()
        rows = kline_response.json()
        if not isinstance(rows, list) or len(rows) < 21 or len(rows) > 32:
            raise PublicFuturesDataError("INVALID_KLINE_COUNT")
        bars: list[Bar] = []
        for row in rows:
            if not isinstance(row, list) or len(row) != 12:
                raise PublicFuturesDataError("INVALID_KLINE_ROW")
            opened = _timestamp_ms(row[0])
            closed = _timestamp_ms(row[6])
            if closed != opened + FOUR_HOURS_MS - 1:
                raise PublicFuturesDataError("INCONSISTENT_KLINE_TIME")
            bars.append(Bar.model_validate({
                "timestamp": datetime.fromtimestamp(opened / 1000, tz=timezone.utc),
                "open": row[1], "high": row[2], "low": row[3],
                "close": row[4], "volume": row[5],
            }))
        return PublicFuturesBars(symbol, as_of, tuple(bars))
    except PublicFuturesDataError:
        raise
    except (httpx.HTTPError, ValueError, TypeError, OverflowError, ValidationError) as exc:
        raise PublicFuturesDataError("REQUEST_OR_PAYLOAD_FAILED") from exc


def fetch_public_futures_bars(
    symbol: str, *, client: httpx.Client | None = None,
) -> PublicFuturesBars:
    """Use only public GET endpoints, with a fixed host and symbol allowlist."""
    if symbol not in SYMBOLS:
        raise PublicFuturesDataError("UNSUPPORTED_SYMBOL")
    if client is not None:
        return _fetch(client, symbol)
    with httpx.Client(timeout=httpx.Timeout(20.0)) as owned:
        return _fetch(owned, symbol)


def plan_from_public_futures(
    risk_request: HumanDirectionRequest, *, client: httpx.Client | None = None,
) -> tuple[CompletedBarStopEvidence, HumanDirectionPlan]:
    """Fail closed on public-data errors; never call an account or order API."""
    if risk_request.protective_stop is not None:
        evidence = CompletedBarStopEvidence(
            "BLOCKED", "EXPLICIT_STOP_MUST_USE_DIRECT_PLANNER",
            risk_request.symbol, risk_request.side, SOURCE,
        )
        return evidence, HumanDirectionPlan(
            "BLOCKED", "STOP_EVIDENCE_EXPLICIT_STOP_MUST_USE_DIRECT_PLANNER",
            risk_request.symbol, risk_request.side,
        )
    try:
        snapshot = fetch_public_futures_bars(risk_request.symbol, client=client)
    except PublicFuturesDataError as exc:
        evidence = CompletedBarStopEvidence(
            "BLOCKED", exc.code, risk_request.symbol, risk_request.side, SOURCE,
        )
        plan = HumanDirectionPlan(
            "BLOCKED", f"PUBLIC_FUTURES_{exc.code}",
            risk_request.symbol, risk_request.side,
        )
        return evidence, plan
    return plan_with_completed_bar_stop(
        risk_request, bars=snapshot.bars, as_of=snapshot.as_of,
        source=snapshot.source,
    )

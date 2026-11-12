from datetime import datetime, timedelta, timezone

import httpx
import pytest

from emergenzix_api.human_direction_plan import HumanDirectionRequest
from emergenzix_api.public_futures_plan import (
    PublicFuturesDataError, fetch_public_futures_bars, plan_from_public_futures,
)
from emergenzix_api import public_futures_plan


START = datetime(2026, 11, 1, tzinfo=timezone.utc)
AS_OF = START + timedelta(hours=85)


@pytest.fixture(autouse=True)
def fixed_clock(monkeypatch):
    monkeypatch.setattr(public_futures_plan, "_utc_now", lambda: AS_OF)


def ms(value):
    return int(value.timestamp() * 1000)


def rows():
    result = []
    for index in range(22):
        opened = ms(START + timedelta(hours=4 * index))
        high = "500" if index == 21 else "102"
        result.append([opened, "100", high, "98", "100", "10",
            opened + 4 * 60 * 60 * 1000 - 1, "1000", 1, "0", "0", "0"])
    return result


def client_for(*, candles=None, server_time=None, fail=False):
    calls = []

    def respond(request):
        calls.append((request.method, request.url.path, dict(request.url.params),
                      request.headers.get("x-mbx-apikey")))
        if fail:
            raise httpx.ConnectError("provider details must not be exposed")
        if request.url.path == "/fapi/v1/time":
            return httpx.Response(200, json={"serverTime": server_time or ms(AS_OF)})
        if request.url.path == "/fapi/v1/klines":
            return httpx.Response(200, json=rows() if candles is None else candles)
        raise AssertionError("account or order endpoint was requested")

    return httpx.Client(transport=httpx.MockTransport(respond)), calls


def risk_request():
    return HumanDirectionRequest("ETHUSDT", "SHORT", 300, 3, 15, 100,
        None, 110, "CROSS", 4, 10)


def test_read_only_provider_time_and_klines_feed_a_paper_plan():
    client, calls = client_for()
    with client:
        evidence, plan = plan_from_public_futures(risk_request(), client=client)
    assert evidence.status == "CANDIDATE"
    assert evidence.stop == pytest.approx(108)
    assert plan.status == "PAPER_REVIEW_ONLY"
    assert plan.protective_stop == pytest.approx(108)
    assert plan.order_permission is False
    assert [item[1] for item in calls] == ["/fapi/v1/time", "/fapi/v1/klines"]
    assert calls[1][2] == {"symbol": "ETHUSDT", "interval": "4h", "limit": "32"}
    assert all(method == "GET" and api_key is None for method, _, _, api_key in calls)


def test_provider_failure_blocks_without_exposing_response():
    client, _ = client_for(fail=True)
    with client:
        evidence, plan = plan_from_public_futures(risk_request(), client=client)
    assert evidence.status == plan.status == "BLOCKED"
    assert plan.reason == "PUBLIC_FUTURES_REQUEST_OR_PAYLOAD_FAILED"
    assert "provider details" not in plan.reason
    assert plan.planned_notional == 0 and plan.order_permission is False


@pytest.mark.parametrize("mutation", [
    lambda data: data.__setitem__(0, [*data[0][:6], data[0][6] + 1, *data[0][7:]]),
    lambda data: data[0].__setitem__(2, "90"),
    lambda data: data.__setitem__(0, data[1]),
])
def test_inconsistent_or_malformed_klines_block(mutation):
    data = rows()
    mutation(data)
    client, _ = client_for(candles=data)
    with client:
        evidence, plan = plan_from_public_futures(risk_request(), client=client)
    assert evidence.status == plan.status == "BLOCKED"
    assert plan.order_permission is False


def test_unsupported_symbol_makes_no_request():
    client, calls = client_for()
    with client, pytest.raises(PublicFuturesDataError, match="UNSUPPORTED_SYMBOL"):
        fetch_public_futures_bars("DOGEUSDT", client=client)
    assert calls == []


def test_explicit_stop_uses_direct_planner_without_market_request():
    client, calls = client_for()
    with client:
        evidence, plan = plan_from_public_futures(
            HumanDirectionRequest("ETHUSDT", "SHORT", 300, 3, 15, 100,
                105, 110, "CROSS", 4, 10), client=client)
    assert evidence.status == plan.status == "BLOCKED"
    assert calls == []


def test_stale_server_time_blocks_even_if_candles_are_valid():
    client, _ = client_for(server_time=ms(AS_OF + timedelta(hours=20)))
    with client:
        evidence, plan = plan_from_public_futures(risk_request(), client=client)
    assert evidence.reason == "SERVER_CLOCK_SKEW"
    assert plan.status == "BLOCKED"


def test_old_candles_block_with_a_current_server_clock():
    old = rows()
    for row in old:
        row[0] -= 20 * 60 * 60 * 1000
        row[6] -= 20 * 60 * 60 * 1000
    client, _ = client_for(candles=old)
    with client:
        evidence, plan = plan_from_public_futures(risk_request(), client=client)
    assert evidence.reason == "STALE_COMPLETED_BARS"
    assert plan.status == "BLOCKED"

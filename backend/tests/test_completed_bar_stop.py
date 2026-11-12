from datetime import datetime, timedelta, timezone

import pytest

from emergenzix_api.completed_bar_stop import (
    CompletedBarStopRequest, derive_completed_bar_stop,
    plan_with_completed_bar_stop,
)
from emergenzix_api.human_direction_plan import HumanDirectionRequest
from emergenzix_api.schemas import Bar


START = datetime(2026, 11, 1, tzinfo=timezone.utc)
AS_OF = START + timedelta(hours=85)


def bars(count=22):
    return [Bar(timestamp=START + timedelta(hours=4 * index),
        open=100, high=102, low=98, close=100, volume=10)
        for index in range(count)]


def stop_request(side="SHORT", **changes):
    values = dict(symbol="ETHUSDT", side=side, entry_price=100.0,
        as_of=AS_OF, source="BINANCE_USDM_PUBLIC_KLINE", bars=bars())
    values.update(changes)
    return CompletedBarStopRequest(**values)


def risk_request(side="SHORT", **changes):
    values = dict(symbol="ETHUSDT", side=side, account_equity=300,
        margin_allocation=3, leverage=15, entry_price=100,
        protective_stop=None, liquidation_price=110 if side == "SHORT" else 90,
        margin_mode="ISOLATED", fee_bps=4, slippage_bps=10)
    values.update(changes)
    return HumanDirectionRequest(**values)


def test_long_and_short_stop_candidates_mirror_and_ignore_forming_bar():
    data = bars()
    data[-1] = data[-1].model_copy(update={"high": 500, "low": 1})
    short = derive_completed_bar_stop(stop_request(bars=data))
    long = derive_completed_bar_stop(stop_request("LONG", bars=data))
    assert short.status == long.status == "CANDIDATE"
    assert short.stop == pytest.approx(108)
    assert long.stop == pytest.approx(92)
    assert short.atr_14 == long.atr_14 == pytest.approx(4)
    assert short.completed_bars_used == long.completed_bars_used == 21
    assert short.last_completed_at == (START + timedelta(hours=84)).isoformat()
    assert short.evidence_sha256 == derive_completed_bar_stop(stop_request()).evidence_sha256
    assert not short.order_permission and not long.order_permission


def test_stop_uses_wider_structure_level_when_atr_stop_is_inside_range():
    data = bars()
    data[-2] = data[-2].model_copy(update={"high": 120})
    result = derive_completed_bar_stop(stop_request(bars=data))
    assert result.status == "CANDIDATE"
    assert result.stop > result.structure_high_20
    assert result.stop > 108


@pytest.mark.parametrize("changes,reason", [
    ({"source": "SPOT"}, "UNSUPPORTED_CANDLE_SOURCE"),
    ({"as_of": AS_OF.replace(tzinfo=None)}, "AWARE_AS_OF_REQUIRED"),
    ({"bars": bars()[:20]}, "INSUFFICIENT_COMPLETED_BARS"),
    ({"bars": [bars()[1], bars()[0], *bars()[2:]]}, "UNORDERED_OR_DUPLICATE_BARS"),
    ({"as_of": AS_OF + timedelta(hours=20)}, "STALE_COMPLETED_BARS"),
])
def test_bad_or_stale_evidence_is_blocked(changes, reason):
    result = derive_completed_bar_stop(stop_request(**changes))
    assert result.status == "BLOCKED"
    assert result.reason == reason
    assert result.stop is None


def test_missing_completed_candle_blocks_stop():
    data = bars(23)
    data.pop(10)
    result = derive_completed_bar_stop(stop_request(
        bars=data, as_of=AS_OF + timedelta(hours=4)))
    assert result.status == "BLOCKED"
    assert result.reason == "CANDLE_GAP"


def test_off_grid_candles_block_stop():
    data = [bar.model_copy(update={"timestamp": bar.timestamp + timedelta(minutes=1)})
            for bar in bars()]
    result = derive_completed_bar_stop(stop_request(bars=data))
    assert result.status == "BLOCKED"
    assert result.reason == "OFF_GRID_CANDLES"


def test_risk_planner_accepts_candidate_but_still_blocks_liquidation_conflict():
    evidence, plan = plan_with_completed_bar_stop(
        risk_request(), bars=bars(), as_of=AS_OF,
        source="BINANCE_USDM_PUBLIC_KLINE")
    assert evidence.stop == 108
    assert plan.status == "PAPER_REVIEW_ONLY"
    assert plan.protective_stop == 108
    assert plan.order_permission is False

    _, blocked = plan_with_completed_bar_stop(
        risk_request(liquidation_price=106), bars=bars(), as_of=AS_OF,
        source="BINANCE_USDM_PUBLIC_KLINE")
    assert blocked.status == "BLOCKED"
    assert blocked.reason == "STOP_NOT_BEFORE_LIQUIDATION"


def test_missing_stop_evidence_never_falls_back_to_explicit_or_old_stop():
    evidence, plan = plan_with_completed_bar_stop(
        risk_request(), bars=bars()[:10], as_of=AS_OF,
        source="BINANCE_USDM_PUBLIC_KLINE")
    assert evidence.status == plan.status == "BLOCKED"
    assert plan.protective_stop is None
    assert plan.planned_notional == 0
    assert plan.order_permission is False

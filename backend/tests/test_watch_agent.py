from __future__ import annotations

from datetime import datetime, timedelta, timezone
from pathlib import Path

import pytest

from emergenzix_api.schemas import Bar
from emergenzix_api.watch_agent import WatchEvent, WatchState, evaluate_market_payload, run_once, should_notify_selective


def _payload(closes: list[float], now: datetime) -> dict[str, object]:
    start = now - timedelta(hours=4 * len(closes))
    bars = [{"timestamp": (start + timedelta(hours=4 * i)).isoformat(), "open": close, "high": close + 1, "low": close - 1, "close": close, "volume": 1_000} for i, close in enumerate(closes)]
    return {"exchange": "binance", "symbol": "BTC/USDT", "timeframe": "4h", "bars": bars}


def test_first_snapshot_emits_once_and_discards_forming_bar() -> None:
    now = datetime(2026, 10, 24, 4, tzinfo=timezone.utc)
    payload = _payload([100 + (index % 3) for index in range(31)], now)
    first_state, first_events = evaluate_market_payload(payload, WatchState(), lookback=20, now=now)
    assert [event.event_type for event in first_events] == ["initial_snapshot"]
    assert first_state.last_completed_at == payload["bars"][-2]["timestamp"]
    second_state, second_events = evaluate_market_payload(payload, first_state, lookback=20, now=now)
    assert second_state == first_state
    assert second_events == []


def test_new_confirmed_breakdown_emits_transition_and_trigger() -> None:
    now = datetime(2026, 10, 24, 4, tzinfo=timezone.utc)
    payload = _payload([100 + (i % 3) for i in range(27)] + [98, 96, 94, 93], now)
    _, events = evaluate_market_payload(payload, WatchState(scenario="range", last_completed_at="earlier"), lookback=20, now=now)
    assert [event.event_type for event in events] == ["scenario_changed", "trade_trigger"]
    assert events[0].details["scenario"] == "continuation_down"


def test_stale_data_blocks_analysis_and_deduplicates_warning() -> None:
    now = datetime(2026, 10, 24, 4, tzinfo=timezone.utc)
    payload = _payload([100.0] * 31, now - timedelta(days=3))
    state, events = evaluate_market_payload(payload, WatchState(), lookback=20, now=now)
    assert [event.event_type for event in events] == ["risk_alert"]
    _, repeated = evaluate_market_payload(payload, state, lookback=20, now=now)
    assert repeated == []


def test_fresh_data_emits_recovery_after_stale_warning() -> None:
    now = datetime(2026, 10, 24, 4, tzinfo=timezone.utc)
    stale_payload = _payload([100.0] * 31, now - timedelta(days=3))
    stale_state, stale_events = evaluate_market_payload(
        stale_payload, WatchState(), lookback=20, now=now
    )
    assert [event.event_type for event in stale_events] == ["risk_alert"]

    fresh_payload = _payload([100 + (index % 3) for index in range(31)], now)
    _, recovered_events = evaluate_market_payload(
        fresh_payload, stale_state, lookback=20, now=now
    )
    assert recovered_events[0].event_type == "risk_recovered"
    assert recovered_events[0].details["condition"] == "market_data_stale"
    assert recovered_events[0].details["alert_key"].endswith(":recovered")


def test_run_once_persists_and_suppresses_duplicate_events(tmp_path: Path) -> None:
    now = datetime(2026, 10, 24, 4, tzinfo=timezone.utc)
    payload = _payload([100 + (i % 3) for i in range(31)], now)
    def fetcher(**_kwargs):
        return payload
    state_path = tmp_path / "watch.json"
    assert run_once(exchange="binance", symbol="BTCUSDT", timeframe="4h", limit=200, lookback=20, state_path=state_path, fetcher=fetcher, now=now)
    assert state_path.exists()
    assert run_once(exchange="binance", symbol="BTCUSDT", timeframe="4h", limit=200, lookback=20, state_path=state_path, fetcher=fetcher, now=now) == []


@pytest.mark.parametrize("direction,closes", [
    ("reversal_up", [100.0] * 21 + [104.0, 105.0]),
    ("continuation_down", [100.0] * 21 + [96.0, 95.0]),
])
def test_selective_telegram_requires_new_two_close_breakout(direction, closes) -> None:
    now = datetime(2026, 10, 24, 4, tzinfo=timezone.utc)
    bars = [Bar.model_validate(bar) for bar in _payload(closes + [100.0], now)["bars"][:-1]]
    event = WatchEvent(
        "trade_trigger", "warning", now.isoformat(), "binance", "BTC/USDT", "4h",
        "paper review", {"scenario": direction, "bar_timestamp": bars[-1].timestamp.isoformat(), "key_levels": {"atr": 1.0}},
    )
    assert should_notify_selective(event, bars, lookback=20)
    sustained = [*bars[1:], bars[-1].model_copy(update={"timestamp": bars[-1].timestamp + timedelta(hours=4)})]
    repeated = event.__class__(**{**event.__dict__, "details": {**event.details, "bar_timestamp": sustained[-1].timestamp.isoformat()}})
    assert not should_notify_selective(repeated, sustained, lookback=20)
    assert not should_notify_selective(event, bars[:-1] + [bars[-1].model_copy(update={"close": 100.0})], lookback=20)
    assert not should_notify_selective(event, bars, lookback=25)
    assert not should_notify_selective(event.__class__(**{**event.__dict__, "event_type": "scenario_changed"}), bars, lookback=20)
    assert should_notify_selective(event.__class__(**{**event.__dict__, "event_type": "risk_alert"}), bars, lookback=20)


def test_selective_telegram_rejects_false_breakdown_and_stale_identity() -> None:
    now = datetime(2026, 10, 24, 4, tzinfo=timezone.utc)
    bars = [Bar.model_validate(bar) for bar in _payload([100.0] * 21 + [96.0, 105.0, 100.0], now)["bars"][:-1]]
    details = {"scenario": "false_breakdown", "bar_timestamp": bars[-1].timestamp.isoformat(), "key_levels": {"atr": 1.0}}
    event = WatchEvent("trade_trigger", "warning", now.isoformat(), "binance", "BTC/USDT", "4h", "paper review", details)
    assert not should_notify_selective(event, bars, lookback=20)
    assert not should_notify_selective(event.__class__(**{**event.__dict__, "details": {**details, "bar_timestamp": "old"}}), bars, lookback=20)


def test_selective_main_delivers_only_confirmed_trigger_and_safety_alert(tmp_path, monkeypatch) -> None:
    from emergenzix_api import notifications, watch_agent

    sent = []

    class Notifier:
        def __init__(self, **_kwargs):
            pass

        def send(self, event, image=None):
            sent.append(event.event_type)

    now = datetime(2026, 10, 24, 4, tzinfo=timezone.utc)
    bars = [Bar.model_validate(bar) for bar in _payload([100.0] * 21 + [104.0, 105.0, 100.0], now)["bars"][:-1]]
    details = {"scenario": "reversal_up", "bar_timestamp": bars[-1].timestamp.isoformat(), "key_levels": {"atr": 1.0}}

    def cycle(**kwargs):
        for kind in ("initial_snapshot", "scenario_changed", "trade_trigger", "risk_alert"):
            kwargs["observer"](WatchEvent(kind, "warning", now.isoformat(), "binance", "BTC/USDT", "4h", kind, details), bars)

    monkeypatch.setattr(watch_agent, "_arguments", lambda _argv=None: _main_args(tmp_path))
    monkeypatch.setattr(watch_agent, "run_once", cycle)
    monkeypatch.setattr(notifications, "TelegramNotifier", Notifier)
    monkeypatch.setenv("EMERGENZIX_TELEGRAM_REQUIRED", "true")
    monkeypatch.setenv("EMERGENZIX_WATCH_SELECTIVE_TELEGRAM", "true")
    monkeypatch.setenv("EMERGENZIX_TELEGRAM_BOT_TOKEN", "test-token")
    monkeypatch.setenv("EMERGENZIX_TELEGRAM_CHAT_ID", "-12345")
    monkeypatch.setenv("EMERGENZIX_NOTIFICATION_DB_PATH", str(tmp_path / "outbox.sqlite3"))

    assert watch_agent.main([]) == 0
    assert sent == ["watcher_startup", "trade_trigger", "risk_alert"]


def _main_args(tmp_path: Path, *, once: bool = True):
    from types import SimpleNamespace

    return SimpleNamespace(
        interval=300,
        exchange="binance",
        symbol="BTCUSDT",
        timeframe="4h",
        limit=200,
        lookback=20,
        state_path=tmp_path / "watch.json",
        notification_backlog_threshold=20,
        operational_alert_state_path=tmp_path / "operational-alert-state.json",
        once=once,
    )


def test_telegram_required_fails_closed_when_credentials_are_missing(
    tmp_path: Path, monkeypatch, capsys
) -> None:
    from emergenzix_api import watch_agent

    monkeypatch.setattr(watch_agent, "_arguments", lambda _argv=None: _main_args(tmp_path))
    monkeypatch.setenv("EMERGENZIX_TELEGRAM_REQUIRED", "true")
    monkeypatch.setenv(
        "EMERGENZIX_NOTIFICATION_DB_PATH",
        str(tmp_path / "notification-outbox.sqlite3"),
    )
    monkeypatch.delenv("EMERGENZIX_TELEGRAM_BOT_TOKEN", raising=False)
    monkeypatch.delenv("EMERGENZIX_TELEGRAM_CHAT_ID", raising=False)
    monkeypatch.setattr(watch_agent, "run_once", lambda **_kwargs: pytest.fail("watcher must not run"))

    assert watch_agent.main([]) == 2
    output = capsys.readouterr().out
    assert "MissingTelegramConfiguration" in output
    assert "watcher will not start" in output


def test_telegram_startup_delivery_failure_blocks_watcher(
    tmp_path: Path, monkeypatch, capsys
) -> None:
    from emergenzix_api import notifications, watch_agent

    class FailingNotifier:
        def __init__(self, **_kwargs):
            pass

        def send(self, _event, image=None):
            raise notifications.NotificationError("Telegram delivery failed")

    monkeypatch.setattr(watch_agent, "_arguments", lambda _argv=None: _main_args(tmp_path))
    monkeypatch.setattr(notifications, "TelegramNotifier", FailingNotifier)
    monkeypatch.setenv("EMERGENZIX_TELEGRAM_REQUIRED", "true")
    monkeypatch.setenv(
        "EMERGENZIX_NOTIFICATION_DB_PATH",
        str(tmp_path / "notification-outbox.sqlite3"),
    )
    monkeypatch.setenv("EMERGENZIX_TELEGRAM_BOT_TOKEN", "secret-token")
    monkeypatch.setenv("EMERGENZIX_TELEGRAM_CHAT_ID", "12345")
    monkeypatch.setattr(watch_agent, "run_once", lambda **_kwargs: pytest.fail("watcher must not run"))

    assert watch_agent.main([]) == 2
    output = capsys.readouterr().out
    assert "Telegram startup delivery check failed" in output
    assert "NotificationError" in output
    assert "secret-token" not in output


def test_telegram_startup_success_sends_paper_only_message(
    tmp_path: Path, monkeypatch
) -> None:
    from emergenzix_api import notifications, watch_agent

    sent = []

    class SuccessfulNotifier:
        def __init__(self, **_kwargs):
            pass

        def send(self, event, image=None):
            sent.append(event)

    monkeypatch.setattr(watch_agent, "_arguments", lambda _argv=None: _main_args(tmp_path))
    monkeypatch.setattr(notifications, "TelegramNotifier", SuccessfulNotifier)
    monkeypatch.setenv("EMERGENZIX_TELEGRAM_REQUIRED", "true")
    monkeypatch.setenv(
        "EMERGENZIX_NOTIFICATION_DB_PATH",
        str(tmp_path / "notification-outbox.sqlite3"),
    )
    monkeypatch.setenv("EMERGENZIX_TELEGRAM_BOT_TOKEN", "secret-token")
    monkeypatch.setenv("EMERGENZIX_TELEGRAM_CHAT_ID", "12345")
    monkeypatch.setattr(watch_agent, "run_once", lambda **_kwargs: [])

    assert watch_agent.main([]) == 0
    assert len(sent) == 1
    assert sent[0].event_type == "watcher_startup"
    assert sent[0].details["live_trading_enabled"] is False


def test_run_once_does_not_advance_state_when_event_persistence_fails(
    tmp_path: Path
) -> None:
    now = datetime(2026, 10, 24, 4, tzinfo=timezone.utc)
    payload = _payload([100 + (i % 3) for i in range(31)], now)
    state_path = tmp_path / "watch.json"

    def fetcher(**_kwargs):
        return payload

    def failing_observer(_event, _bars):
        raise RuntimeError("outbox unavailable")

    with pytest.raises(RuntimeError, match="outbox unavailable"):
        run_once(
            exchange="binance",
            symbol="BTCUSDT",
            timeframe="4h",
            limit=200,
            lookback=20,
            state_path=state_path,
            fetcher=fetcher,
            now=now,
            observer=failing_observer,
        )

    assert not state_path.exists()



def test_watch_cycle_failure_queues_one_alert_and_returns_failure_in_once_mode(
    tmp_path: Path, monkeypatch
) -> None:
    from emergenzix_api import notifications, watch_agent

    sent = []

    class SuccessfulNotifier:
        def __init__(self, **_kwargs):
            pass

        def send(self, event, image=None):
            sent.append(event)

    def failing_cycle(**_kwargs):
        raise RuntimeError("provider details must not be exposed")

    monkeypatch.setattr(watch_agent, "_arguments", lambda _argv=None: _main_args(tmp_path))
    monkeypatch.setattr(notifications, "TelegramNotifier", SuccessfulNotifier)
    monkeypatch.setenv("EMERGENZIX_TELEGRAM_REQUIRED", "true")
    monkeypatch.setenv(
        "EMERGENZIX_NOTIFICATION_DB_PATH",
        str(tmp_path / "notification-outbox.sqlite3"),
    )
    monkeypatch.setenv("EMERGENZIX_TELEGRAM_BOT_TOKEN", "secret-token")
    monkeypatch.setenv("EMERGENZIX_TELEGRAM_CHAT_ID", "12345")
    monkeypatch.setattr(watch_agent, "run_once", failing_cycle)

    assert watch_agent.main([]) == 1
    assert [event.event_type for event in sent] == [
        "watcher_startup",
        "operational_alert",
    ]
    assert sent[1].details["condition"] == "watch_cycle_failure"
    assert sent[1].details["error_type"] == "RuntimeError"
    assert "provider details" not in sent[1].message

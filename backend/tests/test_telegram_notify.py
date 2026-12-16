"""Tests for Telegram notifications (alerts, digests, fail-closed)."""

from __future__ import annotations

import json
from datetime import UTC, datetime
from pathlib import Path

import pytest

from emergenzix_api import telegram_notify as tg

NOW = datetime(2026, 12, 16, 0, 30, tzinfo=UTC)


def test_load_config_requires_token_and_chat(tmp_path: Path) -> None:
    with pytest.raises(FileNotFoundError):
        tg.load_config(tmp_path)
    secrets = tmp_path / "secrets"
    secrets.mkdir()
    (secrets / "telegram_bot_token").write_text("123:abc", encoding="utf-8")
    (secrets / "telegram_chat_id").write_text("999", encoding="utf-8")
    token, chat = tg.load_config(tmp_path)
    assert token == "123:abc" and chat == "999"
    (secrets / "telegram_bot_token").write_text("  \n", encoding="utf-8")
    with pytest.raises(ValueError):
        tg.load_config(tmp_path)


def test_send_text_not_configured_and_dry_run(tmp_path: Path) -> None:
    result = tg.send_text("hello", root=tmp_path)
    assert result["sent"] is False and result["reason"].startswith("not_configured")
    secrets = tmp_path / "secrets"
    secrets.mkdir()
    (secrets / "telegram_bot_token").write_text("t", encoding="utf-8")
    (secrets / "telegram_chat_id").write_text("1", encoding="utf-8")
    dry = tg.send_text("hello", root=tmp_path, dry_run=True)
    assert dry["sent"] is False and dry["reason"] == "dry_run" and dry["text"] == "hello"


def _brain(stance="hold", action="move_stop", ok=True):
    return {
        "ok": ok, "error": "bad json",
        "brain": {
            "regime": "down", "summary": "空头结构", "user_notes_check": "确认",
            "risks": ["杠杆高"],
            "symbols": {"BTCUSDT": {
                "stance": stance, "confidence": 0.6, "stop_suggestion": 46255.0,
                "actions": [{"action": action, "trigger": 46255.0, "reason": "r"}],
            }},
        },
    }


def test_brain_alert_sends_on_change_only_and_on_error() -> None:
    state: dict = {}
    first = tg.compose_brain_alert(_brain(), state, NOW)
    assert first and any("BTCUSDT" in message for message in first)
    assert any("move_stop" in message for message in first)
    assert tg.compose_brain_alert(_brain(), state, NOW) is None
    changed = tg.compose_brain_alert(_brain(stance="reduce_or_exit"), state, NOW)
    assert changed and any("reduce_or_exit" in message for message in changed)
    error = tg.compose_brain_alert({"ok": False, "error": "bad json"}, state, NOW)
    assert error and any("失败" in message for message in error)
    assert tg.compose_brain_alert({"ok": False, "error": "bad json"}, state, NOW) is None


def test_executor_alert_only_for_executed_and_dedupes() -> None:
    state: dict = {}
    action = {"at": "t1", "results": {
        "BTCUSDT": {"executed": True, "action": "move_stop", "old_trigger": 46703.0,
                    "new_trigger": 46255.0, "new_algo_id": "42", "result": "executed"},
        "ETHUSDT": {"executed": False, "result": "skip", "reason": "not_tighter"},
    }}
    messages = tg.compose_executor_alert(action, state, NOW)
    joined = "\n".join(messages or [])
    assert messages is not None and "46,703.00" in joined and "46,255.00" in joined
    assert len(messages) == 2  # header + one message per executed symbol
    assert tg.compose_executor_alert(action, state, NOW) is None
    skipped = {"at": "t2", "results": {"BTCUSDT": {"executed": False, "result": "skip"}}}
    assert tg.compose_executor_alert(skipped, state, NOW) is None


def test_daily_digest_contains_positions_brain_notes_and_pending() -> None:
    monitor = {
        "account": {"wallet": 63.7, "available": 34.4, "gross_leverage": 4.65},
        "positions": {"BTCUSDT": {"side": "short", "qty": 0.002, "entry": 44925.2,
                                  "stance": "hold", "proposed_stop": 46255.0,
                                  "ledger": {"coverage": 1.0}}},
        "symbols": {"BTCUSDT": {"trace": {"regime": "down", "flow_score": -0.27,
                                          "flow_score_72h": -0.25},
                                "intel": {"score": 0.12}}},
    }
    digest = tg.compose_daily_digest(
        monitor, _brain(stance="reduce_or_exit", action="reduce"), None,
        {"last_trigger": 46255.0, "last_move_action": "move_stop",
         "last_move_at": "2026-12-16T00:10:00+00:00"},
        {"date": "2026-12-16", "text": "看空"}, NOW,
    )
    joined = "\n".join(digest)
    assert len(digest) >= 2  # per-symbol messages + footer; no account overview
    assert any("<b>BTCUSDT</b>" in message for message in digest)
    assert "风控与交接" in joined
    assert "钱包" not in joined and "毛杠杆" not in joined and "gross_leverage" not in joined
    assert "flow24 -0.27" in joined
    assert "GPU：" in joined and "需经理决定" in joined
    assert "2026-12-16" in joined and "46,255.00" in joined


def test_run_executor_mode_writes_state_and_skips_without_config(tmp_path: Path) -> None:
    base = tmp_path / "data" / "ai-monitor"
    (base / "latest").mkdir(parents=True)
    (base / "latest" / "trailing-action.json").write_text(json.dumps({
        "at": "t1", "results": {"BTCUSDT": {"executed": True, "action": "move_stop",
                                            "old_trigger": 1, "new_trigger": 2,
                                            "new_algo_id": "x", "result": "executed"}},
    }), encoding="utf-8")
    result = tg.run("executor", root=tmp_path, now=NOW)
    assert result["sent"] is False and result["reason"].startswith("not_configured")
    state = json.loads((base / "telegram-state.json").read_text(encoding="utf-8"))
    assert "last_executor_signature" in state

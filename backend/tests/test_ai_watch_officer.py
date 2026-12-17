"""Tests for the GPU brain watch officer (advisory layer)."""

from __future__ import annotations

import json
from datetime import UTC, datetime
from pathlib import Path

import pytest

from emergenzix_api import ai_watch_officer as wo

NOW = datetime(2026, 12, 16, 0, 15, tzinfo=UTC)


def _report():
    return {
        "generated_at": NOW.isoformat(),
        "account": {"wallet": 63.7, "available": 32.0, "gross_notional": 296.2,
                    "gross_leverage": 4.65},
        "symbols": {
            "BTCUSDT": {
                "intel": {"score": -0.006, "count": 18, "direction": 0,
                          "items": [{"title": "BTC news", "source": "coindesk_rss",
                                     "direction": 1, "published_at": "2026-12-15T20:00:00+00:00"}]},
                "structural": {"score": 0.234, "pending": []},
                "trace": {"flow_score": -0.273, "flow_score_72h": -0.253,
                          "momentum_score": -0.29, "momentum_score_72h": -0.2,
                          "regime": "down", "window_24h": {"perp_taker_net": -0.01},
                          "window_72h": {"price_return_pct": -3.0},
                          "window_7d": {"price_return_pct": -5.3},
                          "window_29d": {"price_return_pct": -31.1}},
                "levels": {"price": 44355.1, "nearest_resistance": 45151.6,
                           "nearest_support": 44051.1, "resistance_gap_pct": 1.8,
                           "support_gap_pct": 0.68, "v4h_pct": 3.44,
                           "web": {"latest_support": 44710.8, "latest_support_age_h": 13.2,
                                   "latest_resistance": 45151.6,
                                   "latest_resistance_age_h": 8.0}},
                "agreement": {"status": "unverified", "note": "weak intel"},
            }
        },
        "positions": {
            "BTCUSDT": {"side": "short", "qty": 0.002, "entry": 44925.2, "mark": 44355.1,
                        "stance": "hold", "support_score": 0.2467,
                        "ledger": {"locked_profit": 0.0, "open_risk": 6.07, "coverage": 1.0},
                        "proposed_stop": 46703.0, "web_anchor": 45151.6,
                        "actions": [{"action": "keep_add"}]},
        },
    }


def _brain_json():
    return {
        "regime": "down", "summary": "空头结构未破，但杠杆偏高。",
        "user_notes_check": "用户看空 BTC，资金流与之一致。",
        "symbols": {
            "BTCUSDT": {
                "stance": "hold", "confidence": 0.7,
                "fund_flow_vs_intel": "unverified",
                "support": 44051.1, "resistance": 45151.6, "stop_suggestion": 46703.0,
                "actions": [{"action": "hold", "trigger": None, "fraction": None,
                             "reason": "空头结构未破"}],
            }
        },
        "risks": ["毛杠杆 4.65x 高于 3x 上限"],
    }


def test_load_daily_notes_recent_old_and_empty(tmp_path: Path) -> None:
    notes_dir = tmp_path / "notes"
    notes_dir.mkdir()
    assert wo.load_daily_notes(notes_dir, NOW) is None
    (notes_dir / "daily-2026-12-16.md").write_text("今天看空 BTC，目标 43000。", encoding="utf-8")
    (notes_dir / "daily-2026-11-01.md").write_text("old", encoding="utf-8")
    loaded = wo.load_daily_notes(notes_dir, NOW)
    assert loaded is not None
    assert loaded["date"] == "2026-12-16" and "43000" in loaded["text"]
    stale = wo.load_daily_notes(notes_dir, NOW.replace(year=2027, month=2, day=1))
    assert stale is None


def test_build_state_packet_contains_market_positions_and_notes() -> None:
    packet = wo.build_state_packet(_report(), {"date": "2026-12-16", "text": "看空"}, NOW)
    assert packet["account"]["gross_leverage"] == 4.65
    assert packet["market"]["BTCUSDT"]["trace"]["regime"] == "down"
    assert packet["market"]["BTCUSDT"]["intel"]["top_items"][0]["title"] == "BTC news"
    assert packet["positions"]["BTCUSDT"]["stance"] == "hold"
    assert packet["user_daily_notes"]["text"] == "看空"
    json.dumps(packet)


def test_extract_json_handles_fences_and_extra_text() -> None:
    assert wo._extract_json('```json\n{"a": 1}\n```') == {"a": 1}
    assert wo._extract_json('here: {"a": 2} done') == {"a": 2}
    with pytest.raises(ValueError, match="no JSON"):
        wo._extract_json("no json here")


def test_validate_brain_accepts_and_rejects() -> None:
    normalized = wo.validate_brain(_brain_json(), ["BTCUSDT"])
    assert normalized["symbols"]["BTCUSDT"]["stance"] == "hold"
    assert normalized["symbols"]["BTCUSDT"]["confidence"] == 0.7
    with pytest.raises(ValueError, match="missing symbol"):
        wo.validate_brain(_brain_json(), ["BTCUSDT", "ETHUSDT"])
    bad = _brain_json()
    bad["symbols"]["BTCUSDT"]["stance"] = "moonshot"
    with pytest.raises(ValueError, match="invalid stance"):
        wo.validate_brain(bad, ["BTCUSDT"])
    alias = _brain_json()
    alias["symbols"]["BTCUSDT"]["stance"] = "reduce_or_exit"
    alias["symbols"]["BTCUSDT"]["actions"].append(
        {"action": "keep_add", "trigger": 43656.0, "reason": "keep"}
    )
    normalized = wo.validate_brain(alias, ["BTCUSDT"])
    assert normalized["symbols"]["BTCUSDT"]["stance"] == "reduce_or_exit"
    assert any(a["action"] == "keep_add" for a in normalized["symbols"]["BTCUSDT"]["actions"])


def test_run_officer_retries_invalid_json_and_succeeds(tmp_path: Path, monkeypatch) -> None:
    calls: list[str] = []

    def fake_call(base_url, model, system_prompt, user_prompt, **kwargs):
        calls.append(user_prompt)
        if len(calls) == 1:
            return {"content": "not json at all", "latency_s": 0.1,
                    "usage": None, "model": model}
        return {"content": json.dumps(_brain_json(), ensure_ascii=False),
                "latency_s": 0.2, "usage": None, "model": model}

    monkeypatch.setattr(wo, "call_brain", fake_call)
    result = wo.run_officer(
        report=_report(), notes_dir=tmp_path / "notes", brain_url="http://127.0.0.1:18100",
        model="qwen2.5-7b-instruct", output_dir=tmp_path / "out", now=NOW, max_attempts=2,
    )
    assert result["ok"] is True and result["attempts"] == 2
    assert result["brain"]["symbols"]["BTCUSDT"]["stance"] == "hold"
    assert (tmp_path / "out" / "brain-report.json").exists()
    assert (tmp_path / "out" / "brain-report.md").read_text(encoding="utf-8").startswith(
        "# GPU Brain"
    )
    assert len(calls) == 2


def test_run_officer_fails_closed_when_model_keeps_returning_garbage(
    tmp_path: Path, monkeypatch,
) -> None:
    monkeypatch.setattr(wo, "call_brain", lambda *args, **kwargs: {
        "content": "garbage", "latency_s": 0.1, "usage": None, "model": "x",
    })
    result = wo.run_officer(
        report=_report(), notes_dir=tmp_path / "notes", brain_url="http://x",
        model="x", output_dir=tmp_path / "out", now=NOW, max_attempts=2,
    )
    assert result["ok"] is False and result["errors"]
    assert not (tmp_path / "out" / "brain-report.md").exists()
    assert json.loads((tmp_path / "out" / "brain-report.json").read_text(encoding="utf-8"))[
        "ok"
    ] is False


def test_macro_context_is_loaded_and_included_in_prompt(tmp_path: Path) -> None:
    notes_dir = tmp_path / "notes"
    notes_dir.mkdir()
    (notes_dir / "macro-context.md").write_text(
        "2027 watch: reclaim $48k; ETF flows must stop.", encoding="utf-8"
    )
    macro = wo.load_macro_context(notes_dir)
    assert macro is not None and "$48k" in macro["text"]
    packet = wo.build_state_packet(_report(), None, NOW, macro=macro)
    assert packet["macro_context"]["text"].startswith("2027 watch")
    result = wo.run_officer(
        report=_report(), notes_dir=notes_dir, brain_url="http://x", model="m",
        output_dir=tmp_path / "out", now=NOW, dry_run=True,
    )
    assert result["macro"]["present"] is True
    prompt = (tmp_path / "out" / "brain-prompt.txt").read_text(encoding="utf-8")
    assert "2027 watch" in prompt and "长期宏观上下文" in prompt
    assert wo.load_macro_context(tmp_path / "absent") is None

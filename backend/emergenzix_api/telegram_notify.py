"""Telegram notifications for the Iron Horizon assistant.

Sends (best effort, never blocks trading) HTML-formatted, split messages:
* executor alerts when the guarded trailing executor actually changed an order;
* brain alerts when the GPU watch officer changes a stance, emits an actionable
  instruction, or fails;
* a daily handoff digest (account, one message per symbol, risk/actions).

Credentials live in secret files (never logged, never committed):
  /home/ubuntu/iron-horizon/secrets/telegram_bot_token
  /home/ubuntu/iron-horizon/secrets/telegram_chat_id
Telegram API is reached through the node proxy (default http://127.0.0.1:7890).
"""

from __future__ import annotations

import argparse
import html
import json
import os
import sys
from datetime import UTC, datetime, timedelta, timezone
from pathlib import Path
from typing import Any, Mapping, Sequence

import httpx

DEFAULT_ROOT = Path("/home/ubuntu/iron-horizon")
TELEGRAM_API = "https://api.telegram.org"
BEIJING = timezone(timedelta(hours=8))


def _e(value: Any) -> str:
    return html.escape(str(value), quote=False)


def _num(value: Any, digits: int = 2) -> str:
    if value is None:
        return "—"
    try:
        return f"{float(value):,.{digits}f}"
    except (TypeError, ValueError):
        return _e(value)


def _signed(value: Any, digits: int = 2) -> str:
    if value is None:
        return "—"
    try:
        return f"{float(value):+.{digits}f}"
    except (TypeError, ValueError):
        return _e(value)


def load_config(root: Path = DEFAULT_ROOT, *, token_env: str | None = None,
                chat_env: str | None = None) -> tuple[str, str]:
    token_file = Path(os.environ.get(token_env or "IRON_HORIZON_TELEGRAM_TOKEN_FILE",
                                     root / "secrets" / "telegram_bot_token"))
    chat_file = Path(os.environ.get(chat_env or "IRON_HORIZON_TELEGRAM_CHAT_ID_FILE",
                                    root / "secrets" / "telegram_chat_id"))
    if not token_file.exists() or not chat_file.exists():
        raise FileNotFoundError("telegram token/chat id not configured")
    token = token_file.read_text(encoding="utf-8").strip()
    chat_id = chat_file.read_text(encoding="utf-8").strip()
    if not token or not chat_id:
        raise ValueError("telegram token/chat id is empty")
    return token, chat_id


def _post_message(token: str, chat_id: str, text: str, proxy: str | None,
                  timeout: float = 20.0) -> dict[str, Any]:
    payload = {"chat_id": chat_id, "text": text[:4000], "parse_mode": "HTML",
               "disable_web_page_preview": True}
    client_kwargs: dict[str, Any] = {"timeout": timeout, "trust_env": False}
    if proxy:
        client_kwargs["proxy"] = proxy
    with httpx.Client(**client_kwargs) as client:
        response = client.post(f"{TELEGRAM_API}/bot{token}/sendMessage", json=payload)
    try:
        body = response.json()
    except ValueError:
        body = {"raw": response.text[:200]}
    return {"status": response.status_code, "ok": bool(body.get("ok")),
            "description": body.get("description")}


def send_text(text: str, *, root: Path = DEFAULT_ROOT, proxy: str | None = None,
              dry_run: bool = False, audit_path: Path | None = None) -> dict[str, Any]:
    proxy = proxy or os.environ.get("IRON_HORIZON_PROXY", "http://127.0.0.1:7890")
    audit_path = audit_path or root / "data" / "ai-monitor" / f"telegram-audit-{datetime.now(UTC).strftime('%Y-%m')}.jsonl"
    try:
        token, chat_id = load_config(root)
    except (FileNotFoundError, ValueError) as error:
        return {"sent": False, "reason": f"not_configured: {error}"}
    if dry_run:
        return {"sent": False, "reason": "dry_run", "text": text}
    try:
        result = _post_message(token, chat_id, text, proxy)
    except httpx.HTTPError as error:
        result = {"status": None, "ok": False, "description": f"{type(error).__name__}"}
    record = {"at": datetime.now(UTC).isoformat(), "ok": bool(result.get("ok")),
              "status": result.get("status"), "description": result.get("description")}
    try:
        audit_path.parent.mkdir(parents=True, exist_ok=True)
        with audit_path.open("a", encoding="utf-8") as handle:
            handle.write(json.dumps(record, ensure_ascii=False) + "\n")
    except OSError:
        pass
    return {"sent": bool(result.get("ok")), "reason": result.get("description") or "sent"}


def _load_json(path: Path, default: Any = None) -> Any:
    try:
        return json.loads(path.read_text(encoding="utf-8"))
    except (OSError, ValueError):
        return default


def _save_json(path: Path, payload: Mapping[str, Any]) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(json.dumps(payload, indent=1, ensure_ascii=False), encoding="utf-8")


def _brain_signature(brain: Mapping[str, Any]) -> str:
    parts = []
    for symbol, entry in sorted((brain.get("symbols") or {}).items()):
        actions = ",".join(sorted(action.get("action", "") for action in entry.get("actions", [])))
        parts.append(f"{symbol}:{entry.get('stance')}:{actions}:{entry.get('stop_suggestion')}")
    return "|".join(parts) + f"|regime={brain.get('regime')}"


def _format_actions(actions: Sequence[Mapping[str, Any]]) -> str:
    parts = []
    for action in actions:
        name = action.get("action", "")
        trigger = action.get("trigger")
        parts.append(f"{name}" + (f"@{_num(trigger)}" if trigger is not None else ""))
    return "、".join(parts) or "—"


def compose_brain_alert(brain_report: Mapping[str, Any], state: dict[str, Any],
                        now: datetime) -> list[str] | None:
    if not brain_report.get("ok"):
        signature = "brain_error"
        if state.get("last_brain_signature") == signature:
            return None
        state["last_brain_signature"] = signature
        return ["⚠️ <b>GPU 大脑本轮分析失败</b>\n"
                + _e(str(brain_report.get("error") or "unknown error")[:500])]
    brain = brain_report.get("brain") or {}
    signature = _brain_signature(brain)
    if state.get("last_brain_signature") == signature:
        return None
    state["last_brain_signature"] = signature
    messages = [
        "🤖 <b>GPU 大脑看盘</b> · " + now.astimezone(BEIJING).strftime("%m-%d %H:%M") + " (UTC+8)\n"
        f"周期：<b>{_e(brain.get('regime'))}</b>\n{_e(str(brain.get('summary') or '')[:200])}"
    ]
    for symbol, entry in (brain.get("symbols") or {}).items():
        lines = [f"<b>{_e(symbol)}</b>"]
        lines.append(f"立场：<b>{_e(entry.get('stance'))}</b>｜信心 {_num(entry.get('confidence'), 2)}")
        if entry.get("stop_suggestion") is not None:
            lines.append(f"止损建议：{_num(entry.get('stop_suggestion'))}")
        actions = entry.get("actions") or []
        if actions:
            lines.append(f"动作：{_e(_format_actions(actions))}")
            reasons = [str(action.get("reason")) for action in actions if action.get("reason")]
            if reasons:
                lines.append(f"理由：{_e(reasons[0][:160])}")
        messages.append("\n".join(lines))
    footer: list[str] = []
    if brain.get("user_notes_check"):
        footer.append(f"📝 经理日报核对：{_e(brain['user_notes_check'][:180])}")
    if brain.get("risks"):
        footer.append("⚠️ " + _e("；".join(str(risk) for risk in brain["risks"][:3])[:200]))
    if footer:
        messages.append("\n".join(footer))
    state["last_brain_alert_at"] = now.isoformat()
    return messages


def compose_executor_alert(action: Mapping[str, Any], state: dict[str, Any],
                           now: datetime) -> list[str] | None:
    results = action.get("results") or {}
    executed = [(symbol, result) for symbol, result in results.items() if result.get("executed")]
    if not executed:
        return None
    signature = f"{action.get('at')}|" + "|".join(f"{symbol}:{r.get('new_algo_id')}"
                                                   for symbol, r in executed)
    if state.get("last_executor_signature") == signature:
        return None
    state["last_executor_signature"] = signature
    messages = ["🛡️ <b>自动止损调整</b> · " + now.astimezone(BEIJING).strftime("%m-%d %H:%M") + " (UTC+8)"]
    for symbol, result in executed:
        messages.append(
            f"<b>{_e(symbol)}</b>\n"
            f"止损：{_num(result.get('old_trigger'))} → <b>{_num(result.get('new_trigger'))}</b>\n"
            f"动作：{_e(result.get('action'))}｜新 algoId <code>{_e(result.get('new_algo_id'))}</code>\n"
            f"对账：{_e(result.get('result'))}"
        )
    return messages


def _position_actions_triggers(position: Mapping[str, Any]) -> list[float]:
    triggers = []
    for action in position.get("actions", []):
        if action.get("action") in ("keep_add", "cancel_add") and action.get("trigger") is not None:
            try:
                triggers.append(float(action["trigger"]))
            except (TypeError, ValueError):
                continue
    return sorted(triggers)


def compose_daily_digest(monitor: Mapping[str, Any], brain_report: Mapping[str, Any] | None,
                         action: Mapping[str, Any] | None, state: Mapping[str, Any] | None,
                         notes: Mapping[str, Any] | None, now: datetime) -> list[str]:
    account = monitor.get("account") or {}
    brain = (brain_report or {}).get("brain") if (brain_report or {}).get("ok") else None
    brain_symbols = (brain or {}).get("symbols") or {}
    messages = [
        "📊 <b>Iron Horizon 每日交接</b>\n"
        f"🕗 {now.astimezone(BEIJING).strftime('%Y-%m-%d %H:%M')} (UTC+8)\n"
        f"💰 钱包 {_num(account.get('wallet'))} USDT\n"
        f"💵 可用 {_num(account.get('available'))} USDT｜毛杠杆 {_num(account.get('gross_leverage'))}×"
    ]
    positions = monitor.get("positions") or {}
    markets = monitor.get("symbols") or {}
    ordered_symbols = list(positions.keys()) + [s for s in markets if s not in positions]
    for symbol in ordered_symbols:
        position = positions.get(symbol)
        analysis = markets.get(symbol)
        brain_entry = brain_symbols.get(symbol)
        lines = [f"<b>{_e(symbol)}</b>"]
        if position:
            ledger = position.get("ledger") or {}
            side = "空" if str(position.get("side")) == "short" else "多"
            lines.append(
                f"📌 持仓：{side} {_num(position.get('qty'), 3)} @ {_num(position.get('entry'))}｜"
                f"现价 {_num(position.get('mark'))}"
            )
            lines.append(
                f"🧭 规则：{_e(position.get('stance'))}｜支持分 {_signed(position.get('support_score'))}｜"
                f"止损覆盖 {_num(ledger.get('coverage'), 2)}"
            )
            if position.get("proposed_stop") is not None:
                lines.append(f"🛑 建议止损：{_num(position.get('proposed_stop'))}")
            triggers = _position_actions_triggers(position)
            if triggers:
                lines.append("📥 加仓单：" + " / ".join(_num(t) for t in triggers))
        else:
            lines.append("📌 无持仓（观察）")
        if analysis:
            trace = analysis.get("trace") or {}
            intel = analysis.get("intel") or {}
            lines.append(
                f"🌊 市场：{_e(trace.get('regime'))}｜flow24 {_signed(trace.get('flow_score'))} · "
                f"flow72 {_signed(trace.get('flow_score_72h'))}｜情报 {_signed(intel.get('score'))}"
            )
        if brain_entry:
            brain_line = (
                f"🤖 GPU：<b>{_e(brain_entry.get('stance'))}</b>｜信心 {_num(brain_entry.get('confidence'), 2)}"
            )
            stop = brain_entry.get("stop_suggestion")
            if stop is not None:
                brain_line += f"｜止损 {_num(stop)}"
            lines.append(brain_line)
            brain_actions = brain_entry.get("actions") or []
            if brain_actions:
                lines.append(f"⚡ 模型动作：{_e(_format_actions(brain_actions))}")
                reasons = [str(a.get("reason")) for a in brain_actions if a.get("reason")]
                if reasons:
                    lines.append(f"💬 {_e(reasons[0][:140])}")
        messages.append("\n".join(lines))

    footer = ["🛡️ <b>风控与交接</b>"]
    checks = account.get("checks") or []
    check_text = "；".join(
        ("✅ " if check.get("ok") else "⚠️ ") + _e(str(check.get("check")))
        for check in checks[:3]
    )
    if check_text:
        footer.append(check_text)
    executed = [(symbol, result) for symbol, result in ((action or {}).get("results") or {}).items()
                if result.get("executed")]
    if executed:
        footer.append("最近自动动作：" + "；".join(
            f"{symbol} {result.get('action')} {_num(result.get('old_trigger'))}→"
            f"{_num(result.get('new_trigger'))}" for symbol, result in executed
        ))
    elif state and state.get("last_trigger"):
        footer.append(
            f"最近自动动作：{state.get('last_move_action')} → 止损 {_num(state.get('last_trigger'))}"
        )
    pending = []
    for symbol, entry in brain_symbols.items():
        actions = [a for a in entry.get("actions", [])
                   if a.get("action") in ("reduce", "close", "open", "cancel_add")]
        if any(a.get("action") in ("reduce", "close", "open") for a in actions) or str(
            entry.get("stance")
        ) in ("reduce", "exit", "reduce_or_exit"):
            pending.append(f"{symbol}（{entry.get('stance')}）")
    if pending:
        footer.append("🧑‍💼 需经理决定：" + "；".join(_e(item) for item in pending))
    if notes:
        footer.append(f"📝 经理日报：{_e(notes.get('date'))} 已读取")
    else:
        footer.append("📝 经理日报：今天还没有 daily 笔记")
    messages.append("\n".join(footer))
    return messages


def run(mode: str, *, root: Path = DEFAULT_ROOT, dry_run: bool = False,
        now: datetime | None = None) -> dict[str, Any]:
    now = now or datetime.now(UTC)
    base = root / "data" / "ai-monitor"
    state_path = base / "telegram-state.json"
    state = _load_json(state_path, {}) or {}
    messages: list[str] | None
    if mode == "test":
        messages = [f"✅ <b>Iron Horizon Telegram 通道测试</b>\n{now.astimezone(BEIJING).strftime('%Y-%m-%d %H:%M')} (UTC+8)"]
    elif mode == "brain":
        report = _load_json(base / "brain" / "brain-report.json", {}) or {}
        messages = compose_brain_alert(report, state, now)
    elif mode == "executor":
        action = _load_json(base / "latest" / "trailing-action.json", {}) or {}
        messages = compose_executor_alert(action, state, now)
    elif mode == "daily":
        monitor = _load_json(base / "latest" / "ai-monitor-report.json", {}) or {}
        brain_report = _load_json(base / "brain" / "brain-report.json", None)
        action = _load_json(base / "latest" / "trailing-action.json", None)
        trailing_state = _load_json(base / "latest" / "trailing-state.json", {}) or {}
        notes_dir = root / "data" / "user-notes"
        notes = None
        candidates = sorted(notes_dir.glob("daily-*.md")) if notes_dir.exists() else []
        if candidates:
            latest = candidates[-1]
            notes = {"date": latest.stem.replace("daily-", "")}
        latest_state = trailing_state.get("BTCUSDT") or trailing_state.get("ETHUSDT") or {}
        messages = compose_daily_digest(monitor, brain_report, action, latest_state, notes, now)
    else:
        raise ValueError(f"unknown mode: {mode}")
    _save_json(state_path, state)
    if not messages:
        return {"mode": mode, "sent": False, "reason": "no_alert"}
    results = [send_text(message, root=root, dry_run=dry_run) for message in messages]
    sent = sum(1 for result in results if result.get("sent"))
    reasons = [str(result.get("reason")) for result in results]
    if dry_run:
        overall = "dry_run"
    elif all(reason.startswith("not_configured") for reason in reasons):
        overall = "not_configured"
    elif sent == len(messages):
        overall = "sent"
    else:
        overall = "partial" if sent else reasons[0]
    return {"mode": mode, "sent": sent == len(messages) and sent > 0,
            "sent_count": sent, "total": len(messages), "reason": overall,
            "messages": messages, "results": results}


def parse_args(argv: Sequence[str] | None = None) -> argparse.Namespace:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--mode", choices=("test", "brain", "executor", "daily"), required=True)
    parser.add_argument("--root", type=Path, default=DEFAULT_ROOT)
    parser.add_argument("--dry-run", action="store_true")
    parser.add_argument("--now", default=None)
    return parser.parse_args(argv)


def main(argv: Sequence[str] | None = None) -> int:
    if hasattr(sys.stdout, "reconfigure"):
        try:
            sys.stdout.reconfigure(encoding="utf-8")
        except (ValueError, OSError):
            pass
    args = parse_args(argv)
    now = datetime.fromisoformat(args.now).astimezone(UTC) if args.now else None
    result = run(args.mode, root=args.root, dry_run=args.dry_run, now=now)
    print(json.dumps(result, ensure_ascii=False, indent=1))
    if result.get("sent"):
        return 0
    if str(result.get("reason", "")) in ("no_alert", "dry_run", "not_configured"):
        return 0
    return 1


if __name__ == "__main__":
    raise SystemExit(main())

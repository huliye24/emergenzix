"""Telegram notifications for the Iron Horizon assistant.

Sends (best effort, never blocks trading):
* executor alerts when the guarded trailing executor actually changed an order;
* brain alerts when the GPU watch officer changes a stance, emits an actionable
  instruction, or fails;
* a daily handoff digest (what happened, thesis check, what needs the manager).

Credentials live in secret files (never logged, never committed):
  /home/ubuntu/iron-horizon/secrets/telegram_bot_token
  /home/ubuntu/iron-horizon/secrets/telegram_chat_id
Telegram API is reached through the node proxy (default http://127.0.0.1:7890).
"""

from __future__ import annotations

import argparse
import json
import os
import sys
from datetime import UTC, datetime
from pathlib import Path
from typing import Any, Mapping, Sequence

import httpx

DEFAULT_ROOT = Path("/home/ubuntu/iron-horizon")
DEFAULT_STATE = "data/ai-monitor/telegram-state.json"
TELEGRAM_API = "https://api.telegram.org"
ACTIONABLE = {"move_stop", "cancel_add", "reduce_close", "reduce", "close", "open"}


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
    payload = {"chat_id": chat_id, "text": text[:4000],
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


def compose_brain_alert(brain_report: Mapping[str, Any], state: dict[str, Any],
                        now: datetime) -> str | None:
    if not brain_report.get("ok"):
        signature = "brain_error"
        if state.get("last_brain_signature") == signature:
            return None
        state["last_brain_signature"] = signature
        return "⚠️ GPU 大脑本轮分析失败\n" + str(brain_report.get("error") or "unknown error")[:500]
    brain = brain_report.get("brain") or {}
    signature = _brain_signature(brain)
    if state.get("last_brain_signature") == signature:
        return None
    state["last_brain_signature"] = signature
    lines = [f"🤖 GPU 大脑 · {now.strftime('%Y-%m-%d %H:%M UTC')}",
             f"周期：{brain.get('regime')}　{brain.get('summary', '')[:180]}"]
    for symbol, entry in (brain.get("symbols") or {}).items():
        actions = "; ".join(
            f"{action.get('action')}"
            + (f"@{action.get('trigger')}" if action.get("trigger") is not None else "")
            for action in entry.get("actions", [])
        )
        lines.append(
            f"{symbol}: {entry.get('stance')} 信心{entry.get('confidence')} "
            f"止损建议 {entry.get('stop_suggestion')} 动作 {actions or '—'}"
        )
    if brain.get("user_notes_check"):
        lines.append(f"经理日报核对：{brain['user_notes_check'][:160]}")
    if brain.get("risks"):
        lines.append("风险：" + "；".join(str(risk) for risk in brain["risks"][:3])[:200])
    state["last_brain_alert_at"] = now.isoformat()
    return "\n".join(lines)


def compose_executor_alert(action: Mapping[str, Any], state: dict[str, Any],
                           now: datetime) -> str | None:
    results = action.get("results") or {}
    executed = [(symbol, result) for symbol, result in results.items() if result.get("executed")]
    if not executed:
        return None
    signature = f"{action.get('at')}|" + "|".join(f"{symbol}:{r.get('new_algo_id')}"
                                                   for symbol, r in executed)
    if state.get("last_executor_signature") == signature:
        return None
    state["last_executor_signature"] = signature
    lines = [f"🛡️ 自动止损调整 · {now.strftime('%Y-%m-%d %H:%M UTC')}"]
    for symbol, result in executed:
        old = result.get("old_trigger")
        new = result.get("new_trigger")
        lines.append(
            f"{symbol}: {result.get('action')} 止损 {old} → {new}，"
            f"新 algoId {result.get('new_algo_id')}，对账 {result.get('result')}"
        )
    lines.append("（规则执行器自动执行；审计已记录）")
    return "\n".join(lines)


def compose_daily_digest(monitor: Mapping[str, Any], brain_report: Mapping[str, Any] | None,
                         action: Mapping[str, Any] | None, state: Mapping[str, Any] | None,
                         notes: Mapping[str, Any] | None, now: datetime) -> str:
    account = monitor.get("account") or {}
    lines = [f"📊 Iron Horizon 每日交接 · {now.strftime('%Y-%m-%d %H:%M UTC')}",
             f"账户：钱包 {account.get('wallet')} USDT｜可用 {account.get('available')}｜"
             f"毛杠杆 {account.get('gross_leverage')}x"]
    positions = monitor.get("positions") or {}
    for symbol, position in positions.items():
        ledger = position.get("ledger") or {}
        lines.append(
            f"持仓 {symbol}: {position.get('side')} {position.get('qty')} "
            f"@ {position.get('entry')}｜立场 {position.get('stance')}｜"
            f"止损覆盖 {ledger.get('coverage')}｜建议止损 {position.get('proposed_stop')}"
        )
    for symbol, analysis in (monitor.get("symbols") or {}).items():
        trace = analysis.get("trace") or {}
        lines.append(
            f"市场 {symbol}: {trace.get('regime')}｜flow24 {trace.get('flow_score')} "
            f"flow72 {trace.get('flow_score_72h')}｜情报 {analysis.get('intel', {}).get('score')}"
        )
    if brain_report and brain_report.get("ok"):
        brain = brain_report.get("brain") or {}
        lines.append(f"GPU 大脑：{brain.get('regime')}｜{str(brain.get('summary') or '')[:150]}")
        pending = []
        for symbol, entry in (brain.get("symbols") or {}).items():
            actions = [action_ for action_ in entry.get("actions", [])
                       if action_.get("action") in ("reduce", "close", "open", "cancel_add")]
            if actions or entry.get("stance") in ("reduce", "exit", "reduce_or_exit"):
                pending.append(f"{symbol}({entry.get('stance')}): "
                               + "、".join(f"{a.get('action')}@{a.get('trigger')}" for a in actions))
        if pending:
            lines.append("需经理决定：" + "；".join(pending))
    if notes:
        lines.append(f"经理日报：{notes.get('date')}（已读）")
    else:
        lines.append("经理日报：今天还没有 daily 笔记")
    executed = [(symbol, result) for symbol, result in ((action or {}).get("results") or {}).items()
                if result.get("executed")]
    if executed:
        lines.append("最近自动动作：" + "；".join(
            f"{symbol} {result.get('action')} {result.get('old_trigger')}→{result.get('new_trigger')}"
            for symbol, result in executed
        ))
    elif state and state.get("last_trigger"):
        lines.append(f"最近自动动作：{state.get('last_move_action')} → 止损 {state.get('last_trigger')} "
                     f"({state.get('last_move_at')})")
    lines.append("回复本消息不会自动执行操作；由经理在节点/会话中确认。")
    return "\n".join(lines)


def run(mode: str, *, root: Path = DEFAULT_ROOT, dry_run: bool = False,
        now: datetime | None = None) -> dict[str, Any]:
    now = now or datetime.now(UTC)
    base = root / "data" / "ai-monitor"
    state_path = base / "telegram-state.json"
    state = _load_json(state_path, {}) or {}
    if mode == "test":
        text = f"✅ Iron Horizon Telegram 通道测试 {now.isoformat()}"
    elif mode == "brain":
        report = _load_json(base / "brain" / "brain-report.json", {}) or {}
        text = compose_brain_alert(report, state, now)
    elif mode == "executor":
        action = _load_json(base / "latest" / "trailing-action.json", {}) or {}
        text = compose_executor_alert(action, state, now)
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
            notes = {"date": latest.stem.replace("daily-", ""),
                     "text": latest.read_text(encoding="utf-8", errors="replace")[:500]}
        latest_state = trailing_state.get("BTCUSDT") or trailing_state.get("ETHUSDT") or {}
        text = compose_daily_digest(monitor, brain_report, action, latest_state, notes, now)
    else:
        raise ValueError(f"unknown mode: {mode}")
    _save_json(state_path, state)
    if text is None:
        return {"mode": mode, "sent": False, "reason": "no_alert"}
    result = send_text(text, root=root, dry_run=dry_run)
    return {"mode": mode, "text": text, **result}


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
    if not result.get("text") or str(result.get("reason", "")).startswith("not_configured"):
        return 0
    if str(result.get("reason", "")) == "dry_run":
        return 0
    return 1


if __name__ == "__main__":
    raise SystemExit(main())

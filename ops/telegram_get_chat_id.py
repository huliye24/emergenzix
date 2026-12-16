"""Discover Telegram chat ids from getUpdates; prefer the group, store the chat id."""

from __future__ import annotations

import json
import os
from pathlib import Path

import httpx

ROOT = Path("/home/ubuntu/iron-horizon")
SECRETS = ROOT / "secrets"
PROXY = os.environ.get("IRON_HORIZON_PROXY", "http://127.0.0.1:7890")


def main() -> int:
    token = (SECRETS / "telegram_bot_token").read_text(encoding="utf-8").strip()
    with httpx.Client(timeout=20.0, proxy=PROXY, trust_env=False) as client:
        response = client.get(f"https://api.telegram.org/bot{token}/getUpdates",
                              params={"timeout": "0", "limit": "100"})
    body = response.json()
    if not body.get("ok"):
        print("telegram error:", body.get("description"))
        return 2
    candidates = []
    for update in body.get("result") or []:
        for field in ("message", "edited_message", "channel_post", "my_chat_member",
                      "chat_member", "chat_join_request"):
            payload = update.get(field)
            if not isinstance(payload, dict):
                continue
            chat = payload.get("chat")
            if isinstance(chat, dict) and chat.get("id") is not None:
                candidates.append({
                    "chat_id": str(chat["id"]),
                    "type": chat.get("type"),
                    "title": chat.get("title") or chat.get("username") or chat.get("first_name"),
                })
    unique = {}
    for item in candidates:
        unique.setdefault(item["chat_id"], item)
    print(json.dumps(list(unique.values()), ensure_ascii=False, indent=1))
    if not unique:
        print("no chats found; send a message in the group")
        return 3
    group = next((item for item in unique.values()
                  if item["type"] in ("group", "supergroup", "channel")), None)
    chosen = group or list(unique.values())[-1]
    (SECRETS / "telegram_chat_id").write_text(chosen["chat_id"], encoding="utf-8")
    os.chmod(SECRETS / "telegram_chat_id", 0o600)
    print("chosen:", json.dumps(chosen, ensure_ascii=False))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())

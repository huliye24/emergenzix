"""AI watch officer: GPU-hosted LLM reviews the monitor state + owner's daily notes.

The CPU node builds a compact state packet (market analysis, positions, risk
ledger, latest news, the owner's daily note), sends it to the GPU brain
(OpenAI-compatible endpoint), parses the strict JSON judgment and records it.
Advisory by default. With ``--execute-move-stop`` and an account snapshot it
may pass brain `move_stop` suggestions through the same guarded trailing
executor (ratchet only, min move, min gap, cooldown, audit).
"""

from __future__ import annotations

import argparse
import json
import re
import sys
import time
import urllib.error
import urllib.request
from datetime import UTC, datetime
from pathlib import Path
from typing import Any, Mapping, Sequence

SCHEMA_TEXT = """{
  "regime": "down|up|range",
  "summary": "中文，2-4句，说明当前市场结构",
  "user_notes_check": "中文，说明用户每日判断是否被数据确认/反驳，或没有笔记",
  "symbols": {
    "<SYMBOL>": {
      "stance": "hold|add|reduce|exit|flat",
      "confidence": 0.0,
      "fund_flow_vs_intel": "confirmed|contradicted|unverified",
      "support": null,
      "resistance": null,
      "stop_suggestion": null,
      "actions": [
        {"action": "hold|move_stop|cancel_add|reduce|close|open",
         "trigger": null, "fraction": null, "reason": "中文简短理由"}
      ]
    }
  },
  "risks": ["中文风险提示"]
}"""

SYSTEM_PROMPT = (
    "你是 Iron Horizon 的加密永续合约盯盘分析师，负责在用户不能盯盘时给出审慎的实时判断。"
    "只使用用户消息中提供的数据，不得编造价格、新闻或指标。"
    "规则优先级：资金流（trace flow）高于新闻情报；24h 与 72h 资金流冲突时要降低信心；"
    "逆势信号只能给低风险建议；账户毛杠杆超过 10x 时不得建议加仓/开新仓。"
    "用户每日笔记与宏观上下文只是背景参考；若宏观观点与实时 trace/趋势规则冲突，"
    "以实时数据和规则为准，不得仅凭宏观观点逆势开仓或加仓。"
    "开仓止损要放宽：距入场至少 3.5%、最多 12%，优先放在结构/蛛网节点外 1×V4h 缓冲处，"
    "不要贴得太紧（避免被正常波动扫掉）；已有持仓的移动止损只允许收紧、不得放松。"
    "方向规则（最重要）：对空单，价格跌破支撑是延续信号（应持有或允许加仓），不是减仓理由；"
    "只有在价格站上蛛网阻力、或 24h 资金流与动量同时转多、或规则监控 stance=reduce_or_exit 时，"
    "才考虑 cancel_add/reduce/exit；对多单镜像（跌破支撑才是离场信号，站上阻力是延续）。"
    "数据不足或矛盾时给 hold。当方向证据确实反向时，可以给出 reduce（fraction 建议 0.5 或 1.0）"
    "或 close 动作；否则不要给 reduce/close。发生强反转（价格越过蛛网节点，且 24h 资金流与动量"
    "同时反向，或规则监控 stance=reduce_or_exit）时应直接给 close 一次全平，而不是继续 reduce 0.5；"
    "close 不受 30 分钟冷却限制。主趋势规则：只有在主趋势方向（regime）与开仓方向一致时才建议 open；"
    "主趋势向下时只做空，小反弹期间保持空仓（不要建议做多，也不要在动量仍向上时追空），"
    "等反弹结束、动量重新向下；主趋势向上时只做多，镜像处理；regime=range 时不建议开仓。"
    "空仓且趋势明确（24h/72h 资金流、动量、regime 同向）时可以给出 open 并提供止损建议，"
    "系统会按趋势评分和风控决定是否开仓与数量；不要逆势开仓。开仓执行另有 15m 确认门槛："
    "需要最近收盘的 15m K 线上出现 2B/蛛网拒绝结构 + 裸K形态（吞没/针/破位）+ 痕迹验证，"
    "并再等 3 根完整 15m K 线收盘确认趋势后才下单；在确认窗口内可给出 open。"
    "只输出一个 JSON 对象，不要 markdown、不要额外文字。"
    "输出 schema：\n" + SCHEMA_TEXT
)


def load_daily_notes(notes_dir: Path, now: datetime, max_chars: int = 6000) -> dict[str, Any] | None:
    directory = Path(notes_dir)
    if not directory.exists():
        return None
    candidates = sorted(directory.glob("daily-*.md"))
    if not candidates:
        return None
    latest = candidates[-1]
    try:
        date_part = latest.stem.replace("daily-", "")
        note_date = datetime.strptime(date_part, "%Y-%m-%d").replace(tzinfo=UTC)
    except ValueError:
        return None
    age_days = (now - note_date).days
    if age_days > 7:
        return None
    text = latest.read_text(encoding="utf-8", errors="replace").strip()
    if not text:
        return None
    return {
        "path": str(latest), "date": date_part, "age_days": age_days,
        "text": text[:max_chars], "truncated": len(text) > max_chars,
    }


def load_macro_context(notes_dir: Path, max_chars: int = 4000) -> dict[str, Any] | None:
    """Persistent macro/security context (no age expiry) for the brain."""
    path = Path(notes_dir) / "macro-context.md"
    try:
        text = path.read_text(encoding="utf-8", errors="replace").strip()
    except OSError:
        return None
    if not text:
        return None
    return {"path": str(path), "text": text[:max_chars], "truncated": len(text) > max_chars}


def build_state_packet(
    report: Mapping[str, Any], notes: Mapping[str, Any] | None, now: datetime,
    macro: Mapping[str, Any] | None = None,
) -> dict[str, Any]:
    symbols: dict[str, Any] = {}
    for symbol, analysis in (report.get("symbols") or {}).items():
        trace = analysis.get("trace") or {}
        levels = analysis.get("levels") or {}
        web = levels.get("web") or {}
        intel = analysis.get("intel") or {}
        symbols[symbol] = {
            "intel": {
                "score": intel.get("score"), "count": intel.get("count"),
                "direction": intel.get("direction"),
                "top_items": [
                    {"title": item.get("title"), "source": item.get("source"),
                     "direction": item.get("direction"), "published_at": item.get("published_at")}
                    for item in (intel.get("items") or [])[:4]
                ],
                "structural": analysis.get("structural", {}).get("score"),
                "structural_pending": analysis.get("structural", {}).get("pending", []),
            },
            "trace": {
                "flow_score_24h": trace.get("flow_score"),
                "flow_score_72h": trace.get("flow_score_72h"),
                "momentum_24h": trace.get("momentum_score"),
                "momentum_72h": trace.get("momentum_score_72h"),
                "regime": trace.get("regime"),
                "window_24h": trace.get("window_24h"),
                "window_72h": trace.get("window_72h"),
                "window_7d": trace.get("window_7d"),
                "window_29d": trace.get("window_29d"),
            },
            "levels": {
                "price": levels.get("price"),
                "nearest_resistance": levels.get("nearest_resistance"),
                "nearest_support": levels.get("nearest_support"),
                "resistance_gap_pct": levels.get("resistance_gap_pct"),
                "support_gap_pct": levels.get("support_gap_pct"),
                "v4h_pct": levels.get("v4h_pct"),
                "web": {
                    "latest_support": web.get("latest_support"),
                    "latest_support_age_h": web.get("latest_support_age_h"),
                    "latest_resistance": web.get("latest_resistance"),
                    "latest_resistance_age_h": web.get("latest_resistance_age_h"),
                },
            },
            "agreement": analysis.get("agreement"),
        }
    return {
        "as_of": now.isoformat(),
        "account": report.get("account"),
        "market": symbols,
        "positions": report.get("positions"),
        "user_daily_notes": notes,
        "macro_context": macro,
        "risk_rules": {
            "gross_leverage_cap": 10.0,
            "max_adds": 6,
            "stop_rule": "web node +/- V4h, ratchet only",
            "advice": "no adds/open when gross leverage > 10x",
        },
    }


def _extract_json(text: str) -> dict[str, Any]:
    cleaned = text.strip()
    cleaned = re.sub(r"^```(?:json)?\s*", "", cleaned)
    cleaned = re.sub(r"\s*```$", "", cleaned)
    try:
        return json.loads(cleaned)
    except json.JSONDecodeError:
        start = cleaned.find("{")
        end = cleaned.rfind("}")
        if start < 0 or end <= start:
            raise ValueError("no JSON object in model output") from None
        return json.loads(cleaned[start:end + 1])


_ACTION_WORDS = {
    "hold", "move_stop", "cancel_add", "keep_add", "reduce", "close", "open", "add",
}
_STANCES = {
    "hold", "add", "reduce", "exit", "flat", "reduce_or_exit",
}
_STANCE_ALIASES = {
    "reduce_or_exit": "reduce_or_exit", "reduce": "reduce", "exit": "exit",
    "trim": "reduce", "cut": "reduce", "close": "exit",
    "hold": "hold", "wait": "hold", "watch": "hold", "keep": "hold",
    "add": "add", "add_allowed": "add", "pyramid": "add",
    "flat": "flat", "none": "flat", "no_position": "flat", "no position": "flat",
    "neutral": "flat",
}


def _normalize_stance(value: Any) -> str:
    raw = str(value or "").strip().lower()
    if raw not in _STANCE_ALIASES:
        raise ValueError(f"invalid stance: {raw}")
    return _STANCE_ALIASES[raw]


def validate_brain(parsed: Mapping[str, Any], symbol_keys: Sequence[str]) -> dict[str, Any]:
    if not isinstance(parsed, dict):
        raise ValueError("brain output is not a JSON object")
    symbols = parsed.get("symbols")
    if not isinstance(symbols, dict):
        raise ValueError("brain output has no symbols object")
    normalized: dict[str, Any] = {}
    for symbol in symbol_keys:
        entry = symbols.get(symbol)
        if not isinstance(entry, dict):
            raise ValueError(f"brain output missing symbol {symbol}")
        stance = _normalize_stance(entry.get("stance", "hold"))
        confidence = float(entry.get("confidence") or 0.0)
        confidence = max(0.0, min(1.0, confidence))
        actions = []
        for action in entry.get("actions") or []:
            if not isinstance(action, dict):
                continue
            name = str(action.get("action", "")).lower()
            if name not in _ACTION_WORDS:
                continue
            actions.append({
                "action": name,
                "trigger": action.get("trigger"),
                "fraction": action.get("fraction"),
                "reason": str(action.get("reason") or "")[:300],
            })
        normalized[symbol] = {
            "stance": stance, "confidence": round(confidence, 3),
            "fund_flow_vs_intel": entry.get("fund_flow_vs_intel"),
            "support": entry.get("support"), "resistance": entry.get("resistance"),
            "stop_suggestion": entry.get("stop_suggestion"),
            "actions": actions,
        }
    return {
        "regime": parsed.get("regime"),
        "summary": str(parsed.get("summary") or ""),
        "user_notes_check": str(parsed.get("user_notes_check") or ""),
        "symbols": normalized,
        "risks": [str(item) for item in (parsed.get("risks") or [])],
    }


def call_brain(
    base_url: str, model: str, system_prompt: str, user_prompt: str, *,
    timeout: float = 120.0, max_tokens: int = 900, temperature: float = 0.2,
) -> dict[str, Any]:
    url = base_url.rstrip("/") + "/v1/chat/completions"
    payload = {
        "model": model,
        "messages": [
            {"role": "system", "content": system_prompt},
            {"role": "user", "content": user_prompt},
        ],
        "temperature": temperature, "max_tokens": max_tokens,
    }
    request = urllib.request.Request(
        url, data=json.dumps(payload).encode("utf-8"),
        headers={"Content-Type": "application/json"},
    )
    started = time.time()
    try:
        with urllib.request.urlopen(request, timeout=timeout) as response:
            body = json.loads(response.read().decode("utf-8"))
    except urllib.error.URLError as error:
        raise RuntimeError(f"brain endpoint failed: {error}") from error
    latency = round(time.time() - started, 3)
    choice = (body.get("choices") or [{}])[0]
    content = (choice.get("message") or {}).get("content") or ""
    return {"content": content, "latency_s": latency,
            "usage": body.get("usage"), "model": body.get("model")}


def run_officer(
    *, report: Mapping[str, Any], notes_dir: Path, brain_url: str, model: str,
    output_dir: Path, now: datetime | None = None, dry_run: bool = False,
    max_attempts: int = 2, timeout: float = 120.0, max_tokens: int = 900,
) -> dict[str, Any]:
    now = now or datetime.now(UTC)
    notes = load_daily_notes(notes_dir, now)
    macro = load_macro_context(notes_dir)
    packet = build_state_packet(report, notes, now, macro=macro)
    symbol_keys = list((report.get("positions") or {}).keys()) or list(
        (report.get("symbols") or {}).keys()
    )
    user_prompt = (
        "请根据以下状态给出判断。只输出 JSON。\n"
        "需要判断的标的：" + ", ".join(symbol_keys) + "\n"
        "用户每日笔记：" + ("（无）" if notes is None else notes["text"]) + "\n"
        "长期宏观上下文（仅背景参考，不覆盖实时趋势/风控规则）："
        + ("（无）" if macro is None else macro["text"]) + "\n"
        "状态数据：\n" + json.dumps(packet, ensure_ascii=False)
    )
    result: dict[str, Any] = {
        "generated_at": now.isoformat(), "model": model, "brain_url": brain_url,
        "dry_run": dry_run, "notes": {"present": notes is not None,
                                       "date": notes["date"] if notes else None},
        "macro": {"present": macro is not None},
        "symbols": symbol_keys, "errors": [],
    }
    output_dir.mkdir(parents=True, exist_ok=True)
    if dry_run:
        (output_dir / "brain-prompt.txt").write_text(
            SYSTEM_PROMPT + "\n\n" + user_prompt, encoding="utf-8",
        )
        result["user_prompt"] = user_prompt
        return result

    last_error: str | None = None
    brain: dict[str, Any] | None = None
    raw_text = ""
    for attempt in range(1, max_attempts + 1):
        prompt = user_prompt
        if attempt > 1:
            prompt = user_prompt + (
                "\n\n上一次输出不是合法 JSON 或缺少字段。请严格按 schema 输出一个 JSON 对象，不要其他内容。"
            )
        response = None
        try:
            response = call_brain(brain_url, model, SYSTEM_PROMPT, prompt,
                                  timeout=timeout, max_tokens=max_tokens)
        except (RuntimeError, OSError, ValueError) as error:
            last_error = str(error)
            result["errors"].append({"attempt": attempt, "error": last_error})
            break
        raw_text = response["content"]
        result["latency_s"] = response["latency_s"]
        result["usage"] = response["usage"]
        result["attempts"] = attempt
        try:
            brain = validate_brain(_extract_json(raw_text), symbol_keys)
            last_error = None
            break
        except (ValueError, json.JSONDecodeError) as error:
            last_error = str(error)
            result["errors"].append({"attempt": attempt, "error": last_error,
                                     "raw_head": raw_text[:300]})
    result["raw_text"] = raw_text[:4000]
    if brain is None:
        result["ok"] = False
        result["error"] = last_error
        (output_dir / "brain-report.json").write_text(
            json.dumps(result, indent=1, ensure_ascii=False), encoding="utf-8",
        )
        return result
    result["ok"] = True
    result["brain"] = brain
    (output_dir / "brain-report.json").write_text(
        json.dumps(result, indent=1, ensure_ascii=False), encoding="utf-8",
    )
    (output_dir / "brain-report.md").write_text(render_brain_markdown(result), encoding="utf-8")
    log_path = output_dir / f"brain-decisions-{now.strftime('%Y-%m')}.jsonl"
    with log_path.open("a", encoding="utf-8") as handle:
        handle.write(json.dumps({
            "at": now.isoformat(), "model": model, "brain": brain,
        }, ensure_ascii=False) + "\n")
    return result


def render_brain_markdown(result: Mapping[str, Any]) -> str:
    brain = result.get("brain") or {}
    lines = [
        "# GPU Brain — AI Watch Officer", "",
        f"生成：{result.get('generated_at')}　模型：{result.get('model')}　"
        f"耗时 {result.get('latency_s')}s　**只读建议，不自动下单**", "",
        f"- 周期判断：**{brain.get('regime')}**",
        f"- 总结：{brain.get('summary')}",
        f"- 用户笔记核对：{brain.get('user_notes_check')}",
        "",
        "| 标的 | 立场 | 信心 | 止损建议 | 动作 |",
        "|---|---|---|---|---|",
    ]
    for symbol, entry in (brain.get("symbols") or {}).items():
        actions = "; ".join(
            f"{action['action']}"
            + (f"@{action['trigger']}" if action.get("trigger") is not None else "")
            + (f" {action['fraction']}" if action.get("fraction") is not None else "")
            for action in entry.get("actions", [])
        ) or "—"
        lines.append(
            f"| {symbol} | {entry.get('stance')} | {entry.get('confidence')} | "
            f"{entry.get('stop_suggestion')} | {actions} |"
        )
    for symbol, entry in (brain.get("symbols") or {}).items():
        lines += ["", f"## {symbol} 模型理由", ""]
        for action in entry.get("actions", []):
            lines.append(f"- {action['action']}：{action.get('reason')}")
    if brain.get("risks"):
        lines += ["", "## 风险提示", ""] + [f"- {risk}" for risk in brain["risks"]]
    return "\n".join(lines)


def parse_args(argv: Sequence[str] | None = None) -> argparse.Namespace:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--report", type=Path, required=True)
    parser.add_argument("--notes-dir", type=Path, required=True)
    parser.add_argument("--output-dir", type=Path, required=True)
    parser.add_argument("--brain-url", default="http://127.0.0.1:18100")
    parser.add_argument("--model", default="qwen2.5-7b-instruct")
    parser.add_argument("--now", default=None)
    parser.add_argument("--dry-run", action="store_true")
    parser.add_argument("--max-attempts", type=int, default=2)
    parser.add_argument("--timeout", type=float, default=120.0)
    parser.add_argument("--max-tokens", type=int, default=900)
    return parser.parse_args(argv)


def main(argv: Sequence[str] | None = None) -> int:
    if hasattr(sys.stdout, "reconfigure"):
        try:
            sys.stdout.reconfigure(encoding="utf-8")
        except (ValueError, OSError):
            pass
    args = parse_args(argv)
    report = json.loads(args.report.read_text(encoding="utf-8"))
    now = datetime.fromisoformat(args.now).astimezone(UTC) if args.now else None
    result = run_officer(
        report=report, notes_dir=args.notes_dir, brain_url=args.brain_url,
        model=args.model, output_dir=args.output_dir, now=now, dry_run=args.dry_run,
        max_attempts=args.max_attempts, timeout=args.timeout, max_tokens=args.max_tokens,
    )
    if args.dry_run:
        print(f"dry run: prompt written to {args.output_dir / 'brain-prompt.txt'}")
        return 0
    if not result.get("ok"):
        print(json.dumps(result, indent=1, ensure_ascii=False))
        return 2
    print(render_brain_markdown(result))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())

"""AI position monitor: latest trace + intel + read-only account snapshot -> stance and actions.

Research/monitoring only: this module never places, changes or cancels an order.
It consumes a read-only account snapshot (positions + conditional orders) and the
node's fresh 15m trace store, 4h klines and event store, then answers for each
position:

* is the fund flow / intel / web structure still on the position's side?
* is the protective stop covered, too wide or too tight?
* should the pending Turtle/conditional adds be kept or cancelled?
* what is the proposed dynamic stop (web node +/- V4h buffer)?
* what would the AI do now: hold / add allowed / reduce / exit / cancel add?

The decision rules mirror ``market_command`` (fund flow wins over intel, 24h and
72h must agree, regime and web acceptance are required for high conviction).
"""

from __future__ import annotations

import argparse
import json
import sys
from datetime import UTC, datetime
from pathlib import Path
from typing import Any, Mapping, Sequence

from .four_hour_roll import load_klines
from .market_command import (
    agreement,
    load_calendar,
    load_events,
    score_intel,
    score_structural,
    trace_metrics,
    level_map,
)
from .trace_web_4h import load_trace_bars, slice_klines

GROSS_CAP = 3.0
STOP_BAND = (0.9, 1.1)


def _account_gross(account: Mapping[str, Any]) -> float:
    return sum(
        abs(float(p.get("amt") or 0)) * float(p.get("mark") or 0)
        for p in account.get("positions", [])
    )


def position_orders(
    account: Mapping[str, Any], symbol: str, side: int,
) -> tuple[list[dict[str, Any]], list[dict[str, Any]]]:
    """Split conditional orders into protective stops and adds for one position."""
    stops: list[dict[str, Any]] = []
    adds: list[dict[str, Any]] = []
    for order in account.get("algo_orders", []):
        if order.get("symbol") != symbol or str(order.get("type", "")).upper() != "STOP_MARKET":
            continue
        order_side = str(order.get("side", "")).upper()
        record = {
            "algoId": order.get("algoId"), "side": order_side,
            "qty": abs(float(order.get("qty") or 0)),
            "trigger": float(order.get("trigger") or 0),
            "reduceOnly": bool(order.get("reduceOnly")),
        }
        if side < 0:
            (stops if order_side == "BUY" else adds).append(record)
        else:
            (stops if order_side == "SELL" else adds).append(record)
    stops.sort(key=lambda item: item["trigger"])
    return stops, adds


def position_ledger(
    *, side: int, qty: float, entry: float, stops: Sequence[Mapping[str, Any]],
) -> dict[str, Any]:
    """Locked profit L, open risk O and stop coverage, allocated to position qty."""
    remaining = qty
    locked = open_risk = 0.0
    for stop in stops:
        if remaining <= 0:
            break
        use = min(abs(float(stop["qty"])), remaining)
        trigger = float(stop["trigger"])
        value = side * use * (trigger - entry)
        if value > 0:
            locked += value
        else:
            open_risk -= value
        remaining -= use
    total_stop_qty = sum(abs(float(stop["qty"])) for stop in stops)
    coverage = total_stop_qty / qty if qty > 0 else None
    return {
        "locked_profit": round(locked, 6),
        "open_risk": round(open_risk, 6),
        "net_lock": round(locked - open_risk, 6),
        "covered_qty": round(qty - remaining, 6),
        "stop_qty_total": round(total_stop_qty, 6),
        "coverage": round(coverage, 3) if coverage is not None else None,
    }


def evaluate_position(
    *, side: int, qty: float, entry: float, mark: float, stops: Sequence[Mapping[str, Any]],
    adds: Sequence[Mapping[str, Any]], analysis: Mapping[str, Any],
) -> dict[str, Any]:
    """Return stance/actions for one open position from the market analysis."""
    metrics = analysis["trace"]
    levels = analysis["levels"]
    intel = analysis["intel"]
    flow = float(metrics["flow_score"])
    flow_72 = float(metrics.get("flow_score_72h") or 0.0)
    momentum = float(metrics["momentum_score"])
    intel_score = float(intel.get("score") or 0.0)
    vol = float(levels.get("v4h_pct") or 0.0) / 100
    web = levels.get("web") or {}
    support = web.get("latest_support")
    resistance = web.get("latest_resistance")
    support_age = web.get("latest_support_age_h")
    resistance_age = web.get("latest_resistance_age_h")
    ledger = position_ledger(side=side, qty=qty, entry=entry, stops=stops)
    support_score = side * (0.45 * flow + 0.20 * flow_72 + 0.25 * momentum + 0.10 * intel_score)
    anchor = resistance if side < 0 else support
    anchor_age = resistance_age if side < 0 else support_age
    if side < 0:
        price_reclaimed = bool(resistance and mark > float(resistance))
        proposed_stop = (
            float(resistance) * (1 + vol)
            if resistance and anchor_age is not None and anchor_age <= 24 else None
        )
    else:
        price_reclaimed = bool(support and mark < float(support))
        proposed_stop = (
            float(support) * (1 - vol)
            if support and anchor_age is not None and anchor_age <= 24 else None
        )
    flow_against = side * flow <= -0.15
    momentum_against = side * momentum <= -0.15
    invalidation_reasons: list[str] = []
    if price_reclaimed:
        invalidation_reasons.append("price crossed the latest accepted web node")
    if flow_against:
        invalidation_reasons.append("24h fund flow turned against the position")
    if momentum_against:
        invalidation_reasons.append("momentum turned against the position")
    invalidated = price_reclaimed or (flow_against and momentum_against)
    if not invalidated and side * intel_score <= -0.30 and side * flow <= -0.15:
        invalidated = True
        invalidation_reasons.append("intel and flow both against the position")

    reasons: list[str] = []
    actions: list[dict[str, Any]] = []
    if invalidated:
        stance = "reduce_or_exit"
        reasons.extend(invalidation_reasons)
        actions.append({
            "action": "reduce", "priority": "high", "symbol_side": side,
            "detail": "consider cutting 50% and cancelling pending adds; re-evaluate after the next 4h close",
        })
        for order in adds:
            actions.append({
                "action": "cancel_add", "priority": "high", "algoId": order.get("algoId"),
                "trigger": order.get("trigger"), "detail": "thesis invalidated; cancel the pending add",
            })
    else:
        fresh_top = anchor is not None and anchor_age is not None and anchor_age <= 24
        if support_score >= 0.25 and ledger["net_lock"] > 0 and fresh_top:
            stance = "add_allowed"
            reasons.append("flow/momentum/intel support the position and locked profit exceeds open risk")
            actions.append({
                "action": "allow_add", "priority": "medium",
                "detail": "D+ add is permitted only through a fresh accepted node, max 6 tranches, 1.5xATR spacing",
            })
        elif support_score >= 0.15 and not price_reclaimed:
            stance = "hold"
            reasons.append("fund flow and structure still support the position; no D+ budget yet")
        else:
            stance = "hold" if support_score > -0.15 else "reduce_or_exit"
            reasons.append("signals are mixed or weakening")
            if stance == "reduce_or_exit":
                actions.append({
                    "action": "reduce", "priority": "medium",
                    "detail": "position-side score is negative: trim or tighten stop",
                })
        if proposed_stop is not None:
            if side < 0 and proposed_stop <= mark * 1.001:
                proposed_stop = None
            elif side > 0 and proposed_stop >= mark * 0.999:
                proposed_stop = None
            if proposed_stop is not None:
                actions.append({
                    "action": "move_stop", "priority": "medium",
                    "detail": f"web node {anchor} +/- V4h buffer -> {proposed_stop:.4f}; "
                              "ratchet only, never loosen",
                })
        for order in adds:
            keep = support_score >= 0.05 and not invalidated
            actions.append({
                "action": "keep_add" if keep else "cancel_add",
                "priority": "low" if keep else "high",
                "algoId": order.get("algoId"), "trigger": order.get("trigger"),
                "detail": "add node still aligned with the flow" if keep
                else "add node no longer aligned with the flow",
            })
    coverage = ledger["coverage"]
    if coverage is not None and coverage < STOP_BAND[0]:
        actions.append({"action": "add_protective_stop", "priority": "high",
                        "detail": f"stop coverage {coverage} is below 1.0 of the position"})
    elif coverage is not None and coverage > STOP_BAND[1]:
        actions.append({"action": "trim_stop_qty", "priority": "medium",
                        "detail": f"stop coverage {coverage} exceeds the position (over-hedged)"})
    return {
        "side": "short" if side < 0 else "long", "qty": qty, "entry": entry, "mark": mark,
        "support_score": round(support_score, 4),
        "stance": stance, "reasons": reasons if reasons else ["signals are not aligned"],
        "actions": actions, "ledger": ledger, "proposed_stop": proposed_stop,
        "web_anchor": anchor, "web_anchor_age_h": anchor_age,
    }


def analyse_market(
    *, symbol: str, trace_rows: Sequence[Mapping[str, Any]],
    klines: Sequence[Sequence[float]], events: Sequence[Mapping[str, Any]],
    calendar: Sequence[Mapping[str, Any]], now: datetime,
) -> dict[str, Any]:
    ticker = symbol.replace("USDT", "")
    metrics = trace_metrics(trace_rows, now)
    levels = level_map(trace_rows, klines, now)
    intel = score_intel(events, ticker, now)
    structural = score_structural(calendar, ticker, now)
    agree = agreement(intel, metrics["flow_score"], metrics["momentum_score"],
                      metrics.get("flow_score_72h") or 0.0)
    return {
        "ticker": ticker, "intel": intel, "structural": structural,
        "trace": metrics, "levels": levels, "agreement": agree,
    }


def evaluate_position_from_account(
    *, symbol: str, account: Mapping[str, Any], analysis: Mapping[str, Any],
    events: Sequence[Mapping[str, Any]], now: datetime,
) -> dict[str, Any] | None:
    position = next(
        (p for p in account.get("positions", [])
         if p.get("symbol") == symbol and abs(float(p.get("amt") or 0)) > 0), None,
    )
    if position is None:
        return None
    side = 1 if float(position.get("amt")) > 0 else -1
    qty = abs(float(position.get("amt")))
    entry = float(position.get("entry") or 0)
    mark = float(position.get("mark") or 0)
    stops, adds = position_orders(account, symbol, side)
    if analysis is not None:
        result = evaluate_position(
            side=side, qty=qty, entry=entry, mark=mark, stops=stops, adds=adds,
            analysis=analysis,
        )
    else:
        ticker = symbol.replace("USDT", "")
        intel = score_intel(events, ticker, now)
        intel_score = float(intel.get("score") or 0.0)
        ledger = position_ledger(side=side, qty=qty, entry=entry, stops=stops)
        stance = "hold"
        reasons = ["no trace/flow coverage for this symbol (equities are intel-only)"]
        actions: list[dict[str, Any]] = []
        if side * intel_score <= -0.35:
            stance = "reduce_or_exit"
            reasons.append("strong news intel is against the position; no fund-flow confirmation available")
            actions.append({"action": "reduce", "priority": "high",
                            "detail": "consider trimming; stock flow data is not collected yet"})
        for order in adds:
            actions.append({"action": "keep_add", "priority": "low",
                            "algoId": order.get("algoId"), "trigger": order.get("trigger"),
                            "detail": "no flow verification available for this symbol"})
        coverage = ledger["coverage"]
        if coverage is not None and coverage < STOP_BAND[0]:
            actions.append({"action": "add_protective_stop", "priority": "high",
                            "detail": f"stop coverage {coverage} below position"})
        elif coverage is not None and coverage > STOP_BAND[1]:
            actions.append({"action": "trim_stop_qty", "priority": "medium",
                            "detail": f"stop coverage {coverage} exceeds position"})
        result = {
            "side": "short" if side < 0 else "long", "qty": qty, "entry": entry,
            "mark": mark, "intel": intel, "stance": stance, "reasons": reasons,
            "actions": actions, "ledger": ledger, "proposed_stop": None,
            "support_score": None,
        }
    result["symbol"] = symbol
    result["intel"] = analysis["intel"] if analysis is not None else result.get("intel")
    return result


def build_report(
    *, trace_dir: Path, kline_dir: Path, events_dir: Path, account: Mapping[str, Any],
    symbols: Sequence[str] = ("BTCUSDT", "ETHUSDT"), calendar: Sequence[Mapping[str, Any]] = (),
    now: datetime | None = None, intel_days: int = 14,
) -> dict[str, Any]:
    now = now or datetime.now(UTC)
    events = load_events(events_dir, now, days=intel_days)
    account_positions = {
        p.get("symbol") for p in account.get("positions", [])
        if abs(float(p.get("amt") or 0)) > 0
    }
    trace_symbols = [s for s in symbols if (Path(trace_dir) / s).exists()]
    report: dict[str, Any] = {
        "generated_at": now.isoformat(), "research_only": True, "order_permission": False,
        "account": {
            "wallet": account.get("wallet"), "available": account.get("available"),
            "unrealized": account.get("unrealized"),
            "gross_notional": round(_account_gross(account), 2),
            "gross_leverage": (
                round(_account_gross(account) / float(account.get("wallet")), 3)
                if account.get("wallet") else None
            ),
            "checks": [
                {"check": "gross_leverage_le_3x",
                 "ok": _account_gross(account) <= GROSS_CAP * float(account.get("wallet") or 0),
                 "detail": f"gross {_account_gross(account):.2f} vs cap 3x wallet"},
                {"check": "available_margin_ge_20pct",
                 "ok": float(account.get("available") or 0) >= 0.2 * float(account.get("wallet") or 0),
                 "detail": f"available {account.get('available')}"},
            ],
        },
        "symbols": {}, "positions": {},
    }
    for symbol in trace_symbols:
        rows = load_trace_bars(trace_dir, symbol)
        klines = slice_klines(rows, load_klines(Path(kline_dir) / f"{symbol}-4h.json"))
        analysis = analyse_market(
            symbol=symbol, trace_rows=rows, klines=klines, events=events,
            calendar=calendar, now=now,
        )
        report["symbols"][symbol] = analysis
        position_eval = evaluate_position_from_account(
            symbol=symbol, account=account, analysis=analysis, events=events, now=now,
        )
        if position_eval is not None:
            report["positions"][symbol] = position_eval
    for symbol in sorted(account_positions - set(trace_symbols)):
        position_eval = evaluate_position_from_account(
            symbol=symbol, account=account, analysis=None, events=events, now=now,
        )
        if position_eval is not None:
            report["positions"][symbol] = position_eval
    return report


def render_markdown(report: Mapping[str, Any]) -> str:
    lines = [
        "# AI Position Monitor", "",
        f"生成：{report['generated_at']}　**只读监控；不会自动下单**", "",
        "## 账户", "",
        f"- 钱包 {report['account']['wallet']} USDT，可用 {report['account']['available']} USDT，"
        f"毛名义 {report['account']['gross_notional']} USDT（{report['account']['gross_leverage']}×）",
    ]
    for check in report["account"]["checks"]:
        lines.append(f"- [{'通过' if check['ok'] else '未通过'}] {check['check']}：{check['detail']}")
    for symbol, analysis in report["symbols"].items():
        trace = analysis["trace"]
        levels = analysis["levels"]
        intel = analysis["intel"]
        lines += [
            "", f"## {symbol} 市场", "",
            f"- 情报：{intel['score']:+.3f}（{intel['count']} 条）　"
            f"flow 24h/72h：{trace['flow_score']:+.3f} / {trace.get('flow_score_72h', 0):+.3f}　"
            f"momentum：{trace['momentum_score']:+.3f}　regime：{trace.get('regime')}",
            f"- 验证：{analysis['agreement']['status']}（{analysis['agreement']['note']}）",
            f"- 价格 {levels['price']}；阻力 {levels['nearest_resistance']}"
            f"（+{levels['resistance_gap_pct']}%）；支撑 {levels['nearest_support']}"
            f"（-{levels['support_gap_pct']}%）",
            f"- 蛛网支撑 {levels['web']['latest_support']} / 阻力 {levels['web']['latest_resistance']}"
            f"（年龄 支撑 {levels['web']['latest_support_age_h']}h / 阻力 {levels['web']['latest_resistance_age_h']}h）",
        ]
    for symbol, position in report["positions"].items():
        ledger = position["ledger"]
        lines += [
            "", f"## {symbol} 持仓 · AI 判断", "",
            f"- 方向 {position['side']} {position['qty']} 币，开仓 {position['entry']}，"
            f"现价 {position['mark']}，支持分 {position.get('support_score')}",
            f"- **立场：{position['stance']}**",
            f"- 锁定利润 {ledger['locked_profit']}，开放风险 {ledger['open_risk']}，"
            f"净锁 {ledger['net_lock']}，止损覆盖 {ledger['coverage']}",
            f"- 建议动态止损 {position.get('proposed_stop')}（蛛网节点 {position.get('web_anchor')}）",
        ]
        for reason in position["reasons"]:
            lines.append(f"- 依据：{reason}")
        for action in position["actions"]:
            extra = ""
            if action.get("algoId") is not None:
                extra = f" [algoId {action['algoId']}, 触发 {action.get('trigger')}]"
            lines.append(f"- 动作[{action['priority']}] {action['action']}：{action['detail']}{extra}")
    return "\n".join(lines)


def parse_args(argv: Sequence[str] | None = None) -> argparse.Namespace:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--trace-dir", type=Path, required=True)
    parser.add_argument("--kline-dir", type=Path, required=True)
    parser.add_argument("--events-dir", type=Path, required=True)
    parser.add_argument("--account-json", type=Path, required=True)
    parser.add_argument("--output-dir", type=Path, required=True)
    parser.add_argument("--symbols", default="BTCUSDT,ETHUSDT")
    parser.add_argument("--calendar", type=Path, default=None)
    parser.add_argument("--intel-days", type=int, default=14)
    parser.add_argument("--now", default=None)
    return parser.parse_args(argv)


def main(argv: Sequence[str] | None = None) -> int:
    if hasattr(sys.stdout, "reconfigure"):
        try:
            sys.stdout.reconfigure(encoding="utf-8")
        except (ValueError, OSError):
            pass
    args = parse_args(argv)
    account = json.loads(args.account_json.read_text(encoding="utf-8"))
    symbols = [item.strip() for item in args.symbols.split(",") if item.strip()]
    calendar = load_calendar(args.calendar)
    now = datetime.fromisoformat(args.now).astimezone(UTC) if args.now else None
    report = build_report(
        trace_dir=args.trace_dir, kline_dir=args.kline_dir, events_dir=args.events_dir,
        account=account, symbols=symbols, calendar=calendar, now=now,
        intel_days=args.intel_days,
    )
    args.output_dir.mkdir(parents=True, exist_ok=True)
    (args.output_dir / "ai-monitor-report.json").write_text(
        json.dumps(report, indent=1, ensure_ascii=False), encoding="utf-8",
    )
    markdown = render_markdown(report)
    (args.output_dir / "ai-monitor-report.md").write_text(markdown, encoding="utf-8")
    log_path = args.output_dir / f"decisions-{datetime.now(UTC).strftime('%Y-%m')}.jsonl"
    with log_path.open("a", encoding="utf-8") as handle:
        handle.write(json.dumps({
            "at": report["generated_at"],
            "positions": {
                symbol: {"stance": position["stance"], "actions": position["actions"]}
                for symbol, position in report["positions"].items()
            },
        }, ensure_ascii=False) + "\n")
    print(markdown)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())

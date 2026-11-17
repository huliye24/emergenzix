#!/usr/bin/env python3
"""Describe market-trace events and confirmed price legs from frozen 15m data."""

from __future__ import annotations

import argparse
import gzip
import hashlib
import json
from datetime import datetime, timedelta, timezone
from pathlib import Path


STEP = 900_000
FOUR_HOURS = 16 * STEP
BEIJING = timezone(timedelta(hours=8))


def load_verified(path: Path) -> tuple[list[dict], dict]:
    manifest_path = path.with_suffix(".manifest.json")
    manifest = json.loads(manifest_path.read_text(encoding="utf-8"))
    if manifest.get("protocol") != "eth-market-trace-15m-v1":
        raise ValueError("unexpected dataset protocol")
    if manifest.get("order_permission") is not False:
        raise ValueError("dataset does not fail closed")
    if hashlib.sha256(path.read_bytes()).hexdigest() != manifest.get("data_sha256"):
        raise ValueError("dataset hash mismatch")
    with gzip.open(path, "rt", encoding="utf-8") as stream:
        rows = [json.loads(line) for line in stream]
    if len(rows) != manifest["rows"] or any(
        b["open_ms"] - a["open_ms"] != STEP for a, b in zip(rows, rows[1:])
    ):
        raise ValueError("dataset is not consecutive")
    return rows, manifest


def iso_beijing(ms: int) -> str:
    return datetime.fromtimestamp(ms / 1000, timezone.utc).astimezone(BEIJING).isoformat()


def enrich(rows: list[dict]) -> list[dict]:
    result = []
    for i, source in enumerate(rows):
        row = dict(source)
        row["spot_quote"] = row["spot_buy_usdt"] + row["spot_sell_usdt"]
        row["perp_quote"] = row["perp_buy_usdt"] + row["perp_sell_usdt"]
        row["return_pct"] = (row["close"] / row["open"] - 1) * 100
        row["oi_change_pct"] = ((row["oi_eth"] / rows[i - 1]["oi_eth"] - 1) * 100
                                if i else None)
        if i >= 6:
            row["spot_ratio"] = row["spot_quote"] / (
                sum(r["spot_buy_usdt"] + r["spot_sell_usdt"] for r in rows[i - 6:i]) / 6)
            row["perp_ratio"] = row["perp_quote"] / (
                sum(r["perp_buy_usdt"] + r["perp_sell_usdt"] for r in rows[i - 6:i]) / 6)
        else:
            row["spot_ratio"] = row["perp_ratio"] = None
        result.append(row)
    return result


def event_points(rows: list[dict]) -> list[dict]:
    events = []
    for row in rows:
        spot = row["spot_ratio"] is not None and row["spot_ratio"] >= 1.8
        oi = (row["oi_change_pct"] is not None
              and row["perp_ratio"] is not None
              and abs(row["oi_change_pct"]) >= .5
              and row["perp_ratio"] >= 1.8)
        if not (spot or oi):
            continue
        kinds = []
        if spot:
            kinds.append("SPOT_TURNOVER")
        if oi:
            kinds.append("OI_OPEN_CANDIDATE" if row["oi_change_pct"] > 0
                         else "OI_CLOSE_CANDIDATE")
        if spot and oi:
            kinds.append("SYNCHRONOUS_SPOT_OI")
        if oi and row["oi_change_pct"] > 0:
            regime = "LEVERAGED_RISE" if row["return_pct"] >= 0 else "BEARISH_BUILD_CANDIDATE"
        elif oi:
            regime = "DELEVERAGING_RISE_CANDIDATE" if row["return_pct"] >= 0 else "LONG_LIQUIDATION_CANDIDATE"
        elif row["return_pct"] > 0 and row["spot_buy_usdt"] / row["spot_quote"] >= .55:
            regime = "SPOT_BUY_IMPULSE"
        elif row["return_pct"] < 0 and row["spot_buy_usdt"] / row["spot_quote"] <= .45:
            regime = "SPOT_SELL_IMPULSE"
        else:
            regime = "HIGH_TURNOVER_MIXED"
        strength = (int(spot and oi) * 2 + int(row["spot_ratio"] >= 3)
                    + int(row["perp_ratio"] >= 3)
                    + int(abs(row["oi_change_pct"]) >= 1)
                    + int(abs(row["spot_buy_usdt"] / row["spot_quote"] - .5) >= .1))
        events.append({
            "open_ms": row["open_ms"], "open_beijing": iso_beijing(row["open_ms"]),
            "price": row["close"], "return_percent": round(row["return_pct"], 4),
            "spot_turnover_ratio": round(row["spot_ratio"], 3),
            "perpetual_turnover_ratio": round(row["perp_ratio"], 3),
            "oi_change_percent": round(row["oi_change_pct"], 4),
            "spot_taker_buy_share": round(row["spot_buy_usdt"] / row["spot_quote"], 4),
            "kinds": kinds, "trace_regime": regime, "strength_score": strength,
        })
    return events


def four_hour_bars(rows: list[dict]) -> list[dict]:
    groups: dict[int, list[dict]] = {}
    for row in rows:
        groups.setdefault(row["open_ms"] // FOUR_HOURS * FOUR_HOURS, []).append(row)
    result = []
    for at, group in sorted(groups.items()):
        if len(group) != 16:
            continue
        result.append({"open_ms": at, "open": group[0]["open"],
                       "high": max(x["high"] for x in group),
                       "low": min(x["low"] for x in group),
                       "close": group[-1]["close"]})
    return result


def confirmed_legs(bars: list[dict], reversal=.03, bar_ms=FOUR_HOURS) -> list[dict]:
    if len(bars) < 2:
        return []
    direction = 0
    start = extreme = 0
    pivots = [0]
    for i in range(1, len(bars)):
        price = bars[i]["close"]
        start_price = bars[start]["close"]
        if direction == 0:
            if price / start_price - 1 >= reversal:
                direction, extreme = 1, i
            elif price / start_price - 1 <= -reversal:
                direction, extreme = -1, i
            continue
        extreme_price = bars[extreme]["close"]
        if direction == 1:
            if price >= extreme_price:
                extreme = i
            elif price / extreme_price - 1 <= -reversal:
                pivots.append(extreme)
                start = extreme
                direction, extreme = -1, i
        else:
            if price <= extreme_price:
                extreme = i
            elif price / extreme_price - 1 >= reversal:
                pivots.append(extreme)
                start = extreme
                direction, extreme = 1, i
    if pivots[-1] != len(bars) - 1:
        pivots.append(len(bars) - 1)
    legs = []
    for number, (a, b) in enumerate(zip(pivots, pivots[1:]), 1):
        change = (bars[b]["close"] / bars[a]["close"] - 1) * 100
        legs.append({"round": number, "start_ms": bars[a]["open_ms"] + bar_ms,
                     "end_ms": bars[b]["open_ms"] + bar_ms,
                     "start_beijing": iso_beijing(bars[a]["open_ms"] + bar_ms),
                     "end_beijing": iso_beijing(bars[b]["open_ms"] + bar_ms),
                     "start_price": bars[a]["close"], "end_price": bars[b]["close"],
                     "change_percent": round(change, 3),
                     "direction": "UP" if change > 0 else "DOWN"})
    return legs


def event_clusters(events: list[dict], maximum_gap_ms=3_600_000) -> list[dict]:
    clusters = []
    for event in events:
        if not clusters or event["open_ms"] - clusters[-1][-1]["open_ms"] > maximum_gap_ms:
            clusters.append([event])
        else:
            clusters[-1].append(event)
    result = []
    for number, group in enumerate(clusters, 1):
        regimes = {}
        for event in group:
            regimes[event["trace_regime"]] = regimes.get(event["trace_regime"], 0) + 1
        result.append({
            "cluster": number, "start_beijing": group[0]["open_beijing"],
            "end_beijing": group[-1]["open_beijing"], "event_count": len(group),
            "start_price": group[0]["price"], "end_price": group[-1]["price"],
            "price_change_percent": round((group[-1]["price"] / group[0]["price"] - 1) * 100, 3),
            "max_spot_turnover_ratio": max(e["spot_turnover_ratio"] for e in group),
            "max_perpetual_turnover_ratio": max(e["perpetual_turnover_ratio"] for e in group),
            "max_absolute_oi_change_percent": max(abs(e["oi_change_percent"]) for e in group),
            "maximum_strength_score": max(e["strength_score"] for e in group),
            "dominant_regime": max(regimes, key=regimes.get), "regime_counts": regimes,
        })
    return result


def summarize_legs(legs: list[dict], selected: list[dict], events: list[dict]) -> None:
    for leg in legs:
        within = [r for r in selected if leg["start_ms"] <= r["open_ms"] < leg["end_ms"]]
        leg_events = [e for e in events if leg["start_ms"] <= e["open_ms"] < leg["end_ms"]]
        if not within:
            leg.update({"oi_change_percent": 0.0, "spot_taker_buy_share": .5,
                        "abnormal_event_count": 0, "synchronous_event_count": 0})
            continue
        leg["oi_change_percent"] = round((within[-1]["oi_eth"] / within[0]["oi_eth"] - 1) * 100, 3)
        leg["spot_taker_buy_share"] = round(
            sum(r["spot_buy_usdt"] for r in within) / sum(r["spot_quote"] for r in within), 4)
        leg["abnormal_event_count"] = len(leg_events)
        leg["synchronous_event_count"] = sum("SYNCHRONOUS_SPOT_OI" in e["kinds"] for e in leg_events)


def analyze(rows: list[dict], manifest: dict, start_ms: int, end_ms: int) -> dict:
    all_rows = enrich(rows)
    selected = [r for r in all_rows if start_ms <= r["open_ms"] < end_ms]
    if not selected or selected[0]["open_ms"] != start_ms or selected[-1]["open_ms"] != end_ms - STEP:
        raise ValueError("requested interval is incomplete")
    events = event_points(selected)
    legs = confirmed_legs(four_hour_bars(selected))
    micro_legs = confirmed_legs(selected, reversal=.01, bar_ms=STEP)
    summarize_legs(legs, selected, events)
    summarize_legs(micro_legs, selected, events)
    overall_change = (selected[-1]["close"] / selected[0]["open"] - 1) * 100
    return {
        "protocol": "emergenzix-market-trace-cycle-analysis-v1",
        "mode": "PAPER_RESEARCH", "symbol": manifest["symbol"], "timeframe": "15m",
        "source_dataset_sha256": manifest["data_sha256"],
        "interval": {"start_beijing": iso_beijing(start_ms),
                     "end_exclusive_beijing": iso_beijing(end_ms), "rows": len(selected)},
        "parameters": {"spot_turnover_ratio": 1.8, "perpetual_turnover_ratio": 1.8,
                       "absolute_oi_change_percent": .5, "trend_bar": "4h",
                       "confirmed_reversal_percent": 3.0,
                       "micro_trend_bar": "15m", "micro_confirmed_reversal_percent": 1.0,
                       "event_cluster_maximum_gap_minutes": 60},
        "overall": {"start_price": selected[0]["open"], "end_price": selected[-1]["close"],
                    "price_change_percent": round(overall_change, 3),
                    "oi_change_percent": round((selected[-1]["oi_eth"] / selected[0]["oi_eth"] - 1) * 100, 3),
                    "direction": "UP" if overall_change > 0 else "DOWN",
                    "event_count": len(events),
                    "synchronous_event_count": sum("SYNCHRONOUS_SPOT_OI" in e["kinds"] for e in events)},
        "trend_rounds": legs, "micro_trend_rounds_15m": micro_legs,
        "event_clusters_1h": event_clusters(events), "market_trace_points": events,
        "limitations": ["Confirmed 3% reversals are descriptive and use later prices.",
                        "OI does not reveal long or short direction.",
                        "Market-trace points are observations, not entries or orders."],
        "automatic_promotion": False, "position_permission": False, "order_permission": False,
    }


def render_markdown(report: dict) -> str:
    o = report["overall"]
    lines = [f"# {report['symbol']} 市场痕迹周期分析", "",
             "**状态：描述性 PAPER_RESEARCH，不是交易信号。**", "",
             f"区间：{report['interval']['start_beijing']} 至 {report['interval']['end_exclusive_beijing']}（右开）。",
             f"全段价格 {o['start_price']:.2f} → {o['end_price']:.2f}（{o['price_change_percent']:+.3f}%），"
             f"OI {o['oi_change_percent']:+.3f}%；方向 `{o['direction']}`。", "",
             "## 趋势轮次", "",
             "| 轮次 | 时间 | 方向 | 价格 | 涨跌 | OI | 现货主动买占比 | 异常点/同步点 |",
             "| ---: | --- | --- | ---: | ---: | ---: | ---: | ---: |"]
    for leg in report["trend_rounds"]:
        lines.append(f"| {leg['round']} | {leg['start_beijing'][5:16]}–{leg['end_beijing'][5:16]} | "
                     f"{leg['direction']} | {leg['start_price']:.2f}→{leg['end_price']:.2f} | "
                     f"{leg['change_percent']:+.3f}% | {leg['oi_change_percent']:+.3f}% | "
                     f"{leg['spot_taker_buy_share']:.2%} | {leg['abnormal_event_count']}/{leg['synchronous_event_count']} |")
    lines += ["", "## 15分钟微趋势轮次（1%反转确认）", "",
              "| 微轮次 | 时间 | 方向 | 价格 | 涨跌 | OI | 主动买占比 | 异常点/同步点 |",
              "| ---: | --- | --- | ---: | ---: | ---: | ---: | ---: |"]
    for leg in report["micro_trend_rounds_15m"]:
        lines.append(f"| {leg['round']} | {leg['start_beijing'][5:16]}–{leg['end_beijing'][5:16]} | "
                     f"{leg['direction']} | {leg['start_price']:.2f}→{leg['end_price']:.2f} | "
                     f"{leg['change_percent']:+.3f}% | {leg['oi_change_percent']:+.3f}% | "
                     f"{leg['spot_taker_buy_share']:.2%} | {leg['abnormal_event_count']}/{leg['synchronous_event_count']} |")
    lines += ["", "## 一小时事件簇", "",
              "| 簇 | 时间 | 主导痕迹 | 事件数 | 价格变化 | 最大现货/合约倍数 | 最大OI变化 | 强度 |",
              "| ---: | --- | --- | ---: | ---: | ---: | ---: | ---: |"]
    for cluster in report["event_clusters_1h"]:
        lines.append(f"| {cluster['cluster']} | {cluster['start_beijing'][5:16]}–{cluster['end_beijing'][5:16]} | "
                     f"{cluster['dominant_regime']} | {cluster['event_count']} | {cluster['price_change_percent']:+.3f}% | "
                     f"{cluster['max_spot_turnover_ratio']:.2f}×/{cluster['max_perpetual_turnover_ratio']:.2f}× | "
                     f"{cluster['max_absolute_oi_change_percent']:.3f}% | {cluster['maximum_strength_score']} |")
    lines += ["", "## 市场痕迹点位", "",
              "| 北京时间 | 痕迹分类 | 类型 | 强度 | 价格 | 单根涨跌 | 现货倍数 | 合约倍数 | OI变化 | 主动买占比 |",
              "| --- | --- | --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |"]
    for event in report["market_trace_points"]:
        lines.append(f"| {event['open_beijing'][5:16]} | {event['trace_regime']} | {'+'.join(event['kinds'])} | "
                     f"{event['strength_score']} | {event['price']:.2f} | "
                     f"{event['return_percent']:+.3f}% | {event['spot_turnover_ratio']:.2f}× | "
                     f"{event['perpetual_turnover_ratio']:.2f}× | {event['oi_change_percent']:+.3f}% | "
                     f"{event['spot_taker_buy_share']:.2%} |")
    lines += ["", "## 限制", "",
              "3%主轮次和1%微轮次均用于事后结构描述，需要后续价格确认；OI 不区分多空；强度分数不是胜率；所有点位均不授予下单权限。", ""]
    return "\n".join(lines)


def parse_ms(value: str) -> int:
    return int(datetime.fromisoformat(value).timestamp() * 1000)


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--data", type=Path, required=True)
    parser.add_argument("--start", required=True, help="timezone-aware ISO timestamp")
    parser.add_argument("--end", required=True, help="exclusive timezone-aware ISO timestamp")
    parser.add_argument("--json-output", type=Path, required=True)
    parser.add_argument("--markdown-output", type=Path, required=True)
    args = parser.parse_args()
    rows, manifest = load_verified(args.data)
    report = analyze(rows, manifest, parse_ms(args.start), parse_ms(args.end))
    args.json_output.parent.mkdir(parents=True, exist_ok=True)
    args.markdown_output.parent.mkdir(parents=True, exist_ok=True)
    args.json_output.write_text(json.dumps(report, indent=2, sort_keys=True) + "\n", encoding="utf-8")
    args.markdown_output.write_text(render_markdown(report), encoding="utf-8")
    print(json.dumps(report["overall"], sort_keys=True))


if __name__ == "__main__":
    main()

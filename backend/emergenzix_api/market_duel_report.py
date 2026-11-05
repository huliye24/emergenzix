"""Deterministic, read-only four-hour long/short market duel report."""

from __future__ import annotations

import argparse
import json
import math
from datetime import datetime, timezone
from pathlib import Path
from typing import Any, Mapping

import httpx

from .market_battlefield import build_market_battlefield
from .scenarios import analyze_scenarios
from .schemas import Bar
from .strategy_evidence_pipeline import canonical_sha256


SCHEMA_VERSION = "emergenzix-market-duel-report/v1"
REST_BASE = "https://fapi.binance.com"


def fetch_public_four_hour_snapshot(symbol: str = "BTCUSDT") -> dict[str, Any]:
    """Fetch one bounded public snapshot without credentials or account APIs."""
    symbol = symbol.upper()
    if symbol not in {"BTCUSDT", "ETHUSDT", "BNBUSDT", "SOLUSDT"}:
        raise ValueError("unsupported duel symbol")
    requests = (
        ("klines", "/fapi/v1/klines", {"symbol": symbol, "interval": "4h", "limit": 120}),
        ("depth", "/fapi/v1/depth", {"symbol": symbol, "limit": 1000}),
        ("trades", "/fapi/v1/aggTrades", {"symbol": symbol, "limit": 1000}),
        ("open_interest", "/fapi/v1/openInterest", {"symbol": symbol}),
        ("open_interest_history", "/futures/data/openInterestHist", {"symbol": symbol, "period": "4h", "limit": 2}),
        ("premium", "/fapi/v1/premiumIndex", {"symbol": symbol}),
        ("global_long_short", "/futures/data/globalLongShortAccountRatio", {"symbol": symbol, "period": "4h", "limit": 1}),
        ("top_account_long_short", "/futures/data/topLongShortAccountRatio", {"symbol": symbol, "period": "4h", "limit": 1}),
        ("top_position_long_short", "/futures/data/topLongShortPositionRatio", {"symbol": symbol, "period": "4h", "limit": 1}),
        ("taker_buy_sell", "/futures/data/takerlongshortRatio", {"symbol": symbol, "period": "4h", "limit": 1}),
    )
    result: dict[str, Any] = {
        "source": "binance_usdm_public_rest",
        "symbol": symbol,
        "timeframe": "4h",
        "observed_at": datetime.now(timezone.utc).isoformat(),
    }
    with httpx.Client(timeout=httpx.Timeout(20.0)) as client:
        for name, path, params in requests:
            response = client.get(f"{REST_BASE}{path}", params=params)
            response.raise_for_status()
            result[name] = response.json()
    return result


def build_four_hour_duel_report(snapshot: Mapping[str, Any]) -> dict[str, Any]:
    """Combine completed 4h candles, visible depth and derivatives evidence."""
    if snapshot.get("timeframe") != "4h":
        raise ValueError("market duel report requires 4h data")
    klines = snapshot.get("klines")
    if not isinstance(klines, list) or len(klines) < 52:
        raise ValueError("at least 52 futures klines are required")
    observed_ms = _iso_to_ms(str(snapshot.get("observed_at")))
    completed_rows = [row for row in klines if int(row[6]) <= observed_ms]
    if len(completed_rows) < 51:
        raise ValueError("at least 51 completed futures klines are required")
    bars = [_bar(row) for row in completed_rows]
    scenario = analyze_scenarios(bars, lookback=20)
    latest = bars[-1]
    previous = bars[-2]
    price_change = latest.close / previous.close - 1.0
    atr_fraction = scenario.atr / latest.close

    oi_history = snapshot.get("open_interest_history")
    if not isinstance(oi_history, list) or len(oi_history) < 2:
        raise ValueError("two open-interest observations are required")
    oi_previous = float(oi_history[-2]["sumOpenInterest"])
    oi_now = float(snapshot["open_interest"]["openInterest"])
    funding_rate = float(snapshot["premium"]["lastFundingRate"])
    normalized = {
        "observed_at": snapshot["observed_at"],
        "symbol": snapshot["symbol"],
        "bids": snapshot["depth"]["bids"],
        "asks": snapshot["depth"]["asks"],
        "trades": [
            {
                "price": row["p"],
                "quantity": row["q"],
                "aggressor_side": "SELL" if bool(row["m"]) else "BUY",
            }
            for row in snapshot["trades"]
        ],
        "derivatives": {
            "open_interest": oi_now,
            "open_interest_previous": oi_previous,
            "funding_rate": funding_rate,
        },
    }
    battlefield = build_market_battlefield(normalized)
    flow = float(battlefield["flow"]["imbalance"])
    depth = float(battlefield["liquidity"]["depth_imbalance"])
    taker_ratio = _ratio(snapshot, "taker_buy_sell", "buySellRatio")
    taker_signal = (taker_ratio - 1.0) / (taker_ratio + 1.0)
    channel_position = _channel_position(latest.close, scenario.support, scenario.resistance)
    momentum = math.tanh(price_change / atr_fraction) if atr_fraction > 0 else 0.0
    oi_change = oi_now / oi_previous - 1.0
    oi_alignment = math.copysign(min(abs(oi_change) * 20.0, 1.0), price_change) if price_change else 0.0
    signed_score = (
        0.30 * flow + 0.25 * depth + 0.15 * taker_signal
        + 0.15 * channel_position + 0.10 * momentum + 0.05 * oi_alignment
    )
    signed_score = max(-1.0, min(1.0, signed_score))
    bull_score = round((signed_score + 1.0) * 50.0, 2)
    bear_score = round(100.0 - bull_score, 2)
    verdict = "BULL_PRESSURE" if bull_score >= 57 else "BEAR_PRESSURE" if bear_score >= 57 else "BALANCED_OR_CONFLICTED"

    ratios = {
        "global_accounts": _ratio(snapshot, "global_long_short", "longShortRatio"),
        "top_accounts": _ratio(snapshot, "top_account_long_short", "longShortRatio"),
        "top_positions": _ratio(snapshot, "top_position_long_short", "longShortRatio"),
        "taker_buy_sell": taker_ratio,
    }
    report = {
        "schema_version": SCHEMA_VERSION,
        "observed_at": snapshot["observed_at"],
        "symbol": snapshot["symbol"],
        "timeframe": "4h",
        "latest_completed_candle": latest.timestamp.isoformat(),
        "price": latest.close,
        "duel": {
            "bull_score": bull_score,
            "bear_score": bear_score,
            "verdict": verdict,
            "score_is_probability": False,
            "components": {
                "aggressive_flow": round(flow, 6),
                "visible_depth": round(depth, 6),
                "four_hour_taker_ratio": round(taker_signal, 6),
                "channel_position": round(channel_position, 6),
                "one_bar_momentum": round(momentum, 6),
                "open_interest_alignment": round(oi_alignment, 6),
            },
        },
        "structure": {
            "kline_support": scenario.support,
            "kline_resistance": scenario.resistance,
            "atr": scenario.atr,
            "scenario": scenario.scenario,
            "book_support": battlefield["liquidity"]["support"],
            "book_resistance": battlefield["liquidity"]["resistance"],
        },
        "orders_and_flow": {
            "aggressive_buy_notional": battlefield["flow"]["buy_notional"],
            "aggressive_sell_notional": battlefield["flow"]["sell_notional"],
            "bid_depth_1pct": battlefield["liquidity"]["bid_depth_1pct"],
            "ask_depth_1pct": battlefield["liquidity"]["ask_depth_1pct"],
            "depth_pressure": battlefield["liquidity"]["pressure"],
            "sample_trades": battlefield["flow"]["sample_trades"],
        },
        "derivatives": {
            "open_interest": oi_now,
            "open_interest_change_4h": oi_change,
            "funding_rate": funding_rate,
            "ratios": ratios,
        },
        "limitations": battlefield["limitations"] + [
            "The duel score is a deterministic evidence index, not a calibrated probability or trade signal.",
            "Visible orders can be cancelled; one snapshot cannot prove persistent support or resistance.",
            "Account ratios describe crowding and do not reveal the direction of the next price move.",
        ],
        "advisory_only": True,
        "paper_order_permission": False,
        "live_order_permission": False,
        "source_snapshot_sha256": canonical_sha256(snapshot),
    }
    report["report_sha256"] = canonical_sha256(report)
    return report


def render_markdown(report: Mapping[str, Any]) -> str:
    duel, structure = report["duel"], report["structure"]
    flow, derivatives = report["orders_and_flow"], report["derivatives"]
    return (
        f"# {report['symbol']} · 4小时多空对决\n\n"
        f"- 观察时间：`{report['observed_at']}`\n"
        f"- 最新完成 K 线：`{report['latest_completed_candle']}`\n"
        f"- 当前价格：`{report['price']}`\n"
        f"- 裁判结果：`{duel['verdict']}`（不是概率）\n\n"
        f"## 比分\n\n| 多方 | 空方 |\n| ---: | ---: |\n"
        f"| {duel['bull_score']} | {duel['bear_score']} |\n\n"
        f"## 支撑与阻力\n\n| 来源 | 支撑 | 阻力 |\n| --- | ---: | ---: |\n"
        f"| 完成 K 线结构 | {structure['kline_support']} | {structure['kline_resistance']} |\n"
        f"| 可见订单簿墙 | {structure['book_support']['price']} | {structure['book_resistance']['price']} |\n\n"
        f"## 买卖与挂单\n\n| 主动买入名义额 | 主动卖出名义额 | 1% 买盘深度 | 1% 卖盘深度 |\n"
        f"| ---: | ---: | ---: | ---: |\n"
        f"| {flow['aggressive_buy_notional']:.2f} | {flow['aggressive_sell_notional']:.2f} | "
        f"{flow['bid_depth_1pct']:.2f} | {flow['ask_depth_1pct']:.2f} |\n\n"
        f"## 衍生品\n\n- 4h OI 变化：`{derivatives['open_interest_change_4h']:.4%}`\n"
        f"- 资金费率：`{derivatives['funding_rate']:.6%}`\n"
        f"- 全市场账户多空比：`{derivatives['ratios']['global_accounts']:.4f}`\n\n"
        f"> 可见挂单可以撤销；本报告只用于研究，不授予 PAPER 或 LIVE 订单权限。\n"
    )


def _bar(row: list[Any]) -> Bar:
    return Bar.model_validate({
        "timestamp": datetime.fromtimestamp(int(row[0]) / 1000, tz=timezone.utc),
        "open": float(row[1]), "high": float(row[2]), "low": float(row[3]),
        "close": float(row[4]), "volume": float(row[5]),
    })


def _iso_to_ms(value: str) -> int:
    parsed = datetime.fromisoformat(value.replace("Z", "+00:00"))
    if parsed.tzinfo is None:
        raise ValueError("observed_at must include a timezone")
    return int(parsed.timestamp() * 1000)


def _ratio(snapshot: Mapping[str, Any], key: str, field: str) -> float:
    rows = snapshot.get(key)
    if not isinstance(rows, list) or not rows:
        raise ValueError(f"{key} is missing")
    value = float(rows[-1][field])
    if not math.isfinite(value) or value <= 0:
        raise ValueError(f"{key} ratio must be positive")
    return value


def _channel_position(price: float, support: float, resistance: float) -> float:
    width = resistance - support
    if width <= 0:
        raise ValueError("support must be below resistance")
    return max(-1.0, min(1.0, 2.0 * (price - support) / width - 1.0))


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--symbol", default="BTCUSDT")
    parser.add_argument("--output-dir", type=Path, required=True)
    args = parser.parse_args()
    snapshot = fetch_public_four_hour_snapshot(args.symbol)
    report = build_four_hour_duel_report(snapshot)
    args.output_dir.mkdir(parents=True, exist_ok=True)
    stem = f"{args.symbol.lower()}-4h-{datetime.now(timezone.utc).strftime('%Y%m%dT%H%M%SZ')}"
    json_path = args.output_dir / f"{stem}.json"
    md_path = args.output_dir / f"{stem}.md"
    json_path.write_text(json.dumps(report, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
    md_path.write_text(render_markdown(report), encoding="utf-8")
    print(json.dumps({"json": str(json_path), "markdown": str(md_path), "report_sha256": report["report_sha256"]}))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())

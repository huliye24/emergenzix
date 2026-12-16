"""BTC market-structure evolution 2021-2026: is long-horizon trend/rolling still viable?

Research only. Uses BTCUSDT USD-M futures bars:
* 1d klines 2021-01-01 .. now
* 4h klines 2021-01-01 .. now

Per calendar year it measures:
* daily trend quality: Hurst (R/S of log price), variance ratios (5/10/20d),
  lag-1 autocorrelation, Kaufman efficiency ratio, ADX(14), zigzag (10%) legs;
* 4h Donchian(20) breakout follow-through: hit rate and mean return in the
  signal direction after 4/8/16/32/48 bars, +3ATR-before-2ATR probability,
  48-bar survival, MFE/MAE;
* the repository's 4h trend engine (static / trail / trail+roll with 3xATR)
  and the fraction of campaigns that actually reached rolling adds.
"""

from __future__ import annotations

import argparse
import json
import math
import statistics
from datetime import UTC, datetime
from pathlib import Path
from typing import Any, Mapping, Sequence

from .four_hour_roll import _atr, run_four_hour_roll


def load_bars(path: Path) -> list[list[float]]:
    payload = json.loads(Path(path).read_text(encoding="utf-8"))
    return payload["bars"]


def _year(ms: int) -> int:
    return datetime.fromtimestamp(ms / 1000, tz=UTC).year


def _returns(closes: Sequence[float]) -> list[float]:
    return [closes[i] / closes[i - 1] - 1 for i in range(1, len(closes)) if closes[i - 1]]


def zigzag_legs(closes: Sequence[float], times: Sequence[int], threshold: float = 0.10) -> list[dict]:
    if len(closes) < 2:
        return []
    legs: list[dict] = []
    pivot_idx, pivot_price = 0, float(closes[0])
    direction = 0
    extreme_idx, extreme_price = 0, float(closes[0])
    for index in range(1, len(closes)):
        price = float(closes[index])
        if direction == 0:
            if price >= pivot_price * (1 + threshold):
                direction, extreme_idx, extreme_price = 1, index, price
            elif price <= pivot_price * (1 - threshold):
                direction, extreme_idx, extreme_price = -1, index, price
        elif direction == 1:
            if price > extreme_price:
                extreme_idx, extreme_price = index, price
            elif price <= extreme_price * (1 - threshold):
                legs.append(_leg(pivot_idx, pivot_price, extreme_idx, extreme_price,
                                 times, 1))
                pivot_idx, pivot_price = extreme_idx, extreme_price
                direction, extreme_idx, extreme_price = -1, index, price
        else:
            if price < extreme_price:
                extreme_idx, extreme_price = index, price
            elif price >= extreme_price * (1 + threshold):
                legs.append(_leg(pivot_idx, pivot_price, extreme_idx, extreme_price,
                                 times, -1))
                pivot_idx, pivot_price = extreme_idx, extreme_price
                direction, extreme_idx, extreme_price = 1, index, price
    return legs


def _leg(start_idx: int, start_price: float, end_idx: int, end_price: float,
         times: Sequence[int], direction: int) -> dict:
    return {
        "direction": direction,
        "start_ms": int(times[start_idx]), "end_ms": int(times[end_idx]),
        "change_pct": (end_price / start_price - 1) * 100 * direction,
        "days": (int(times[end_idx]) - int(times[start_idx])) / 86_400_000,
    }


def hurst_exponent(values: Sequence[float]) -> float | None:
    """R/S estimate on a level series (log prices); 0.5 = random walk."""
    if len(values) < 80:
        return None
    split = max(8, len(values) // 2)
    lags = sorted({lag for lag in (10, 20, 40, 80, 160) if 8 <= lag <= split})
    if len(lags) < 2:
        return None
    xs, ys = [], []
    for lag in lags:
        ratios = []
        for start in range(0, len(values) - lag + 1, lag):
            chunk = values[start:start + lag]
            mean = sum(chunk) / lag
            cumulative = []
            running = 0.0
            for value in chunk:
                running += value - mean
                cumulative.append(running)
            spread = max(cumulative) - min(cumulative)
            deviation = math.sqrt(sum((value - mean) ** 2 for value in chunk) / lag)
            if deviation > 0 and spread > 0:
                ratios.append(spread / deviation)
        if ratios:
            xs.append(math.log(lag))
            ys.append(math.log(statistics.mean(ratios)))
    if len(xs) < 2:
        return None
    mean_x, mean_y = statistics.mean(xs), statistics.mean(ys)
    denom = sum((x - mean_x) ** 2 for x in xs)
    if denom == 0:
        return None
    slope = sum((x - mean_x) * (y - mean_y) for x, y in zip(xs, ys)) / denom
    return round(slope, 4)


def variance_ratio(returns: Sequence[float], q: int) -> float | None:
    if len(returns) <= q + 2:
        return None
    mean = statistics.mean(returns)
    var1 = sum((r - mean) ** 2 for r in returns) / (len(returns) - 1)
    if var1 == 0:
        return None
    sums = [sum(returns[i:i + q]) for i in range(len(returns) - q + 1)]
    mean_q = statistics.mean(sums)
    var_q = sum((s - mean_q) ** 2 for s in sums) / (len(sums) - 1)
    return round(var_q / (q * var1), 4)


def autocorrelation(values: Sequence[float], lag: int) -> float | None:
    if len(values) <= lag + 2:
        return None
    mean = statistics.mean(values)
    denom = sum((v - mean) ** 2 for v in values)
    if denom == 0:
        return None
    num = sum((values[i] - mean) * (values[i + lag] - mean)
              for i in range(len(values) - lag))
    return round(num / denom, 4)


def efficiency_ratio(closes: Sequence[float], window: int) -> float | None:
    if len(closes) <= window:
        return None
    ratios = []
    for index in range(window, len(closes)):
        path = sum(abs(closes[i] - closes[i - 1]) for i in range(index - window + 1, index + 1))
        if path > 0:
            ratios.append(abs(closes[index] - closes[index - window]) / path)
    return round(statistics.mean(ratios), 4) if ratios else None


def adx_series(bars: Sequence[Sequence[float]], period: int = 14) -> list[float | None]:
    highs = [float(bar[2]) for bar in bars]
    lows = [float(bar[3]) for bar in bars]
    closes = [float(bar[4]) for bar in bars]
    n = len(bars)
    adx: list[float | None] = [None] * n
    if n <= period + 1:
        return adx
    tr = [0.0] * n
    plus_dm = [0.0] * n
    minus_dm = [0.0] * n
    for i in range(1, n):
        tr[i] = max(highs[i] - lows[i], abs(highs[i] - closes[i - 1]),
                    abs(lows[i] - closes[i - 1]))
        up = highs[i] - highs[i - 1]
        down = lows[i - 1] - lows[i]
        plus_dm[i] = up if up > down and up > 0 else 0.0
        minus_dm[i] = down if down > up and down > 0 else 0.0
    smoothed_tr = sum(tr[1:period + 1])
    smoothed_plus = sum(plus_dm[1:period + 1])
    smoothed_minus = sum(minus_dm[1:period + 1])
    di_plus, di_minus = [], []
    for i in range(period + 1, n):
        smoothed_tr = smoothed_tr - smoothed_tr / period + tr[i]
        smoothed_plus = smoothed_plus - smoothed_plus / period + plus_dm[i]
        smoothed_minus = smoothed_minus - smoothed_minus / period + minus_dm[i]
        plus = 100 * smoothed_plus / smoothed_tr if smoothed_tr else 0.0
        minus = 100 * smoothed_minus / smoothed_tr if smoothed_tr else 0.0
        di_plus.append(plus)
        di_minus.append(minus)
    if len(di_plus) < period:
        return adx
    dx = []
    for plus, minus in zip(di_plus, di_minus):
        total = plus + minus
        dx.append(100 * abs(plus - minus) / total if total else 0.0)
    adx_value = statistics.mean(dx[:period])
    adx[period * 2] = adx_value
    for i in range(period, len(dx)):
        adx_value = (adx_value * (period - 1) + dx[i]) / period
        adx[2 * period + i - period + 1] = adx_value
    return [value for value in adx if value is not None]


def _drawdown(closes: Sequence[float]) -> float:
    peak = closes[0] if closes else 0.0
    worst = 0.0
    for price in closes:
        peak = max(peak, price)
        if peak > 0:
            worst = max(worst, (peak - price) / peak)
    return worst * 100


def daily_year_metrics(daily: Sequence[Sequence[float]]) -> dict[str, Any]:
    years: dict[int, list[Sequence[float]]] = {}
    for bar in daily:
        years.setdefault(_year(int(bar[0])), []).append(bar)
    ordered = sorted(years)
    result: dict[str, Any] = {}
    previous_close: float | None = None
    for year in ordered:
        bars = years[year]
        closes = [float(bar[4]) for bar in bars]
        highs = [float(bar[2]) for bar in bars]
        lows = [float(bar[3]) for bar in bars]
        returns = _returns(closes)
        start_price = previous_close if previous_close else float(bars[0][1])
        end_price = closes[-1]
        log_prices = [math.log(price) for price in closes if price > 0]
        legs = zigzag_legs(closes, [int(bar[0]) for bar in bars], threshold=0.10)
        legs_in_year = [leg for leg in legs if _year(leg["end_ms"]) == year]
        adx = adx_series(bars)
        result[str(year)] = {
            "bars": len(bars),
            "buy_hold_pct": round((end_price / start_price - 1) * 100, 2),
            "max_drawdown_pct": round(_drawdown(closes), 2),
            "annualized_vol_pct": round(statistics.pstdev(returns) * math.sqrt(365) * 100, 2)
            if len(returns) > 2 else None,
            "hurst_rs": hurst_exponent(log_prices),
            "variance_ratio_5": variance_ratio(returns, 5),
            "variance_ratio_10": variance_ratio(returns, 10),
            "variance_ratio_20": variance_ratio(returns, 20),
            "autocorr_lag1": autocorrelation(returns, 1),
            "efficiency_ratio_10": efficiency_ratio(closes, 10),
            "efficiency_ratio_20": efficiency_ratio(closes, 20),
            "adx_mean": round(statistics.mean(adx), 2) if adx else None,
            "adx_ge25_pct": round(100 * sum(1 for v in adx if v >= 25) / len(adx), 1) if adx else None,
            "adx_ge30_pct": round(100 * sum(1 for v in adx if v >= 30) / len(adx), 1) if adx else None,
            "zigzag_legs_10pct": len(legs_in_year),
            "zigzag_median_leg_days": round(statistics.median([leg["days"] for leg in legs_in_year]), 1)
            if legs_in_year else None,
            "zigzag_median_move_pct": round(statistics.median(
                [leg["change_pct"] for leg in legs_in_year]), 2)
            if legs_in_year else None,
            "daily_range_pct": round(statistics.mean(
                (highs[i] - lows[i]) / closes[i - 1] * 100
                for i in range(1, len(bars))
            ), 2) if len(bars) > 1 else None,
        }
        previous_close = end_price
    return result


def breakout_stats(klines: Sequence[Sequence[float]], entry_bars: int = 20,
                   atr_bars: int = 14, horizons: Sequence[int] = (4, 8, 16, 32, 48),
                   max_holding: int = 48, stop_atr: float = 2.0,
                   target_atr: float = 3.0) -> dict[str, Any]:
    atr = _atr(klines, atr_bars)
    records: list[dict[str, Any]] = []
    n = len(klines)
    start = max(entry_bars, atr_bars) + 1
    for index in range(start, n):
        prior = klines[index - entry_bars:index]
        prior_high = max(float(bar[2]) for bar in prior)
        prior_low = min(float(bar[3]) for bar in prior)
        close = float(klines[index][4])
        direction = 1 if close > prior_high else (-1 if close < prior_low else 0)
        if direction == 0 or atr[index] is None:
            continue
        atr_value = float(atr[index])
        entry = close
        future_returns = {}
        for horizon in horizons:
            if index + horizon < n:
                future_returns[horizon] = direction * (
                    float(klines[index + horizon][4]) / entry - 1
                ) * 100
        stop_price = entry - direction * stop_atr * atr_value
        target_price = entry + direction * target_atr * atr_value
        stop_index = target_index = None
        mfe = mae = 0.0
        last_index = min(n - 1, index + max_holding)
        for j in range(index + 1, last_index + 1):
            high, low = float(klines[j][2]), float(klines[j][3])
            if direction > 0:
                mfe = max(mfe, (high / entry - 1) * 100)
                mae = min(mae, (low / entry - 1) * 100)
                hit_stop = low <= stop_price
                hit_target = high >= target_price
            else:
                mfe = max(mfe, (1 - low / entry) * 100)
                mae = min(mae, (1 - high / entry) * 100)
                hit_stop = high >= stop_price
                hit_target = low <= target_price
            if hit_stop and stop_index is None:
                stop_index = j  # conservative: stop wins if both hit in one bar
                break
            if hit_target and target_index is None:
                target_index = j
                break
        records.append({
            "year": _year(int(klines[index][0])), "direction": direction,
            "returns": future_returns, "stop_offset": (stop_index - index) if stop_index else None,
            "target_offset": (target_index - index) if target_index else None,
            "stop_before_target": stop_index is not None and (
                target_index is None or stop_index <= target_index),
            "target_before_stop": target_index is not None and (
                stop_index is None or target_index < stop_index),
            "mfe_pct": round(mfe, 3), "mae_pct": round(mae, 3),
            "complete_horizon": {h: index + h < n for h in horizons},
        })
    by_year: dict[str, Any] = {}
    for year in sorted({record["year"] for record in records}):
        subset = [record for record in records if record["year"] == year]
        row: dict[str, Any] = {"signals": len(subset),
                               "long_signals": sum(1 for r in subset if r["direction"] > 0),
                               "short_signals": sum(1 for r in subset if r["direction"] < 0)}
        for horizon in horizons:
            values = [r["returns"][horizon] for r in subset
                      if horizon in r["returns"]]
            if values:
                row[f"hit_{horizon}"] = round(100 * sum(1 for v in values if v > 0) / len(values), 1)
                row[f"mean_ret_{horizon}"] = round(statistics.mean(values), 3)
            complete = [r for r in subset if r["complete_horizon"][horizon]]
            if complete:
                survived = [
                    1 for r in complete
                    if not (r["stop_offset"] is not None and r["stop_offset"] <= horizon)
                ]
                row[f"survive_{horizon}"] = round(100 * len(survived) / len(complete), 1)
        row["target_before_stop_pct"] = round(
            100 * sum(1 for r in subset if r["target_before_stop"]) / len(subset), 1)
        row["median_stop_bars"] = round(statistics.median(
            [r["stop_offset"] for r in subset if r["stop_offset"] is not None]), 1
        ) if any(r["stop_offset"] is not None for r in subset) else None
        row["mean_mfe_pct"] = round(statistics.mean(r["mfe_pct"] for r in subset), 3)
        row["mean_mae_pct"] = round(statistics.mean(r["mae_pct"] for r in subset), 3)
        by_year[str(year)] = row
    return {"records": len(records), "by_year": by_year}


def _equity_year_returns(equity_curve: Sequence[Mapping[str, Any]], initial: float = 10_000.0) -> dict[str, float]:
    by_year: dict[int, float] = {}
    for point in equity_curve:
        by_year[_year(int(datetime.fromisoformat(point["time"]).timestamp() * 1000))] = float(
            point["equity"]
        )
    result: dict[str, float] = {}
    previous = initial
    for year in sorted(by_year):
        result[str(year)] = round((by_year[year] / previous - 1) * 100, 2)
        previous = by_year[year]
    return result


def engine_stats(klines: Sequence[Sequence[float]]) -> dict[str, Any]:
    variants: dict[str, dict[str, Any]] = {
        "static_stop": {"trailing": False, "rolling": False},
        "trail_stop_3atr": {"trail_mult": 3.0, "rolling": False},
        "trail_roll_wide": {"trail_mult": 3.0, "rolling": True},
    }
    result: dict[str, Any] = {"year_returns": {}, "rolling": {}}
    for name, kwargs in variants.items():
        run = run_four_hour_roll(
            klines, include_events=(name == "trail_roll_wide"), **kwargs,
        )
        result["year_returns"][name] = _equity_year_returns(run["equity_curve"])
    by_year: dict[int, float] = {}
    for bar in klines:
        by_year[_year(int(bar[0]))] = float(bar[4])
    previous = float(klines[0][1])
    holdings = {}
    for year in sorted(by_year):
        holdings[str(year)] = round((by_year[year] / previous - 1) * 100, 2)
        previous = by_year[year]
    result["year_returns"]["buy_hold"] = holdings
    run = run_four_hour_roll(klines, trail_mult=3.0, rolling=True, include_events=True)
    campaigns: list[dict[str, Any]] = []
    current: dict[str, Any] | None = None
    for event in run.get("events", []):
        action = event.get("action")
        year = _year(int(datetime.fromisoformat(event["time"]).timestamp() * 1000))
        if action == "OPEN":
            current = {"year": year, "adds": 0}
            campaigns.append(current)
        elif action == "ADD" and current is not None:
            current["adds"] += 1
    by_entry_year: dict[str, Any] = {}
    for year in sorted({c["year"] for c in campaigns}):
        subset = [c for c in campaigns if c["year"] == year]
        by_entry_year[str(year)] = {
            "campaigns": len(subset),
            "avg_adds": round(statistics.mean(c["adds"] for c in subset), 2),
            "campaigns_with_adds_pct": round(
                100 * sum(1 for c in subset if c["adds"] > 0) / len(subset), 1),
            "campaigns_with_2plus_adds_pct": round(
                100 * sum(1 for c in subset if c["adds"] >= 2) / len(subset), 1),
            "max_adds": max(c["adds"] for c in subset),
        }
    result["rolling"] = by_entry_year
    return result


def build_report(*, kline_4h: Path, kline_1d: Path) -> dict[str, Any]:
    daily = load_bars(kline_1d)
    klines = load_bars(kline_4h)
    daily_metrics = daily_year_metrics(daily)
    breakouts = breakout_stats(klines)
    engine = engine_stats(klines)
    four_hour_years: dict[str, Any] = {}
    by_year_4h: dict[int, list[Sequence[float]]] = {}
    for bar in klines:
        by_year_4h.setdefault(_year(int(bar[0])), []).append(bar)
    for year, bars in sorted(by_year_4h.items()):
        closes = [float(bar[4]) for bar in bars]
        adx = adx_series(bars)
        four_hour_years[str(year)] = {
            "bars": len(bars),
            "efficiency_ratio_20": efficiency_ratio(closes, 20),
            "adx_mean": round(statistics.mean(adx), 2) if adx else None,
            "adx_ge25_pct": round(100 * sum(1 for v in adx if v >= 25) / len(adx), 1)
            if adx else None,
            "range_pct": round(statistics.mean(
                (float(bar[2]) - float(bar[3])) / float(bar[4]) * 100 for bar in bars
            ), 3),
        }
    return {
        "generated_at": datetime.now(UTC).isoformat(),
        "research_only": True,
        "symbol": "BTCUSDT",
        "data": {
            "daily_bars": len(daily),
            "four_hour_bars": len(klines),
            "daily_first": datetime.fromtimestamp(int(daily[0][0]) / 1000, tz=UTC).isoformat(),
            "daily_last": datetime.fromtimestamp(int(daily[-1][0]) / 1000, tz=UTC).isoformat(),
            "four_hour_last": datetime.fromtimestamp(int(klines[-1][0]) / 1000, tz=UTC).isoformat(),
            "note": "2026 is year-to-date (through the last bar); engine yearly returns are "
                    "calendar-year slices of one continuous run (initial 10000).",
        },
        "daily_years": daily_metrics,
        "four_hour_years": four_hour_years,
        "breakouts_4h": breakouts,
        "engine_year_returns": engine["year_returns"],
        "rolling_by_entry_year": engine["rolling"],
    }


def render_markdown(report: Mapping[str, Any]) -> str:
    def table(rows: list[list[str]], header: list[str]) -> list[str]:
        out = ["| " + " | ".join(header) + " |", "|" + "---|" * len(header)]
        out += ["| " + " | ".join(str(cell) for cell in row) + " |" for row in rows]
        return out

    lines = [
        "# BTC 市场特征演变 2021–2026：长线/滚仓是否越来越难",
        "",
        "**研究用途。数据：BTCUSDT USD-M 永续 1d/4h K 线，2021-01-01 至 2026-12-15（2026 为年内至今）。**",
        "",
        "## 1. 日线趋势质量（按年）",
        "",
    ]
    daily = report["daily_years"]
    headers = ["年", "涨跌%", "最大回撤%", "年化波动%", "Hurst", "VR5", "VR10", "VR20",
               "lag1自相关", "效率比10", "效率比20", "ADX均值", "ADX≥25%", "折返段10%", "中位段天数"]
    rows = []
    for year, row in daily.items():
        rows.append([
            year, row["buy_hold_pct"], row["max_drawdown_pct"], row["annualized_vol_pct"],
            row["hurst_rs"], row["variance_ratio_5"], row["variance_ratio_10"],
            row["variance_ratio_20"], row["autocorr_lag1"], row["efficiency_ratio_10"],
            row["efficiency_ratio_20"], row["adx_mean"], row["adx_ge25_pct"],
            row["zigzag_legs_10pct"], row["zigzag_median_leg_days"],
        ])
    lines += table(rows, headers)
    lines += ["", "## 2. 4h Donchian(20) 突破后的跟随（按年）", ""]
    breakouts = report["breakouts_4h"]["by_year"]
    headers2 = ["年", "信号数", "16根胜率%", "48根胜率%", "32根均值%", "48根均值%",
                "32根存活%", "48根存活%", "+3ATR先于-2ATR%", "MFE均值%", "MAE均值%"]
    rows2 = []
    for year, row in breakouts.items():
        rows2.append([
            year, row["signals"], row.get("hit_16"), row.get("hit_48"),
            row.get("mean_ret_32"), row.get("mean_ret_48"), row.get("survive_32"),
            row.get("survive_48"), row["target_before_stop_pct"],
            row["mean_mfe_pct"], row["mean_mae_pct"],
        ])
    lines += table(rows2, headers2)
    lines += ["", "## 3. 4h 趋势引擎年度收益（%）", ""]
    engine = report["engine_year_returns"]
    variants = ["buy_hold", "static_stop", "trail_stop_3atr", "trail_roll_wide"]
    years = sorted(daily)
    rows3 = []
    for year in years:
        rows3.append([year] + [engine.get(v, {}).get(year) for v in variants])
    lines += table(rows3, ["年", "买入持有", "静态止损", "动态止损3ATR", "动态+滚仓3ATR"])
    lines += ["", "## 4. 滚仓实际发生情况（按战役开仓年份）", ""]
    rolling = report["rolling_by_entry_year"]
    rows4 = []
    for year, row in rolling.items():
        rows4.append([year, row["campaigns"], row["avg_adds"],
                      row["campaigns_with_adds_pct"], row["campaigns_with_2plus_adds_pct"],
                      row["max_adds"]])
    lines += table(rows4, ["年", "战役数", "平均加仓数", "有加仓战役%", "≥2次加仓战役%", "最多加仓"])
    lines += ["", "## 5. 4h 逐年结构", ""]
    fh = report["four_hour_years"]
    rows5 = []
    for year, row in fh.items():
        rows5.append([year, row["efficiency_ratio_20"], row["adx_mean"],
                      row["adx_ge25_pct"], row["range_pct"]])
    lines += table(rows5, ["年", "效率比20", "ADX均值", "ADX≥25%", "4h平均振幅%"])
    lines += [
        "",
        "## 读法与局限",
        "",
        "- Hurst 基于 log 价格 R/S；>0.5 偏向持续，0.5 随机游走，<0.5 均值回归。",
        "- 方差比 VR<1 = 均值回归；>1 = 顺势；效率比越接近 1 趋势越干净；ADX 高说明趋势性强。",
        "- 突破跟随：Donchian(20) 在 4h 收盘突破时计信号；未来 4/8/16/32/48 根为 16h/32h/64h/128h/192h；"
        "-2ATR 止损、+3ATR 目标，同一根 K 线同时触及则按止损先触发（保守）；存活率=截至该窗口未被 −2ATR 打掉。",
        "- 年度引擎收益来自同一段连续运行（初始 10000），并非每年重新开始。",
        "- 2026 为年内至今（12 月 15 日），与整年样本的比较需注意季节性/样本长度；单一年份的指标波动大。",
        "",
    ]
    return "\n".join(lines)


def parse_args(argv: Sequence[str] | None = None) -> argparse.Namespace:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--kline-4h", type=Path, required=True)
    parser.add_argument("--kline-1d", type=Path, required=True)
    parser.add_argument("--output-dir", type=Path, required=True)
    return parser.parse_args(argv)


def main(argv: Sequence[str] | None = None) -> int:
    args = parse_args(argv)
    report = build_report(kline_4h=args.kline_4h, kline_1d=args.kline_1d)
    args.output_dir.mkdir(parents=True, exist_ok=True)
    (args.output_dir / "btc-regime-evolution-report.json").write_text(
        json.dumps(report, indent=1, ensure_ascii=False), encoding="utf-8",
    )
    markdown = render_markdown(report)
    (args.output_dir / "btc-regime-evolution-report.md").write_text(markdown, encoding="utf-8")
    print(markdown)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())

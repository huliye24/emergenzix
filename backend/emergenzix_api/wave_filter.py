"""Causal DF-2 (double filter) + DF-3 (spectral diagnostics) wave state filter.

DF-2:
  1. trailing Hampel filter on log returns (bad/outlier data) + winsorized clean log price
     -> causal EMA trend -> main-wave residual = clean_log_close - EMA
  2. Bollinger(20, 2) on the main-wave residual -> %B, bandwidth, wave_z

DF-3:
  trailing FFT spectrum on the wave residual -> dominant period, peak ratio, spectral entropy,
  high/mid/low band power ratios, peak stability across the last three windows.

Only closed-bar, trailing-window, causal calculations are used. No future data.
Risk/stop decisions must use raw prices, not this filtered series.
"""

from __future__ import annotations

import cmath
import math
from statistics import median
from typing import Any, Iterable, Mapping, Sequence


def _median(vals: Sequence[float]) -> float:
    return float(median(vals))


def _mad(vals: Sequence[float], med: float | None = None) -> float:
    med = _median(vals) if med is None else med
    return _median([abs(x - med) for x in vals]) * 1.4826


def hampel_trailing(
    values: Sequence[float], window: int = 20, n_mads: float = 3.0
) -> tuple[list[float], list[bool]]:
    """Trailing Hampel filter. For i+1 < window, values are kept unchanged.

    Returns (cleaned, outlier_flags). The flagged value is replaced by the trailing
    median; the flag is retained for the data-quality / shock output.
    """
    window = max(3, int(window))
    cleaned: list[float] = []
    flags: list[bool] = []
    for i, value in enumerate(values):
        if i + 1 < window:
            cleaned.append(float(value))
            flags.append(False)
            continue
        w = values[i - window + 1:i + 1]
        med = _median(w)
        mad = _mad(w, med)
        if mad <= 1e-12:
            flag = False
            out = float(value)
        else:
            z = (value - med) / mad
            flag = abs(z) > n_mads
            out = med if flag else float(value)
        cleaned.append(out)
        flags.append(flag)
    return cleaned, flags


def ema(values: Sequence[float], period: int) -> list[float]:
    period = max(1, int(period))
    if not values:
        return []
    alpha = 2.0 / (period + 1.0)
    out = [float(values[0])]
    for value in values[1:]:
        out.append(out[-1] + alpha * (float(value) - out[-1]))
    return out


def _rolling_mean_std(values: Sequence[float], window: int) -> tuple[list[float | None], list[float | None]]:
    window = max(2, int(window))
    means: list[float | None] = []
    stds: list[float | None] = []
    for i in range(len(values)):
        if i + 1 < window:
            means.append(None)
            stds.append(None)
            continue
        w = values[i - window + 1:i + 1]
        mean = sum(w) / len(w)
        var = sum((x - mean) ** 2 for x in w) / len(w)
        means.append(mean)
        stds.append(math.sqrt(var))
    return means, stds


def bollinger_series(
    values: Sequence[float], window: int = 20, k: float = 2.0
) -> dict[str, list[float | None]]:
    """Bollinger bands on a series, using trailing windows only."""
    means, stds = _rolling_mean_std(values, window)
    mids: list[float | None] = []
    uppers: list[float | None] = []
    lowers: list[float | None] = []
    for i, value in enumerate(values):
        mid, sd = means[i], stds[i]
        if mid is None or sd is None:
            mids.append(None); uppers.append(None); lowers.append(None)
            continue
        upper = mid + k * sd
        lower = mid - k * sd
        mids.append(mid); uppers.append(upper); lowers.append(lower)
    return {"mid": mids, "upper": uppers, "lower": lowers}


def _fft(values: Sequence[complex]) -> list[complex]:
    """Iterative radix-2 Cooley-Tukey FFT. len(values) must be a power of two."""
    n = len(values)
    if n == 0 or (n & (n - 1)) != 0:
        raise ValueError("FFT length must be a power of two")
    a = [complex(v) for v in values]
    j = 0
    for i in range(1, n):
        bit = n >> 1
        while j & bit:
            j ^= bit
            bit >>= 1
        j ^= bit
        if i < j:
            a[i], a[j] = a[j], a[i]
    length = 2
    while length <= n:
        angle = -2.0 * math.pi / length
        wlen = complex(math.cos(angle), math.sin(angle))
        half = length // 2
        for start in range(0, n, length):
            w = 1.0 + 0j
            for offset in range(half):
                u = a[start + offset]
                v = a[start + offset + half] * w
                a[start + offset] = u + v
                a[start + offset + half] = u - v
                w *= wlen
        length <<= 1
    return a


def spectral_analysis(
    values: Sequence[float], window: int = 256, min_period: float = 4.0,
    max_period: float | None = None,
) -> dict[str, Any]:
    """Trailing spectral diagnostics on a wave/return series.

    Uses one Hann-windowed FFT on the last `window` bars (next power-of-two <= window
    if needed, at least 64) and reports dominant period, peak ratio, spectral entropy,
    band-power ratios and dominant-period stability over the last three windows.
    """
    result: dict[str, Any] = {"window": window, "warmup": True, "min_period": min_period}
    n = 1
    while n * 2 <= min(int(window), len(values)):
        n *= 2
    if len(values) < 64 or n < 64:
        return result
    max_period = float(max_period if max_period is not None else n / 2.0)
    min_k = max(2, int(math.ceil(n / max_period)))
    max_k = min(n // 2 - 1, int(math.floor(n / min_period)))
    if max_k <= min_k:
        return result

    def one(seq: Sequence[float]) -> dict[str, Any]:
        x = list(seq[-n:])
        mean = sum(x) / n
        x = [(v - mean) for v in x]
        hann = [0.5 - 0.5 * math.cos(2.0 * math.pi * i / (n - 1)) for i in range(n)]
        spectrum = _fft([complex(x[i] * hann[i], 0.0) for i in range(n)])
        power = [(abs(z) ** 2) for z in spectrum]
        total = sum(power[1:n // 2])
        if total <= 0:
            return {"dominant_period": None, "peak_ratio": 0.0, "entropy": 1.0,
                    "band_power": {"high": 0.0, "mid": 0.0, "low": 0.0}}
        k_peak = max(range(min_k, max_k + 1), key=lambda k: power[k])
        period = n / k_peak
        p = [power[k] / total for k in range(1, n // 2)]
        entropy = -sum(pi * math.log(pi) for pi in p if pi > 0) / math.log(len(p))
        def band(lo_period: float, hi_period: float) -> float:
            k_lo = max(1, int(math.floor(n / hi_period)))
            k_hi = min(n // 2 - 1, int(math.ceil(n / lo_period)))
            ks = [k for k in range(k_lo, k_hi + 1) if 1 <= k < n // 2]
            return sum(power[k] for k in ks) / total if ks else 0.0
        return {
            "dominant_period": period, "peak_ratio": power[k_peak] / total, "entropy": entropy,
            "band_power": {"high": band(2.0, 8.0), "mid": band(8.0, 32.0), "low": band(32.0, n / 2.0)},
            "bars": n, "boundary_peak": bool(k_peak == min_k or k_peak == max_k),
        }

    latest = one(values)
    periods = []
    for offset in (0, n, 2 * n):
        if len(values) >= n + offset:
            periods.append(one(values[:len(values) - offset])["dominant_period"])
    stable = None
    if periods and all(p is not None for p in periods):
        lo, hi = min(periods), max(periods)
        stable = bool(hi <= lo * 1.25)
    latest.update({"warmup": False, "window": n, "peak_stable": stable,
                   "recent_periods": [round(p, 2) if p else None for p in periods]})
    return latest


def compute_series(
    rows: Sequence[Mapping[str, Any]], *,
    trend_period: int = 200, bb_window: int = 20, bb_k: float = 2.0,
    hampel_window: int = 20, hampel_mads: float = 3.0,
) -> dict[str, Any]:
    """Compute causal DF-2 series arrays from closed 4h OHLC rows (ascending time)."""
    if len(rows) < 2:
        raise ValueError("need at least 2 rows")
    closes = [float(r["close"]) for r in rows]
    if any(c <= 0 for c in closes):
        raise ValueError("close must be positive")
    log_close = [math.log(c) for c in closes]
    returns = [0.0] + [log_close[i] - log_close[i - 1] for i in range(1, len(log_close))]
    clean_ret, outlier_flags = hampel_trailing(returns[1:], window=hampel_window, n_mads=hampel_mads)
    clean_log = [log_close[0]]
    for r in clean_ret:
        clean_log.append(clean_log[-1] + r)
    trend = ema(clean_log, trend_period)
    wave = [clean_log[i] - trend[i] for i in range(len(clean_log))]
    bb = bollinger_series(wave, window=bb_window, k=bb_k)
    pct_b: list[float | None] = []
    bandwidth: list[float | None] = []
    wave_z: list[float | None] = []
    _, stds = _rolling_mean_std(wave, bb_window)
    for i, value in enumerate(wave):
        mid, up, lo = bb["mid"][i], bb["upper"][i], bb["lower"][i]
        if mid is None or up is None or lo is None:
            pct_b.append(None); bandwidth.append(None); wave_z.append(None)
            continue
        width = up - lo
        pct_b.append((value - lo) / width if width > 0 else None)
        bandwidth.append((up - lo) / abs(clean_log[i]) if abs(clean_log[i]) > 1e-12 else None)
        sd = stds[i]
        wave_z.append((value - mid) / sd if sd and sd > 1e-12 else None)
    slope_k = min(20, len(trend) - 1)
    slope_pct = None
    if slope_k > 0 and len(trend) > slope_k:
        slope_pct = (math.exp(trend[-1] - trend[-1 - slope_k]) - 1.0) * 100.0
    return {
        "closes": closes, "log_close": log_close, "clean_log": clean_log, "returns": returns,
        "clean_returns": clean_ret, "outlier_flags": outlier_flags, "trend": trend, "wave": wave,
        "bb_mid": bb["mid"], "bb_upper": bb["upper"], "bb_lower": bb["lower"], "pct_b": pct_b,
        "bandwidth": bandwidth, "wave_z": wave_z, "trend_slope_pct": slope_pct,
        "hampel_window": hampel_window, "hampel_mads": hampel_mads,
    }


def _round(value: Any, ndigits: int = 4) -> Any:
    if value is None:
        return None
    try:
        return round(float(value), ndigits)
    except (TypeError, ValueError):
        return value


def analyze(
    rows: Sequence[Mapping[str, Any]], *, trend_period: int = 200, bb_window: int = 20,
    bb_k: float = 2.0, hampel_window: int = 20, hampel_mads: float = 3.0,
    spectral_window: int = 256, intraday_15m_closes: Sequence[float] | None = None,
) -> dict[str, Any]:
    """Analyze the latest closed 4h bar; returns filter state and a Chinese summary."""
    s = compute_series(rows, trend_period=trend_period, bb_window=bb_window, bb_k=bb_k,
                       hampel_window=hampel_window, hampel_mads=hampel_mads)
    last_price = s["closes"][-1]
    wave = s["wave"][-1]
    pct_b = s["pct_b"][-1]
    bandwidth = s["bandwidth"][-1]
    wave_z = s["wave_z"][-1]
    slope = s["trend_slope_pct"]
    outlier = bool(s["outlier_flags"][-1]) if s["outlier_flags"] else False
    warmup = len(rows) < max(trend_period, bb_window + 1, hampel_window + 1)
    trend_state = "up" if slope is not None and slope > 0.5 else (
        "down" if slope is not None and slope < -0.5 else "range")
    if pct_b is None:
        wave_state = "warmup"
    elif pct_b > 1.0 or (wave_z is not None and wave_z > 2.0):
        wave_state = "extreme_hot"
    elif pct_b > 0.8 or (wave_z is not None and wave_z > 1.5):
        wave_state = "hot"
    elif pct_b < 0.0 or (wave_z is not None and wave_z < -2.0):
        wave_state = "extreme_cold"
    elif pct_b < 0.2 or (wave_z is not None and wave_z < -1.5):
        wave_state = "cold"
    else:
        wave_state = "normal"
    spec = spectral_analysis(s["wave"], window=spectral_window)
    if spec.get("warmup"):
        spectral_state = "warmup"
    elif spec.get("entropy", 1.0) >= 0.85:
        spectral_state = "noisy"
    elif spec.get("peak_ratio", 0.0) < 0.15:
        spectral_state = "no_clear_cycle"
    elif spec.get("boundary_peak"):
        spectral_state = "long_wave_boundary"
    else:
        spectral_state = "cycle_visible"
    summary = (
        f"趋势{trend_state}（EMA{trend_period}斜率{_round(slope,2)}%/20bar）；"
        f"主波{wave_state}（%B={_round(pct_b,2)}，z={_round(wave_z,2)}，带宽={_round(bandwidth,3)}）；"
        f"谱{spectral_state}（熵={_round(spec.get('entropy'),3)}，主周期={_round(spec.get('dominant_period'),1)}bars，"
        f"峰占比={_round(spec.get('peak_ratio'),3)}）；"
        f"{'⚠ 当前bar异常/冲击，信号需等待，风控用原始数据' if outlier else '数据正常'}；"
        f"暖机={'是' if warmup or spec.get('warmup') else '否'}。"
    )
    confirm = None
    if intraday_15m_closes and len(intraday_15m_closes) >= 4:
        c = [float(x) for x in intraday_15m_closes[-4:]]
        diffs = [c[i] - c[i - 1] for i in range(1, len(c))]
        direction = "up" if all(d > 0 for d in diffs) else (
            "down" if all(d < 0 for d in diffs) else "mixed")
        confirm = {"last3_all_up": direction == "up", "last3_all_down": direction == "down",
                   "direction": direction, "last3_return_pct": _round((c[-1] / c[0] - 1) * 100, 3),
                   "last3_closes": [_round(x, 2) for x in c[-3:]]}
    out = {
        "last_close": _round(last_price, 4), "bars": len(rows), "warmup": bool(warmup or spec.get("warmup")),
        "trend": {"state": trend_state, "slope_pct_per_20bars": _round(slope, 3),
                   "trend_log_ema": _round(s["trend"][-1], 6), "period": trend_period},
        "wave": {"state": wave_state, "wave": _round(wave, 6), "pct_b": _round(pct_b, 4),
                  "wave_z": _round(wave_z, 4), "bandwidth": _round(bandwidth, 5),
                  "bb_mid": _round(s["bb_mid"][-1], 6), "bb_upper": _round(s["bb_upper"][-1], 6),
                  "bb_lower": _round(s["bb_lower"][-1], 6), "window": bb_window, "k": bb_k},
        "data_quality": {"last_outlier": outlier, "outlier_count": sum(1 for x in s["outlier_flags"] if x),
                          "hampel_window": hampel_window, "hampel_mads": hampel_mads},
        "spectral": {**spec, "state": spectral_state},
        "state_summary": summary,
        "intraday_15m": confirm,
    }
    return out


def format_text(symbol: str, result: Mapping[str, Any]) -> str:
    return f"{symbol}: {result.get('state_summary')} | last={result.get('last_close')}"

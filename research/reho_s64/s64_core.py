"""S64-01 / S64-04 synthetic reference library.

Reads the user-supplied private baseline ZIP only at runtime; never copies
private source/config into the public repository. No exchange/account access.
"""
from __future__ import annotations
import hashlib, importlib, json, math, pathlib, sys, tempfile, zipfile
import numpy as np

ZIP_DEFAULT = pathlib.Path(r"E:\emergenzix-live-strategy-export\Live_Strategy_State64_Export_20261230.zip")
EXPECTED_ZIP_SHA = "e15cc6de2ec0d1e7f89e4d39f28d4a8d62519cb49089f655562e39faa9f0f98a"


def load_private(zip_path=ZIP_DEFAULT):
    zip_path = pathlib.Path(zip_path)
    if not zip_path.exists(): raise FileNotFoundError(f"private baseline ZIP missing: {zip_path}")
    sha = hashlib.sha256(zip_path.read_bytes()).hexdigest()
    if sha != EXPECTED_ZIP_SHA: raise RuntimeError(f"baseline ZIP SHA mismatch: {sha}")
    td = pathlib.Path(tempfile.mkdtemp(prefix="s64_private_")); pkg = td / "emergenzix_api"; pkg.mkdir(); (pkg / "__init__.py").write_text("")
    with zipfile.ZipFile(zip_path) as z:
        for f in ["state64_live.py", "position_management.py", "binance_algo_orders.py", "ai_monitor_executor.py"]:
            (pkg / f).write_bytes(z.read("source/" + f))
        cfg = json.loads(z.read("config/state64-live-config.json"))
    sys.path.insert(0, str(td)); mod = importlib.import_module("emergenzix_api.state64_live")
    pm = importlib.import_module("emergenzix_api.position_management")
    return mod, pm, cfg, sha


def reference_open_risk(symbols):
    total = 0.0
    for st in symbols.values():
        for t in st.get("tranches", []):
            q = float(t["qty"]); entry = float(t["entry"]); stop = float(t["stop"]); sign = 1 if q > 0 else -1
            total += abs(q) * max(0.0, sign * (entry - stop))
    return total


def reference_tp(plan, state, hold_side, tranches):
    """TP using initial stop/risk, not the trailing-adjusted current stop."""
    if not tranches or not hold_side: return False
    r = plan.get("take_profit_r")
    if not r: return False
    total = sum(abs(float(t["qty"])) for t in tranches)
    if total <= 0: return False
    wentry = sum(float(t["entry"]) * abs(float(t["qty"])) for t in tranches) / total
    wrisk = sum(abs(float(t["entry"]) - float(t.get("initial_stop", t["stop"]))) * abs(float(t["qty"])) for t in tranches) / total
    gain = (float(state.get("close") or 0) - wentry) * (1 if hold_side > 0 else -1)
    return bool(wrisk > 0 and gain >= float(r) * wrisk)


def synthetic_bars(n=300, step_ms=4 * 3600 * 1000, start_ms=1640995200000, seed=20270420, daily=False):
    rng = np.random.default_rng(seed)
    logp = np.log(30000.0) + np.cumsum(rng.normal(0.0002, 0.006, n)); close = np.exp(logp)
    openp = np.r_[close[0], close[:-1]]; hi = np.maximum(openp, close) * (1 + np.abs(rng.normal(0, .002, n)))
    lo = np.minimum(openp, close) * (1 - np.abs(rng.normal(0, .002, n))); vol = rng.lognormal(5, .5, n)
    out = []
    for i in range(n):
        ts = start_ms + i * step_ms; out.append({"open_ms": ts, "close_ms": ts + step_ms, "open": float(openp[i]),
            "high": float(hi[i]), "low": float(lo[i]), "close": float(close[i]), "volume": float(vol[i]),
            "quote_volume": float(vol[i] * close[i]), "taker_buy_quote": float(vol[i] * close[i] * .52)})
    return out


def ref_daily_bits(rows):
    closes = [r["close"] for r in rows]; i = len(rows) - 1
    def ema(v, p):
        k = 2 / (p + 1); e = v[0]; a = []
        for x in v: e = x * k + e * (1 - k); a.append(e)
        return a
    def trend(period, slope):
        if len(closes) < period + slope + 1: return "unknown"
        e = ema(closes, period); g = (e[i] - e[i - slope]) / e[i - slope] * 100
        return "up" if g > .5 else "down" if g < -.5 else "range"
    t1, tm = trend(200, 20), trend(50, 5)
    trs = []; prev = 0
    for j, b in enumerate(rows):
        tr = b["high"] - b["low"]
        if j: tr = max(tr, abs(b["high"] - prev), abs(b["low"] - prev))
        trs.append(tr); prev = b["close"]
    def atr_at(k):
        n = min(14, k + 1); return sum(trs[k - n + 1:k + 1]) / n
    atr = atr_at(i); vol_high = i >= 20 and rows[i]["volume"] > float(np.median([r["volume"] for r in rows[i - 20:i]]))
    atr_high = i >= 20 and atr > float(np.median([atr_at(j) for j in range(i - 20, i)]))
    cloc = rows[i]["close"] > (rows[i]["high"] + rows[i]["low"]) / 2
    bits = [1 if t1 == "up" else 0, 1 if tm == "up" else 0, 1 if closes[i] > closes[i - 1] else 0,
            1 if vol_high else 0, 1 if cloc else 0, 1 if atr_high else 0]
    return {"label": "".join(map(str, bits)), "side": 1 if t1 == "up" and tm == "up" else -1 if t1 == "down" and tm == "down" else 0,
            "bits": bits, "trend_1d": t1, "trend_mid": tm, "atr": atr}


def ref_4h_bits(h4, d1):
    closes4 = [r["close"] for r in h4]; i = len(h4) - 1
    def ema(v, p):
        k = 2 / (p + 1); e = v[0]; a = []
        for x in v: e = x * k + e * (1 - k); a.append(e)
        return a
    def trend_from(v, period=200, slope=20):
        if len(v) < period + slope + 1: return "unknown"
        e = ema(v, period); g = (e[-1] - e[-1 - slope]) / e[-1 - slope] * 100
        return "up" if g > .5 else "down" if g < -.5 else "range"
    tr1 = trend_from([r["close"] for r in d1]); tr4 = trend_from(closes4)
    trs = []; prev = 0
    for j, b in enumerate(h4):
        tr = b["high"] - b["low"]
        if j: tr = max(tr, abs(b["high"] - prev), abs(b["low"] - prev))
        trs.append(tr); prev = b["close"]
    def atr_at(k):
        n = min(14, k + 1); return sum(trs[k - n + 1:k + 1]) / n
    vol_high = i >= 20 and h4[i]["volume"] > float(np.median([r["volume"] for r in h4[i - 20:i]]))
    taker = h4[i]["quote_volume"] > 0 and h4[i]["taker_buy_quote"] / h4[i]["quote_volume"] > .5
    atr = atr_at(i); atr_high = i >= 20 and atr > float(np.median([atr_at(j) for j in range(i - 20, i)]))
    bits = [1 if tr1 == "up" else 0, 1 if tr4 == "up" else 0, 1 if closes4[i] > closes4[i - 1] else 0,
            1 if vol_high else 0, 1 if taker else 0, 1 if atr_high else 0]
    return {"label": "".join(map(str, bits)), "side": 1 if tr1 == "up" and tr4 == "up" else -1 if tr1 == "down" and tr4 == "down" else 0,
            "bits": bits, "trend_1d": tr1, "trend_4h": tr4, "atr": atr}


class FakeAdapter:
    def __init__(self, h4, d1): self.h4 = h4; self.d1 = d1
    def klines(self, symbol, interval, limit):
        rows = self.h4 if interval == "4h" else self.d1
        data = [[r["open_ms"], f"{r['open']}", f"{r['high']}", f"{r['low']}", f"{r['close']}", f"{r['volume']}", r["close_ms"],
                 f"{r['quote_volume']}", 0, "0", f"{r['taker_buy_quote']}"] for r in rows[-limit:]]
        return 200, data

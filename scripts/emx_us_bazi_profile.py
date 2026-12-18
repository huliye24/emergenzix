"""Compute eight BaZi-style quantitative traits for WDC/STX (20y daily)."""
from __future__ import annotations

import json
import math
import statistics
import sys
from datetime import UTC, datetime
from pathlib import Path

import httpx

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT / "backend"))
sys.path.insert(0, str(ROOT / "scripts"))
from emx_state64_v3_daily import build  # noqa: E402
from emx_yahoo_data import fetch  # noqa: E402


def rets(rows):
    out = []
    for i in range(1, len(rows)):
        a, b = float(rows[i - 1]["close"]), float(rows[i]["close"])
        if a > 0:
            out.append(b / a - 1)
    return out


def maxdd(values):
    peak = values[0] if values else 1.0
    eq = 1.0
    m = 0.0
    for x in values:
        eq *= 1 + x
        peak = max(peak, eq)
        m = max(m, (peak - eq) / peak if peak else 0.0)
    return m


def var_ratio(rs, q=20):
    if len(rs) < q * 3:
        return None
    one = statistics.pvariance(rs) if len(rs) > 1 else 0
    blocks = [sum(rs[i:i + q]) for i in range(0, len(rs) - q + 1, 1)]
    if not blocks or one == 0:
        return None
    return statistics.pvariance(blocks) / (q * one)


def profile(name, rows, start_ms, end_ms, spx):
    daily = [x for x in rows if start_ms <= int(x["t"]) + 86400000 <= end_ms]
    rs = rets(daily)
    vol = statistics.pstdev(rs) * math.sqrt(252) if len(rs) > 1 else 0
    years = len(rs) / 252 if rs else 1
    cagr = (float(daily[-1]["close"]) / float(daily[0]["close"])) ** (1 / years) - 1 if daily and years > 0 else 0
    md = maxdd(rs)
    dv = [float(x["close"]) * float(x["volume"]) for x in daily]
    dollar_volume = statistics.median(dv) if dv else 0
    vr = var_ratio(rs, 20)
    jump = sum(1 for x in rs if abs(x) > 3 * statistics.pstdev(rs)) / len(rs) if len(rs) > 1 else 0
    # beta to S&P 500 aligned by trading date (UK and US timestamps differ)
    spx_by_date = {datetime.fromtimestamp(int(t) / 1000, tz=UTC).date(): x for t, x in spx.items()}
    pairs = []
    for i in range(1, len(daily)):
        d = datetime.fromtimestamp(int(daily[i]["t"]) / 1000, tz=UTC).date()
        if d in spx_by_date:
            a, b = float(daily[i - 1]["close"]), float(daily[i]["close"])
            if a > 0:
                pairs.append((b / a - 1, spx_by_date[d]))
    if len(pairs) > 2:
        xs, ys = [p[0] for p in pairs], [p[1] for p in pairs]
        mx, my = statistics.mean(xs), statistics.mean(ys)
        cov = sum((a - mx) * (b - my) for a, b in zip(xs, ys)) / len(xs)
        vy = sum((b - my) ** 2 for b in ys) / len(xs)
        beta = cov / vy if vy else None
    else:
        beta = None
    st = build(rows, start_ms, end_ms)
    counts = [x["n"] for x in st["states"]]
    total = sum(counts) or 1
    entropy = -sum((n / total) * math.log(n / total) for n in counts if n > 0) / math.log(64)
    return {
        "name": name,
        "year_stem_growth": round(cagr, 4),
        "year_branch_tail": round(md, 4),
        "month_stem_cycle_beta": round(beta, 3) if beta is not None else None,
        "month_branch_liquidity": round(math.log10(dollar_volume), 3) if dollar_volume > 0 else None,
        "day_stem_trend_vr20": round(vr, 3) if vr is not None else None,
        "day_branch_volatility": round(vol, 4),
        "hour_stem_event_jump": round(jump, 4),
        "hour_branch_state_entropy": round(entropy, 4),
        "current_state": (st.get("current") or {}).get("label"),
        "valid": st["valid"],
    }


def main() -> int:
    with httpx.Client(proxy="http://127.0.0.1:7890", timeout=30.0, headers={"User-Agent": "Mozilla/5.0"}) as c:
        w = fetch(c, "WDC", "1d", "20y")["rows"]
        s = fetch(c, "STX", "1d", "20y")["rows"]
        sp = fetch(c, "^GSPC", "1d", "20y")["rows"]
    start = int(datetime(2006, 1, 1, tzinfo=UTC).timestamp() * 1000)
    end = int(datetime(2026, 12, 18, tzinfo=UTC).timestamp() * 1000)
    # build timestamp->return mapping for SPX
    spx = {}
    for i in range(1, len(sp)):
        if float(sp[i - 1]["close"]) > 0:
            spx[int(sp[i]["t"])] = float(sp[i]["close"]) / float(sp[i - 1]["close"]) - 1
    out = {"window": ["2006-01-01", "2026-12-18"],
           "wdc": profile("WDC", w, start, end, spx),
           "stx": profile("STX", s, start, end, spx)}
    Path("outputs/emx-us-bazi-profile").mkdir(parents=True, exist_ok=True)
    Path("outputs/emx-us-bazi-profile/summary.json").write_text(json.dumps(out, ensure_ascii=False, indent=1), encoding="utf-8")
    print(json.dumps(out, ensure_ascii=False, indent=1))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())

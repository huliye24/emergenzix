"""Fetch perp/spot 15m klines + taker flows + funding for 2026-09-04..2026-12-11.

Historical OI/top-trader ratios are not available before ~30 days (Binance limit) and S3
archive starts Nov-12, so the long-period test uses the flow features that exist for the
whole window: perp/spot taker flow, funding, price+flow context, web nodes.
"""

from __future__ import annotations

import json
import time
from datetime import UTC, datetime
from pathlib import Path

import httpx

PROXY = "http://127.0.0.1:7890"
START = int(datetime(2026, 9, 4, tzinfo=UTC).timestamp() * 1000)
END = int(datetime(2026, 12, 12, tzinfo=UTC).timestamp() * 1000)
OUT = Path("/home/ubuntu/iron-horizon/data/research")


def fetch_klines(client: httpx.Client, base: str, path: str, symbol: str) -> list[list]:
    out = []
    start = START
    while start < END:
        r = client.get(base + path, params={"symbol": symbol, "interval": "15m",
                                            "startTime": start, "endTime": END - 1, "limit": 1500})
        r.raise_for_status()
        data = r.json()
        if not isinstance(data, list) or not data:
            break
        out.extend(data)
        last = int(data[-1][0])
        if last <= start:
            break
        start = last + 900_000
        time.sleep(0.08)
    return out


def fetch_funding(client: httpx.Client, symbol: str) -> list[tuple[int, float]]:
    out = []
    start = START
    while start < END:
        r = client.get("https://fapi.binance.com/fapi/v1/fundingRate",
                       params={"symbol": symbol, "startTime": start, "endTime": END - 1, "limit": 1000})
        if r.status_code != 200:
            print("funding err", symbol, r.status_code, r.text[:120]); break
        data = r.json()
        if not data:
            break
        for x in data:
            out.append((int(x["fundingTime"]), float(x["fundingRate"])))
        if len(data) < 1000:
            break
        start = int(data[-1]["fundingTime"]) + 1
        time.sleep(0.08)
    out.sort()
    return out


def main() -> int:
    with httpx.Client(proxy=PROXY, timeout=30.0) as c:
        for symbol in ("BTCUSDT", "ETHUSDT"):
            perp = fetch_klines(c, "https://fapi.binance.com", "/fapi/v1/klines", symbol)
            spot = fetch_klines(c, "https://api.binance.com", "/api/v3/klines", symbol)
            print(symbol, "perp", len(perp), "spot", len(spot), flush=True)
            funding = fetch_funding(c, symbol)
            spot_by_t = {int(k[0]): k for k in spot}
            rows = []
            fi = 0; last_f = 0.0
            prev_close = None
            for k in perp:
                t = int(k[0])
                if t < START or t >= END:
                    continue
                s = spot_by_t.get(t)
                o, h, l, cl = float(k[1]), float(k[2]), float(k[3]), float(k[4])
                q = float(k[7]); tb = float(k[10])
                so = sh = sl = sc = sq = stb = 0.0
                if s:
                    so, sh, sl, sc = float(s[1]), float(s[2]), float(s[3]), float(s[4])
                    sq = float(s[7]); stb = float(s[10])
                while fi < len(funding) and funding[fi][0] <= t:
                    last_f = funding[fi][1]; fi += 1
                ret = (cl / prev_close - 1.0) if prev_close else 0.0
                prev_close = cl
                perp_imb = (2.0 * tb / q - 1.0) if q > 0 else 0.0
                spot_imb = (2.0 * stb / sq - 1.0) if sq > 0 else 0.0
                if ret > 0:
                    regime = "SPOT_BUY_IMPULSE" if spot_imb > 0.05 else "LEVERAGED_RISE"
                elif ret < 0:
                    regime = "SPOT_SELL_IMPULSE" if spot_imb < -0.05 else "BEARISH_BUILD_CANDIDATE"
                else:
                    regime = "LEVERAGED_RISE" if perp_imb > 0 else "BEARISH_BUILD_CANDIDATE"
                rows.append({
                    "open_ms": t, "open": o, "high": h, "low": l, "close": cl,
                    "quote_volume": q, "perp_taker_buy_quote": tb,
                    "perp_taker_sell_quote": q - tb,
                    "spot_open": so, "spot_high": sh, "spot_low": sl, "spot_close": sc,
                    "spot_quote_volume": sq, "spot_taker_buy_quote": stb,
                    "spot_taker_sell_quote": sq - stb,
                    "funding_rate": last_f, "return_pct": ret * 100.0,
                    "strength_score": abs(perp_imb) + abs(spot_imb),
                    "trace_regime": regime, "complete": True,
                })
            out = OUT / f"flow-long-{symbol}.json"
            out.write_text(json.dumps(rows), encoding="utf-8")
            print(symbol, "rows", len(rows), "first", datetime.fromtimestamp(rows[0]["open_ms"]/1000, tz=UTC) if rows else None,
                  "last", datetime.fromtimestamp(rows[-1]["open_ms"]/1000, tz=UTC) if rows else None,
                  "funding_events", len(funding), flush=True)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())

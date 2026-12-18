"""Eight-trait vessel profile for BTC/ETH (Binance daily, available history)."""
from __future__ import annotations

import json
import sys
from datetime import UTC, datetime
from pathlib import Path

import httpx

ROOT = Path("/home/ubuntu/iron-horizon")
sys.path.insert(0, str(ROOT / "backend"))
sys.path.insert(0, str(ROOT / "scripts"))
from emx_us_bazi_profile import profile  # noqa: E402
from emx_longtrend_h1 import fetch_klines  # noqa: E402
from emx_yahoo_data import fetch  # noqa: E402


def main() -> int:
    start = int(datetime(2020, 1, 1, tzinfo=UTC).timestamp() * 1000)
    end = int(datetime(2026, 12, 18, tzinfo=UTC).timestamp() * 1000)
    with httpx.Client(proxy="http://127.0.0.1:7890", timeout=30.0, headers={"User-Agent": "Mozilla/5.0"}) as c:
        sp = fetch(c, "^GSPC", "1d", "20y")["rows"]
        spx = {}
        for i in range(1, len(sp)):
            if float(sp[i - 1]["close"]) > 0:
                spx[int(sp[i]["t"])] = float(sp[i]["close"]) / float(sp[i - 1]["close"]) - 1
        out = {}
        for symbol in ("BTCUSDT", "ETHUSDT"):
            rows = fetch_klines(c, symbol, "1d", start, end)
            p = profile(symbol, rows, start, end, spx)
            p["symbol"] = symbol
            p["history_note"] = "Binance daily from 2020; shorter than 20y; beta is to S&P 500"
            out[symbol] = p
            print(json.dumps(p, ensure_ascii=False, indent=1))
    Path(ROOT / "outputs/emx-crypto-bazi").mkdir(parents=True, exist_ok=True)
    (ROOT / "outputs/emx-crypto-bazi/summary.json").write_text(json.dumps(out, ensure_ascii=False, indent=1), encoding="utf-8")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())

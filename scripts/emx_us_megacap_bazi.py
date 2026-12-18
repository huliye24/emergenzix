"""20-year eight-trait BaZi-style profile for six US mega caps (research only)."""
from __future__ import annotations

import json
import sys
from datetime import UTC, datetime
from pathlib import Path

import httpx

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT / "backend"))
sys.path.insert(0, str(ROOT / "scripts"))
from emx_us_bazi_profile import profile  # noqa: E402
from emx_yahoo_data import fetch  # noqa: E402

SYMBOLS = ["AAPL", "MSFT", "AMZN", "GOOGL", "META", "NVDA"]


def main() -> int:
    start = int(datetime(2006, 1, 1, tzinfo=UTC).timestamp() * 1000)
    end = int(datetime(2026, 12, 18, tzinfo=UTC).timestamp() * 1000)
    with httpx.Client(proxy="http://127.0.0.1:7890", timeout=30.0, headers={"User-Agent": "Mozilla/5.0"}) as c:
        sp = fetch(c, "^GSPC", "1d", "20y")["rows"]
        spx = {}
        for i in range(1, len(sp)):
            if float(sp[i - 1]["close"]) > 0:
                spx[int(sp[i]["t"])] = float(sp[i]["close"]) / float(sp[i - 1]["close"]) - 1
        out = {}
        for symbol in SYMBOLS:
            rows = fetch(c, symbol, "1d", "20y")["rows"]
            out[symbol] = profile(symbol, rows, start, end, spx)
            print(json.dumps(out[symbol], ensure_ascii=False), flush=True)
    Path("outputs/emx-us-megacap-bazi").mkdir(parents=True, exist_ok=True)
    Path("outputs/emx-us-megacap-bazi/summary.json").write_text(json.dumps(out, ensure_ascii=False, indent=1), encoding="utf-8")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())

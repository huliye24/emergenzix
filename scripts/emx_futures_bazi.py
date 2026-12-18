"""Add US/ICE-linked futures to the 20-year eight-trait research set."""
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
from emx_yahoo_data import fetch  # noqa: E402

# Yahoo continuous symbols; FTSE=F and Z=F returned 404, so no FTSE 100
# futures are claimed. BZ=F is Brent crude, labelled as ICE-linked.
SYMBOLS = [
    "ES=F", "NQ=F", "YM=F", "RTY=F",       # US equity index futures
    "GC=F", "SI=F", "HG=F",                # metals
    "CL=F", "NG=F",                        # energy
    "ZC=F", "ZS=F", "ZW=F",                # grains
    "6E=F", "6B=F",                        # CME FX futures
    "BZ=F",                                # Brent crude (ICE-linked)
]


def main() -> int:
    start = int(datetime(2006, 1, 1, tzinfo=UTC).timestamp() * 1000)
    end = int(datetime(2026, 12, 18, tzinfo=UTC).timestamp() * 1000)
    out = {}
    with httpx.Client(proxy="http://127.0.0.1:7890", timeout=30.0, headers={"User-Agent": "Mozilla/5.0"}) as c:
        sp = fetch(c, "^GSPC", "1d", "20y")["rows"]
        spx = {}
        for i in range(1, len(sp)):
            if float(sp[i - 1]["close"]) > 0:
                spx[int(sp[i]["t"])] = float(sp[i]["close"]) / float(sp[i - 1]["close"]) - 1
        for symbol in SYMBOLS:
            try:
                d = fetch(c, symbol, "1d", "20y")
                p = profile(symbol, d["rows"], start, end, spx)
                p.update({"symbol": symbol, "exchange": d.get("exchange"),
                          "source": "Yahoo Finance continuous futures"})
                out[symbol] = p
                print(json.dumps({k: p[k] for k in ("symbol", "valid", "current_state")}, ensure_ascii=False), flush=True)
            except Exception as exc:
                print(json.dumps({"symbol": symbol, "error": repr(exc)[:200]}, ensure_ascii=False), flush=True)
    Path(ROOT / "outputs/emx-futures-bazi").mkdir(parents=True, exist_ok=True)
    (ROOT / "outputs/emx-futures-bazi/summary.json").write_text(json.dumps(out, ensure_ascii=False, indent=1), encoding="utf-8")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())

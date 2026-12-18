"""Two-period eight-trait profiles for US 503 and UK 100 (stability study)."""
from __future__ import annotations

import csv
import json
import sys
import time
from concurrent.futures import ThreadPoolExecutor, as_completed
from datetime import UTC, datetime
from pathlib import Path

import httpx

ROOT = Path("/home/ubuntu/iron-horizon")
sys.path.insert(0, str(ROOT / "backend"))
sys.path.insert(0, str(ROOT / "scripts"))
from emx_us_bazi_profile import profile  # noqa: E402
from emx_yahoo_data import fetch  # noqa: E402

OUT = ROOT / "outputs/emx-jiazi-stability"
PROFILES = OUT / "period_profiles.jsonl"
ERRORS = OUT / "errors.jsonl"


def yahoo_symbol(symbol: str) -> str:
    if symbol.endswith(".L"):
        return symbol[:-2].replace(".", "-") + ".L"
    return symbol.replace(".", "-")


def main() -> int:
    import argparse
    ap = argparse.ArgumentParser()
    ap.add_argument("--workers", type=int, default=8)
    args = ap.parse_args()
    OUT.mkdir(parents=True, exist_ok=True)
    assets = {}
    with (ROOT / "data/research/sp500-constituents.csv").open(encoding="utf-8") as f:
        for r in csv.DictReader(f):
            s = r["Symbol"].strip()
            if s:
                assets[s] = "us"
    with (ROOT / "data/research/ftse100-constituents.csv").open(encoding="utf-8") as f:
        for r in csv.DictReader(f):
            s = r["symbol"].strip()
            if s:
                assets[s] = "uk"
    done = set()
    if PROFILES.exists():
        for line in PROFILES.read_text(encoding="utf-8").splitlines():
            if line.strip():
                try:
                    r = json.loads(line)
                    done.add(r["symbol"])
                except Exception:
                    pass
    periods = [("p1", "2006-01-01", "2015-12-31"), ("p2", "2016-01-01", "2026-12-18")]
    start0 = int(datetime(2006, 1, 1, tzinfo=UTC).timestamp() * 1000)
    end0 = int(datetime(2026, 12, 18, tzinfo=UTC).timestamp() * 1000)
    with httpx.Client(proxy="http://127.0.0.1:7890", timeout=30.0, headers={"User-Agent": "Mozilla/5.0"}) as c:
        sp = fetch(c, "^GSPC", "1d", "20y")["rows"]
    spx = {}
    for i in range(1, len(sp)):
        if float(sp[i - 1]["close"]) > 0:
            spx[int(sp[i]["t"])] = float(sp[i]["close"]) / float(sp[i - 1]["close"]) - 1

    def one(symbol, pool):
        with httpx.Client(proxy="http://127.0.0.1:7890", timeout=30.0,
                          headers={"User-Agent": "Mozilla/5.0"}) as c:
            rows = fetch(c, yahoo_symbol(symbol), "1d", "20y")["rows"]
        out = []
        for pname, s, e in periods:
            sm = int(datetime.fromisoformat(s).replace(tzinfo=UTC).timestamp() * 1000)
            em = int(datetime.fromisoformat(e).replace(tzinfo=UTC).timestamp() * 1000)
            p = profile(symbol, rows, sm, em, spx)
            p["symbol"] = symbol
            p["pool"] = pool
            p["period"] = pname
            out.append(p)
        return out

    pending = [(s, p) for s, p in assets.items() if s not in done]
    print("TOTAL", len(assets), "DONE", len(done), "PENDING", len(pending), flush=True)
    with ThreadPoolExecutor(max_workers=args.workers) as ex:
        futs = {ex.submit(one, s, p): s for s, p in pending}
        for f in as_completed(futs):
            s = futs[f]
            try:
                ps = f.result()
                with PROFILES.open("a", encoding="utf-8") as fh:
                    for p in ps:
                        fh.write(json.dumps(p, ensure_ascii=False) + "\n")
                print(json.dumps({"symbol": s, "valid_p1": ps[0]["valid"], "valid_p2": ps[1]["valid"]},
                                 ensure_ascii=False), flush=True)
            except Exception as exc:
                rec = {"symbol": s, "error": repr(exc)[:300]}
                with ERRORS.open("a", encoding="utf-8") as fh:
                    fh.write(json.dumps(rec, ensure_ascii=False) + "\n")
                print(json.dumps(rec, ensure_ascii=False), flush=True)
    print("DONE", flush=True)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())

"""Build 20-year eight-trait profiles for S&P 500 current constituents (research only)."""
from __future__ import annotations

import argparse
import csv
import json
import sys
import time
from concurrent.futures import ProcessPoolExecutor, as_completed
from datetime import UTC, datetime
from pathlib import Path

import httpx

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT / "backend"))
sys.path.insert(0, str(ROOT / "scripts"))
from emx_us_bazi_profile import profile  # noqa: E402
from emx_yahoo_data import fetch  # noqa: E402

LIST = ROOT / "data/research/sp500-constituents.csv"
OUT = ROOT / "outputs/emx-us-sp500-bazi"
PROFILES = OUT / "profiles.jsonl"
ERRORS = OUT / "errors.jsonl"


def yahoo_symbol(symbol: str) -> str:
    return symbol.replace(".", "-")


def load_done() -> set[str]:
    done = set()
    if PROFILES.exists():
        for line in PROFILES.read_text(encoding="utf-8").splitlines():
            try:
                done.add(json.loads(line)["symbol"])
            except Exception:
                pass
    return done


def worker(symbol, meta, start, end, spx):
    with httpx.Client(proxy="http://127.0.0.1:7890", timeout=30.0,
                      headers={"User-Agent": "Mozilla/5.0"}) as c:
        ys = yahoo_symbol(symbol)
        rows = fetch(c, ys, "1d", "20y")["rows"]
        p = profile(symbol, rows, start, end, spx)
        p["yahoo_symbol"] = ys
        p["sector"] = meta.get("GICS Sector")
        p["sub_industry"] = meta.get("GICS Sub-Industry")
        p["date_added"] = meta.get("Date added")
        return p


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--workers", type=int, default=12)
    args = ap.parse_args()
    OUT.mkdir(parents=True, exist_ok=True)
    with LIST.open(encoding="utf-8") as f:
        rows = list(csv.DictReader(f))
    uniq = {}
    for r in rows:
        sym = r["Symbol"].strip()
        if sym:
            uniq[sym] = r
    done = load_done()
    start = int(datetime(2006, 1, 1, tzinfo=UTC).timestamp() * 1000)
    end = int(datetime(2026, 12, 18, tzinfo=UTC).timestamp() * 1000)
    with httpx.Client(proxy="http://127.0.0.1:7890", timeout=30.0,
                      headers={"User-Agent": "Mozilla/5.0"}) as c:
        sp = fetch(c, "^GSPC", "1d", "20y")["rows"]
        spx = {}
        for i in range(1, len(sp)):
            if float(sp[i - 1]["close"]) > 0:
                spx[int(sp[i]["t"])] = float(sp[i]["close"]) / float(sp[i - 1]["close"]) - 1
    pending = [(s, m) for s, m in uniq.items() if s not in done]
    print("TOTAL", len(uniq), "DONE", len(done), "PENDING", len(pending), flush=True)
    with ProcessPoolExecutor(max_workers=args.workers) as ex:
        futs = {ex.submit(worker, s, m, start, end, spx): s for s, m in pending}
        for fut in as_completed(futs):
            s = futs[fut]
            try:
                p = fut.result()
                with PROFILES.open("a", encoding="utf-8") as f:
                    f.write(json.dumps(p, ensure_ascii=False) + "\n")
                print(json.dumps({"symbol": s, "valid": p["valid"], "current": p["current_state"]},
                                 ensure_ascii=False), flush=True)
            except Exception as exc:
                rec = {"symbol": s, "error": repr(exc)[:300]}
                with ERRORS.open("a", encoding="utf-8") as f:
                    f.write(json.dumps(rec, ensure_ascii=False) + "\n")
                print(json.dumps(rec, ensure_ascii=False), flush=True)
    print("DONE", flush=True)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())

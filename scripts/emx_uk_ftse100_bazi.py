"""Build 20-year eight-trait profiles for FTSE 100 constituents (research only)."""
from __future__ import annotations

import csv
import json
import sys
from concurrent.futures import ProcessPoolExecutor, as_completed
from datetime import UTC, datetime
from pathlib import Path

import httpx

ROOT = Path("/home/ubuntu/iron-horizon")
sys.path.insert(0, str(ROOT / "backend"))
sys.path.insert(0, str(ROOT / "scripts"))
from emx_us_bazi_profile import profile  # noqa: E402
from emx_yahoo_data import fetch  # noqa: E402

LIST = ROOT / "data/research/ftse100-constituents.csv"
OUT = ROOT / "outputs/emx-uk-ftse100-bazi"
PROFILES = OUT / "profiles.jsonl"
ERRORS = OUT / "errors.jsonl"


def yahoo_symbol(symbol: str) -> str:
    if symbol.endswith(".L"):
        return symbol[:-2].replace(".", "-") + ".L"
    return symbol


def worker(symbol, meta, start, end, spx):
    with httpx.Client(proxy="http://127.0.0.1:7890", timeout=30.0,
                      headers={"User-Agent": "Mozilla/5.0"}) as c:
        rows = fetch(c, yahoo_symbol(symbol), "1d", "20y")["rows"]
        p = profile(symbol, rows, start, end, spx)
        p["symbol"] = symbol
        p["company"] = meta.get("company")
        p["sector"] = meta.get("sector")
        return p


def main() -> int:
    import argparse
    ap = argparse.ArgumentParser()
    ap.add_argument("--workers", type=int, default=2)
    args = ap.parse_args()
    OUT.mkdir(parents=True, exist_ok=True)
    with LIST.open(encoding="utf-8") as f:
        rows = list(csv.DictReader(f))
    meta = {r["symbol"]: r for r in rows}
    done = set()
    if PROFILES.exists():
        for line in PROFILES.read_text(encoding="utf-8").splitlines():
            try:
                done.add(json.loads(line)["symbol"])
            except Exception:
                pass
    start = int(datetime(2006, 1, 1, tzinfo=UTC).timestamp() * 1000)
    end = int(datetime(2026, 12, 18, tzinfo=UTC).timestamp() * 1000)
    with httpx.Client(proxy="http://127.0.0.1:7890", timeout=30.0,
                      headers={"User-Agent": "Mozilla/5.0"}) as c:
        sp = fetch(c, "^GSPC", "1d", "20y")["rows"]
        spx = {}
        for i in range(1, len(sp)):
            if float(sp[i - 1]["close"]) > 0:
                spx[int(sp[i]["t"])] = float(sp[i]["close"]) / float(sp[i - 1]["close"]) - 1
    pending = [(s, m) for s, m in meta.items() if s not in done]
    print("TOTAL", len(meta), "DONE", len(done), "PENDING", len(pending), flush=True)
    def save(symbol, p):
        with PROFILES.open("a", encoding="utf-8") as f:
            f.write(json.dumps(p, ensure_ascii=False) + "\n")
        print(json.dumps({"symbol": symbol, "valid": p["valid"], "current": p["current_state"]},
                         ensure_ascii=False), flush=True)

    if args.workers <= 1:
        for s, m in pending:
            try:
                save(s, worker(s, m, start, end, spx))
            except Exception as exc:
                rec = {"symbol": s, "error": repr(exc)[:300]}
                with ERRORS.open("a", encoding="utf-8") as f:
                    f.write(json.dumps(rec, ensure_ascii=False) + "\n")
                print(json.dumps(rec, ensure_ascii=False), flush=True)
    else:
        with ProcessPoolExecutor(max_workers=args.workers) as ex:
            futs = {ex.submit(worker, s, m, start, end, spx): s for s, m in pending}
            for fut in as_completed(futs):
                s = futs[fut]
                try:
                    save(s, fut.result())
                except Exception as exc:
                    rec = {"symbol": s, "error": repr(exc)[:300]}
                    with ERRORS.open("a", encoding="utf-8") as f:
                        f.write(json.dumps(rec, ensure_ascii=False) + "\n")
                    print(json.dumps(rec, ensure_ascii=False), flush=True)
    print("DONE", flush=True)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())

#!/usr/bin/env python3
"""Compare Go emx-marketdata snapshots with a direct Python Binance public fetch.

Read-only parity check. No private key, account, position, or order endpoint.
"""
from __future__ import annotations

import argparse
import json
import math
import time
from pathlib import Path

import httpx


def py_bars(client: httpx.Client, base_url: str, symbol: str, interval: str) -> list[dict]:
    r = client.get(
        base_url.rstrip("/") + "/fapi/v1/klines",
        params={"symbol": symbol, "interval": interval, "limit": 500},
    )
    r.raise_for_status()
    now_ms = int(time.time() * 1000)
    out = []
    for row in r.json():
        close_time = int(row[6])
        if close_time >= now_ms:
            continue
        out.append({
            "open_time": int(row[0]),
            "open": float(row[1]),
            "high": float(row[2]),
            "low": float(row[3]),
            "close": float(row[4]),
            "volume": float(row[5]),
            "close_time": close_time,
        })
    return out


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--go-url", default="http://127.0.0.1:19080")
    ap.add_argument("--python-base-url", default="https://fapi.binance.com")
    ap.add_argument("--proxy", default="http://127.0.0.1:7890")
    ap.add_argument("--out", default="/tmp/emx-marketdata-parity.json")
    ap.add_argument("--symbols", default="BTCUSDT,ETHUSDT,WDCUSDT,STXXUSDT")
    ap.add_argument("--intervals", default="15m,1h,4h,1d")
    args = ap.parse_args()

    checks = []
    with httpx.Client(timeout=30.0,
                      headers={"User-Agent": "emx-parity/read-only"}) as go_client, \
         httpx.Client(proxy=args.proxy, timeout=30.0,
                      headers={"User-Agent": "emx-parity/read-only"}) as py_client:
        for symbol in [s.strip() for s in args.symbols.split(",") if s.strip()]:
            for interval in [s.strip() for s in args.intervals.split(",") if s.strip()]:
                snap_r = go_client.get(
                    args.go_url.rstrip("/") + "/v1/snapshot",
                    params={"symbol": symbol, "interval": interval},
                )
                if snap_r.status_code != 200:
                    checks.append({"symbol": symbol, "interval": interval,
                                   "ok": False, "error": f"Go HTTP {snap_r.status_code}"})
                    continue
                snap = snap_r.json()
                go_bars = snap.get("bars") or []
                py = py_bars(py_client, args.python_base_url, symbol, interval)
                go_map = {int(b["close_time"]): b for b in go_bars}
                py_map = {int(b["close_time"]): b for b in py}
                common = sorted(set(go_map) & set(py_map))
                mismatches = []
                for ct in common:
                    a, b = go_map[ct], py_map[ct]
                    for field in ("open_time", "open", "high", "low", "close", "volume", "close_time"):
                        av, bv = a[field], b[field]
                        equal = (av == bv) if isinstance(av, int) else math.isclose(float(av), float(bv), rel_tol=0, abs_tol=1e-9)
                        if not equal:
                            mismatches.append({"close_time": ct, "field": field,
                                               "go": av, "python": bv})
                            break
                checks.append({
                    "symbol": symbol, "interval": interval,
                    "go_ready": bool(snap.get("ready")),
                    "go_schema": snap.get("schema_version"),
                    "go_bars": len(go_bars), "python_bars": len(py),
                    "common": len(common),
                    "missing_in_go": sorted(set(py_map) - set(go_map))[-5:],
                    "missing_in_python": sorted(set(go_map) - set(py_map))[-5:],
                    "mismatches": mismatches[:5],
                    "ok": len(mismatches) == 0 and len(go_bars) > 0,
                })

    report = {
        "checked_at": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()),
        "all_ok": all(c.get("ok") for c in checks),
        "checks": checks,
    }
    Path(args.out).write_text(json.dumps(report, ensure_ascii=False, indent=1), encoding="utf-8")
    print(json.dumps(report, ensure_ascii=False, indent=1))
    return 0 if report["all_ok"] else 1


if __name__ == "__main__":
    raise SystemExit(main())

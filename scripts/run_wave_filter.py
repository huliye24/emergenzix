"""24h live market-state filter snapshot (DF-2 + DF-3), research only, no orders.

Fetches Binance USD-M 4h klines (default WDCUSDT, STXXUSDT, BTCUSDT, ETHUSDT),
15m last bars for 3-bar confirmation, and funding/mark info; computes causal
wave_filter.analyze(); appends one JSON snapshot and log line.

Run once:  python scripts/run_wave_filter.py --symbols WDCUSDT,STXXUSDT,BTCUSDT,ETHUSDT
24h loop:  python scripts/run_wave_filter.py --loop --interval 900
"""

from __future__ import annotations

import argparse
import json
import os
import sys
import time
from datetime import UTC, datetime
from pathlib import Path

import httpx

ROOT = Path("/home/ubuntu/iron-horizon")
sys.path.insert(0, str(ROOT / "backend"))
from emergenzix_api.wave_filter import analyze, format_text  # noqa: E402
from emergenzix_api.wave_filter_sync import maybe_notify, update_model_notes  # noqa: E402
from emergenzix_api.duel_value_filter import analyze_dvl  # noqa: E402
from emergenzix_api.v3_decision import plan_symbol  # noqa: E402

BASE = "https://fapi.binance.com"


def fetch_klines(client: httpx.Client, symbol: str, interval: str, limit: int) -> list[list]:
    r = client.get(BASE + "/fapi/v1/klines", params={"symbol": symbol, "interval": interval, "limit": limit})
    r.raise_for_status()
    return r.json()


def rows_from_klines(raw: list[list]) -> list[dict]:
    # Binance kline: open_time, open, high, low, close, volume, close_time, ...
    return [{"t": int(x[0]), "open": float(x[1]), "high": float(x[2]), "low": float(x[3]),
             "close": float(x[4]), "volume": float(x[5]),
             "quote_volume": float(x[7]) if len(x) > 7 else 0.0,
             "taker_buy_quote": float(x[10]) if len(x) > 10 else 0.0} for x in raw]


def fetch_json(client: httpx.Client, path: str, params: dict) -> object:
    r = client.get(BASE + path, params=params)
    r.raise_for_status()
    return r.json()


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--symbols", default="WDCUSDT,STXXUSDT,BTCUSDT,ETHUSDT")
    ap.add_argument("--out", default=str(ROOT / "data/research/wave-filter-latest.json"))
    ap.add_argument("--log", default=str(ROOT / "data/research/wave-filter.log"))
    ap.add_argument("--loop", action="store_true")
    ap.add_argument("--interval", type=int, default=900)
    args = ap.parse_args()
    proxy = os.environ.get("IRON_HORIZON_PROXY") or os.environ.get("EMERGENZIX_BINANCE_PROXY") or "http://127.0.0.1:7890"
    symbols = [s.strip().upper() for s in args.symbols.split(",") if s.strip()]
    anchors_path = Path(ROOT / "data/research/dvl-value-anchors.json")
    v_state_path = Path(ROOT / "data/research/dvl-v-state.json")
    held_path = Path(ROOT / "data/research/v3-held-symbols.json")
    while True:
        try:
            anchors = json.loads(anchors_path.read_text(encoding="utf-8")) if anchors_path.exists() else {}
        except Exception:
            anchors = {}
        try:
            prev_v_state = json.loads(v_state_path.read_text(encoding="utf-8")) if v_state_path.exists() else {}
        except Exception:
            prev_v_state = {}
        try:
            held_symbols = set(json.loads(held_path.read_text(encoding="utf-8"))) if held_path.exists() else set()
        except Exception:
            held_symbols = set()
        snapshot = {"generated_at": datetime.now(UTC).isoformat(), "source": "BINANCE_USDM_PUBLIC",
                    "research_only": True, "order_permission": False, "symbols": {}}
        lines = []
        try:
            with httpx.Client(proxy=proxy, timeout=25.0) as client:
                for sym in symbols:
                    try:
                        # use only completed bars: request a few extra and drop the current forming bar
                        k4 = fetch_klines(client, sym, "4h", 700)
                        k4_closed = k4[:-1] if k4 else []
                        rows = rows_from_klines(k4_closed)
                        k15 = fetch_klines(client, sym, "15m", 12)
                        k15_closed = k15[:-1] if k15 else []
                        closes15 = [float(x[4]) for x in k15_closed]
                        premium = client.get(BASE + "/fapi/v1/premiumIndex", params={"symbol": sym}).json()
                        res = analyze(rows, intraday_15m_closes=closes15)
                        res["funding_rate"] = premium.get("lastFundingRate")
                        res["mark_price"] = premium.get("markPrice")
                        res["index_price"] = premium.get("indexPrice")
                        res["as_of_open_ms"] = rows[-1]["t"] if rows else None
                        try:
                            oi_hist = fetch_json(client, "/futures/data/openInterestHist",
                                                 {"symbol": sym, "period": "4h", "limit": 500})
                            top_pos = fetch_json(client, "/futures/data/topLongShortPositionRatio",
                                                 {"symbol": sym, "period": "4h", "limit": 500})
                            top_acct = fetch_json(client, "/futures/data/topLongShortAccountRatio",
                                                  {"symbol": sym, "period": "4h", "limit": 500})
                            glob = fetch_json(client, "/futures/data/globalLongShortAccountRatio",
                                              {"symbol": sym, "period": "4h", "limit": 500})
                            depth = fetch_json(client, "/fapi/v1/depth", {"symbol": sym, "limit": 20})
                            prev_v_mid = None
                            if isinstance(prev_v_state.get(sym), dict):
                                prev_v_mid = prev_v_state[sym].get("v_mid")
                            res["dvl"] = analyze_dvl(rows, oi_hist=oi_hist, top_pos_hist=top_pos,
                                                     top_acct_hist=top_acct, global_hist=glob,
                                                     funding_rate=float(premium.get("lastFundingRate") or 0.0),
                                                     depth=depth, factor_anchor=anchors.get(sym),
                                                     previous_v_mid=prev_v_mid,
                                                     market_state={"trend": (res.get("trend") or {}).get("state"),
                                                                    "wave": (res.get("wave") or {}).get("state"),
                                                                    "spectral": (res.get("spectral") or {}).get("state")},
                                                     intraday_confirm=(res.get("intraday_15m") or {}).get("direction"))
                            v2 = res["dvl"].get("v2") or {}
                            if v2.get("mid") is not None:
                                prev_v_state[sym] = {"v_mid": v2.get("mid"), "low": v2.get("low"),
                                                     "high": v2.get("high"), "ts": snapshot["generated_at"]}
                        except Exception as exc:
                            res["dvl"] = {"error": repr(exc)[:250]}
                        try:
                            res["v3_action"] = plan_symbol(sym, res, held=sym in held_symbols)
                        except Exception as exc:
                            res["v3_action"] = {"error": repr(exc)[:200], "action": "SHADOW_ERROR"}
                        snapshot["symbols"][sym] = res
                        line = format_text(sym, res)
                        lines.append(line)
                        print(line, flush=True)
                    except Exception as exc:  # keep other symbols working
                        snapshot["symbols"][sym] = {"error": repr(exc)[:300]}
                        print(f"{sym}: ERROR {exc!r}", flush=True)
        except Exception as exc:
            snapshot["error"] = repr(exc)[:300]
            print(f"snapshot error: {exc!r}", flush=True)
        out = Path(args.out); out.parent.mkdir(parents=True, exist_ok=True)
        tmp = out.with_suffix(out.suffix + ".tmp")
        tmp.write_text(json.dumps(snapshot, ensure_ascii=False, indent=1), encoding="utf-8")
        tmp.replace(out)
        with open(args.log, "a", encoding="utf-8") as f:
            f.write(snapshot["generated_at"] + " " + " || ".join(lines) + "\n")
        try:
            v_state_path.parent.mkdir(parents=True, exist_ok=True)
            v_state_path.write_text(json.dumps(prev_v_state, ensure_ascii=False, indent=1), encoding="utf-8")
        except Exception as exc:
            print(f"v_state ERROR {exc!r}", flush=True)
        try:
            hist_row = {"generated_at": snapshot["generated_at"], "symbols": {}}
            for sym, row in (snapshot.get("symbols") or {}).items():
                if not isinstance(row, dict) or "error" in row:
                    continue
                dvl = row.get("dvl") or {}; v2 = dvl.get("v2") or {}
                hist_row["symbols"][sym] = {
                    "price": row.get("last_close"),
                    "trend": (row.get("trend") or {}).get("state"),
                    "wave": (row.get("wave") or {}).get("state"),
                    "spectral": (row.get("spectral") or {}).get("state"),
                    "e_line": dvl.get("e_line"), "e_state": dvl.get("e_state"),
                    "e_slope": dvl.get("e_slope"), "v2_low": v2.get("low"),
                    "v2_mid": v2.get("mid"), "v2_high": v2.get("high"),
                    "price_position": v2.get("price_position"), "v_state": v2.get("v_state"),
                    "entry_grade": dvl.get("entry_grade"),
                    "v3_action": (row.get("v3_action") or {}).get("action"),
                }
            with open(ROOT / "data/research/v3-history.jsonl", "a", encoding="utf-8") as f:
                f.write(json.dumps(hist_row, ensure_ascii=False) + "\n")
        except Exception as exc:
            print(f"v3_history ERROR {exc!r}", flush=True)
        try:
            note_res = update_model_notes(snapshot, ROOT)
            print("model_notes", note_res.get("daily"), flush=True)
        except Exception as exc:
            print(f"model_notes ERROR {exc!r}", flush=True)
        try:
            tg = maybe_notify(snapshot, ROOT, proxy)
            print("telegram", json.dumps(tg, ensure_ascii=False), flush=True)
        except Exception as exc:
            print(f"telegram ERROR {exc!r}", flush=True)
        if not args.loop:
            return 0
        time.sleep(max(60, int(args.interval)))


if __name__ == "__main__":
    raise SystemExit(main())

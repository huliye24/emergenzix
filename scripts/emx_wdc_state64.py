"""WDC 64-state historical research (descriptive, no orders).

State is encoded at each completed 4h close. Outcomes begin at the next 4h open.
Only already-closed bars are used for state; future bars only for scoring.
"""
from __future__ import annotations

import argparse
import json
import statistics
import sys
from bisect import bisect_right
from datetime import UTC, datetime
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT / "backend"))
sys.path.insert(0, str(ROOT / "scripts"))
from emx_kernel.longterm.research import D1_MS, H4_MS, LongTermConfig, _trends, atr  # noqa: E402
from emergenzix_api.state64 import BIT_NAMES as V1_NAMES, decode_state as decode_v1, encode_state as encode_v1  # noqa: E402
from emergenzix_api.state64_v2 import BIT_NAMES as V2_NAMES, decode_state as decode_v2, encode_state as encode_v2  # noqa: E402
from emx_longtrend_h1 import fetch_klines  # noqa: E402
import httpx  # noqa: E402

SYMBOL = "WDCUSDT"  # overridden by --symbol


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--symbol", default=SYMBOL)
    ap.add_argument("--version", choices=("v1", "v2"), default="v1")
    ap.add_argument("--start", default="2020-01-01")
    ap.add_argument("--end", default=datetime.now(UTC).date().isoformat())
    ap.add_argument("--proxy", default="http://127.0.0.1:7890")
    ap.add_argument("--out-dir", default=str(ROOT / "outputs" / "emx-wdc-state64"))
    args = ap.parse_args()
    start_ms = int(datetime.fromisoformat(args.start).replace(tzinfo=UTC).timestamp() * 1000)
    end_ms = int(datetime.fromisoformat(args.end).replace(tzinfo=UTC).timestamp() * 1000)
    now_ms = int(datetime.now(UTC).timestamp() * 1000)
    cfg = LongTermConfig()
    symbol = args.symbol.upper()
    encode = encode_v2 if args.version == "v2" else encode_v1
    decode = decode_v2 if args.version == "v2" else decode_v1
    bit_names = V2_NAMES if args.version == "v2" else V1_NAMES
    with httpx.Client(proxy=args.proxy, timeout=30.0) as c:
        h4_all = fetch_klines(c, symbol, "4h", start_ms, end_ms)
        d1_all = fetch_klines(c, symbol, "1d", start_ms, end_ms)
    h4 = [r for r in h4_all if int(r["t"]) + H4_MS <= now_ms]
    d1 = [r for r in d1_all if int(r["t"]) + D1_MS <= now_ms]
    if len(h4) < 40 or len(d1) < 25:
        raise SystemExit("not enough history")
    h_closes = [float(r["close"]) for r in h4]
    vols = [float(r["volume"]) for r in h4]
    tr4 = _trends(h_closes, cfg)
    tr1 = _trends([float(r["close"]) for r in d1], cfg)
    d1_close_times = [int(r["t"]) + D1_MS for r in d1]
    atr4 = atr(h4, cfg.atr_period)

    def bits_at(i: int) -> dict:
        dtr = tr1[bisect_right(d1_close_times, int(h4[i]["t"]) + H4_MS) - 1] \
            if bisect_right(d1_close_times, int(h4[i]["t"]) + H4_MS) > 0 else "unknown"
        volume_high = i >= 20 and vols[i] > statistics.median(vols[i - 20:i])
        qv = float(h4[i].get("quote_volume") or 0.0)
        tbq = float(h4[i].get("taker_buy_quote") or 0.0)
        taker = qv > 0 and tbq / qv > 0.5
        vol_high = i >= 20 and float(atr4[i]) > statistics.median(float(x) for x in atr4[i - 20:i])
        flow_bit = (1 if float(h4[i]["close"]) > (float(h4[i]["high"]) + float(h4[i]["low"])) / 2 else 0) \
            if args.version == "v2" else (1 if taker else 0)
        return encode([
            1 if dtr == "up" else 0,
            1 if tr4[i] == "up" else 0,
            1 if i > 0 and h_closes[i] > h_closes[i - 1] else 0,
            1 if volume_high else 0,
            flow_bit,
            1 if vol_high else 0,
        ])

    states = {f"{i:06b}": {"state": i, "n": 0, "up3": 0, "up6": 0, "down3": 0, "down6": 0,
                            "ret3_sum": 0.0, "ret6_sum": 0.0, "neg6_sum": 0.0,
                            "worst6": 0.0, "dd6_sum": 0.0}
              for i in range(64)}
    valid = 0
    for i in range(20, len(h4) - 6):
        ent = float(h4[i + 1]["open"])
        if ent <= 0:
            continue
        c3 = float(h4[i + 3]["close"])
        c6 = float(h4[i + 6]["close"])
        lows = [float(h4[k]["low"]) for k in range(i + 1, i + 7)]
        st = bits_at(i)["label"]
        s = states[st]
        s["n"] += 1
        s["up3"] += int(c3 > ent)
        s["up6"] += int(c6 > ent)
        s["down3"] += int(c3 < ent)
        s["down6"] += int(c6 < ent)
        r6 = c6 / ent - 1.0
        s["ret3_sum"] += c3 / ent - 1.0
        s["ret6_sum"] += r6
        if r6 < 0:
            s["neg6_sum"] += r6
        s["worst6"] = min(s["worst6"], r6)
        s["dd6_sum"] += min(lows) / ent - 1.0
        valid += 1
    out_states = []
    for label, s in states.items():
        n = s["n"]
        out_states.append({
            "state": s["state"], "label": label, "bits": decode(s["state"])["bits"],
            "n": n,
            "p_up_3": round(s["up3"] / n, 4) if n else None,
            "p_up_6": round(s["up6"] / n, 4) if n else None,
            "p_down_3": round(s["down3"] / n, 4) if n else None,
            "p_down_6": round(s["down6"] / n, 4) if n else None,
            "avg_ret_3": round(s["ret3_sum"] / n, 6) if n else None,
            "avg_ret_6": round(s["ret6_sum"] / n, 6) if n else None,
            "avg_down_ret_6": round(s["neg6_sum"] / s["down6"], 6) if s["down6"] else None,
            "worst_ret_6": round(s["worst6"], 6) if n else None,
            "avg_max_drawdown_6": round(s["dd6_sum"] / n, 6) if n else None,
        })
    out_states.sort(key=lambda x: (-x["n"], x["state"]))
    last_i = len(h4) - 1
    current = {**bits_at(last_i), "price": float(h4[last_i]["close"]),
               "close_time": int(h4[last_i]["t"]) + H4_MS,
               "historical_n": states[bits_at(last_i)["label"]]["n"]}
    summary = {"symbol": symbol, "start": args.start, "end": args.end,
               "bars_4h": len(h4), "bars_1d": len(d1), "valid_observations": valid,
               "version": args.version, "bit_names": bit_names, "current": current, "states": out_states}
    out = Path(args.out_dir)
    out.mkdir(parents=True, exist_ok=True)
    (out / "summary.json").write_text(json.dumps(summary, ensure_ascii=False, indent=1), encoding="utf-8")
    with (out / "states.csv").open("w", encoding="utf-8") as f:
        fields = ("label", "n", "p_up_3", "p_up_6", "p_down_3", "p_down_6", "avg_ret_3", "avg_ret_6",
                  "avg_down_ret_6", "worst_ret_6", "avg_max_drawdown_6")
        f.write(",".join(fields) + "\n")
        for s in out_states:
            f.write(",".join(str(s[k]) for k in fields) + "\n")
    print(json.dumps({"symbol": symbol, "bars_4h": len(h4), "bars_1d": len(d1),
                      "valid": valid, "current": current,
                      "nonempty_states": sum(1 for s in out_states if s["n"] > 0),
                      "top": out_states[:8]}, ensure_ascii=False, indent=1))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())

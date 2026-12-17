"""Reconstruct 2026-12-01..12-11 special case from trace: prices, flows, OI, ratios, web nodes."""

from __future__ import annotations

import json
import os
from datetime import UTC, datetime

ROOT = "/home/ubuntu/iron-horizon/data/trace-15m/BTCUSDT"


def ts(ms: int) -> datetime:
    return datetime.fromtimestamp(ms / 1000, tz=UTC)


def load() -> list[dict]:
    rows = []
    for fn in sorted(os.listdir(ROOT)):
        if fn in ("bars-2026-11.jsonl", "bars-2026-12.jsonl"):
            for line in open(os.path.join(ROOT, fn), encoding="utf-8"):
                if line.strip():
                    rows.append(json.loads(line))
    rows.sort(key=lambda r: int(r["open_ms"]))
    return [r for r in rows if "2026-12-01" <= ts(int(r["open_ms"])).strftime("%Y-%m-%d") <= "2026-12-11"]


def agg(rows: list[dict], label: str, start: str, end: str) -> None:
    a = datetime.fromisoformat(start + "+00:00"); b = datetime.fromisoformat(end + "+00:00")
    w = [r for r in rows if a <= ts(int(r["open_ms"])) < b]
    if not w:
        print(label, "no bars"); return
    o = float(w[0]["open"]); c = float(w[-1]["close"])
    hi = max(float(x["high"]) for x in w); lo = min(float(x["low"]) for x in w)
    oi0 = float(w[0]["open_interest"]); oi1 = float(w[-1]["open_interest"])
    pb = sum(float(x.get("perp_taker_buy_quote") or 0) for x in w)
    ps = sum(float(x.get("perp_taker_sell_quote") or 0) for x in w)
    sb = sum(float(x.get("spot_taker_buy_quote") or 0) for x in w)
    ss = sum(float(x.get("spot_taker_sell_quote") or 0) for x in w)
    tpr0 = float(w[0].get("top_position_long_short_ratio") or 0); tpr1 = float(w[-1].get("top_position_long_short_ratio") or 0)
    tar0 = float(w[0].get("top_account_long_short_ratio") or 0); tar1 = float(w[-1].get("top_account_long_short_ratio") or 0)
    gl0 = float(w[0].get("global_long_short_ratio") or 0); gl1 = float(w[-1].get("global_long_short_ratio") or 0)
    f0 = float(w[0].get("funding_rate") or 0); f1 = float(w[-1].get("funding_rate") or 0)
    print(f"\n== {label} ({start} -> {end}) bars={len(w)}")
    print(f" price {o:.1f}->{c:.1f} ({(c/o-1)*100:+.1f}%) high {hi:.1f} low {lo:.1f}")
    print(f" OI {oi0:.0f}->{oi1:.0f} ({(oi1/oi0-1)*100:+.1f}%) | perp buy/sell {pb/1e9:.2f}/{ps/1e9:.2f} net {(pb-ps)/1e9:+.2f}B ({(pb/(pb+ps)*100 if pb+ps else 0):.1f}% buy)")
    print(f" spot buy/sell {sb/1e9:.2f}/{ss/1e9:.2f} net {(sb-ss)/1e9:+.2f}B ({(sb/(sb+ss)*100 if sb+ss else 0):.1f}% buy)")
    print(f" topPos {tpr0:.3f}->{tpr1:.3f} ({(tpr1/tpr0-1)*100 if tpr0 else 0:+.1f}%) | topAcct {tar0:.3f}->{tar1:.3f} ({(tar1/tar0-1)*100 if tar0 else 0:+.1f}%) | global {gl0:.3f}->{gl1:.3f}")
    print(f" funding {f0:.6f}->{f1:.6f}")


def main() -> int:
    rows = load()
    print("rows", len(rows), "range", ts(int(rows[0]["open_ms"])), ts(int(rows[-1]["open_ms"])))
    for label, s, e in [
        ("Dec2 08:00-Dec3 00:00 drift", "2026-12-02T08:00", "2026-12-03T00:00"),
        ("Dec3 00:00-12:00 crash1", "2026-12-03T00:00", "2026-12-03T12:00"),
        ("Dec3 12:00-16:00 bounce", "2026-12-03T12:00", "2026-12-03T16:00"),
        ("Dec3 16:00-Dec4 01:00 fade", "2026-12-03T16:00", "2026-12-04T01:00"),
        ("Dec4 01:00-23:00 crash2", "2026-12-04T01:00", "2026-12-04T23:00"),
        ("Dec4 23:00-Dec5 13:00 final low", "2026-12-04T23:00", "2026-12-05T13:00"),
        ("Dec5 13:00-Dec9 17:00 rebound", "2026-12-05T13:00", "2026-12-09T17:00"),
        ("Dec9 17:00-Dec11 23:45 rollover", "2026-12-09T17:00", "2026-12-11T23:45"),
    ]:
        agg(rows, label, s, e)
    # daily summaries
    from collections import defaultdict
    days = defaultdict(list)
    for r in rows:
        days[ts(int(r["open_ms"])).strftime("%Y-%m-%d")].append(r)
    print("\nDAILY")
    prev = None
    for d in sorted(days):
        w = days[d]; o = float(w[0]["open"]); c = float(w[-1]["close"])
        hi = max(float(x["high"]) for x in w); lo = min(float(x["low"]) for x in w)
        pb = sum(float(x.get("perp_taker_buy_quote") or 0) for x in w)
        ps = sum(float(x.get("perp_taker_sell_quote") or 0) for x in w)
        sb = sum(float(x.get("spot_taker_buy_quote") or 0) for x in w)
        ss = sum(float(x.get("spot_taker_sell_quote") or 0) for x in w)
        oi0 = float(w[0]["open_interest"]); oi1 = float(w[-1]["open_interest"])
        gp0 = float(w[0].get("global_long_short_ratio") or 0); gp1 = float(w[-1].get("global_long_short_ratio") or 0)
        f = float(w[-1].get("funding_rate") or 0)
        print(f"{d} | O {o:.0f} H {hi:.0f} L {lo:.0f} C {c:.0f} | {((c/prev-1)*100 if prev else 0):+.1f}% | OI {((oi1/oi0-1)*100):+.1f}% | perp net {(pb-ps)/1e9:+.2f}B | spot net {(sb-ss)/1e9:+.2f}B | global {gp0:.2f}->{gp1:.2f} | fund {f:.5f}")
        prev = c
    # web events in window
    import sys
    sys.path.insert(0, "/home/ubuntu/iron-horizon/backend")
    from emergenzix_api.trace_web_4h import web_sequences
    print("\nWEB NODES ACCEPTED Dec1-11")
    for direction in (1, -1):
        acc, _ = web_sequences(rows, direction)
        items = []
        for at, rec in acc.items():
            if rec.get("outcome") in ("ACCEPTED_SUPPORT", "ACCEPTED_RESISTANCE"):
                items.append((ts(int(rec.get("available_ms") or at)), rec.get("outcome"),
                              rec.get("support") if direction > 0 else rec.get("resistance")))
        items.sort()
        for t, outcome, level in items[-8:]:
            print(direction, t.strftime("%m-%d %H:%M"), outcome, level)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())

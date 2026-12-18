"""State64 v3-Daily Vessel Registry and 64-state playbook (research only)."""
from __future__ import annotations

import argparse
import csv
import json
from collections import Counter
from datetime import UTC, datetime
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
SOURCES = {
    "emx-state64-v3-daily/summary.json": "v3_daily",
    "emx-state64-v3-uk/summary.json": "v3_uk",
    "emx-state64-v3-us/summary.json": "v3_us",
    "emx-state64-v3-fx/summary.json": "v3_fx",
}


def classify(symbol: str, source: str) -> str:
    if source == "v3_fx":
        return "fx_future"
    if source == "v3_uk":
        return "uk_index" if symbol.startswith("^") else "uk_equity"
    if source == "v3_us":
        return "us_index" if symbol.startswith("^") else "us_etf"
    if symbol in ("WDCUSDT", "STXXUSDT"):
        return "crypto_short"
    if symbol in ("WDC", "STX"):
        return "us_equity"
    if symbol == "GC=F":
        return "gold_future"
    return "crypto"


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--out", default=str(ROOT / "outputs" / "emx-vessel-registry-v3"))
    args = ap.parse_args()
    out = Path(args.out)
    out.mkdir(parents=True, exist_ok=True)
    vessels = []
    for rel, src in SOURCES.items():
        root = json.loads((ROOT / "outputs" / rel).read_text(encoding="utf-8"))
        for symbol, s in root.items():
            current = s.get("current") or {}
            cur_label = current.get("label")
            cur_row = next((x for x in s["states"] if x["label"] == cur_label), None) if cur_label else None
            n_cur = int(cur_row["n"]) if cur_row else 0
            vessels.append({
                "vessel": symbol, "market": classify(symbol, src), "dataset": src,
                "source": "Binance USD-M" if src == "v3_daily" and symbol.endswith("USDT") else "Yahoo Finance",
                "bars": s["bars"], "valid": s["valid"],
                "states_observed": s["nonempty"], "states_missing": 64 - s["nonempty"],
                "current_state": cur_label, "current_date": (
                    datetime.fromtimestamp(current["date"] / 1000, tz=UTC).isoformat()
                    if current.get("date") is not None else None),
                "current_close": current.get("close"),
                "current_state_n": n_cur,
                "current_p_up_6": cur_row["p_up_6"] if cur_row else None,
                "current_avg_ret_6": cur_row["avg_ret_6"] if cur_row else None,
            })
    # 64-state playbook aggregate
    total_valid = sum(v["valid"] for v in vessels)
    state_rows = []
    for i in range(64):
        label = f"{i:06b}"
        n_total = 0
        assets_present = 0
        eligible = 0
        p6s = []
        for v in vessels:
            # Re-open summaries lazily for state-level detail.
            pass
        # Load all state maps once (outside loop alternative: build map below).
        state_rows.append({"label": label})
    # build lookup from loaded summaries
    state_maps = {}
    for rel, src in SOURCES.items():
        root = json.loads((ROOT / "outputs" / rel).read_text(encoding="utf-8"))
        for symbol, s in root.items():
            state_maps[symbol] = {x["label"]: x for x in s["states"]}
    rows = []
    for i in range(64):
        label = f"{i:06b}"
        n_total = 0
        present = 0
        eligible = 0
        p6s = []
        weighted_ret6 = 0.0
        for v in vessels:
            x = state_maps[v["vessel"]][label]
            n_total += x["n"]
            if x["n"] > 0:
                present += 1
            if x["n"] >= 20 and x["p_up_6"] is not None:
                eligible += 1
                p6s.append(x["p_up_6"])
            if x["avg_ret_6"] is not None:
                weighted_ret6 += x["avg_ret_6"] * x["n"]
        up = sum(1 for p in p6s if p > .5)
        down = sum(1 for p in p6s if p < .5)
        eligible_dir = up + down
        consensus = max(up, down) / eligible_dir if eligible_dir else None
        pmean = round(sum(p6s) / len(p6s), 4) if p6s else None
        freq = n_total / total_valid if total_valid else None
        if n_total < 300:
            freq_tier = "RARE"
        elif n_total < 1000:
            freq_tier = "LOW"
        elif n_total < 3000:
            freq_tier = "COMMON"
        else:
            freq_tier = "HIGH"
        if eligible < 5 or n_total < 300:
            signal = "SPARSE_OR_RARE"
        elif pmean is not None and pmean > .55 and consensus is not None and consensus >= .7 and eligible >= 10:
            signal = "UP_CANDIDATE"
        elif pmean is not None and pmean < .45 and consensus is not None and consensus >= .7 and eligible >= 10:
            signal = "DOWN_CANDIDATE"
        else:
            signal = "NO_PROVEN_EDGE"
        rows.append({
            "label": label, "total_n": n_total,
            "frequency": round(freq, 6) if freq is not None else None,
            "frequency_tier": freq_tier,
            "assets_present": present, "eligible_assets_n20": eligible,
            "p_up_6_mean": pmean,
            "direction_consensus": round(consensus, 3) if consensus is not None else None,
            "signal": signal,
            "plan": ("NO_ACTION; sample/coverage insufficient" if signal == "SPARSE_OR_RARE"
                     else "NO_ADD; observation only" if signal == "NO_PROVEN_EDGE"
                     else "OBSERVATION CANDIDATE; requires asset-specific + OOS + cost + risk checks"),
        })
    rows.sort(key=lambda r: (-r["total_n"], r["label"]))
    (out / "vessels.json").write_text(json.dumps({"vessels": vessels, "total_valid": total_valid}, ensure_ascii=False, indent=1), encoding="utf-8")
    with (out / "playbook_v3.csv").open("w", newline="", encoding="utf-8") as f:
        w = csv.DictWriter(f, fieldnames=list(rows[0].keys()))
        w.writeheader()
        w.writerows(rows)
    cur_by_state = {}
    for v in vessels:
        if v["current_state"]:
            cur_by_state.setdefault(v["current_state"], []).append({
                "vessel": v["vessel"], "market": v["market"], "state_n": v["current_state_n"],
                "p_up_6": v["current_p_up_6"], "close": v["current_close"]})
    (out / "current_by_state.json").write_text(json.dumps(cur_by_state, ensure_ascii=False, indent=1), encoding="utf-8")
    print(json.dumps({
        "vessels": len(vessels), "total_valid": total_valid,
        "market_counts": dict(Counter(v["market"] for v in vessels)),
        "frequency_tiers": dict(Counter(r["frequency_tier"] for r in rows)),
        "signals": dict(Counter(r["signal"] for r in rows)),
        "current_states": cur_by_state,
        "010110": next(r for r in rows if r["label"] == "010110"),
    }, ensure_ascii=False, indent=1))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())

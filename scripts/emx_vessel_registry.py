"""Build a vessel registry from State64 v2 summaries (research only)."""
from __future__ import annotations

import argparse
import json
import math
from pathlib import Path
from typing import Any

ROOT = Path(__file__).resolve().parents[1]
SOURCES = {
    "BTCUSDT": ("crypto_perp", "Binance USD-M", "outputs/emx-btcusdt-v2-state64/summary.json"),
    "ETHUSDT": ("crypto_perp", "Binance USD-M", "outputs/emx-ethusdt-v2-state64/summary.json"),
    "SOLUSDT": ("crypto_perp", "Binance USD-M", "outputs/emx-solusdt-v2-state64/summary.json"),
    "BNBUSDT": ("crypto_perp", "Binance USD-M", "outputs/emx-bnbusdt-v2-state64/summary.json"),
    "WDCUSDT": ("crypto_perp", "Binance USD-M", "outputs/emx-wdcusdt-v2-state64/summary.json"),
    "STXXUSDT": ("crypto_perp", "Binance USD-M", "outputs/emx-stxxusdt-v2-state64/summary.json"),
    "WDC": ("us_equity", "Yahoo Finance", "outputs/emx-state64-v2-yahoo/summary.json"),
    "STX": ("us_equity", "Yahoo Finance", "outputs/emx-state64-v2-yahoo/summary.json"),
    "GC=F": ("comex_gold", "Yahoo Finance", "outputs/emx-state64-v2-yahoo/summary.json"),
}
MIN_SAMPLE = 20


def wilson_lower(p: float, n: int, z: float = 1.96) -> float | None:
    if n <= 0 or p is None:
        return None
    denom = 1 + z * z / n
    center = (p + z * z / (2 * n)) / denom
    margin = z * math.sqrt(p * (1 - p) / n + z * z / (4 * n * n)) / denom
    return center - margin


def load(name: str, path: str) -> dict[str, Any]:
    root = json.loads((ROOT / path).read_text(encoding="utf-8"))
    return root[name] if name in root else root


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--out", default=str(ROOT / "outputs" / "emx-vessel-registry"))
    args = ap.parse_args()
    out = Path(args.out)
    out.mkdir(parents=True, exist_ok=True)
    vessels = []
    for name, (market, source, path) in SOURCES.items():
        s = load(name, path)
        label = s["current"]["label"]
        row = next(x for x in s["states"] if x["label"] == label)
        n = int(row["n"])
        p6 = row["p_up_6"]
        p3 = row["p_up_3"]
        lower = wilson_lower(p6, n) if p6 is not None else None
        sample_tier = "insufficient" if n < MIN_SAMPLE else ("weak" if n < 50 else "adequate")
        z = ((p6 - 0.5) / math.sqrt(0.25 / n)) if (n and p6 is not None) else None
        pval = math.erfc(abs(z) / math.sqrt(2.0)) if z is not None else None
        bonf = bool(pval is not None and pval < 0.05 / 64)
        if n < MIN_SAMPLE:
            signal = "SPARSE_NO_ACTION"
        elif bonf and p6 is not None and p6 > 0.5:
            signal = "RESONANCE"
        elif lower is not None and lower > 0.5:
            signal = "OBSERVATION_CANDIDATE"
        else:
            signal = "NO_PROVEN_EDGE"
        vessels.append({
            "vessel": name, "market": market, "source": source,
            "state_version": "state64_v2", "current_state": label,
            "current_close": s["current"].get("price", s["current"].get("close")),
            "current_state_n": n, "p_up_3": p3, "p_up_6": p6,
            "avg_ret_6": row["avg_ret_6"],
            "wilson_lower_6": round(lower, 4) if lower is not None else None,
            "z_p_up_6": round(z, 3) if z is not None else None,
            "p_value_normal_approx": round(pval, 6) if pval is not None else None,
            "bonferroni_pass_0_05": bonf,
            "sample_tier": sample_tier, "signal": signal,
        })
    # Rank only within the same current state and only when n >= MIN_SAMPLE.
    for state in sorted({v["current_state"] for v in vessels}):
        group = [v for v in vessels if v["current_state"] == state and v["current_state_n"] >= MIN_SAMPLE]
        group.sort(key=lambda v: v["wilson_lower_6"] if v["wilson_lower_6"] is not None else -1, reverse=True)
        for rank, v in enumerate(group, start=1):
            v["rank_in_current_state"] = rank if len(group) > 1 else None
    for v in vessels:
        v.setdefault("rank_in_current_state", None)
    vessels.sort(key=lambda v: (v["current_state"], -v["current_state_n"], v["vessel"]))
    (out / "vessels.json").write_text(json.dumps({
        "state_version": "state64_v2", "min_sample_for_rank": MIN_SAMPLE,
        "note": "Same-state ranking only; Wilson lower bound is conservative, not an entry signal.",
        "vessels": vessels,
    }, ensure_ascii=False, indent=1), encoding="utf-8")
    current = {v["vessel"]: {k: v[k] for k in ("market", "current_state", "current_state_n",
                                                "p_up_3", "p_up_6", "wilson_lower_6",
                                                "p_value_normal_approx", "bonferroni_pass_0_05",
                                                "signal", "rank_in_current_state")} for v in vessels}
    (out / "current.json").write_text(json.dumps(current, ensure_ascii=False, indent=1), encoding="utf-8")
    print(json.dumps({"vessels": len(vessels), "states": sorted({v['current_state'] for v in vessels}),
                      "resonance": [v["vessel"] for v in vessels if v["signal"] == "RESONANCE"]},
                     ensure_ascii=False, indent=1))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())

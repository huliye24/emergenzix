"""Map S&P 500 eight-trait profiles to 60-Jiazi pillar labels (research only)."""
from __future__ import annotations

import csv
import json
import math
from collections import Counter
from pathlib import Path

ROOT = Path("/home/ubuntu/iron-horizon")
IN = ROOT / "outputs/emx-us-sp500-bazi"
OUT = ROOT / "outputs/emx-us-jiazi"
OUT.mkdir(parents=True, exist_ok=True)

STEMS = "甲乙丙丁戊己庚辛壬癸"
BRANCHES = "子丑寅卯辰巳午未申酉戌亥"
JIAZI = [STEMS[i % 10] + BRANCHES[i % 12] for i in range(60)]

rows = []
seen = set()
for line in (IN / "profiles.jsonl").read_text(encoding="utf-8").splitlines():
    if line.strip():
        r = json.loads(line)
        sym = r.get("symbol") or r.get("name")
        if sym and sym not in seen:
            seen.add(sym)
            r["symbol"] = sym
            rows.append(r)
# deterministic: use the last/latest duplicate if any
by = {}
for line in (IN / "profiles.jsonl").read_text(encoding="utf-8").splitlines():
    if line.strip():
        r = json.loads(line)
        sym = r.get("symbol") or r.get("name")
        if sym:
            r["symbol"] = sym
            by[sym] = r
rows = [by[s] for s in sorted(by)]
n = len(rows)


def pct(value, vals):
    if value is None:
        return None
    return (sum(1 for x in vals if x <= value) / len(vals)) if vals else None


def bins(scores, q=60):
    order = sorted(range(len(scores)), key=lambda i: scores[i])
    out = [0] * len(scores)
    for rank, i in enumerate(order):
        out[i] = min(q - 1, int(rank * q / len(scores)))
    return out


pairs = {
    "year": ("year_stem_growth", "year_branch_tail"),
    "month": ("month_stem_cycle_beta", "month_branch_liquidity"),
    "day": ("day_stem_trend_vr20", "day_branch_volatility"),
    "hour": ("hour_stem_event_jump", "hour_branch_state_entropy"),
}
for pillar, (a, b) in pairs.items():
    va = [r[a] for r in rows if r.get(a) is not None]
    vb = [r[b] for r in rows if r.get(b) is not None]
    for r in rows:
        r[f"{pillar}_upper_pct"] = pct(r.get(a), va)
        r[f"{pillar}_lower_pct"] = pct(r.get(b), vb)
        r[f"{pillar}_score"] = ((r[f"{pillar}_upper_pct"] or 0) + (r[f"{pillar}_lower_pct"] or 0)) / 2
    idx = bins([r[f"{pillar}_score"] for r in rows], 60)
    for r, i in zip(rows, idx):
        r[f"{pillar}_jiazi"] = JIAZI[i]
        r[f"{pillar}_stem"] = JIAZI[i][0]
        r[f"{pillar}_branch"] = JIAZI[i][1]

with (OUT / "assignments.csv").open("w", newline="", encoding="utf-8") as f:
    fields = ["symbol", "sector"] + list(pairs)
    fields = ["symbol", "sector", "year_jiazi", "month_jiazi", "day_jiazi", "hour_jiazi",
              "year_stem", "year_branch", "month_stem", "month_branch", "day_stem", "day_branch",
              "hour_stem", "hour_branch",
              "year_stem_growth", "year_branch_tail", "month_stem_cycle_beta", "month_branch_liquidity",
              "day_stem_trend_vr20", "day_branch_volatility", "hour_stem_event_jump", "hour_branch_state_entropy"]
    w = csv.DictWriter(f, fieldnames=fields)
    w.writeheader()
    for r in rows:
        w.writerow({k: r.get(k) for k in fields})
(OUT / "assignments.json").write_text(json.dumps(rows, ensure_ascii=False, indent=1), encoding="utf-8")
day_counts = Counter(r["day_jiazi"] for r in rows)
targets = {s: next((r for r in rows if r["symbol"] == s), None) for s in ("WDC", "STX", "AAPL", "MSFT", "AMZN", "GOOGL", "META", "NVDA")}
summary = {
    "profiles_unique": n, "jiazi_per_pillar": 60,
    "day_pillar_counts": dict(sorted(day_counts.items(), key=lambda kv: (-kv[1], kv[0]))),
    "day_pillar_empty": [j for j in JIAZI if j not in day_counts],
    "targets": {s: ({k: r.get(k) for k in ("symbol", "day_jiazi", "day_stem", "day_branch",
                                                  "year_jiazi", "month_jiazi", "hour_jiazi",
                                                  "day_stem_trend_vr20", "day_branch_volatility")}
                    if r else None) for s, r in targets.items()},
}
(OUT / "summary.json").write_text(json.dumps(summary, ensure_ascii=False, indent=1), encoding="utf-8")
print(json.dumps(summary, ensure_ascii=False, indent=1))

"""Map FTSE 100 profiles to 60-Jiazi pillar labels (research only)."""
from __future__ import annotations

import csv
import json
import math
from collections import Counter
from pathlib import Path

ROOT = Path("/home/ubuntu/iron-horizon")
IN = ROOT / "outputs/emx-uk-ftse100-bazi"
OUT = ROOT / "outputs/emx-uk-jiazi"
OUT.mkdir(parents=True, exist_ok=True)

STEMS = "甲乙丙丁戊己庚辛壬癸"
BRANCHES = "子丑寅卯辰巳午未申酉戌亥"
JIAZI = [STEMS[i % 10] + BRANCHES[i % 12] for i in range(60)]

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
    return sum(1 for x in vals if x <= value) / len(vals) if vals else None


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

fields = ["symbol", "company", "sector", "year_jiazi", "month_jiazi", "day_jiazi", "hour_jiazi",
          "year_stem", "year_branch", "month_stem", "month_branch", "day_stem", "day_branch",
          "hour_stem", "hour_branch",
          "year_stem_growth", "year_branch_tail", "month_stem_cycle_beta", "month_branch_liquidity",
          "day_stem_trend_vr20", "day_branch_volatility", "hour_stem_event_jump", "hour_branch_state_entropy"]
with (OUT / "assignments.csv").open("w", newline="", encoding="utf-8") as f:
    w = csv.DictWriter(f, fieldnames=fields)
    w.writeheader()
    for r in rows:
        w.writerow({k: r.get(k) for k in fields})
(OUT / "assignments.json").write_text(json.dumps(rows, ensure_ascii=False, indent=1), encoding="utf-8")
day_counts = Counter(r["day_jiazi"] for r in rows)
out = {"profiles_unique": n, "day_pillar_counts": dict(sorted(day_counts.items(), key=lambda kv: (-kv[1], kv[0]))),
       "empty_day_pillars": [j for j in JIAZI if j not in day_counts],
       "top_day_pillars": list(Counter(r["day_jiazi"] for r in rows).most_common(10)),
       "current_states": dict(Counter(r["current_state"] for r in rows))}
(OUT / "summary.json").write_text(json.dumps(out, ensure_ascii=False, indent=1), encoding="utf-8")
print(json.dumps(out, ensure_ascii=False, indent=1))

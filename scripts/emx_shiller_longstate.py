"""LongState64 monthly US study from Shiller data (1871-present), research only.

This is NOT State64 v3. Shiller monthly data has no volume or intraday OHLC.
Six monthly bits: long trend, mid trend, momentum, CAPE valuation, real-rate
regime, volatility. Results are a separate long-horizon hypothesis.
"""
from __future__ import annotations

import json
import math
import statistics
from pathlib import Path

import xlrd

OUT = Path("data/research/emx-shiller-longstate")
OUT.mkdir(parents=True, exist_ok=True)
book = xlrd.open_workbook("/home/ubuntu/iron-horizon/data/research/shiller/ie_data.xls")
sh = book.sheet_by_name("Data")
rows = []
for i in range(8, sh.nrows):
    try:
        date = float(sh.cell_value(i, 0))
    except (TypeError, ValueError):
        continue
    year = int(date)
    month = int(round((date - year) * 100))
    if month < 1 or month > 12:
        continue
    def val(col):
        try:
            return float(sh.cell_value(i, col))
        except (TypeError, ValueError):
            return None
    price = val(9)  # real total return price
    cape = val(12)
    cpi = val(4)
    rate = val(6)
    if not price or price <= 0 or not cape or cape <= 0 or not cpi or cpi <= 0 or rate is None:
        continue
    rows.append({"year": year, "month": month, "price": price, "cape": cape, "cpi": cpi, "rate": rate})
rows.sort(key=lambda r: (r["year"], r["month"]))
labels = [f"{i:06b}" for i in range(64)]
states = {l: {"n": 0, "up3": 0, "up6": 0, "ret3": 0.0, "ret6": 0.0} for l in labels}
valid = 0
for i in range(120, len(rows) - 6):
    p = rows[i]["price"]
    ma12 = sum(rows[j]["price"] for j in range(i - 11, i + 1)) / 12
    ma24 = sum(rows[j]["price"] for j in range(i - 23, i + 1)) / 24
    ma120 = sum(rows[j]["price"] for j in range(i - 119, i + 1)) / 120
    ma120_prev = sum(rows[j]["price"] for j in range(i - 131, i - 11)) / 120
    rets = [rows[j]["price"] / rows[j - 1]["price"] - 1 for j in range(i - 11, i + 1)]
    vol = statistics.pstdev(rets)
    vol_med = statistics.median([statistics.pstdev([rows[k]["price"] / rows[k - 1]["price"] - 1
                                                     for k in range(j - 11, j + 1)])
                                  for j in range(i - 59, i + 1)])
    inflation = rows[i]["cpi"] / rows[i - 12]["cpi"] - 1
    real_rate = rows[i]["rate"] - inflation * 100
    bits = [
        1 if p > ma120 and ma120 > ma120_prev else 0,
        1 if p > ma12 and ma12 > ma24 else 0,
        1 if p > rows[i - 1]["price"] else 0,
        1 if rows[i]["cape"] > 20 else 0,
        1 if real_rate < 2.0 else 0,
        1 if vol > vol_med else 0,
    ]
    label = "".join(str(b) for b in bits)
    if i + 6 >= len(rows):
        continue
    entry = rows[i + 1]["price"]
    c3, c6 = rows[i + 3]["price"], rows[i + 6]["price"]
    s = states[label]
    s["n"] += 1
    s["up3"] += int(c3 > entry)
    s["up6"] += int(c6 > entry)
    s["ret3"] += c3 / entry - 1
    s["ret6"] += c6 / entry - 1
    valid += 1
out_rows = []
for l, s in states.items():
    n = s["n"]
    out_rows.append({"label": l, "n": n,
                     "p_up_3": round(s["up3"] / n, 4) if n else None,
                     "p_up_6": round(s["up6"] / n, 4) if n else None,
                     "avg_ret_3": round(s["ret3"] / n, 6) if n else None,
                     "avg_ret_6": round(s["ret6"] / n, 6) if n else None})
out_rows.sort(key=lambda x: (-x["n"], x["label"]))
summary = {"source": "Shiller monthly US data 1871-present; no volume/intraday; NOT State64 v3",
           "rows": len(rows), "valid": valid, "states": out_rows,
           "nonempty": sum(x["n"] > 0 for x in out_rows)}
(OUT / "summary.json").write_text(json.dumps(summary, ensure_ascii=False, indent=1), encoding="utf-8")
print(json.dumps({"rows": len(rows), "valid": valid, "nonempty": summary["nonempty"],
                  "top": out_rows[:6]}, ensure_ascii=False, indent=1))

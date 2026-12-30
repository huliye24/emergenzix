#!/usr/bin/env python3
from __future__ import annotations
import json, pathlib
import pandas as pd
from openpyxl import Workbook
from openpyxl.styles import Font, Alignment, PatternFill
from openpyxl.utils import get_column_letter
ROOT = pathlib.Path(__file__).resolve().parents[1]; OUT = ROOT / "outputs/EE03A-20270303"; OUT.mkdir(parents=True, exist_ok=True)
wb = Workbook(); wb.remove(wb.active)
readme = [
 ["Reho EE03-A", "Robust Temporal Representation, Cross-System Transfer and Selective Inference"],
 ["Seed base", "20270303"], ["Evidence", "EE01 #1571; EE02 #1575; A0 PASS; new EE03-A worlds"],
 ["H1", "NOT SUPPORTED"], ["H2", "NOT SUPPORTED"], ["H3", "NOT SUPPORTED"],
 ["R2/R3/R5-Chronos", "HOLD — no approved new GPU window; EE02 release has no raw embedding cache; E08/E09/JL_CUDA not preempted"],
 ["Important", "Synthetic only; no real-market, live-order, deployment or financial claim; all failures/negatives preserved"],
 ["License/use", "Internal research; data and code in PR; evidence ZIP local"],
]
ws = wb.create_sheet("README")
for r in readme: ws.append(r)
ws["A1"].font = Font(bold=True, size=14); ws["A4"].fill = PatternFill("solid", fgColor="FFF2CC"); ws.column_dimensions["A"].width = 24; ws.column_dimensions["B"].width = 110

def add_df(name, df):
    ws = wb.create_sheet(name)
    ws.append(list(df.columns))
    for c in range(1, len(df.columns) + 1): ws.cell(1, c).font = Font(bold=True); ws.cell(1, c).fill = PatternFill("solid", fgColor="D9EAF7")
    for row in df.itertuples(index=False): ws.append(list(row))
    ws.freeze_panes = "A2"; ws.auto_filter.ref = ws.dimensions
    for i, col in enumerate(df.columns, 1): ws.column_dimensions[get_column_letter(i)].width = min(max(12, len(str(col)) + 2), 42)

m = pd.read_csv(ROOT / "results/metrics_ee03a.csv"); add_df("Metrics", m)
add_df("Noise_curve", m[(m.system.isin(["S01", "S02"])) & (m.arm.isin(["R0_C1", "R1_C1", "R4_C1"])) & (m.setting.str.startswith("N"))])
add_df("Mechanism", m[m.setting.str.startswith("M")])
add_df("Selection", m[m.arm.str.startswith("U")])
add_df("Fewshot", pd.read_csv(ROOT / "results/fewshot_ee03a.csv"))
add_df("Calibration", pd.read_csv(ROOT / "matlab/inputs/calibration_curve_ee03a.csv"))
add_df("Risk_coverage", pd.read_csv(ROOT / "matlab/inputs/risk_coverage_ee03a.csv"))
add_df("Leadtime", pd.read_csv(ROOT / "matlab/inputs/leadtime_ee03a.csv"))
h = json.loads((ROOT / "results/h_decisions_ee03a.json").read_text())
flat = []
for hk in ["H1", "H2", "H3"]:
    flat.append({"hypothesis": hk, "decision": h[hk]["decision"], "detail": json.dumps(h[hk], ensure_ascii=False)})
flat.append({"hypothesis": "R2/R3", "decision": "HOLD", "detail": json.dumps(h["hold"], ensure_ascii=False)})
add_df("Decisions", pd.DataFrame(flat))
a0 = pd.DataFrame([{"check": "ZIP SHA256", "value": "3f119d73b7e9c49beaf82cc6cbb54bccdc114f2c237896e6a9ec97bbb5f76532"},
                   {"check": "ZIP entries", "value": 130}, {"check": "SHA256SUMS mismatch", "value": 0},
                   {"check": "freeze code count vs final", "value": "4 vs 22 (historical limitation)"},
                   {"check": "independent primary rows", "value": "S01 15982; S02 15968; S03 31905"},
                   {"check": "primary metric max error", "value": "<1e-9"}, {"check": "EE02 tests", "value": "5 passed"},
                   {"check": "new GPU inference", "value": "none (HOLD)"}])
add_df("A0_receipt", a0)
wb.save(OUT / "Reho_EE03A_科研数据.xlsx")
print("workbook saved", OUT / "Reho_EE03A_科研数据.xlsx")

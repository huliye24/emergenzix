#!/usr/bin/env python3
from __future__ import annotations
import json, pathlib
import pandas as pd
from openpyxl import Workbook
from openpyxl.styles import Font, PatternFill
from openpyxl.utils import get_column_letter
ROOT = pathlib.Path(__file__).resolve().parents[1]; OUT = ROOT / "outputs/EE03A_V02-20270415"; OUT.mkdir(parents=True, exist_ok=True)
wb = Workbook(); wb.remove(wb.active)
ws = wb.create_sheet("README")
for r in [["Reho EE03-A v0.2", "Causal Selective Inference and Prior-Corrected Few-Shot Calibration"], ["Seed", 20270415],
          ["H1", "NOT SUPPORTED"], ["H2", "SUPPORTED (calibration only; AP unchanged)"], ["H3", "NOT SUPPORTED"],
          ["HOLD", "R2/R3/R5-Chronos; no new GPU window; no preemption"],
          ["v0.1", "PR #1578 commit d2705236 preserved unchanged"],
          ["A0", "EE02 release verification PASS; 4 vs 22 code list gap recorded"],
          ["KTB", "kairos-ktb-01 pure-Python; 0 label mismatches; max metric error 8.1e-8; PASS"],
          ["Note", "Synthetic only; no real market, live order, deployment or financial claim"]]: ws.append(r)
ws.column_dimensions["A"].width = 22; ws.column_dimensions["B"].width = 105
ws["A1"].font = Font(bold=True, size=14); ws["A4"].fill = PatternFill("solid", fgColor="C6EFCE"); ws["A3"].fill = PatternFill("solid", fgColor="FFF2CC")

def add_df(name, df):
    ws = wb.create_sheet(name); ws.append(list(df.columns))
    for c in range(1, len(df.columns) + 1): ws.cell(1, c).font = Font(bold=True); ws.cell(1, c).fill = PatternFill("solid", fgColor="D9EAF7")
    for row in df.itertuples(index=False): ws.append(list(row))
    ws.freeze_panes = "A2"; ws.auto_filter.ref = ws.dimensions
    for i, col in enumerate(df.columns, 1): ws.column_dimensions[get_column_letter(i)].width = min(max(12, len(str(col)) + 2), 38)

add_df("Selection_metrics", pd.read_csv(ROOT / "results/selection_metrics_ee03a_v02.csv"))
add_df("Calibration_groups", pd.read_csv(ROOT / "results/calibration_groups_ee03a_v02.csv"))
add_df("Uncertainty_direction", pd.read_csv(ROOT / "matlab/inputs/uncertainty_direction_v02.csv"))
add_df("Risk_coverage", pd.read_csv(ROOT / "matlab/inputs/risk_coverage_v02.csv"))
add_df("Review_timeline", pd.read_csv(ROOT / "matlab/inputs/review_timeline_v02.csv"))
add_df("Noise_metrics", pd.read_csv(ROOT / "matlab/inputs/noise_metrics_v02.csv"))
add_df("v01_v02_compare", pd.read_csv(ROOT / "matlab/inputs/v01_v02_compare.csv"))
h = json.loads((ROOT / "results/h_decisions_ee03a_v02.json").read_text())
rows = []
for hk in ["H1", "H2", "H3"]: rows.append({"hypothesis": hk, "decision": h[hk]["decision"], "detail": json.dumps(h[hk], ensure_ascii=False)})
add_df("Decisions", pd.DataFrame(rows))
add_df("KTB_receipt", pd.DataFrame([{"status": "PASS", "label_mismatches": "0/0", "h1_max_error": 8.1e-8, "host": "kairos-ktb-01", "implementation": "pure Python 3"}]))
add_df("Red_green", pd.DataFrame([{"mode": "legacy", "result": "3 checks FAIL (recorded)"}, {"mode": "fixed", "result": "3 checks PASS; tests 4/4"}]))
wb.save(OUT / "Reho_EE03A_V02_科研数据.xlsx")
print("workbook", OUT / "Reho_EE03A_V02_科研数据.xlsx")

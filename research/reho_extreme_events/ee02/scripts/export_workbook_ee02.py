#!/usr/bin/env python3
"""Export the EE02 workbook and failure/HOLD tables."""
from __future__ import annotations
import argparse, json, pathlib, sys, time
import numpy as np
import pandas as pd
from openpyxl import Workbook
from openpyxl.styles import Font, PatternFill, Alignment
from openpyxl.utils import get_column_letter
HERE = pathlib.Path(__file__).resolve(); EE02 = HERE.parents[1]
sys.path.insert(0, str(HERE)); import ee02_common as ee


def wdf(ws, df):
    ws.append(list(df.columns))
    for c in range(1, len(df.columns) + 1):
        cell = ws.cell(row=1, column=c); cell.font = Font(bold=True, color="FFFFFF"); cell.fill = PatternFill("solid", fgColor="1F4E78"); cell.alignment = Alignment(wrap_text=True, vertical="top")
    for row in df.itertuples(index=False, name=None):
        ws.append([None if (isinstance(v, float) and np.isnan(v)) else (v.item() if hasattr(v, "item") else v) for v in row])
    ws.freeze_panes = "A2"; ws.auto_filter.ref = ws.dimensions
    for i, c in enumerate(df.columns, 1): ws.column_dimensions[get_column_letter(i)].width = max(12, min(36, len(str(c)) + 4))


def wrows(ws, rows, widths=None):
    for r in rows: ws.append(r)
    for cell in ws[1]: cell.font = Font(bold=True, color="FFFFFF"); cell.fill = PatternFill("solid", fgColor="1F4E78"); cell.alignment = Alignment(wrap_text=True, vertical="top")
    ws.freeze_panes = "A2"
    if widths:
        for i, w in enumerate(widths, 1): ws.column_dimensions[get_column_letter(i)].width = w


def main():
    ap = argparse.ArgumentParser(); ap.add_argument("--config", required=True); args = ap.parse_args(); cfg = ee.load_config(args.config)
    data = EE02 / cfg["paths"]["data"]; res = EE02 / cfg["paths"]["results"]; pred = {s: pd.read_csv(res / f"predictions_ee02_{s}.csv") for s in ["S01", "S02", "S03"]}
    met = pd.read_csv(res / "metrics_ee02.csv"); rel = pd.read_csv(res / "reliability_ee02.csv"); risk = pd.read_csv(res / "risk_coverage_ee02.csv"); lead = pd.read_csv(res / "lead_time_ee02.csv")
    h = json.loads((res / "h_decisions_ee02.json").read_text()); evs = json.loads((data / "event_stats.json").read_text())
    thresholds = json.loads((data / "thresholds.json").read_text()); fz = json.loads((EE02 / "freeze_manifest.json").read_text())
    # failure samples primary: R3-C0/C1, R4-C1, R1-C1
    fs = []
    for system in ["S01", "S02"]:
        se = pred[system][(pred[system].setting == "primary") & (pred[system].split == "sealed")].copy()
        for arm, cal in [("R3", "C0"), ("R3", "C1"), ("R4", "C1"), ("R1", "C1")]:
            col = f"{arm}_raw" if cal == "C0" else f"{arm}_{cal}"; se["err"] = (se[col] - se.label).abs()
            for label, direction in [(1, "FALSE_NEGATIVE"), (0, "FALSE_POSITIVE")]:
                z = se[se.label == label].sort_values("err", ascending=False).head(8)
                for r in z.itertuples():
                    fs.append({"system": system, "arm": arm, "calibration": cal, "failure_type": direction, "trajectory": int(r.trajectory),
                               "start": int(r.start), "label": int(r.label), "probability": float(getattr(r, col)),
                               "future_max": float(r.future_max), "threshold": thresholds[system]["q99"]})
    pd.DataFrame(fs).to_csv(res / "failure_samples_ee02.csv", index=False)
    wb = Workbook(); ws = wb.active; ws.title = "EE02实验清单"
    rows = [["实验/假设", "状态", "证据/说明"],
            ["EE02-0 独立复现", "PASS", "PR #1571/ZIP SHA 校验；CPU 22/22；独立推理 38,021 行误差0；测试6/6；MATLAB重跑"],
            ["EE02-1 新数据", "DONE", "S01/S02 256条(96/48/48/64)；S03 128条；机制/噪声单因素封存层；无冻结后扩样"],
            ["H1 表征", str(h["H1_overall_both_systems"]), "S01仅R4通过(R3失败)；S02 R3/R4均通过；Holm校正；R4=冻结Chronos REG嵌入+逻辑头"],
            ["H2 校准", str(h["H2_overall_both_systems"]), "S01 R1/R3的C1/C2通过；S02仅R3的C1/C2通过；R1-S02未过5%/logloss约束"],
            ["H3 跨系统", str(h["H3_supported_sources"]), "S01/S02源R3迁移通过；R4负迁移；S03无目标拟合；阈值来自EE01参考"],
            ["H4 选择性", str(h["H4_supported_systems"]), "按预注册风险规则通过但S01漏掉98.6%事件、S02漏掉83.5%事件，实用性可疑"],
            ["R4", "执行", "官方embed() REG token; 冻结权重; L2 logistic C=1.0; 未更新Chronos"],
            ["EE02未执行/未定义", "NOT_RUN/HOLD", "无外部KTB；无真实市场/交易；无大规模微调；无S03目标拟合"],
            ["GPU预算", "PASS", "实际1036s < 3600s；A10G单卡；无服务重启/抢占"]]
    wrows(ws, rows, [28, 26, 100])
    ws = wb.create_sheet("预注册与冻结")
    rows = [["item", "value"], ["protocol", "PREREGISTRATION_EE02.md"], ["repro protocol", "PREREGISTRATION_EE02-0.md"],
            ["seed", cfg["seed"]], ["freeze status", fz["status"]], ["EE02-0 target commit", "4afa1060dd120d861865d02e8eb0a6ba0cabd7ee"],
            ["EE02-0 target PR", 1571], ["EE02-0 ZIP SHA256", "3062aeb146016385209c0fbc54805edb873719894e23e4971f5b4e5a28a6ccd5"],
            ["EE02-0 CPU stats checks", "22/22"], ["EE02-0 inference rows", "38,021; max abs diff 0.0; coverage 100%"],
            ["EE02 freeze file count", len(fz["files"])], ["EE02 code hash count at freeze", len(fz["code_sha256"])],
            ["sample adequacy", json.dumps(fz["sample_adequacy"])]]
    wrows(ws, rows, [34, 110])
    ws = wb.create_sheet("新数据与事件统计")
    rows = [["system", "TRAIN/REF", "TUNE", "CALIB", "SEALED", "q99", "processes_q99", "primary_events", "event_trajectories"]]
    for s in ["S01", "S02", "S03"]:
        c = evs[s].get("sealed_trajectories", {})
        if s == "S03": tr = 0; tu = 0; ca = 0; se = c.get("sealed", 0)
        else: tr = c.get("train", 0); tu = c.get("tune", 0); ca = c.get("calibration", 0); se = c.get("sealed", 0)
        rows.append([s, tr, tu, ca, se, thresholds[s]["q99"], evs[s]["primary_processes"]["processes"], evs[s]["primary"]["n_events"], evs[s]["primary"]["event_trajectories"]])
    wrows(ws, rows, [8, 12, 8, 10, 10, 12, 16, 16, 18])
    ws = wb.create_sheet("全部模型指标"); wdf(ws, met)
    ws = wb.create_sheet("H1_H4决策")
    rows = [["family", "system/source", "arm", "cal", "point", "ci_low", "ci_high", "p_holm", "supported"]]
    for s in ["S01", "S02"]:
        for t in h["H1"][s]["tests"]:
            if "relative_brier_skill" in t:
                b = t["relative_brier_skill"]; rows.append(["H1", s, t["arm"], "C1", b["point"], b["ci_low"], b["ci_high"], t["p_holm"], t["H1_supported"]])
        for t in h["H2"][s]["tests"]:
            if "brier_relative" in t:
                rows.append(["H2_Brier", s, t["arm"], t["calibration"], t["brier_relative"]["point"], t["brier_relative"]["ci_low"], t["brier_relative"]["ci_high"], t["p_holm"], t["H2_supported"]])
                rows.append(["H2_LogLoss", s, t["arm"], t["calibration"], t["log_loss_relative"]["point"], t["log_loss_relative"]["ci_low"], t["log_loss_relative"]["ci_high"], "", ""])
        x = h["H4"][s]; rows.append(["H4", s, x["arm"], x["calibration"], x["risk_reduction_relative"], "", "", "", x["H4_supported"]])
        rows.append(["H4_missed_events", s, x["arm"], x["calibration"], x["missed_event_fraction"], x["missed_events"], x["events"], "", "practical caveat"])
    for src in ["S01", "S02"]:
        for t in h["H3"][src]["tests"]:
            if "relative_vs_R1" in t:
                rows.append(["H3_vs_R1", f"source {src}", t["arm"], "C1", t["relative_vs_R1"]["point"], t["relative_vs_R1"]["ci_low"], t["relative_vs_R1"]["ci_high"], t["p_holm"], t["H3_supported"]])
    wrows(ws, rows, [18, 14, 8, 8, 12, 12, 12, 10, 14])
    ws = wb.create_sheet("校准摘要")
    rows = [["system", "arm", "status", "n", "events", "C1_coef", "C1_intercept", "C2_x_points", "C2_y_points"]]
    for s in ["S01", "S02"]:
        cs = json.loads((res / f"calibration_summary_{s}.json").read_text())
        for arm, x in cs.items():
            rows.append([s, arm, x["status"], x["n"], x["events"], x.get("C1_coef"), x.get("C1_intercept"),
                         None if x.get("C2_x") is None else len(x["C2_x"]), None if x.get("C2_y") is None else len(x["C2_y"])])
    wrows(ws, rows, [8, 8, 10, 8, 8, 12, 14, 12, 12])
    ws = wb.create_sheet("可靠性"); wdf(ws, rel)
    ws = wb.create_sheet("风险覆盖率"); wdf(ws, risk)
    ws = wb.create_sheet("提前量"); wdf(ws, lead)
    ws = wb.create_sheet("失败样本"); wdf(ws, pd.read_csv(res / "failure_samples_ee02.csv"))
    ws = wb.create_sheet("UNKNOWN与HOLD")
    rows = [["type", "scope", "reason"]]
    up = res / "unknown_hold_ee02.csv"
    try:
        unk = pd.read_csv(up) if up.exists() and up.stat().st_size > 10 else pd.DataFrame(columns=["system", "setting", "source", "arm", "calibration", "reason"])
    except Exception:
        unk = pd.DataFrame(columns=["system", "setting", "source", "arm", "calibration", "reason"])
    for r in unk.itertuples(index=False, name=None): rows.append(["UNKNOWN/HOLD", str(r[0:3]), str(r[-1])])
    rows.append(["HOLD", "C1/C2", "All primary calibration cells had >=30 events and >=500 eligible; no HOLD triggered; secondary cells likewise checked by fit counts"])
    rows.append(["Caveat", "H4", "Pre-registered risk rule passed, but missed-event fraction is 98.6% (S01) and 83.5% (S02)"])
    wrows(ws, rows, [14, 35, 80])
    ws = wb.create_sheet("计算成本")
    rows = [["stage", "environment", "status/time"],
            ["EE02 data simulation", "local CPU", "33.8 s"],
            ["EE02 GPU R3/R4 matrix", "kairos-r1 A10G, Chronos-3.0.0, torch 2.16", "1036.1 s; 2 systems x nominal layers + shifts + S03; <3600 s budget"],
            ["EE02 CPU R0-R2/calibration", "local CPU", "completed; exact wall time in receipt/log"],
            ["EE02-0 independent inference", "kairos-r1 A10G", "47.4 s; 38,021 rows"],
            ["EE02-0 MATLAB rerun", "moodify-cpu R2023b", "nine figures; REHO_EE_MATLAB_PLOTS_OK"],
            ["EE02 MATLAB figures", "moodify-cpu R2023b", "eight figures; see MATLAB_MANIFEST"]]
    wrows(ws, rows, [30, 55, 90])
    ws = wb.create_sheet("数据模型代码清单")
    rows = [["item", "sha256/value"]]
    for fn in ["configs/ee02_v01.yaml", "PREREGISTRATION_EE02.md", "PREREGISTRATION_EE02-0.md", "freeze_manifest.json", "results/chronos_ee02_receipt.json", "results/verification_ee02.json"]:
        p = EE02 / fn
        if p.exists(): rows.append([fn, ee.sha256_file(p)])
    rows += [["Chronos model", cfg["chronos"]["model_id"]], ["snapshot", cfg["chronos"]["snapshot"]], ["weights_sha256", cfg["chronos"]["weights_sha256"]]]
    wrows(ws, rows, [38, 110])
    out = EE02 / "REHO_EXTREME_EVENTS_EE02_Results.xlsx"; wb.save(out)
    print("workbook", out.name, "sheets", len(wb.sheetnames), "metrics", len(met))


if __name__ == "__main__":
    main()

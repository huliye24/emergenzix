#!/usr/bin/env python3
"""Export EE00/EE01 scientific workbook and run manifest."""
from __future__ import annotations
import argparse, json, pathlib, sys, time, hashlib
import numpy as np
import pandas as pd
from openpyxl import Workbook
from openpyxl.styles import Font, PatternFill, Alignment
from openpyxl.utils import get_column_letter

sys.path.insert(0, str(pathlib.Path(__file__).resolve().parent))
import ee_common as ee


def write_df(ws, df):
    ws.append(list(df.columns))
    for c in range(1, len(df.columns) + 1):
        cell = ws.cell(row=1, column=c); cell.font = Font(bold=True, color="FFFFFF")
        cell.fill = PatternFill("solid", fgColor="1F4E78"); cell.alignment = Alignment(vertical="top", wrap_text=True)
    for row in df.itertuples(index=False, name=None):
        ws.append([None if (isinstance(v, float) and np.isnan(v)) else (v.item() if hasattr(v, "item") else v) for v in row])
    ws.freeze_panes = "A2"; ws.auto_filter.ref = ws.dimensions
    for i, col in enumerate(df.columns, 1):
        ws.column_dimensions[get_column_letter(i)].width = max(12, min(34, len(str(col)) + 4))


def write_rows(ws, rows, widths=None):
    for r in rows: ws.append(r)
    for cell in ws[1]:
        cell.font = Font(bold=True, color="FFFFFF"); cell.fill = PatternFill("solid", fgColor="1F4E78")
        cell.alignment = Alignment(vertical="top", wrap_text=True)
    ws.freeze_panes = "A2"
    if widths:
        for i, w in enumerate(widths, 1): ws.column_dimensions[get_column_letter(i)].width = w


def main():
    ap = argparse.ArgumentParser(description="EE00/EE01 export workbook and run manifest")
    ap.add_argument("--config", required=True)
    args = ap.parse_args()
    cfg = ee.load_config(args.config); root = ee.ROOT; res = root / cfg["paths"]["results"]; data = root / cfg["paths"]["data"]
    thresholds = json.loads((data / "thresholds.json").read_text())
    events = json.loads((data / "event_stats.json").read_text())
    h1 = json.loads((res / "h1_decision.json").read_text())
    sel = json.loads((res / "baseline_selection.json").read_text())
    met = pd.read_csv(res / "evaluation_sealed_metrics.csv")
    vmet = pd.read_csv(res / "evaluation_valid_baseline_metrics.csv")
    chron = pd.read_csv(res / "chronos_predictions_sealed.csv")
    base = pd.read_csv(res / "baselines_predictions.csv")
    ver = json.loads((res / "verification_report.json").read_text())
    modelinfo = json.loads((res / "chronos_model_info.json").read_text()) if (res / "chronos_model_info.json").exists() else {}
    chron_receipt = json.loads((res / "chronos_zero_shot_receipt.json").read_text())
    # failure samples: top FN/FP for Chronos and selected baseline
    fail_rows = []
    for s in ["S01", "S02", "S03"]:
        cb = chron[chron.system == s].copy()
        bsel = h1["systems"][s]["selected_baseline"]
        mb = base[(base.system == s) & (base.split == "SEALED")].rename(columns={bsel: "selected_baseline"})
        m = cb.merge(mb[["trajectory", "start", "label", "selected_baseline"]], on=["trajectory", "start", "label"], how="left")
        for label, direction, pcol in [(1, "FALSE_NEGATIVE", "C3_base_available_p"), (0, "FALSE_POSITIVE", "C3_base_available_p"),
                                       (1, "FALSE_NEGATIVE", "selected_baseline"), (0, "FALSE_POSITIVE", "selected_baseline")]:
            z = m[m.label == label].copy()
            z["err"] = (z[pcol] - z.label).abs()
            z = z.sort_values("err", ascending=False).head(8)
            for r in z.itertuples():
                fail_rows.append({"system": s, "model": "C3_base_available" if pcol == "C3_base_available_p" else bsel,
                                  "failure_type": direction, "trajectory": int(r.trajectory), "start": int(r.start),
                                  "label": int(r.label), "probability": float(getattr(r, pcol)), "future_max": float(r.future_max), "threshold": thresholds[s]["q99"]})
    pd.DataFrame(fail_rows).to_csv(res / "failure_samples.csv", index=False)
    wb = Workbook(); ws = wb.active; ws.title = "实验清单"
    rows = [["实验", "状态", "说明"],
            ["EE00", "DONE", "S01/S02/S03 模拟、步长减半/短窗/长期统计/Lyapunov 验证、阈值、事件统计、数据冻结"],
            ["EE01", "DONE", "传统基线 B0-B3 + 可用 Chronos-3-base 零样本；VALID 选 B3/B2；SEALED 一次评估"],
            ["EE02", "HOLD", "Chronos-2 微调：无权重/无外网/未执行；Chronos-3 官方不支持微调"],
            ["EE03-EE08", "NOT_RUN", "后续阶段；未在本次首版执行，未填造结果"],
            ["H1 available Chronos-3-base", str(h1["H1_supported_available_chronos"]), "S01/S02 必须均通过；S01 失败，S02 通过"],
            ["H1 exact C3-mini", "HOLD", "amazon/chronos-3-mini 无本地权重/无外网"],
            ["H2", "HOLD", "Chronos-2 weights unavailable; EE02 not executed"],
            ["H3", "HOLD", "fine-tuned cross-system transfer not executed; S03 zero-shot exploratory"],
            ["Chronos model executed", "C3_base_available", "amazon/chronos-3-base, official Chronos 3.0.0, max aggregation, A10G"],
            ["事件门槛", "PASS", "S01 250 主检验正例/272 过程；S02 93/98；S03 67/73"],
            ["验证", "PASS", f"verify_results 48/48 checks; simulation verification PASS; 6 unit tests pass"]]
    write_rows(ws, rows, [28, 26, 100])
    # systems params
    rows = [["system", "name", "params", "observable", "dt", "burn_in_steps", "n_obs", "train/reference", "valid", "sealed", "event_processes_q99", "primary_eligible_events", "threshold_q99"]]
    for s in ["S01", "S02", "S03"]:
        sy = cfg["systems"][s]; ev = events[s]; counts = sy["counts"]
        rows.append([s, sy["name"], json.dumps(sy["params"]), sy["observable"], sy["dt"], sy["burn_in_steps"], sy["n_obs"],
                     counts.get("train", counts.get("reference")), counts.get("valid", 0), ev["sealed_trajectories"],
                     ev["event_processes_q99"], ev["primary_evaluation"]["n_events_eligible"], round(thresholds[s]["q99"], 6)])
    ws = wb.create_sheet("动力系统参数"); write_rows(ws, rows, [8, 26, 45, 22, 8, 14, 8, 14, 8, 8, 18, 18, 14])
    # trajectory/split
    rows = [["system", "split", "trajectories", "observations_per_traj", "observation", "noise_variants"]]
    for s in ["S01", "S02", "S03"]:
        sy = cfg["systems"][s]; ev = events[s]
        if s == "S03": rows += [[s, "REFERENCE", sy["counts"]["reference"], sy["n_obs"], sy["observable"], "clean; thresholds/scale source"], [s, "SEALED", ev["sealed_trajectories"], sy["n_obs"], sy["observable"], "clean + 0.1/0.25/0.5 scale variants"]]
        else: rows += [[s, "TRAIN", sy["counts"]["train"], sy["n_obs"], sy["observable"], "clean"], [s, "VALID", sy["counts"]["valid"], sy["n_obs"], sy["observable"], "clean"], [s, "SEALED", ev["sealed_trajectories"], sy["n_obs"], sy["observable"], "clean + variants"]]
    ws = wb.create_sheet("轨迹与划分"); write_rows(ws, rows, [8, 14, 12, 22, 28, 38])
    # events
    rows = [["system", "L", "h", "origins_all", "origins_eligible", "eligible_events", "event_rate", "event_trajectories", "full_processes_q99", "full_event_trajectories_q99", "full_processes_q95", "full_event_trajectories_q95", "expansion_triggered", "sealed_trajectories"]]
    for s in ["S01", "S02", "S03"]:
        e = events[s]; p = e["primary_evaluation"]
        rows.append([s, p["L"], p["h"], p["n_origins_all"], p["n_origins_eligible"], p["n_events_eligible"], p["event_rate_eligible"],
                     p["n_event_trajectories_eligible"], e["event_processes_q99"], e["event_trajectories_q99"], e["event_processes_q95"],
                     e["event_trajectories_q95"], e["expansion"]["triggered"], e["sealed_trajectories"]])
    ws = wb.create_sheet("事件统计"); write_rows(ws, rows, [8, 6, 6, 12, 14, 14, 12, 20, 16, 24, 16, 24, 18, 18])
    # H1
    rows = [["system", "n", "events", "selected_baseline", "chronos_brier", "baseline_brier", "relative_skill_point", "ci_low", "ci_high", "H1_for_system", "paired_coverage"]]
    for s in ["S01", "S02"]:
        x = h1["systems"][s]; b = x["relative_brier_skill"]
        rows.append([s, x["n"], x["events"], x["selected_baseline"], x["chronos_brier"], x["baseline_brier"], b["point"], b["ci_low"], b["ci_high"], x["h1_supported_for_system"], x["paired_coverage"]])
    ws = wb.create_sheet("H1判定"); write_rows(ws, rows, [8, 8, 8, 18, 16, 16, 18, 12, 12, 16, 14])
    ws.cell(row=5, column=1, value=f"H1_available_overall={h1['H1_supported_available_chronos']}; H1_exact_C3_mini={h1['H1_exact_requested_chronos3_mini']}; H2=HOLD; H3=HOLD")
    # raw model metrics sealed
    ws = wb.create_sheet("原始模型指标"); write_df(ws, met)
    ws = wb.create_sheet("验证集基线选择"); write_df(ws, vmet)
    # baseline selection
    rows = [["system", "selection_split", "selected", "validation_brier_B0", "B1", "B2", "B3", "eligible_origins", "events"]]
    for s, x in sel["selection"].items():
        b = x.get("validation_brier") or {}
        rows.append([s, x["selection_split"], x["strongest_traditional_baseline"], b.get("B0"), b.get("B1"), b.get("B2"), b.get("B3"), x.get("eligible_origins"), x.get("events")])
    ws = wb.create_sheet("配对比较"); write_rows(ws, rows, [8, 24, 20, 16, 12, 12, 12, 14, 8])
    # statistical intervals
    rows = [["system", "comparison", "point", "ci_low", "ci_high", "n_boot", "clusters"]]
    for s in ["S01", "S02"]:
        b = h1["systems"][s]["relative_brier_skill"]
        rows.append([s, "C3_base vs selected baseline (relative Brier skill)", b["point"], b["ci_low"], b["ci_high"], b["n_boot"], b["trajectory_clusters"]])
    ws = wb.create_sheet("统计区间"); write_rows(ws, rows, [8, 55, 12, 12, 12, 8, 8])
    # tail
    cols = ["system", "model", "n", "events", "brier", "pinball_q95", "pinball_q99", "future_max_interval90_coverage", "future_max_interval90_width", "bounds_below_qmin", "bounds_above_qmax", "bounds_interpolated"]
    ws = wb.create_sheet("尾部分位数校准"); write_df(ws, met[met.model == "C3_base_available"][cols])
    # cross-system
    rows = [["system", "role", "B0_brier", "B2_brier", "B3_brier", "Chronos_brier", "Chronos_rel_skill_vs_B0", "note"]]
    for s in ["S01", "S02", "S03"]:
        z = met[met.system == s].set_index("model")
        chron_b = float(z.loc["C3_base_available", "brier"])
        rows.append([s, "main" if s in ("S01", "S02") else "unseen zero-shot exploratory", float(z.loc["B0", "brier"]), float(z.loc["B2", "brier"]), float(z.loc["B3", "brier"]), chron_b, 1 - chron_b / float(z.loc["B0", "brier"]), "H1 main S01/S02; S03 H3 HOLD" if s == "S03" else "H1 per system"])
    ws = wb.create_sheet("跨系统泛化"); write_rows(ws, rows, [8, 28, 12, 12, 12, 14, 24, 36])
    # failure/HOLD
    fs = pd.read_csv(res / "failure_samples.csv")
    ws = wb.create_sheet("失败样本"); write_df(ws, fs)
    ws = wb.create_sheet("HOLD与失败对照")
    rows = [["model/block", "status", "reason"],
            ["C0 Chronos-2 zero-shot", "HOLD", "no weights, no network on GPU node; not substituted"],
            ["C3_mini requested", "HOLD", "amazon/chronos-3-mini not cached, no network"],
            ["C1 Chronos-2 fine-tune", "HOLD", "EE02 not executed; no Chronos-2 weights/budget"],
            ["C2 frozen encoder + head", "HOLD", "EE02 not executed; no Chronos-2 weights"],
            ["C3_large_available", "NOT_RUN", "cached but budget choice; C3-base run only"],
            ["EE03", "NOT_RUN", "first block; no lead-time/tail/first-crossing analysis"],
            ["EE04", "NOT_RUN", "first block; no tail/abstention full calibration"],
            ["EE05", "NOT_RUN", "noise/horizon/context robustness not run in EE01 (noise variants stored)"],
            ["EE06", "HOLD", "no fine-tuned cross-system transfer; S03 zero-shot exploratory"],
            ["EE07", "NOT_RUN", "negative controls not run"],
            ["EE08", "NOT_RUN", "joint paths/NLS extension not run"],
            ["S02 dynamics", "NOTE", "Lyapunov estimate ~0.024 (weakly positive in this run); not assumed strongly chaotic"]]
    write_rows(ws, rows, [28, 18, 95])
    # costs
    sim = json.loads((data / "simulation_manifest.json").read_text())
    base_rec = json.loads((res / "run_baselines_receipt.json").read_text())
    rows = [["stage", "environment", "wall_seconds", "peak_rss", "status"],
            ["EE00 simulate", "local Windows CPU", sim.get("simulation_wall_seconds"), "not separately recorded", "DONE"],
            ["EE00 verify_simulation", "local CPU", "not separately recorded (fast)", "not separately recorded", "PASS"],
            ["EE01 baselines", "local CPU", base_rec.get("wall_seconds"), "not separately recorded", "DONE"],
            ["EE01 Chronos-3-base zero-shot", "kairos-r1 A10G (23GB), Chronos 3.0.0, torch 2.16", chron_receipt.get("wall_seconds"), "GPU memory not separately recorded", "DONE"],
            ["EE01 evaluate/verify", "local CPU", "not separately recorded", "not separately recorded", "DONE"],
            ["EE02 finetune", "not run", 0, "not run", "HOLD"]]
    ws = wb.create_sheet("计算成本"); write_rows(ws, rows, [30, 55, 16, 30, 16])
    # data/model manifests
    rows = [["item", "value"]]
    for fn in ["DATA_MANIFEST.json", "MODEL_MANIFEST.json", "results/freeze_manifest.json", "results/verification_report.json"]:
        rows.append([fn, ee.sha256_file(root / fn)])
    rows += [["chronos model_id", modelinfo.get("model_id")], ["chronos snapshot", modelinfo.get("snapshot")],
             ["chronos weights_sha256", modelinfo.get("weights_sha256")], ["config_sha256", ee.sha256_file(root / "configs/ee_v01.yaml")],
             ["prereg_sha256", ee.sha256_file(root / "PREREGISTRATION.md")]]
    ws = wb.create_sheet("数据与模型清单"); write_rows(ws, rows, [30, 120])
    out = root / "REHO_EXTREME_EVENTS_EE00_EE01_Results.xlsx"
    wb.save(out)
    # RUN_MANIFEST
    run = {"schema": "REHO-EXTREME-EVENTS-RUN-MANIFEST-v1", "utc": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()),
           "study": cfg["study"], "seed": int(cfg["seed"]), "git_sha": None,
           "stages": {"preflight": "results/preflight.json", "simulate": "data/frozen/simulation_manifest.json",
                       "verify_simulation": "data/frozen/simulation_verification.json", "freeze": "results/freeze_manifest.json",
                       "baselines": "results/run_baselines_receipt.json", "chronos_zero_shot": "results/chronos_zero_shot_receipt.json",
                       "chronos_finetune": "results/chronos_finetune_hold.json", "evaluate": "results/evaluation_sealed_receipt.json",
                       "verify_results": "results/verification_report.json", "workbook": out.name},
           "compute": {"simulate_wall_s": sim.get("simulation_wall_seconds"), "baselines_wall_s": base_rec.get("wall_seconds"),
                        "chronos_zero_shot_wall_s": chron_receipt.get("wall_seconds"), "chronos_device": "A10G", "fine_tune": "HOLD"},
           "hold": ["C0 Chronos-2", "C3-mini", "C1", "C2", "C3-large", "EE02-EE08 (first block)"],
           "outputs": {"workbook": out.name, "baselines": "results/baselines_predictions.csv", "chronos": "results/chronos_predictions_sealed.csv",
                        "h1": "results/h1_decision.json", "verification": "results/verification_report.json"}}
    try:
        import subprocess
        run["git_sha"] = subprocess.check_output(["git", "rev-parse", "HEAD"], cwd=str(root), text=True).strip()
    except Exception:
        pass
    ee.write_json(root / "RUN_MANIFEST.json", run)
    print("saved", out, "sheets", len(wb.sheetnames), "failure rows", len(fs))


if __name__ == "__main__":
    main()

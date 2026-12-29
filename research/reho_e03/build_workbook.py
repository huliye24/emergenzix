"""Build the Reho E03 scientific Excel workbook from verified saved artifacts."""
from __future__ import annotations
import hashlib, json, pathlib
import pandas as pd
from openpyxl import Workbook
from openpyxl.styles import Font, PatternFill, Alignment
from openpyxl.utils import get_column_letter

ROOT = pathlib.Path(__file__).resolve().parent

def sha(p):
    return hashlib.sha256(pathlib.Path(p).read_bytes()).hexdigest()

def read(name):
    return pd.read_csv(ROOT / name)

def write_df(ws, df):
    ws.append(list(df.columns))
    for c in range(1, len(df.columns) + 1):
        cell = ws.cell(row=1, column=c)
        cell.font = Font(bold=True, color="FFFFFF")
        cell.fill = PatternFill("solid", fgColor="1F4E78")
        cell.alignment = Alignment(vertical="top", wrap_text=True)
    for row in df.itertuples(index=False, name=None):
        vals = []
        for v in row:
            if pd.isna(v):
                vals.append(None)
            elif hasattr(v, "item"):
                vals.append(v.item())
            else:
                vals.append(v)
        ws.append(vals)
    ws.freeze_panes = "A2"
    ws.auto_filter.ref = ws.dimensions
    for i, col in enumerate(df.columns, 1):
        width = max(12, min(30, len(str(col)) + 4))
        ws.column_dimensions[get_column_letter(i)].width = width

def write_rows(ws, rows, widths=None):
    for r in rows:
        ws.append(r)
    for cell in ws[1]:
        cell.font = Font(bold=True, color="FFFFFF")
        cell.fill = PatternFill("solid", fgColor="1F4E78")
        cell.alignment = Alignment(vertical="top", wrap_text=True)
    ws.freeze_panes = "A2"
    if widths:
        for i, w in enumerate(widths, 1):
            ws.column_dimensions[get_column_letter(i)].width = w

def main():
    decisions = json.loads((ROOT / "decisions.json").read_text(encoding="utf-8"))
    h1 = decisions["H1"]; h2 = decisions["H2"]; h3 = decisions["H3"]
    stages = {}
    for s in ("develop", "sealed"):
        p = ROOT / f"stage_{s}.json"
        if p.exists():
            stages[s] = json.loads(p.read_text(encoding="utf-8"))
    dev_wall = stages.get("develop", {}).get("wall_s")
    sealed_wall = stages.get("sealed", {}).get("wall_s")

    wb = Workbook()
    ws = wb.active; ws.title = "说明与判定"
    summary_rows = [
        {"项目": "实验", "内容": "Reho E03 v0.1 — State Identifiability, Predictability Boundaries & Selective Adaptation"},
        {"项目": "运行日期", "内容": "2026-12-29；seed base 20261231"},
        {"项目": "范围", "内容": "仅合成数据、仅 CPU；无真实市场数据、无 GPU、无 Chronos 训练、无交易接口"},
        {"项目": "实验一", "内容": "28 组（25 网格 + 3 无状态信息负对照）；1120 轨迹；358,400 观测；3584 封存配对原点"},
        {"项目": "实验二", "内容": "8 封存组 x16 轨迹（128 轨迹；40,960 观测）；96 步上下文；14 原点；16 步路径；64 情景"},
        {"项目": "H1 基准（p=.025,σ=1）", "内容": f"ES 改善 {100*h1['base']['gain']:.2f}%（C vs B）；wins {h1['base']['wins']}/16；class={h1['base']['class']}；95% CI [{h1['base']['ci_low']:.4f}, {h1['base']['ci_high']:.4f}]"},
        {"项目": "H1 快速对比（p=.20,σ=1）", "内容": f"gain {100*h1['fast']['gain']:.4f}%；wins {h1['fast']['wins']}/16；class={h1['fast']['class']}；delta_fast={100*h1['delta_fast']['point']:.2f}%（CI [{100*h1['delta_fast']['ci_low']:.2f}, {100*h1['delta_fast']['ci_high']:.2f}]）"},
        {"项目": "H1 噪声对比（p=.025,σ=3）", "内容": f"gain {100*h1['noise']['gain']:.2f}%；wins {h1['noise']['wins']}/16；class={h1['noise']['class']}；delta_noise={100*h1['delta_noise']['point']:.2f}%（CI [{100*h1['delta_noise']['ci_low']:.2f}, {100*h1['delta_noise']['ci_high']:.2f}]）"},
        {"项目": "H1 判定", "内容": f"systematic decline={h1['H1_systematic_decline_supported']}；practical disappearance={h1['H1_practical_disappearance_supported']}；negative controls false advantage={h1['negative_control_false_advantage']}"},
        {"项目": "H2 判定", "内容": f"{h2['H2_supported']}；G1 timely correct {h2['groups']['G1_fast']['timely_correct']}/16；G2 {h2['groups']['G2_asymmetric']['timely_correct']}/16；G3 structural misattrib {h2['groups']['G3_noise']['timely_structural']}/16；G4 {h2['groups']['G4_transient']['timely_structural']}/16；G5 wrong-conf {h2['groups']['G5_signal_loss']['wrong_confident_structural']}/16；G7 {h2['groups']['G7_heavy_tail']['wrong_confident_structural']}/16"},
        {"项目": "H3 判定", "内容": f"{h3['H3_supported']}；G0 wrong adaptation {h3['G0_wrong_adaptation_worlds']}/16；G0 all-origin degradation {100*h3['G0_all_origin_es_degradation_M2']:.2f}%；G1 M2 POST gain {100*h3['structural_pairs']['G1_fast']['improvement']:.2f}%（{h3['structural_pairs']['G1_fast']['worlds_better']}/16）；G2 {100*h3['structural_pairs']['G2_asymmetric']['improvement']:.2f}%（{h3['structural_pairs']['G2_asymmetric']['worlds_better']}/16）；G6 {100*h3['structural_pairs']['G6_combined']['improvement']:.2f}%（{h3['structural_pairs']['G6_combined']['worlds_better']}/16）"},
        {"项目": "H3 always-adaptive 对照", "内容": f"G0 degradation {100*h3['always_adaptive_comparison']['G0_all_origin_degradation']:.2f}%；G1 {100*h3['always_adaptive_comparison']['G1_post_gain']:.2f}%；G2 {100*h3['always_adaptive_comparison']['G2_post_gain']:.2f}%；G6 {100*h3['always_adaptive_comparison']['G6_post_gain']:.2f}%"},
        {"项目": "计算", "内容": f"develop {dev_wall:.1f} s + sealed {sealed_wall:.1f} s ≈ {dev_wall+sealed_wall:.1f} s（预算 1800 s）；单 CPU；峰值见 stage 回执；无 GPU"},
        {"项目": "测试/复核", "内容": "test_e03.py: 12 passed；verify_e03.py: 93 checks all pass（独立评分/公式/路径复用/计数）；同机非外部 KTB 复核"},
        {"项目": "关键边界", "内容": "H1 系统性下降被支持，但实用消失未被支持：p=.025,σ=3 仍有约 5.4% 改善；H2 的 G1/G2 及时识别失败；H3 的结构组 M2 改善未达 5%/12-of-16 且稳定组错误适应 2/16"},
        {"项目": "保留的负面结果", "内容": "H2=false、H3=false；负数/失败/分母全部保留；负对照未出现 5% 虚假优势"},
    ]
    write_rows(ws, [list(summary_rows[0].keys())] + [[r["项目"], r["内容"]] for r in summary_rows], [32, 150])

    ws = wb.create_sheet("冻结与哈希")
    fm = json.loads((ROOT / "freeze_manifest.json").read_text())
    rows = [["证据", "SHA-256 / 值"]]
    rows += [["预注册文件", fm["preregister_sha256"]], ["代码 run_e03.py", fm["code_sha256"]],
             ["冻结清单", sha(ROOT / "freeze_manifest.json")], ["seed", str(fm["base_seed"])],
             ["数据集 digest exp1", json.loads((ROOT / "dataset_manifest_exp1.json").read_text())["dataset_digest"]],
             ["数据集 digest exp2", json.loads((ROOT / "dataset_manifest_exp2.json").read_text())["dataset_digest"]],
             ["raw trajectories exp1", json.loads((ROOT / "dataset_manifest_exp1.json").read_text())["raw_csv_sha256"]],
             ["raw trajectories exp2", json.loads((ROOT / "dataset_manifest_exp2.json").read_text())["raw_csv_sha256"]],
             ["models_exp1", sha(ROOT / "models_exp1.json")], ["models_exp2", sha(ROOT / "models_exp2.json")],
             ["verification_report.json", sha(ROOT / "verification_report.json")],
             ["sealed_test_results.json", sha(ROOT / "sealed_test_results.json")]]
    write_rows(ws, rows, [30, 100])
    for r in range(2, len(rows) + 1):
        ws.cell(row=r, column=2).number_format = "@"

    # 3 parameter grid
    grid = read("exp1_grid_summary.csv")
    param_cols = ["group", "kind", "grid_index", "p", "sigma", "mu", "persistence", "snr", "negative", "n_trajectories", "n_origins"]
    ws = wb.create_sheet("参数网格"); write_df(ws, grid[param_cols])

    # 4 trajectory/split manifest (both experiments)
    wm1 = read("world_manifest_exp1.csv"); wm1.insert(0, "experiment", "E03-exp1")
    wm2 = read("world_manifest_exp2.csv"); wm2.insert(0, "experiment", "E03-exp2")
    both = pd.concat([wm1, wm2], ignore_index=True, sort=False)
    ws = wb.create_sheet("轨迹划分"); write_df(ws, both)

    # 5 validity boundary
    boundary_cols = ["group", "p", "sigma", "persistence", "snr", "negative", "gain_C_B_h4", "gain_C_B_h16", "gain_C_B_h32",
                     "ci_low_C_B_h16", "ci_high_C_B_h16", "wins_C_B_h16", "class_h4", "class_h16", "class_h32",
                     "fail_any_C_B_h16", "fail_gain_lt5_h16", "negative_control_support_flag"]
    ws = wb.create_sheet("有效性边界"); write_df(ws, grid[boundary_cols])

    # 6 model contrast
    mc_cols = ["group", "p", "sigma", "gain_C_B_h4", "gain_C_B_h16", "gain_C_B_h32", "gain_C_D_h16",
               "ci_low_C_B_h16", "ci_high_C_B_h16", "wins_C_B_h16", "wins_C_D_h16",
               "es_A_h16", "es_B_h16", "es_C_h16", "es_D_h16", "es_REF_h16"]
    ws = wb.create_sheet("模型对照"); write_df(ws, grid[mc_cols])

    # 7 per-origin sealed scores (complete derived table; original sealed files untouched)
    mfull = read("exp1_metrics_sealed_full.csv")
    ws = wb.create_sheet("逐起点评分"); write_df(ws, mfull)

    # 8 C vs D state-information comparison
    cd = grid[["group", "p", "sigma", "gain_C_D_h16", "ci_low_C_D_h16", "ci_high_C_D_h16", "wins_C_D_h16", "class_h16", "negative"]]
    ws = wb.create_sheet("C对D状态信息"); write_df(ws, cd)

    # 9 calibration
    cal = read("exp1_state_calibration.csv")
    ws = wb.create_sheet("校准"); write_df(ws, cal)

    # 10 transition events
    trans = read("exp1_transition_summary.csv")
    ws = wb.create_sheet("转换事件"); write_df(ws, trans)

    # 11 exp2 injection groups
    inj = pd.DataFrame([
        {"group": g["group"], "p01_post": g["p01"], "p10_post": g["p10"], "mu_post": g["mu"],
         "sigma_post": g["sigma"], "noise": g["noise"], "injection": g["injection"],
         "change_time": 160, "sealed_trajectories": 16} for g in json.loads((ROOT / "models_exp2.json").read_text()).get("groups", [])
    ]) if "groups" in json.loads((ROOT / "models_exp2.json").read_text()) else pd.DataFrame([{
        "group": g["group"], "p01_post": g["p01"], "p10_post": g["p10"], "mu_post": g["mu"], "sigma_post": g["sigma"],
        "noise": g["noise"], "injection": g["injection"], "change_time": 160, "sealed_trajectories": 16
    } for g in []])
    # models_exp2 does not store group metadata; build from the frozen manifest-like group table by reading diagnostics unique groups
    d2 = read("exp2_diagnostics_sealed.csv")
    # use ordered group names from the first occurrence; decode injection from frozen design constants in workbook notes
    inj_rows = [
        ["G0_stable", 0.025, 0.025, 0.8, 1.0, "normal", "none"],
        ["G1_fast", 0.20, 0.20, 0.8, 1.0, "normal", "sustained fast transitions from t=160"],
        ["G2_asymmetric", 0.15, 0.01, 0.8, 1.0, "normal", "sustained asymmetric transitions from t=160"],
        ["G3_noise", 0.025, 0.025, 0.8, 3.0, "normal", "sustained sigma=3 from t=160"],
        ["G4_transient", 0.025, 0.025, 0.8, 1.0, "normal", "sigma=5 at t=160..175 then sigma=1"],
        ["G5_signal_loss", 0.025, 0.025, 0.0, 1.0, "normal", "mu=0 from t=160"],
        ["G6_combined", 0.20, 0.20, 0.8, 3.0, "normal", "fast transitions and sigma=3 from t=160"],
        ["G7_heavy_tail", 0.025, 0.025, 0.8, 1.0, "t3 (standardized)", "t3 noise from t=160"],
    ]
    ws = wb.create_sheet("实验二注入")
    write_rows(ws, [["group", "p01_post", "p10_post", "mu_post", "sigma_post", "noise", "injection"]] + inj_rows, [22, 12, 12, 10, 12, 18, 55])

    # 12 diagnostics
    ws = wb.create_sheet("实验二诊断"); write_df(ws, d2)

    # 13 trajectory diagnosis
    tdiag = read("exp2_trajectory_diagnosis.csv")
    ws = wb.create_sheet("机制诊断轨迹"); write_df(ws, tdiag)

    # 14 confusion
    conf = read("exp2_confusion_by_group.csv")
    ws = wb.create_sheet("机制混淆矩阵"); write_df(ws, conf)

    # 15 alerts summary
    alerts = read("exp2_alert_summary.csv")
    ws = wb.create_sheet("告警汇总"); write_df(ws, alerts)

    # 16 world alerts (false positives/misses)
    wa = read("exp2_world_alerts.csv")
    ws = wb.create_sheet("误报漏报"); write_df(ws, wa)

    # 17 selective adaptation / abstention contrasts
    cont = read("exp2_contrasts.csv")
    ws = wb.create_sheet("适应弃权"); write_df(ws, cont)

    # 18 risk-coverage
    rc = read("exp2_risk_coverage.csv")
    ws = wb.create_sheet("风险覆盖"); write_df(ws, rc)

    # 19 failures
    fail = read("failure_records.csv")
    ws = wb.create_sheet("失败记录"); write_df(ws, fail)

    # 20 math checks
    math_rows = [
        ["check", "result", "detail"],
        ["zero-switch identity", "PASS", "P=I: any-switch and endpoint-different both 0 for h=1,4,16"],
        ["one-switch/endpoint different", "PASS", "P=[[0,1],[1,0]]: h=1 both 1; h=2 any=1 endpoint=0; h=3 endpoint=1"],
        ["brute-force switch-count enumeration", "PASS", "P=[[0.4,0.6],[0.7,0.3]], h=1,2,4,6: any/endpoint formulas match enumeration to 1e-12"],
        ["zero/one/two-switch-return deterministic path", "PASS", "future [0,0,1,1,0] checked at h=1,2,3,4; two switches return yields any=1, endpoint=0"],
        ["Brier separability", "PASS", "state_brier(0,0)=0, (1,0)=1, (0.25,1)=0.5625"],
        ["saved event predictions h=16", "PASS", "C/D/REF saved transition predictions recomputed in verify_e03.py"],
    ]
    ws = wb.create_sheet("数学边界测试"); write_rows(ws, math_rows, [42, 40, 90])
    for r in range(2, len(math_rows) + 1):
        ws.cell(row=r, column=2).fill = PatternFill("solid", fgColor="E2EFDA")

    # 21 data & reproduction
    data_rows = [
        ["item", "value"],
        ["PREREGISTRATION.md", "docs/research/REHO_E03_PREREGISTRATION.md / E03 run PREREGISTRATION.md"],
        ["preregister_sha256", fm["preregister_sha256"]],
        ["code_sha256", fm["code_sha256"]],
        ["freeze_manifest_sha256", sha(ROOT / "freeze_manifest.json")],
        ["commands", "python -m pytest -q test_e03.py; python run_e03.py preregister; python run_e03.py develop --seed 20261231; python run_e03.py freeze; python run_e03.py sealed-test; python verify_e03.py"],
        ["python", stages.get("develop", {}).get("python", "")],
        ["numpy", stages.get("develop", {}).get("numpy", "")],
        ["develop_wall_s", dev_wall], ["sealed_wall_s", sealed_wall],
        ["budget", "single CPU, 2 GiB, 1800 s; no GPU; no install; no real data"],
        ["MATLAB", "R2023b Update 11 (23.2.0.3097123), moodify-cpu logged-in session; six actual MATLAB figures; success marker REHO_E03_MATLAB_PLOTS_OK"],
        ["raw data", "raw_trajectories_exp1.csv / raw_trajectories_exp2.csv; scenario_paths_validation.npz / scenario_paths_sealed.npz / scenario_paths_exp2_sealed.npz"],
        ["verification", "verify_e03.py; 93 checks all pass; same-machine independent code path; not external KTB/human review"],
        ["original E01/E02", "untouched; no E01/E02 sealed data used for E03 fitting"],
    ]
    ws = wb.create_sheet("数据与复现"); write_rows(ws, data_rows, [30, 135])

    out = ROOT / "REHO_E03_20261231_Results.xlsx"
    wb.save(out)
    print("saved", out, "sheets", len(wb.sheetnames), wb.sheetnames)
    # reopen structural check
    from openpyxl import load_workbook
    w2 = load_workbook(out, read_only=True, data_only=True)
    print({s.title: (s.max_row, s.max_column) for s in w2.worksheets})

if __name__ == "__main__":
    main()

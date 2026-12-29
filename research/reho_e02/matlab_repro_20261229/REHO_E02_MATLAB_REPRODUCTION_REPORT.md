# Reho E02 复现与 MATLAB 重制工作报告

- 实验：Reho E02 v0.1 — Nonstationary State Dynamics and Hypothesis Falsification
- 日期：2026-12-29
- 范围：仅合成数据、仅云端 CPU、研究用途；无真实金融数据、无 GPU、无交易账户/下单/排程变更
- 原始归档：`Reho_E02_完整科研证据包_v0.1.zip`
- 原始归档 SHA-256：`64419c4c1265035bed8414ef4d3c0fea7f76cd64dbd4d02ee3dd8198eef10e98`

---

## 1. 上传与验证

原始归档已上传并校验：

- 云服务器：`moodify-cpu:/home/ubuntu/reho-research-staging/e02-archive/Reho_E02_完整科研证据包_v0.1.zip`
- 远端 SHA-256 与原始一致：`64419c4c1265035bed8414ef4d3c0fea7f76cd64dbd4d02ee3dd8198eef10e98`
- GitHub 分支：`research/reho-e02-20261229`
- GitHub 路径：`research/reho_e02/Reho_E02_完整科研证据包_v0.1.zip`
- GitHub commit：`cd9948151d71b2b1dfdd06476a88d41dbfb4aff4`
- 归档内冻结文件哈希核对通过：
  - `PREREGISTRATION.md`: `2106c6f481facecd5b7f382906f6e480f54596d51a6971936cdfc53386d0e851`
  - `run_e02.py`: `05f25daaf07de08edfa31e41fe9d82e2231818f1e916ceadebf35bbb3d80728f`
  - `e01_reference.py`: `632f08f0ff691aa670beebbb0a7a655e2ee8a0cdedc2b6326d01202d8de4ff89`

独立复现目录（不复用原始评分输出）：
`/home/ubuntu/reho-research-staging/e02-repro-20261229T1345Z`

---

## 2. 云端 CPU 复现

按任务书 5.1：只解压冻结源码/脚本；单 CPU 核；`ulimit -v 1048576`（1 GiB）；`timeout 600s`；单线程 BLAS；无 GPU；无网络。

| 项目 | 历史归档运行 | 本次云端复现 |
|---|---|---|
| Python | 3.12.16 | 3.12.3 |
| NumPy | 2.3.5 | 1.26.4 |
| CPU / 内存限制 | 单核；1 GiB 上限 | 单核；1 GiB 上限 |
| 运行时间（wall） | 35.505 s | **12.329 s** |
| 峰值 RSS | 175,816 KiB | **182,224 KiB** |
| 退出码 | 0 | **0** |
| 原始世界 / 观测 | 112 / 35,840 | **112 / 35,840** |
| 逐起点评分 | 4,032 / 4,032 | **4,032 / 4,032** |
| failures | 0 | **0** |

5.2 回执/分母/哈希检查通过：112 worlds、expected_rows=4032、actual_rows=4032、failures=0；各产出文件 SHA-256 与 receipt 一致。

**历史 vs 复现数值差异：**
- 冻结阈值：历史 `1.93980684449173`，复现 `1.9398068444915886`；绝对差 `1.414e-13`
- 最大 Energy Score 差：`2.365e-10`
- MAE/覆盖率/宽度/状态概率/Brier 差值均在约 `1e-12` 量级或更小
- 文本字段差异：**0**
- `alert_summary.csv`：逐行一致
- 12 个 POST contrasts：文本字段一致，数值差最大约 `6.4e-14`
- H1（monitor）：历史 False，复现 **False**
- H2（adaptive）：历史 False，复现 **False**

结论：**复现结果与历史证据在浮点容差内一致，未改变任何主假设结论。**

---

## 3. MATLAB 实际运行证据

原始归档的 `plot_e02.m` 此前未运行，原图由 Python 绘制。本次在 `moodify-cpu` 的已登录 MATLAB 会话中实际执行：

- MATLAB：**R2023b Update 11（23.2.0.3097123）**
- 工作目录：`/home/ubuntu/reho-research-staging/e02-repro-20261229T1345Z`
- 执行命令：
  `diary('matlab_run.log'); disp(version); addpath(pwd); plot_e02(pwd, fullfile(pwd,'figures_matlab')); diary off;`
- 输出日志：
  ```
  23.2.0.3097123 (R2023b) Update 11
  REHO_E02_MATLAB_PLOTS_OK
  ```
- 脚本：`plot_e02.m`
- 脚本 SHA-256：`6f028d395ce5c53ca043584d08b0c4716686bfaeb3d564865cd43d1d128fc105`
- 输入（复现 CSV）：
  - `alert_summary.csv`: `418a0e1b56351d322a9abbaddbf717fe91845cda3cf82b4666aef9a3eba9f5ad`
  - `metrics.csv`: `217ad349b3d9663153f6048edd17e9ee55512fcf18ba7db9572566c7be9f00f1`
  - `contrasts.csv`: `b1b70e48292183601be7f1a11b0a80e65043faf02e3685ab393ecead99923b50`
  - `example_paths.csv`: `961e82ebb8a2d256423c068187f5580a97bcb797aedd611aff84734db4661cde`
- 输出图 SHA-256：
  - `fig01_surprise.png`: `9285e9cd780a861da04ac68fc601ccf09111f07043ecfca1e3abe938498eb399`
  - `fig02_detection.png`: `7c7dcdbbafdb2b473d9e15f9695487c3a9e7f3333cda1f00465c3a93a9084df7`
  - `fig03_adaptation.png`: `2dff107a6139274ee50653da9e1cd21ea49a996abb94221683075792e9fe2b94`
  - `fig04_scenario_paths.png`: `3641da4391099de06fe63651d156c55cf8e3e3fb55900faa4f23b114971c5c1b`

四张图已逐张检查；数据来自本次复现的 CSV，不是原归档的 Python 图。原始归档的 11 页签 Excel 也已验证存在并保留：11 个工作表，行数/列数正常（原文件未修改）。

---

## 4. 科学结论（保持负面结果）

- **H1 未获支持**：冻结 NLL 告警不能可靠识别结构转换。
  - 稳定组：0/12 任意告警
  - 快速转换：仅 3/12 在 32 步内告警，另有 8/12 迟报
  - 非对称转换：0/12 及时告警
  - 测量噪声：12/12；瞬时噪声：12/12；状态信息消失：9/12 及时（其中 1 个提前误报，干净及时 8/12）
- **H2 未获支持**：
  - POST 快速组 C vs B：+26.76%（12/12 世界改善）
  - POST 非对称组 C vs B：+5.74%（9/12 世界改善，95% 描述区间跨零）
  - 稳定组 C：-6.02%（2/12 改善），超过 -5% 保护门
  - 告警门控 D：稳定组 0%，快速组仅 +0.95%，非对称组 0%
- **解释边界**：
  - 预测失配 ≠ 真实状态转换机制识别；噪声/暂态冲击/信息消失也会触发告警。
  - G3/G5 的预测改善反映模型失配，不代表恢复了真实隐状态。
  - 当前本地的复现为同机/非作者运行，尚非独立 KTB 跨机复算，也不是真实金融市场或交易收益证据。
  - #1562/#1563 保持开放；E03 需另行预注册。

---

## 5. 产物与后续

本次新增/保留的产物：
- 原归档（未修改）：`research/reho_e02/Reho_E02_完整科研证据包_v0.1.zip`
- MATLAB 四图与运行日志：`research/reho_e02/matlab_repro_20261229/figures_matlab/`（本次同步）
- MATLAB 复现论文：`Reho_E02_WorkingPaper_v0.1_MATLAB_Reproduction.pdf`
- 复现验证清单：`reproduction_verification.json`
- MATLAB 运行回执：`MATLAB_RUN_RECEIPT.json`
- 云端复现目录：`/home/ubuntu/reho-research-staging/e02-repro-20261229T1345Z`

下一实验建议：E03 分开观测分布变化与动力学/转换证据；对稳定/不确定状态约束适应或弃权；使用新的独立世界，不能回调 E02 封存集；完成独立 KTB/跨机复算后再讨论更大的模型或真实数据。

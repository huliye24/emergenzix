# Reho S64-H01 v0.1 工作报告

**日期:** 2026-12-30 UTC  
**基线:** PR #1580/#1581/#1582；用户提供 `Live_Strategy_State64_Export_20261230.zip`（SHA256 `e15cc6de...`）。  
**总结:** H01-0 账本 KTB 通过；A0/A1/B/E 在 64 个 pilot + 64 个独立 final sealed 合成世界上运行；**C（Chronos）与 D（Reho+Chronos）HOLD**，因为 E08/E09 活动且没有 H01 GPU 授权。联合模型不做成功声明；没有真实 BTC 收益结论。

## 命令与阶段

```bash
python run_s64_hybrid.py --stage preflight
python run_s64_hybrid.py --stage ledger-fixtures
python run_s64_hybrid.py --stage pilot
python run_s64_hybrid.py --stage freeze
python run_s64_hybrid.py --stage experiment --resume --max-hours 24
python run_s64_hybrid.py --stage verify
python run_s64_hybrid.py --stage report
```

实际运行：pilot 64/64 世界（0.013 h）；final sealed 64/64 世界（0.013 h）；未为了 24 小时延长计算。保存 `pilot_state.json`、`final_state.json` 与逐世界结果，支持 `--resume`。未启动实盘执行器、未连接交易所/账户、未下单、未修改审批/杠杆/风控/生产配置。

## 门禁

| 项目 | 状态 | 原因/证据 |
|---|---|---|
| H01-0 A0/A1 账本 | **PASS（合成）** | 9/9 行 KTB 独立重算；A0 在 stop 越过 entry 后高估剩余风险；A1 分离剩余风险/锁定收益 |
| H01-1 模型审计 | **C/D HOLD** | Chronos-3-base 存在且有哈希；A10G 空闲但 E08/E09 活动（HOLD_WINDOW），无 H01 授权；不抢占 E08/E09/JL_CUDA |
| Reho E08 模型 | **HOLD / 不适用** | E08 Reho 是 9×448、21.8M 参数、128×8 输入、极端事件路径基准；不是 State64 状态表征 checkpoint，且 E08/E09 正在用 |
| B Reho 代理 | **合成运行** | `RehoStateFilter-H01-v0.1` CPU 在线滤波，仅作独立代理；报告明确不是官方 E08/JL checkpoint |
| E kNN 基线 | **合成运行** | TRAIN 世界特征库、k=15；无未来数据 |
| A0/A1/B/E pilot | **PASS（合成）** | 64/64 世界，256 行（4 组×64） |
| A0/A1/B/E final sealed | **PASS（合成）** | 64/64 独立世界，256 行 |
| KTB 合成验证 | **PASS** | 账本 9/9、结果行 256、groups 4、worlds 64、finite 256 |
| 真实 BTC | **HOLD** | D01-A 权利 HOLD；D01-D 未执行；真实数据未进入训练/回放 |
| 联合模型 | **NOT_TESTABLE_JOINT** | C/D HOLD；无 Reho+Chronos 联合结果；不晋升、不生成实盘白名单 |

## 模型/数据审计

- Chronos-3-base：缓存 `/home/ubuntu/emergenzix-chronos-v3/hf-cache`；snapshot `b65dbfd2bd25406babf520e5da5a13a5e94beca2`；config SHA256 `1ddbfda3e4cdd21e7c00868d15e23a2d4ae7ec2c6afef832cd487518b246322b`；weights SHA256 `ff8ec0605f8fa6114fa8b9a379a016babb547c7dada91c007ac9bea7643a8ccc`；946,782,092 bytes。
- 2026-12-30T11:31Z A10G 显存 0 MiB；但 E08/E09 进程活动（E08 已保存 63 步、HOLD_WINDOW；E09 等待）；无 H01 GPU 授权；不启动 Chronos 推理。
- Reho E08：9×448、7 heads、21,827,650 参数，输入 128×8；不是 H01 State64 状态模型；不加载/不抢占。
- Jiangliu JL 0.2：合成路径模拟器（8 状态、32,768 组联合扰动、CUDA 批处理）；不是 H01 状态表征 checkpoint；未用于 H01。
- B 使用独立 CPU `RehoStateFilter-H01-v0.1`：3 状态在线贝叶斯滤波，使用当前可见 State64 历史、趋势斜率、5-bar 收益；不读取事后隐状态；明确标注为代理，不是官方 Reho。

## 合成世界与结果

四类：trend、range、switch、noisy（高噪声+缺失/延迟；保守 timely 掩码，不填补/不回填）。Pilot 每类 16（8 train/4 cal/2 valid/2 sealed），每日线/4h 各半；final sealed 64（16/类）。所有组同预热 221、H=4、5 bps/边、1% 风险/2.5 ATR、相同机会。

Final sealed 均值（4 组，64 世界）：

| 指标 | A0/A1 | B | E |
|---|---:|---:|---:|
| Brier | 1.2498 | 1.1331 | **0.6039** |
| log loss | 12.9499 | 2.9922 | **1.0962** |
| ECE | 0.6249 | 0.5556 | **0.1727** |
| 转换延迟 | 2.998 | 2.981 | **1.044** |
| 趋势保持 | -0.0069 | -0.0076 | 0.0005 |
| 错误退出 | 0.5954 | **0.5563** | 0.6608 |
| 尾部漏判 | 0.8524 | **0.8461** | 0.8669 |
| 尾部误报 | **0.1816** | 0.1962 | 0.1371 |
| 净财富 | 1.0066 | **1.0160** | 0.7743 |
| 最大回撤 | 0.1793 | 0.1806 | 0.2460 |
| 尾部损失 | -0.0075 | -0.0078 | **-0.0048** |
| 换手 | 0.0309 | **0.0279** | 0.4295 |

配对（final）：B-A1 Brier -0.1167（CI [-0.1425,-0.0921]）；B-A1 净财富 +0.0095（CI [0.0017,0.0179]）；B-A1 尾部损失 -0.0003（CI [-0.0005,-0.0002]）；E-A1 Brier -0.6459（CI [-0.7128,-0.5791]）；E-A1 净财富 -0.2322（CI [-0.3154,-0.1639]）。B 的概率优于 A1、财务改善很小但尾部略差；E 概率/校准最好但换手与净财富更差。B 未优于最佳概率基线 E；没有趋势保持证据；联合模型未运行，不能宣称 Reho+Chronos 增量成功。最终标记 **NOT_SUPPORTED / NOT_TESTABLE_JOINT**（不是“联合模型已验证有效”）。

## 仍 HOLD 与所需证据

1. **Chronos/C-D：** 明确 H01 的 A10 资源授权、E08/E09/JL_CUDA 空闲窗口或获准的独立 GPU；固定 Chronos-3-base 快照/权重哈希后再 run；不得抢占当前 E08/E09。
2. **官方 Reho/JL：** 取得与 H01 输入/标签/State64 兼容的冻结状态表征 checkpoint 与授权；当前 E08 模型与 JL 0.2 模拟器均不能冒充 H01 Reho。
3. **真实 BTC：** D01-A 权利、D01-B 时间合同、D01-D KHS/KTB 同哈希复验；本轮未训练/回放真实数据。
4. **联合融合：** C/D 可运行后按预注册 0.5/0.5 固定合同；不得在 sealed 调权；无独立优势不晋升。
5. **报告与证据：** 公共 PR 只含合成研究材料、审计哈希、图表、报告与 KTB 回执；无私有源码/脱敏配置/真实受限数据。

## 本地产物

- `h01/S64_H01_Evidence.xlsx`
- `h01/reports/H01_Scientific_Report.pdf` / `.tex`
- `S64_H01_Work_Report.md`
- `h01/h01_0_ledger_fixtures.csv/.json`
- `h01/pilot_results.csv`、`h01/final_results.csv`、`h01/pilot_state.json`、`h01/final_state.json`
- `h01/figures/`（7 张 MATLAB 图）
- `h01/ktb_h01_receipt.json`（KTB PASS，合成）
- `h01/preflight.json`、`h01/PRE_RUN_MANIFEST.json`、`h01/world_plan.json`、`h01/verification.json`、`h01/report_state.json`
- `S64_H01_Evidence_20261230.zip`（公共合成证据包）

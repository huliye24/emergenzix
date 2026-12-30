# Reho S64-01～S64-05 工作报告

**日期:** 2026-12-30 UTC  
**基准:** `Live_Strategy_State64_Export_20261230.zip`，SHA256 `e15cc6de2ec0d1e7f89e4d39f28d4a8d62519cb49089f655562e39faa9f0f98a`  
**结论:** S64-01、S64-04 合成夹具完成；S64-02、S64-03、S64-05 仅预注册，因 D01-A 权利 HOLD 未执行。没有真实市场收益、趋势保持或 Reho 优势结论。

## 执行的命令

```bash
python run_state64_research.py --stage preflight
python run_state64_research.py --stage freeze
python run_state64_research.py --experiment S64-01 --resume
python run_state64_research.py --experiment S64-04 --resume
python run_state64_research.py --experiment S64-02 --resume   # HOLD / pre-registered
python run_state64_research.py --experiment S64-03 --resume   # HOLD / pre-registered
python run_state64_research.py --experiment S64-05 --resume   # HOLD / pre-registered
python run_state64_research.py --stage verify
python run_state64_research.py --stage report
```

## 门禁与状态

| 门 | 状态 | 事实 |
|---|---|---|
| Zip 基准哈希 | PASS | `e15cc6de...`，与冻结 SHA 一致 |
| D01-A 数据权利 | **HOLD** | 无 dataset-SHA256 绑定的许可/授权；真实数据未进入任何实验 |
| S64-01 定义/因果/账本 | **SYNTHETIC_ONLY PASS** | BTC 日线 + ETH 4h 分别复现；见下列反例 |
| S64-04 资金/执行 | **SYNTHETIC_ONLY PASS** | 当前权益 9.6991 USDT 下两资产最小名义/步长不可执行 |
| S64-02 信息价值 | HOLD_DATA_RIGHTS | 仅预注册；无真实 64 状态统计 |
| S64-03 退出与趋势保持 | HOLD_DATA_RIGHTS | 仅预注册；没有真实趋势保持结论；这是最优先待数据实验 |
| S64-05 Reho 终局 | HOLD_DATA_RIGHTS | 仅预注册；无 Reho 优势结论 |
| KTB 独立验证 | PASS（合成） | 6 行账本、48 行可行性、24 行成本重算一致；只验证合成数学 |
| 原实盘执行器/交易所/账户 | 未启动/未连接 | 无下单、无审批/杠杆/风控/生产配置变更 |

## S64-01 具体发现

1. **BTC 日线与 ETH 4h 不可合并：** 合成夹具 BTC 日线 101110、ETH 4h 110011；两者各自与独立参考一致，但位定义不同（BTC 用收盘区间位置与 50/5 日趋势，ETH 用 taker-buy 与 4h 趋势）。
2. **因果边界：** `state64` 以 `close_ms <= now_ms` 过滤；`_daily_state64` 自身不筛未来，调用者必须冻结 cutoff。未来 bar 注入测试中 `state64` 稳定；直接给 `_daily_state64` 追加未来行会改变结果，已记录为合同风险。
3. **`plan_exit_required` 的 R 漂移：** take-profit 用当前 stop 计算加权风险。多头 entry 100 / initial stop 90 / current stop 101 / price 112，原版返回 TP=True，按初始 R 应为 False；空头 entry 100 / initial 110 / current 99 / price 90 同样 True vs False。
4. **`open_risk_usdt` 高估：** 使用 `abs(entry-stop)`；long stop 101（初始 90）或 short stop 99（初始 110）原版计 1.0，参考剩余风险为 0。原因是保护单越过入场后被计为正的开仓风险，而不是已锁定利润。
5. **部分减仓后的每单位风险：** `trailing_stop_target` 与 `scale_out_last_tranche` 用 `risk/current_qty`；合成 qty=0.5、risk=10、initial risk/unit=10 时，原版保本/scale-out 不触发，参考应触发。该问题不修改原代码，提交独立风险审查。
6. **参考账本路径：** 多单 entry 100、qty 1、初始 stop 90、费用 0.05；追踪到 stop 101，原版 open risk 1.0 vs 参考 0；部分减仓 40% 后原版 0.6 vs 0；缺口成交失败保留仓位、重复事件参考账本忽略、缺口重试成交；记录了初始风险、当前保护距离、剩余风险、净权益、费用与成交状态。均为合成路径。

## S64-04 具体发现

- 合成资金梯度：5、9.6991、29.5、100、1000、10000 USDT；BTC 45,000 / ETH 1,500；ATR 0.5%/1%/2%/5%；2.5 ATR stop；步长 0.001；最小名义 BTC 50 / ETH 20。
- 当前权益 **9.6991 USDT**、ATR 1%：BTC qty_raw 0.000172→0（低于步长），ETH qty_raw 0.005173→0.005，名义 7.5<20；**两者均不可执行**。
- 权益 29.5：BTC 仍不可执行（低于步长），ETH 0.015 / 22.5 可执行；权益 100：BTC 0.001 / 45<50 不可执行，ETH 0.053 / 79.5 可执行；权益 1000：BTC 0.004 / 180 可执行。
- 费用/滑点为合成假设 0–20 bps/边；同一合成 R 序列 120 个机会，10% 未成交、缺口损失；1000 USDT、7 bps 路径最终 1096.77 USDT，1000 USDT、20 bps 因 session loss limit 在第 2 笔停机。该路径不是真实收益，也不是新市场样本。
- 不能通过提高风险上限、忽略步长、强行放大订单来解决不可执行；真实费用/滑点/资金费率/维护规则仍未知。

## 公共/私有边界

- 私有（本地、不进入公共 PR）：原始基准 ZIP、`state64_live.py`、`position_management.py` 等审核源文件、脱敏 `state64-live-config.json`、实盘状态/审批/审计日志、完整原始证据 ZIP。
- 公共 PR 仅放：独立参考研究代码、预注册协议、合成夹具结果/图/报告、KTB 合成验证回执；不复制私有源码/配置。
- 没有真实数据训练/回放/收益表；没有修改原审批、杠杆、风控、生产配置；没有启动原实盘执行器、连接交易所或账户。

## 仍 HOLD 与所需证据

1. D01-A：dataset-SHA256 绑定的权利许可、owner/legal 授权、研究/训练/自动化交易/商业用途的明确范围。
2. D01-D：KHS/KTB 对同一冻结数据与时间窗的独立同哈希复验。
3. S64-02：通过 D01-D 后冻结状态样本、64×64 转移、稀疏 UNKNOWN 门槛与置信区间方案。
4. S64-03：冻结同一批历史入场/风险/成交；预注册原版/简单持有/假设失效/固定初始 R 四对照；独立样本外评价趋势捕捉、过早退出、反转损失、重复切换、回撤与净财富。**目前不能回答原策略是否保留趋势利润。**
5. S64-05：通过 F01～F04 与真实成本/资金费率证据后再做配对终局；无独立优势不晋升。
6. 独立风险审查：`plan_exit_required` 初始 R/当前 R 语义、`open_risk_usdt` 锁定利润计量、部分减仓后每单位风险；在本轮只报告反例，不修改原策略。

## 本地产物

- `research/reho_s64/s64/S64_Evidence.xlsx`
- `research/reho_s64/s64/S64_Scientific_Report.pdf` 与 `.tex`
- `research/reho_s64/S64_Work_Report.md`
- `research/reho_s64/s64/s64_01_results.json`、`s64_01_reference_ledger.csv`
- `research/reho_s64/s64/s64_04_feasibility.csv`、`s64_04_cost_sensitivity.csv`、`s64_04_summary.csv`、`s64_04_synthetic_path.csv`
- `research/reho_s64/s64/figures/`（5 张 MATLAB 合成审计图）
- `research/reho_s64/s64/ktb_s64_receipt.json`（KTB 独立合成验证 PASS）
- 私有原始证据包：`S64_Private_Evidence_20261230.zip`（本地，不进入公共仓库；包含私有基准哈希清单/研究结果，是否含受限源文件由 owner 控制）

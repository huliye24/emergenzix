# Emergenzix 工程严谨性与可靠性审查

> 范围：当前在 CPU/GPU 节点上运行的 BTC 4h/15m 研究、纸面账户、7B 模型 watcher、风险与反馈模块。
> 不是产品 FastAPI/PAPER API 的实现审计。
> 前提：市场近似随机漫步；交易系统不能靠预测获得确定性，"金融武器"的可信度来自**风险边界、状态一致性、执行可靠性、可审计性**。
> 本报告不修改规则，只记录问题、证据、优先级和整改建议。

---

## 0. 总体结论

**当前系统的风险思想比工程实现成熟。**

已经具备：决策语法、RiskKernel/tail-risk/risk governor/model brake 的纯规则模块、单元测试、历史归档、纸面/实盘隔离、15m 自动交易停用。

但**工程上还不能称为可靠的金融系统**。主要问题不是“指标不够”，而是：

1. 规则没有成为唯一的执行路径；
2. 纸面账户不是事务性账本；
3. 成交/止损/盈亏模型过于理想化；
4. watcher 缺少服务级可靠性；
5. 类型、CI、集成测试、数据质量门、告警和恢复机制不完整。

当前更适合称为**研究原型 + 纸面实验台**，不应宣传为生产级金融武器。

---

## 1. 严重问题（P0：先冻结新增风险，再修）

### P0-1 双轨执行：新风险内核没有接管旧脚本

**证据**
- `risk_kernel.py`、`tail_risk.py`、`risk_governor.py`、`model_brake.py` 是纯函数/契约，测试通过；
- 但 `day2/day8/day14/day16...` 的纸面脚本仍然：
  - 直接读取 `v4_signal` 的字典输出；
  - 手工计算 qty、notional、stop、TP、avg；
  - 手工写 `paper-account...json`；
  - 没有经过 `RiskKernel`。
- `v4_signal.py` 也还没有成为统一 paper engine 的唯一入口。

**影响**
- 任何旧脚本、手工命令、临时修改都可能绕过尾部约束、风险 governor 和模型刹车；
- 同一套“规则”实际有多种执行口径；
- 审计无法证明某笔交易经过了全部硬约束。

**整改**
- 冻结新的自动纸面 entry；
- 只保留一个 `paper_engine`：读数据 → 算 signal → `RiskKernel.evaluate` → 事件账本 → 输出；
- 旧日脚本全部归档、禁止写入活动账户；
- 入口处校验 GitHub commit/配置版本。

---

### P0-2 纸面账户不是事务性账本

**证据**
- `paper-account-btc-v4-restart-1117.json` 与 `paper-account-btc-v4-forward.json` 被直接 `json.dump(..., open(...,'w'))` 覆盖；
- watcher 的 `_apply_paper_reduction` 也在直接改账户文件；
- 无文件锁、无原子替换、无单写者、无事件 ID、无幂等键；
- 日脚本和 watcher 之间没有协调。

**影响**
- 并发写可能损坏/覆盖账户；
- 进程崩溃可能留下半写文件；
- 没有不可篡改的仓位/成交事件源；
- 无法从日志重建账户，只能相信当前 JSON。

**整改**
- 单一 writer + 文件锁；
- 临时文件 + fsync + 原子 rename；
- append-only 事件账本（决策、下单、成交、止损、TP、加仓、模型意见）；
- 可由事件账本重算余额/仓位/已实现盈亏；
- 账本和账户对账失败即 fail closed。

---

### P0-3 纸面成交/止损模型过于理想化

**证据**
- 日脚本用 4h bar 的 high/low 判断 TP/stop 触发；
- 同一根 K 线内 TP1、TP2、止损、加仓、新 setup 的顺序由手工假设；
- 4h 纸面账户没有统一扣手续费/资金费率/滑点；
- 没有 gap 成交、部分成交、拒单、延迟、mark price 与 last price 差异模型；
- 15m 有 7bps 假设，但 4h 不一定一致。

**影响**
- 回测/纸面 PnL 可能系统性偏乐观；
- 同根 K 线的“先 TP 还是先止损”会改变结果；
- 跳空场景下，止损无法成交，但账户仍按止损价记账；
- 无法判断策略收益是真实还是执行假设。

**整改**
- 统一事件顺序：先检查 stop gap（跳空），再处理 TP/add/setup；
- 明确 bar 内顺序和无法判断时的保守处理；
- 统一费用、滑点、资金费率、mark/last；
- 纸面成交写事件；回测和纸面共用同一执行模型；
- 增加对账报告：信号价/成交价/滑点/偏离。

---

### P0-4 历史回放与实时 watcher 的时间语义未隔离

**证据**
- 24/7 watcher 使用 live `premiumIndex` mark price；
- 历史回放账户使用 11 月的 K 线；
- 我们只能通过手工暂停 watcher、建立 forward 账户来避免污染。

**影响**
- live price 可能修改历史账户；
- 同一个账户可能同时被回放和实时服务操作；
- 没有统一的 `mode`（REPLAY/PAPER/LIVE）和 `time_source`。

**整改**
- 账户/引擎强制携带 `mode` 与 `time_source`；
- REPLAY 模式只能读历史时间，禁止 live watcher；
- PAPER 模式只能读约定价格源；
- LIVE 模式独立凭据和独立进程；
- 模式不匹配直接拒绝启动/写入。

---

### P0-5 24/7 watcher 是单点、无服务级可靠性

**证据**
- watcher 用 `nohup` 启动，PID 文件曾因 shell 展开问题丢失；
- 没有 systemd/supervisor 自动重启；
- 没有心跳、存活检测、告警通道；
- `model-watch.out` 无轮转；
- watcher 出现异常时仅写日志，未必通知 owner；
- 模型 GPU 服务故障时没有清晰降级状态。

**影响**
- “24/7 盯盘”可能在无人知晓时停止；
- 模型/价格源失败后风险警报可能不送达；
- 进程异常会静默失效。

**整改**
- systemd/supervisor 托管，自动重启；
- 心跳文件/HTTP health；
- 告警：Telegram/本地声音/邮件（只发 risk alert，不发交易信号）；
- 日志轮转、磁盘上限、PID/锁文件；
- 模型、price feed、账户、磁盘失败分别记录；
- 软/硬 kill switch。

---

## 2. 重要问题（P1）

### P1-1 类型/契约只覆盖 RiskKernel，未覆盖全系统

- `TradeSignal`、`RiskDecision` 是 frozen dataclass；
- 但日脚本、v4_signal 输出、账户文件仍是裸 dict；
- Python 的类型注解不会被运行时强制执行；
- 未发现统一 mypy/pyright/ruff/CI 门；
- `RiskKernel` 的非法状态是运行时 `ValueError`，不是编译期保证。

**整改**
- 强制 mypy strict（至少对交易核心模块）；
- 所有策略/风险/执行边界使用强类型对象；
- 配置、账户、数据、模型输出 schema 校验；
- CI 作为合并门；未通过禁止部署；
- 运行配置写入 manifest，并校验 commit/hash。

### P1-2 规则常量与策略路径多源

- 8%/15%/2%/3.5%/10%/12%/25%/30%/50%/2.5×ATR 等参数分布在文档、模块、日脚本中；
- `tail_risk`、`risk_governor`、`model_brake`、`fourh_exit`、`pyramid` 各自独立；
- 没有单一**版本化 RiskConfig** 和完整 pre-trade 顺序；
- 策略/风控/执行可能在演化中漂移。

**整改**
- 单一 `RiskConfig` + schema version；
- 所有硬约束通过 `RiskKernel` 组合；
- 配置、规则、模型/数据版本写入决策日志；
- 任何配置变更产生新版本和归档。

### P1-3 账务、均价、TP/加仓数量缺少统一会计定义

- 加仓后均价、TP1/TP2 数量基准（初始 qty 还是当前 qty）、部分平仓后已实现盈亏、剩余仓位成本；
- 4h 纸面没有统一会计事件；
- `day16` 的 TP 数量和均价是手工算的；
- 没有 fee/funding 会计。

**整改**
- 明确定义 lot/avg-cost/fee 会计；
- 所有 TP/Add/Stop 输出为事件，由引擎重算；
- 每晚/每事件 reconciliation；
- 任何手工修正必须写审批和处理日志（不能直接改 JSON）。

### P1-4 存档是“有快照”但不是“不可篡改审计链”

- `archive/events.jsonl` 是普通文件；
- 没有 hash chain、签名、WORM、远端备份；
- 没有定期 restore/verify 流程；
- watcher/手动写入时快照读取不是一致性快照；
- 存入仓库不是安全存储。

**整改**
- 事件 hash chain；
- 每日 manifest 签名 + 远端只读备份；
- 恢复演练；
- 访问控制；
- 关键事件必须有 actor、source、commit、config hash。

### P1-5 模型/GPU 后端没有服务级可用性保证

- 单 A10G、单 vLLM 进程；
- watcher 调用失败只记录；
- 模型版本、量化权重 hash、prompt 版本没有进入决策日志；
- 模型无校准、无离线评估；
- vLLM `0.0.0.0` 暴露方式需网络/认证审查；
- 没有模型故障时告警发送保证。

**整改**
- 记录 model/tokenizer/version hash；
- health check + readiness + failover（可降级到无模型）；
- 模型服务仅内网访问/认证；
- 模型离线评测/校准；
- 模型失败只降级为确定性规则，绝不静默放宽风险。

### P1-6 数据质量门不完整

- 只有部分 stale/error 处理；
- 未统一校验缺口、异常价格、时间漂移、交易所状态、流动性、funding 异常；
- 历史/实时数据没有统一 checksum/版本；
- 15m OI/大户数据不足；
- 反馈数据集为新旧规则混合。

**整改**
- 统一数据 contract：时间对齐、缺口、离群、重复、交易所状态；
- 数据新鲜度硬阈值，超时禁止新单；
- 缓存 immutable snapshot + sha256；
- 反馈按策略版本/风控版本分桶，避免新旧混算。

---

## 3. 次要问题（P2）

- 日脚本大量重复，入口不统一，研究/运行代码混杂；
- 没有统一 CLI / engine 入口；
- 缺少指标：event latency、watch uptime、model latency/失败率、滑点、rejection rate、近止损告警数、数据延迟；
- 日志 JSONL 无 rotation、无集中检索；
- 没有灾难恢复/节点故障切换演练；
- 没有正式的 kill switch 操作手册与 owner 确认流；
- 文档状态与实现可能漂移（如“v4 未接线”仍然出现在旧文档）；
- 部分历史策略测试（如旧 strategy_gate）依赖 pytest，当前环境不统一；
- 没有 property-based/fuzz/chaos/fault injection；
- 无正式 SLO（可用性、延迟、对账频率、最大数据延迟）。

---

## 4. 应该保留的优点

- 决策语法将 PERMISSION/SETUP/SIGNAL/INTENT/POSITION 分层；
- 风险优先、无摊平、止损只收紧、禁止模型扩权；
- tail-risk 与 risk governor 的硬边界思想正确；
- 模型风险制动只降风险、模型不授权交易；
- 15m 在样本外不达标后被禁用；
- 有历史归档和纸面/实盘隔离意识；
- 关键纯函数有单元测试（risk_kernel 9/9、tail_risk 5/5、risk_governor 6/6、model_brake 10/10）。

---

## 5. 整改优先级

### Phase 0 — 立即（停止新增风险）
1. 冻结旧日脚本对活动账户的写入；
2. 只允许 `RiskKernel` 作为新 entry 的唯一入口；
3. watcher 与历史回放模式强隔离；
4. 引入单 writer + 文件锁 + 原子写；
5. 建立告警与 watcher 心跳。

### Phase 1 — 两周内
1. 事件账本 + 统一会计 + 对账；
2. 统一成交/滑点/费用/资金费率/跳空模型；
3. mypy/ruff/CI + 集成测试 + fault injection；
4. 统一 RiskConfig、配置版本、commit 校验；
5. 数据质量门与 stale fail-closed；
6. 模型版本/健康/告警/降级。

### Phase 2 — 稳定后
1. 归档 hash-chain + 远端备份 + restore 演练；
2. 组合级（非单笔级）尾部敞口；
3. 指标/日志/仪表盘/SLO；
4. 产品 API 与研究员 runtime 明确边界，禁止研究运行时冒充产品执行。

---

## 6. 一句话结论

> 目前系统已经具备“风险哲学”，但尚未完成“金融工程闭环”。先解决执行路径唯一性、账本事务性、成交模型、时间隔离和 watcher 存活，再谈策略收益；否则再好的信号也只是纸面假设。

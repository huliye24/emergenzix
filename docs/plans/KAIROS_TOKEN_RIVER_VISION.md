# Kairos Token River — 愿景、架构与完整落地方案

- **状态：** Draft / 待分阶段执行
- **日期：** 2026-12-19
- **关联方案：** [`PAPER_PLATFORM_V2.md`](PAPER_PLATFORM_V2.md)
- **主边界：** CPU 实盘系统保持不动；GPU 研究系统与实盘隔离；研究与模型不直接下单。

---

## 0. 一句话愿景

构建一个**全天候运行的量化研究与工程工厂**：

> 市场数据不断流入，多个研究账户和策略并行模拟；  
> 大量模型请求生产候选代码、测试和分析；  
> 确定性验证器筛选；工具型智能体修改仓库；  
> 只有经过样本外验证和人工审批的正反馈，才允许升级实盘。

关键词不是“生成更多 token”，而是：

```text
token → 候选产物 → 验证 → 可复现实验 → 正反馈 → 人工 gate → 实盘升级
```

Token 是水，项目是河道。没有河堤和水厂，水越多只会淹掉系统。

---

## 1. 当前所在的真实位置

### 1.1 CPU 实盘系统

```text
CPU 主机：30GB RAM，27GB 可用，8 vCPU
WDCUSDT：Go live reduce-only ladder
STXXUSDT：Go live reduce-only ladder
ETH：旧确定性 AI monitor / pullback / whale-exit 逻辑
风险 governor、硬止损、authority、审计
```

原则：

```text
实盘只跑确定性规则
LLM 没有 order authority
模型只做研究与开发
实盘升级需要独立审批
```

### 1.2 GPU 研究系统

```text
GPU：NVIDIA A10G，23GB VRAM
vLLM：Qwen2.5-7B-Instruct-AWQ，约 13GB VRAM
Kairos lab：/home/ubuntu/kairos-lab
```

已经具备：

```text
BTC 4h/1h/1d 研究数据
State64 / 第二波 / OOS 回测
Go paper engine
10 个 baseline 账户
3 个系统账户：
  sys_eth_state64
  sys_wdc_ladder_shadow
  sys_stxx_ladder_shadow
24h soak 已开始
```

### 1.3 当前缺口

```text
账户数量仍主要由代码决定
每个 baseline 账户仍是一策略跑多个品种
配置 loader 已有，但尚未接入运行时
策略没有统一注册表和参数化
没有真正的同品种 A/B 实验管理
1m 数据仍是 REST 每 10 秒轮询
没有 WebSocket / 订单簿 / 历史 OI / funding
没有 token factory
OpenClaw 7B 目前只能做很小的任务，且需严格验证
2-worker 试点暴露过 package/测试失败
```

最近两次实证：

```text
7B 做 O1 配置加载器：没有产出文件
2 worker 试点：A 无文件；B 写出 package 错误和变量遮蔽
verifier 成功发现失败
```

---

## 2. 目标形态

### 2.1 五层架构

```text
┌──────────────────────────────────────────────────────┐
│ 数据层 Data Plane                                    │
│ 公开 Binance WS/REST · 1m/4h/1d · OI/funding/flow    │
│ 数据新鲜度 · 数据快照 · 时间戳校验                   │
└──────────────────────────────────────────────────────┘
                         ↓
┌──────────────────────────────────────────────────────┐
│ 策略层 Strategy Plane                                │
│ 策略注册表 · 版本 · 参数 · 信号型/路径型             │
│ baseline.* · research.* · system.*                   │
└──────────────────────────────────────────────────────┘
                         ↓
┌──────────────────────────────────────────────────────┐
│ 模拟层 Paper Plane                                   │
│ 账户 · 每品种策略 · 仓位 · 止损 · ladder · slide     │
│ 手续费/滑点/资金费 · A/B 多个账户                     │
└──────────────────────────────────────────────────────┘
                         ↓
┌──────────────────────────────────────────────────────┐
│ 实验层 Experiment Plane                              │
│ run id · config hash · OOS · 指标 · 归因 · 报告      │
│ Promotion Gate 人工审核                              │
└──────────────────────────────────────────────────────┘
                         ↓
┌──────────────────────────────────────────────────────┐
│ 智能体层 Agent Plane                                 │
│ Token Factory（30 个短请求）                         │
│ Tool Agents（2-4 个 OpenClaw worker）                │
│ Deterministic Verifier（go test / diff / secrets）   │
└──────────────────────────────────────────────────────┘
                         ↓
┌──────────────────────────────────────────────────────┐
│ 实盘层 Live Plane                                    │
│ CPU 确定性规则 · 人工审批 · 单独发布                 │
└──────────────────────────────────────────────────────┘
```

### 2.2 数据与反馈闭环

```text
市场数据
  → 策略研究
  → 模拟盘多账户 A/B
  → 样本外验证
  → 风险/成本审查
  → 人工 Promotion Gate
  → 小仓位 canary
  → 实盘
```

反馈不是自动的；模型输出也不会直接成为实盘订单。

---

## 3. 核心设计原则

### 原则 1：实盘只收确定性结果

```text
没有 LLM 下单权
没有模型自动改止损
没有 agent 直接部署
所有实盘变更都要有独立 diff、测试、审批、回滚
```

### 原则 2：模拟盘按账户和品种配置，不靠代码固定

```text
账户数量配置化
每个账户资金配置化
每个品种可分配不同策略
同一品种可在不同账户跑不同策略
```

### 原则 3：策略必须版本化

```text
strategy_id + version + params
```

同一个策略名字不能在不同时间偷偷改变行为。

### 原则 4：Token 必须经过验证

```text
raw token ≠ accepted artifact
```

只有通过：

```text
json/schema 校验
go test / pytest
diff 边界检查
无 secret / 无 live 路径检查
```

才算候选产物。

### 原则 5：模型负责生产，验证器负责裁决

```text
模型：生成、解释、建议
verifier：编译、测试、边界
assistant：架构、合并、部署
owner：实盘审批
```

### 原则 6：时间也是测试条件

```text
24h/72h soak
实时 paper trading
真实 4h/daily 收盘
不能压缩的观察窗口
```

---

## 4. 模拟盘目标设计

### 4.1 账户配置

```json
{
  "schema_version": "paper-config.v2",
  "experiment_id": "btc-ab-001",
  "accounts": [
    {
      "id": "acct_btc_ema",
      "initial_equity": 1000,
      "assignments": {
        "BTCUSDT": {
          "strategy_id": "baseline.ema_cross",
          "version": 1,
          "params": {"fast": 12, "slow": 26}
        }
      }
    },
    {
      "id": "acct_btc_second_wave",
      "initial_equity": 1000,
      "assignments": {
        "BTCUSDT": {
          "strategy_id": "research.second_wave",
          "version": 2,
          "params": {}
        }
      }
    },
    {
      "id": "acct_multi",
      "initial_equity": 1000,
      "assignments": {
        "BTCUSDT": {"strategy_id": "baseline.momentum"},
        "ETHUSDT": {"strategy_id": "system.eth_state64"}
      }
    }
  ]
}
```

### 4.2 账户行为

```text
一个账户内 BTC 策略 A、ETH 策略 B：支持
两个账户都跑 BTC、不同策略：支持
同策略不同参数：支持
不同账户不同资金：支持
未配置品种：不交易
不能把未配置策略默认套到其他品种
```

### 4.3 策略注册表

```json
{
  "id": "baseline.ema_cross",
  "version": 1,
  "family": "baseline",
  "kind": "signal",
  "params_schema": {
    "fast": "int",
    "slow": "int"
  },
  "required_data": ["1m_klines"],
  "stateful": false,
  "status": "active"
}
```

策略分类：

```text
baseline.*    通用研究对照
research.*    State64、第二波等研究策略
system.*      ETH pullback/whale、WDC/STXX ladder shadow
```

约束：

```text
system.* 必须逐条映射实盘规则
baseline.* 不能冒充 system.*
研究结果必须经过 Promotion Gate
```

---

## 5. Token 工厂与智能体系统

### 5.1 目标结构

```text
                 ┌──────────────────────────────┐
                 │ 任务生成器 Task Generator    │
                 │ 3000 个微任务 / 可变队列     │
                 └──────────────┬───────────────┘
                                ↓
                 ┌──────────────────────────────┐
                 │ Token Factory                │
                 │ 30 个短上下文 vLLM 请求       │
                 │ 结构化输出 / 小任务 / 超时     │
                 └──────────────┬───────────────┘
                                ↓
                 ┌──────────────────────────────┐
                 │ Deterministic Verifier        │
                 │ go test / pytest / schema     │
                 │ diff 边界 / secret / 禁止路径 │
                 └──────────────┬───────────────┘
                                ↓
                 ┌──────────────────────────────┐
                 │ Tool Agents                  │
                 │ 2-4 个 OpenClaw worker        │
                 │ 读仓库 / 修改文件 / 运行测试   │
                 └──────────────┬───────────────┘
                                ↓
                 ┌──────────────────────────────┐
                 │ Assistant / Architect         │
                 │ 审查 / 合并 / 部署 / 审批      │
                 └──────────────────────────────┘
```

### 5.2 为什么不是 30 个 OpenClaw agent

当前只适合：

```text
30 个短上下文、无工具或少量工具的 vLLM 请求
2-4 个带工具权限的 OpenClaw agent
```

原因是：

```text
一个 Qwen 7B 模型实例
GPU KV 预算有限
长上下文的 agent 会话会迅速耗尽 KV
OpenClaw 工具调用有额外开销
```

### 5.3 任务 schema

```json
{
  "task_id": "paper-config-o1",
  "repo": "/srv/quant-dev/agent-work/workerA",
  "goal": "add empty-accounts config test",
  "allowed_files": ["research/paper/config_test.go"],
  "forbidden_paths": ["secrets", "systemd", "live"],
  "acceptance": ["go test ./research/paper/..."],
  "max_context_tokens": 4096,
  "max_output_tokens": 1024,
  "max_attempts": 2,
  "timeout_seconds": 900
}
```

### 5.4 输出 schema

```json
{
  "task_id": "...",
  "patch": "...",
  "tests_run": ["go test ./..."],
  "confidence": 0.4,
  "blockers": []
}
```

### 5.5 Token 漏斗指标

必须追踪：

```text
raw tokens
candidate patches
schema-pass
compile-pass
test-pass
boundary-pass
assistant-accepted
merged
effective accepted per 1M tokens
```

最重要的不是 5400w-8800w tokens/day，而是：

```text
accepted patch / 1M tokens
test pass rate
compile rate
rework rate
merge conflict rate
```

### 5.6 当前能力判断

```text
7B 做 O1：未成功
7B 2-worker 试点：A 无文件，B package 错误/变量遮蔽
verifier：成功拦截
```

所以 7B 可以用于：

```text
短任务草案
测试建议
文档
结构化分析
小函数草稿
```

不适合独立负责：

```text
架构
跨模块重构
实盘规则
部署
最终合并
```

---

## 6. 资源与并发计划

### 6.1 当前资源

```text
CPU：30GB RAM，27GB 可用，8 vCPU
GPU：A10G 23GB VRAM
vLLM：约 13GB VRAM，已加载一个 Qwen 7B
GPU 主机：15GB RAM，约 10GB 可用
OpenClaw Gateway：约 1.4GB RSS
```

### 6.2 推荐并发

```text
Token Factory：30 个短上下文请求（需 benchmark 后确认）
OpenClaw Tool Agents：2-4 个
Verifier：1 个确定性进程
Assistant/Architect：1 个强模型或人工
```

### 6.3 需要先做的 benchmark

```text
并发：5 / 10 / 30
上下文：2k / 4k / 8k
max_tokens：256 / 512 / 1024
记录：
  tokens/s
  p50/p95 latency
  error rate
  GPU KV usage
  timeout
```

结论将决定：

```text
30 并发是否可用
上下文上限
max_tokens
任务分片大小
是否需要第二个 GPU / 新 Kairos
```

### 6.4 30 并发的前提

```text
优先使用短任务、短上下文、结构化输出
不把完整 32k OpenClaw 会话复制 30 份
Token Factory 直接调用 vLLM API
Tool Agents 才走 OpenClaw + 工具
```

---

## 7. 分阶段施工路线

### Phase 0 — 当前基线冻结

状态：进行中。

```text
10 baseline 账户
3 个系统 shadow 账户
24h soak 已开始
CPU 实盘未改
```

验收：

```text
24h soak 无崩溃
feed_errors/engine_errors 可解释
cycles/bars_processed 连续
状态文件/日志大小可观测
```

### Phase 1 — 配置层接入运行时

任务：

```text
O1：config struct/loader（已完成）
O2：把 PaperConfig 接入账号创建
O3：迁移 baseline 账户到配置
O4：配置无效时 fail closed
```

验收：

```text
账户数量由配置决定
每品种策略由配置决定
无配置不交易
现有测试 + 新测试通过
```

### Phase 2 — 策略注册表

任务：

```text
StrategySpec registry
params schema
版本号
strategy interface
baseline.* 参数化
research.* 参数化
system.* 保留明确映射
```

验收：

```text
策略 ID 不能不存在
版本/参数可追溯
报告写出 strategy_id/version/params
```

### Phase 3 — 正式模拟账户运行时

任务：

```text
Account 内每个 symbol 独立策略
同品种 A/B 不同账户
统一仓位/手续费/滑点
系统账户不再硬编码
停止/部分退出/ladder 统一接口
```

验收：

```text
一账户 BTC/ETH 不同策略
两账户 BTC 不同策略
测试通过
```

### Phase 4 — A/B 实验管理

任务：

```text
experiment_id
config_hash
data_snapshot
account comparison
per-symbol attribution
```

验收：

```text
报告能明确回答：
策略 A vs 策略 B
同一时间段、同一数据、同资金
```

### Phase 5 — 实时行情

任务：

```text
WebSocket kline/aggTrade/markPrice
OI/funding/top-trader 定时 REST
数据新鲜度
断线重连
REST fallback
```

验收：

```text
数据时间戳连续
旧数据拒绝
断线恢复
不落后于配置窗口
```

### Phase 6 — Token Factory 与 Agent Pool

任务：

```text
vLLM 并发 benchmark
任务 generator
30 个短请求 worker
2-4 个 OpenClaw tool agent
verifier
worktree
token metrics
```

验收：

```text
30 请求不 OOM
context/limits 明确
verifier 能拦住错误
token 使用统计完整
accepted patch 率可测
```

### Phase 7 — 24h/72h soak 与加固

任务：

```text
单实例锁
状态备份
日志轮转
API 重试/退避
监控告警
内存/显存/磁盘
```

验收：

```text
至少 24h 连续
无未解释错误
可恢复重启
可复盘
```

### Phase 8 — Promotion Gate

```text
OOS trades >= 30
OOS net R > 0
|t| >= 2
costs included
walk-forward
risk review
manual owner approval
separate live ADR
```

任何阶段都不自动修改实盘。

---

## 8. 近期任务拆分

```text
T1  benchmark vLLM 5/10/30 并发
T2  完成 24h soak 报告
T3  把配置接入运行时
T4  策略注册表
T5  每品种独立策略
T6  A/B 对照报告
T7  真实 WebSocket 行情
T8  Token Factory 任务 schema
T9  2-worker 修正提示词并重试
T10 24h token factory + paper 观察
```

优先顺序：

```text
T2（已有 soak）
→ T3（配置）
→ T4（策略注册表）
→ T5（每品种）
→ T1（并发 benchmark）
→ T8/T9（token factory）
→ T6/T7
```

---

## 9. 风险与反目标

### 风险

```text
token 洪水，无有效产出
7B 错误代码直接合并
多 agent 冲突
上下文/KV 耗尽
模型越权读 secrets
研究过拟合
把 paper 结果直接当实盘
```

### 反目标

```text
不做“生成量 KPI”替代质量
不让 30 个 agent 无审改同一仓库
不让 LLM 直接下单
不让模型决定止损/仓位
不让研究结果自动进实盘
不复制实盘密钥到 GPU
不把不同时间段/资金的结果伪称 A/B
```

---

## 10. Definition of Done

这套系统完成的标准：

```text
1. 账户配置化
2. 每品种策略可独立分配
3. 策略版本/参数可追溯
4. 同品种 A/B 可复现
5. 实时行情可验证
6. paper 至少 24h 稳定
7. token factory 能统计有效 patch
8. verifier 拦截失败
9. promotion gate 人工审批
10. CPU 实盘未发生未审批变更
```

---

## 11. 最终愿景

这不是一个“让模型自己写项目”的玩具，而是一个**可审计、可复现、可扩展的量化研究与工程工厂**：

```text
数据流持续进入
  → 模拟账户持续运行
  → 策略库持续积累
  → token 工厂持续产生候选
  → 验证器持续过滤
  → 智能体持续修补
  → 人工 gate 决定是否进入实盘
```

Token 河流的目的是提高**被验证的有效产出率**，不是单纯增加 token。

```text
没有验证器的 token：洪水
有验证器的 token：建筑材料
有 A/B 和 OOS 的策略：研究成果
有 Promotion Gate 的研究：实盘升级候选
```

下一步不是立刻开 30 个 agent，而是：

```text
先 benchmark
再让 2 个 agent 成功完成小任务
再建立 token factory
最后扩大并发
```

这条河要能通航，先要有堤坝。

# Paper Research Platform v2 — 落地方案与 OpenClaw 协作协议

- **状态：** Proposed / 待执行
- **日期：** 2026-12-19
- **目标：** 把当前 Go paper engine 升级为可配置、可版本化、可做 A/B 对照的模拟交易研究平台。
- **实盘边界：** 本方案不改 CPU 实盘、不持有实盘密钥、不部署 GPU 服务；所有变更先经过评审和测试。

## 1. 当前已知事实

当前 Go paper engine（`research/paper`）已有：

- 10 个 baseline 账户，固定策略列表；
- 3 个系统账户：ETH A-entry、WDC/STXX 固定 ladder shadow；
- 公共 Binance 1m K 线，10 秒 REST 轮询；
- 文件状态、成交 JSONL、报告 JSON、health endpoint、systemd 服务；
- 5 个研究品种：BTC/ETH/WDC/STXX/AMD。

当前缺口：

- 账户数量固定，不能由配置选择；
- 每个 baseline 策略同时作用于 5 个品种，不能一账户内按品种分配不同策略；
- 策略 ID、版本、参数、注册表缺失；
- 没有干净的同品种 A/B 对照；
- 没有 run id、配置 hash、实验元数据；
- 没有 WebSocket 实时流；
- 没有统一策略接口承载 stop/ladder/partial exit；
- 24h soak 尚未完成。

## 2. 目标配置模型

示例（最终实现应支持该形状）：

```json
{
  "schema_version": "paper-config.v2",
  "experiment_id": "btc-strategy-ab-001",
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
      "id": "acct_multi_symbol",
      "initial_equity": 1000,
      "assignments": {
        "BTCUSDT": {"strategy_id": "baseline.momentum", "version": 1, "params": {}},
        "ETHUSDT": {"strategy_id": "system.eth_state64", "version": 1, "params": {}}
      }
    }
  ]
}
```

### 必须支持的账户行为

- 一个账户内，BTC 用策略 A，ETH 用策略 B；
- 两个账户可以都跑 BTC，但使用不同策略/参数；
- 两个账户可以有不同初始资金；
- 账户数量由配置文件决定；
- 策略 ID + version + params 可追溯；
- 没有策略不会默认套用其他策略；
- 未配置的品种不交易。

## 3. 策略注册表

计划中的注册表包含：

```text
strategy_id
version
family: baseline | research | system
entry/exit semantics
params schema
stateful / stateless
required market data
status: active | shadow | research | retired
```

分类：

- `baseline.*`：当前 10 个通用对照策略；
- `research.*`：第二波、State64 等研究策略；
- `system.*`：ETH pullback/whale、WDC/STXX ladder shadow 等实盘规则映射。

约束：`system.*` 只能由实盘规则逐条映射；不能用近似策略冒充实盘。

## 4. 阶段与微任务

### Phase 0 — 冻结与观察（完成/进行中）

- 10 个账户标记 `baseline`；
- 3 个系统账户与 baseline 分开；
- Go 模拟盘正在运行；
- 24h soak 进行中。

### Phase 1 — 配置模型与加载器（可交给 OpenClaw）

- 新增配置 struct 与加载/校验；
- 不改变当前运行时行为；
- 单元测试覆盖非法配置。

### Phase 2 — 策略注册表与参数化（OpenClaw 做机械部分）

- 策略元数据；
- 参数 schema；
- 策略函数支持参数；
- baseline 策略迁移到注册表；
- 真实系统退出规则保持逐条映射。

### Phase 3 — 每品种独立策略运行时（Assistant 主导）

- Account 内按 symbol 分配 strategy；
- 每 symbol 独立仓位/策略状态；
- A/B 同品种独立账户；
- 统一报告与归因。

### Phase 4 — 实时行情（Assistant 主导，7B 辅助）

- 公共 WebSocket：kline/aggTrade/mark price；
- OI/top-trader/funding 定时 REST；
- 数据新鲜度、时间戳、断线重连；
- 保留 REST fallback。

### Phase 5 — A/B 实验与比较

- experiment_id、config hash、策略版本；
- 同数据、同资金、同时间段；
- 收益、回撤、胜率、交易数、平均 R；
- 不把“不同时期/不同资金”的比较当作 A/B。

### Phase 6 — 工程加固与 24h/72h soak

- 单实例锁、日志轮转、状态备份；
- API 重试/退避、数据缺口处理；
- 监控 health/告警；
- 完成至少 24h soak 后再声称稳定。

### Phase 7 — 真实系统迁移

- ETH A entry + pullback/whale；
- WDC/STXX 当前仓位 exit shadow；
- 明确数据缺口与假设；
- 不自动进实盘。

## 5. OpenClaw 分工与能力判断

OpenClaw（7B）适合：

- 小范围、单文件/少文件实现；
- 配置 struct、JSON loader、校验函数；
- 机械式测试补齐；
- 将规则翻译成明确的 Go 函数；
- 运行 `ssh host-cpu` 上的 Go test。

不适合让其独立完成：

- 整体架构和跨模块重构；
- 实盘风险规则/真实资金相关判断；
- 部署到 GPU、修改 systemd、读取密钥；
- 无明确验收标准的“优化”；
- 自己审查自己的大改动。

原则：

```text
OpenClaw 先写第一版
→ 提交/保留 diff
→ Assistant 审查、测试、修正
→ Assistant 才部署 GPU/更新服务
→ 任何实盘变化另行走 approval
```

## 6. 第一项可交给 OpenClaw 的任务（O1）

**目标：** 增加 paper config 数据模型和严格加载器，不改行为。

**允许改动文件：**

```text
research/paper/config.go        新增
research/paper/config_test.go   新增
```

**禁止改动：**

```text
main.go / strategy.go / system.go
systemd / 实盘 / GPU 服务 / 密钥
```

**验收标准：**

```text
1. 定义 PaperConfig / AccountConfig / Assignment / StrategySpec
2. LoadPaperConfig(path) 读取 JSON
3. 校验：
   - accounts 非空
   - account id 唯一
   - initial_equity > 0
   - assignments 非空
   - symbol、strategy_id 非空
   - 同一账户同一 symbol 不重复
4. 错误包含明确原因
5. config_test.go 覆盖 valid / duplicate account / duplicate symbol /
   missing strategy / nonpositive equity
6. ssh host-cpu 'cd /srv/emx-dev/research/paper && go test ./...' 通过
7. 不运行服务、不部署、不提交密钥
```

验收由 Assistant 复核 diff 和测试；若 7B 多次失败，Assistant 直接接手并保留其可用部分。

## 7. 评审与部署规则

- OpenClaw 工作在开发仓库 `/srv/emx-dev`，不直接修改运行中的二进制/服务；
- 每个任务一个小 commit 或一个文件夹 diff；
- Assistant 审查：
  - 是否越界改文件；
  - 是否包含密钥/实盘连接；
  - 是否保持现有测试；
  - 是否只做当前任务；
- 只有 Assistant 在 GPU 上构建、安装、重启；
- 不存在“研究结果自动进实盘”的路径；实盘改变必须另行审批。

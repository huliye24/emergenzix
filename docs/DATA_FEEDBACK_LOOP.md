# Data Feedback -> Repository Loop

Status: implemented 2026-12-24. This is feedback for GPT task planning, not an
executable task and not a trading change.

## Principle

Do not keep changing code without evidence. Let the system run, then publish
what actually happened into GitHub so GPT can read the evidence and propose the
next smallest task.

```text
system runs -> board/repair/timer/KRA data -> daily Data Feedback Issue
          -> GPT reads feedback -> writes a precise gpt-oss task Issue
          -> claim/execute/KTB -> new feedback -> wait for next evidence
```

## Feedback content

The daily public-safe Issue contains:

- board status counts and delta versus the previous report
- active running task IDs
- recent reported task IDs/titles
- recent needs_fix IDs/titles
- bounded repair state counts
- GPT-OSS/proxy/GitHub-sync/repair timer health
- KRA catalog counts (theories/strategies/papers/methods)
- questions/next-task inputs derived from the board
- template reminder for writing the next task

## Public-safe boundary

The repository is public. Feedback must not contain:

```text
live balances / equity / positions
account IDs, API keys, tokens, signatures
order IDs/intents, exchange credentials
private logs or secret-bearing request payloads
```

It contains counts, task IDs, titles and service health only.

## Issue labels

```text
data-feedback  = information only; not claimed by auto_claim
gpt-oss        = executable task intake
```

Data Feedback Issues do NOT have `gpt-oss` or `agent:ready`.

## Runtime

```text
script: ops/orchestration/feedback_to_github.py
service: emx-data-feedback.service
timer: emx-data-feedback.timer
schedule: daily 00:10 UTC
state: /data/kairos-lab/emx-work/github/feedback_state.json
token: /home/ubuntu/.config/emx/github.env (mode 600)
```

## Handoff rule

When GPT is unsure what to do next:

1. Read the latest `[DATA-FEEDBACK]` Issue.
2. Check board deltas, repair state and timer health.
3. Prefer waiting for more data or writing one narrow evidence-backed task.
4. Do not create a task from a single anecdote; preserve negative results.
5. Never put live account/key/order information into an Issue.

## Data First Doctrine · 数据第一与研发准入

每轮先问，上轮留下了哪条可以复查的观测？下一轮能排除什么解释？
优先恢复可复现实验所缺的数据、证据与必要设施。空仓、失败、未知与否定结果同样保留。
工单吞吐、GPU 忙时、测试变绿均不能替代上述证据。

### 人工评审规则

沿用 [原任务模板](../ops/orchestration/TASK_TEMPLATE.md)，适用于新评审和原卡返修。
这是评审约定，未改变自动领取、执行权限或重试额度。

1. 记录原问题、既有资产引用及缺口。相同输入、方法和产物已有有效凭据时直接复用。
2. 选择一种交付。资产类写出新增的可验证记录、版本、来源、可用时点、依赖与复验办法。
   基础设施类写出受阻资产、现有失败反例、最小修复与能验证恢复的命令。两者均缺则退回。
3. 锁定输入、时间划分、基线、资源上限和停止条件。先过来源权利、时点、隔离与依赖审查。
   未知字段显式 UNKNOWN，对相应用途 HOLD。合成试验不能解除真实数据、归档、对外分享或交易门禁。
4. 先排 P0 证据保全与阻塞修复，再排 P1 复验与复用。P2 训练等下游工作等待相应数据验收。
   同级优先复用已验证组件、解除多个依赖且预算较低的工作。无新证据时等待，避免空转。
5. 交付时核对候选树、差异、独立 KTB 回执和原卡逐条反例。按固定分母记录预期、有效、失败、
   未知与未成交，附时间与算力成本。失败也能成为资产，但不能冒充修复通过。重复引用按内容去重。
   公开仅用合成样例和脱敏结论。原卡保留历史，缺独立证据时不得自动关闭、合并或发布。

例如，缩量回调研究的产物应是同一批样本上逐项特征及缺失记录。若代码仅返回空结果，
先在原卡复现一个已知应有观测的合成输入，修复后检查有效分母，保留失败输入供下一轮回归。

### 模块与依赖清点

研发分支 `agent/ksl-20261224` 基线 `22ab6132b8109e7557403f1d99808036b527f31a`。
KIL-DAP DA01/02 (#1060/#1061) 与 KIL-DATA DA01/02 (#987/#988) 为不同编号空间。
对照下表中的既有实现，避免另建目录、运行服务或并行任务板。

| 协议 | 现有可核对的代码 | 待补证据与依赖 |
| --- | --- | --- |
| RDAP | historical/research_data_identity.go 的 AuditIdentities 检查内容重复与 ID 冲突 | #987 #988 #989 目录、血缘、使用权 → #1021 RD01 → #1035，哈希不能授予访问权 |
| KDR | historical/ksl_data_feedback_coverage.go 与 ksl_strategy_failure_feedback.go 记录覆盖与失败判定 | #1033 KD01 至 #1034 KD04 → #1036，精炼前后分母、缺失原因与不可变输入 |
| KHAP | historical/hist_bundle_inventory.go 的 HistBundle.Validate 检查分块声明 | #1023 KH01 至 #1027 KH04 → #1037，恢复后的独立校验才能支持 #1065 |
| DNE | strategy/ksl_negative_archive.go 保存负样本 | #1025 DN01 至 #1029 DN04 → #1039，同预算、隔离评测及失败样本，#1064 另验发布权 |

表中代码路径相对 platform/core。逐项提取 KIL-DATA DA01–24、RD01–04、KH01–04、
KD01–04、DN01–23 共 59 张原卡的 Go 白名单，基线 118 个指定路径均未落入该树。
复核时对各卡的两个路径运行 `git ls-tree <base> -- <impl> <test>`，再核对合入记录和精确树回执。
该结果只说明目标路径缺失，其他分支、等价实现及云端暂存件须分别核验。

### 本轮 35 张 CODEX 原卡的产出与顺序

| 原卡 | 预期资产或必要设施 | 准入 |
| --- | --- | --- |
| #1060 #1061 | 研发准入记录、脱敏资产清单与跨版读取证据 | P0，仅清点 |
| #953 #1016 | 组件签名与缺口、授权资产元数据与试点边界 | 只读清点先行，真实处理须另批 |
| #954 #955 #956 #957 #958 | 因子输出 → 历史复演 → 隔离 Paper 对照 → 失败反馈 → 独立验收 | 依次等前一阶段、#953 和各原卡范围批准 |
| #1035 #1036 #1037 #1038 #1039 #1040 | 引用 → 精炼 → 恢复 → 跨模型检索、同预算试验 → 累计验收 | 等 #1016 和各自协议，按原卡范围审批 |
| #1064 #1065 | 发布判定与恢复证据 | P1，等精炼、分级和归档验收 |
| #1066 #1067 #1068 | 学习评测、跨环境复现、授权边界证明 | P2，等数据验收，禁止推定训练和外发权限 |

剩余 15 张 KRA 原卡均须复核。对照 `platform/core/strategy/kra_classic_cNNN.go`
及同名测试，当前实现与原验收有以下差距。修复范围限各自的文件对，保留先前回执。
历史状态 done 不足以证明经济假说，禁止将这些缺口直接计作独立策略。

| 原卡 | 编号 | 缺口或待补产物 |
| --- | --- | --- |
| #541 | C226 | OnBar 返回 nil，缺少现货、资金费及强平路径比较 |
| #542 | C232 | OnBar 返回 nil，缺少信号后第一个可成交窗口 |
| #545 | C231 | Evaluate 返回 placeholder，缺少反向实验 |
| #550 | C238 | 基线将入场价固定加 0.2，缺少随机基线与共同退出对照 |
| #551 | C240 | 固定 Wait，缺少冻结区间与逐年复验 |
| #557 | C242 | 所有状态用第一列估计自转移，缺少独立样本外检验 |
| #558 | C248 | 每次重采样重置相同种子，重复同一排列 |
| #573 | C260 | 固定给出退出动作，缺少同路径分批与整仓对照 |
| #575 | C262 | OnBar 返回 nil，缺少相同风险的期权与永续比较 |
| #584 | C269 | OnBar 返回 nil，缺少低位放量观察记录 |
| #586 | C273 | Validate 忽略事件时间，缺少时点及增量对照 |
| #590 | C278 | OnBar 返回 nil，缺少直接突破和回踩失效对照 |
| #591 | C277 | CombineEvidence 只按类型计数，缺少相关特征去重对照 |
| #593 | C280 | Score 只统计 Callback.Success，缺少缩量、深度与结构对照 |
| #598 | C288 | OnBar 返回 nil，缺少跨周期冻结复验与失败表 |

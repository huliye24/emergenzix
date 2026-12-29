# T325.1｜单一研究问题与任务准入门槛

状态：`STAGED / DOCUMENT CANDIDATE`，不是新的调度器、可领取任务、运行回执或交易授权。对应 [#1465（T900.1465）](https://github.com/huliye24/emergenzix/issues/1465)，父计划 [#1464](https://github.com/huliye24/emergenzix/issues/1464)。本文件只建立研究主管的人工判定规则及现有契约映射，不定义第二套存储、注册、哈希、验证或工作队列。

## 1. 一个问题，一轮证据

遵循 [#1138](https://github.com/huliye24/emergenzix/issues/1138) 的唯一 RHEO 研究循环：

**Observation → Question → Hypothesis → Preregistration → Experiment → Evidence → Belief Update → Next Question / WAIT**。

研究对象是可检验的市场模型及其边界，而非更多交易软件。观察与代理变量不是因果事实；支持一种解释不等于否定所有竞争解释。

每轮使用现有 DATA-FEEDBACK 证据引用，明确一个可复核的 primary question。允许 0–2 个 supporting questions，仅用于主问题的证据覆盖、竞争解释或反证，使用同一冻结范围；不得借此扩大任务或同时优化另一模型。如果不能给出一项可检验问题，明确 WAIT。以下字段是现有评审记录中的检查项，不是新数据库 schema：

| 项目 | 判定要求 |
|---|---|
| Primary question | 单句完整疑问，指定不确定的市场机制、观察关系或现有证据缺口；不能写“添加功能 X”替代问题 |
| Scope | instrument、market/venue、明确 spot/perpetual 区别、UTC observation/decision grid、horizon、regime 定义、原假设/模型版本及适用边界 |
| Supporting questions | 只允许直接服务主问题的必要问题，例如该效应是否由样本覆盖、时点延迟或成本差异解释 |
| Hypothesis / rival | 一条预注册主假设、至少一条竞争解释或简单 null；写出什么结果会反驳/限制假设，什么只能 inconclusive |
| Expected decision value | 正、负、未知结果分别改变何种研究判断，例如保留或淘汰候选、限制适用范围、等待新数据；并说明不做该实验的机会成本 |
| Material evidence | 本轮可引用且可追溯的新数据、待独立核实的新回执或具体反例；同一报告、重试、同源衍生视图不是独立新证据 |
| Run boundary | 已冻结输入及证据引用、现有卡号/模块、已核实的资源范围、最低样本与验证门槛、完成/失败/停止条件 |

当前真实研究范围按 [RHEO_THEORY.md §8](RHEO_THEORY.md) 的 BTC-first 约定；BTCUSDT 现货与 USD-M 永续分别建模与验证，跨资产扩展不是当前默认任务。代码或合成诊断没有赋予真实市场证据或下单权限。

## 2. 硬门槛：按顺序检查，任一未证即 HOLD / WAIT

不使用加权主观分数、综合排名或“容易完成”代替任何门槛。

1. **重要性/决策影响**：如果结果无论正负都不改变模型理解、适用边界、证据质量或下一步选择，该工作不应成为新任务。已有反例可能比新候选更有价值。说明预期可用认知、成本/算力、放弃的替代研究。
2. **可证伪**：主张可在固定 scope/horizon/regime 内接受反证。冻结主指标、效果下限/容差、否定/无增益/未知条件、最低样本与停止规则，区分符号为零和 UNKNOWN。未定义潜变量的可识别性、单纯叙事或相关性不能升级为因果证据。
3. **数据可得与权利**：明确源/版本、用途权利及分享/训练/商业边界、覆盖和成熟窗口、原始与规范化哈希、质量和独立来源。公开可下载不等于可复用或可发布；权利收据缺失不是允许。真实观察缺失则 WAIT；独立合成反例可作为另一个已有的限定代码验收，不冒充该真实问题的答案。不从私有数据、受限源、账号、实盘或 sealed OOS 擅自补证。
4. **Point-in-time**：区分 event、received/observed、available、decision、label maturity 和 UTC cutoff；可用时刻不晚于决策，成熟标签仅在结算后用于评估。晚到、缺失、冲突、过期、未闭合、尚未成熟分别保留 UNKNOWN/PENDING，不回填未来、静默填零或排序掩盖问题。原始时钟和修订版本必须可审计。
5. **公平基线与预注册**：匹配同一资产、时间、机会、覆盖、初始资金、成本/执行假设、风险预算等适用比较条件，预注册版本、数据/分割、主假说、评价口径、特征、参数、阈值、多重检验和停止规则。分开 development、validation、sealed OOS、Paper-forward；禁止测试集或 Paper 调参和重复挑选胜者。无合法基线或新的未见区间则 WAIT；不为追求优势删掉失败臂。
6. **重复工作检查**：分页读原 Issue/PR、原卡验收、现分支的实际 head/tree/blob、历史独立回执、失败次数、未审候选与依赖。发现已有未审/未决候选、重复或失败原因未澄清时 WAIT，先完成现有证据核验；不创建副本、重派任务或重置既有次数。已关闭/merged/标签/旧绿灯不能证明当前完整运行。
7. **复用优先与最小范围**：按 §5 现有契约/接口映射，先判断能否直接读取现有结果、复算既有实验、修复既有原卡。仅当所有门满足且明确证明现有能力无法回答时才推荐最小新任务；不得重复建注册表、引擎或 scheduler。任何代码提案必须指定原卡或最小范围、证据和独立验收；若需超原白名单、真实数据、资源调度、权限或部署，另行授权前 WAIT。

人工决策在现有研究项的记录中保留：审核时点、已检查模块/卡号、各门 PASS/HOLD/INVALID 的实际证据、选择原因、机会成本、停止规则、结果的有效适用边界、下一步/WAIT 的重查条件。已有规则限制数量只是资源上限，不表示每天必须生成一张卡。

## 3. 五种互斥结论

从上到下判定，不以“计划将获得证据”视为已通过；WAIT 优先于任何执行结论。

| 结果 | 触发条件 | 允许结果 |
|---|---|---|
| WAIT | 无新材料证据，数据/权利/时间/基线未证，问题暂不可证伪，已有相关任务未审、修复积压、依赖或权限未齐 | 记录具体 HOLD/UNKNOWN/INVALID、保留失败和不确定性，写出解除门槛及重查条件；不新建、不启动或重派 |
| NO_NEW_CODE | 有可审查新证据且门槛满足，但复评后确认该设想没有独立研究问题/增量价值，或学习结果已经确定而不需要任何进一步实验 | 淘汰该提案或记录新所得，保留否定证据；不修改代码，不为数量找任务。若实际无证据，仍为 WAIT |
| REUSE_EXISTING | 所有门满足，现有已审模型/报告/模块与问域、版本、证据范围相符，直接回答问题 | 用现有接口及证据给出有范围的结论或诊断；不得以历史合成绿灯代替真实结论。不新增实现 |
| EXPERIMENT_ONLY | 所有门满足，现有实验入口能运行所需冻结对照，但尚需新的独立复算/观察 | 使用既有 KHS/KRA/KTB（真实授权材料或明确 synthetic）；归档所有臂结果与覆盖、费用、风险、局限。不增加代码和新引擎 |
| NEW_TASK | 所有门满足，现有实现和既有任务确实无法回答；缺口以反例或明确接口/证据缺失证明 | 仅提出一个最小、独立可审查的研究任务或授权范围内的原卡修复。明确为何现有模块不足、精确输入/输出、验收与停机线。该判定本身不创建 Issue、不领取、不批准、不过门自动合并 |

实施和知识更新必须分开：独立测试通过可更新工程事实，但不是市场假说 supported-in-scope。研究结果分为支持（限定范围）、反驳、无增益、证据不足、实验无效或不兼容；旧状态和原因保留，版本更新有明确来源。不追溯修改原协议和报告。

## 4. 每一项代码变更的追溯链

在已有 Issue/PR 和反馈记录中使用不新增设施的链：

```text
Question (primary, scope) → hypothesis/version and falsifier
→ evidence gap (actual receipt/counterexample, current head/tree, duplicate check)
→ frozen experiment/reference and minimal original card/files
→ expected decision value (positive / negative / unknown) + opportunity cost
→ actual evidence + independent review + stop / next question / WAIT
```

没有完整链条即不申请新的代码；如果验证显示无增益、新版本超出风险预算或已达到预注册停止条件，停止并保留结果，不因为要关闭 Issue 而降低门槛。证伪有效时也算研究进步。适用 Go 原卡验收保持 gofmt、专项和全量测试/vet/build、非实施者复核、最新累计 KTB、允许文件和精确 tree/merge-preview 核对；不得以本文改变任何门禁。

## 5. 现有契约映射与实际证据

静态审计快照：2026-12-29，`agent/ksl-20261224` head `c73e069dc5b0a1556bdc0a16264d193c52af55ca`，tree `18f38e6efaee0987d2bcea5d7518e409d09b2d5f`。下表所称“存在”为该版本内容读回；“merged”为 GitHub PR 状态和合并提交树核对；“独立回执”为所链历史证据的文字/身份读回，非本次重新执行服务器或独立验收。批次回执不能证明每个契约满足所有原始条件，更不能证明当前实际调用、市场表现、数据权利或部署。没有测试运行就不声明通过。

| 需求 / 唯一复用方向 | 已核实的文件、函数、Issue/PR 和证据 | 当前限制 |
|---|---|---|
| 现有研究循环、准入前的 backlog 冻结、一次最小动作 | [#1138](https://github.com/huliye24/emergenzix/issues/1138)，[RHEO_THEORY.md §5–6](RHEO_THEORY.md)、[KIL_DAILY_LOOP.md §10](KIL_DAILY_LOOP.md)、[DATA_FEEDBACK_LOOP.md](DATA_FEEDBACK_LOOP.md)；[research_director.py](../ops/orchestration/research_director.py) 的 `plan`, `permitted`、`note_return` 源码存在（blob `11cb36a5df78724cd9ab96346556ed342028df8f`），在失败、待审、存量或时限等条件下 freeze，priority 不等于资格。 | [PR #1142](https://github.com/huliye24/emergenzix/pull/1142) 文档部分交付已合并，非日循环实证；[#1138 回执](https://github.com/huliye24/emergenzix/issues/1138#issuecomment-8153981138) 显示既有源观测尝试 HOLD、未获得新数据。保留 #1138 OPEN/HOLD：真实完整日、调用图、实际幂等、前瞻。 |
| 研究问题/claim scope、反证和知识演化 | [#1013 DA22](https://github.com/huliye24/emergenzix/issues/1013) 源 [kil_data_claim_evolution_graph.go](../platform/core/historical/kil_data_claim_evolution_graph.go)、[tests](../platform/core/historical/kil_data_claim_evolution_graph_test.go)；`KILDA22Claim`, `KILDA22TransformClaim`, `KILDA22AddEvidence`, `KILDA22UpdateClaimStatus`。当前 blob `882ee7a883e5dfe91427d2d235680d81ae75c93a` 与 [PR #1118](https://github.com/huliye24/emergenzix/pull/1118) 合并树 `33fe25b76f8f3c228ce639af883687c1836733b1` 对应文件相同；[关单回执](https://github.com/huliye24/emergenzix/issues/1013#issuecomment-8120062627) 为批次通过报告。 | 只读静态反例：`KILDA22AddClaim(c)` 保存 caller 指针，`KILDA22GetClaim` 返回同一指针，可从调用者修改历史；`KILDA22TransformClaim` 不验证父节点存在，普通 `EvidenceIDs []string` 不绑定正/反方向、availability 或独立来源。故 claim 生命周期端到端 HOLD，交 [#1466](https://github.com/huliye24/emergenzix/issues/1466) 审计，不新建 registry。 |
| 预注册/匹配基线、样本外措施 | [#121](https://github.com/huliye24/emergenzix/issues/121)，[ksl_strategy_repair_comparison.go](../platform/core/historical/ksl_strategy_repair_comparison.go)、[tests](../platform/core/historical/ksl_strategy_repair_comparison_test.go)，`ComparisonInput`、`CompareStrategyRepair`；窗口、数据/分割/measurement/hypothesis、paired lower bound 和 risk gate。当前 blob `aa045ee486c48aea6889639962611bb35168e8eb` 等于 [PR #861](https://github.com/huliye24/emergenzix/pull/861) 合并版本；[关单回执](https://github.com/huliye24/emergenzix/issues/121#issuecomment-8089819516) 声称独立 KTB 合并树 `9c082e83c602c53727d635b06a18fdc4ac09640e` 通过。 | 静态限制：`EvidenceVerified` 是 caller bool；`CohortID` / `CostModelID` 只比相等可同时为空；`PreRegTime` 零时间早于有效窗口。不能凭比较返回 improvement 把缺少冻结身份/权威回执算验收；须在现有 #121 契约外围先核验身份，并交 [#1467](https://github.com/huliye24/emergenzix/issues/1467) 审计。 |
| 真实授权输入、PIT、数据生产 | [KIL_DAP_DATA_FIRST_DOCTRINE.md](KIL_DAP_DATA_FIRST_DOCTRINE.md)、[DATA_RIGHTS_POLICY.md](DATA_RIGHTS_POLICY.md)、[KIL_MARKET_DATA_CONTRACT.md](KIL_MARKET_DATA_CONTRACT.md)、[RDAP_SPEC.md](RDAP_SPEC.md) 与 RHEO §8 的具体源用途许可；[#83 E0](https://github.com/huliye24/emergenzix/issues/83) [btc_readiness.go](../platform/core/historical/btc_readiness.go)，`AuditBTCReadiness`、`BTCReadinessBarsSHA256` 验证 TRAIN/DEVELOPMENT 与 SEALED_TEST 元数据边界；当前 blob `7d4eeb4371a60b5d5382ad0fc40a21543626f472` 等于 [PR #103](https://github.com/huliye24/emergenzix/pull/103) 合并版本。 | [#83 最近回执](https://github.com/huliye24/emergenzix/issues/83#issuecomment-8175647544) 明确没有真实 E0；[#1016 DI01](https://github.com/huliye24/emergenzix/issues/1016) [元数据回执](https://github.com/huliye24/emergenzix/issues/1016#issuecomment-8153977446) 是完整性/合成证据而非新来源、完整 PIT、真实产线。须有来源权利和成熟独立证据；未知许可不以内部政策代替实际授权。 |
| 跨版本/模型语义回放 | [#1027 KH04](https://github.com/huliye24/emergenzix/issues/1027)，[kil_khap_historical_replay_compatibility.go](../platform/core/historical/kil_khap_historical_replay_compatibility.go)、[tests](../platform/core/historical/kil_khap_historical_replay_compatibility_test.go)，`KILKHAPKH04Archive`、`KILKHAPKH04ReplayCompatible`；当前 blob `40a8e5f9a834f8ca3fcf61b2b4ac0b7663e1ae1b` 等于 [PR #1122](https://github.com/huliye24/emergenzix/pull/1122) 的合并版本，[KTB 批次报告](https://github.com/huliye24/emergenzix/issues/1027#issuecomment-8120640801)。 | 现实现只是把 archive 的 Bars 与 Config 交给当前 `Run`；没有旧 evaluator identity/预先冻结 reference output 或明确语义差异结构。不能证明跨版本语义兼容，交 [#1468](https://github.com/huliye24/emergenzix/issues/1468) 审计，禁止覆盖旧结果。 |
| 负面配置知识与有条件复用 | [#938 QB07](https://github.com/huliye24/emergenzix/issues/938) [kil_qb_configuration_experience_ledger.go](../platform/core/strategy/kil_qb_configuration_experience_ledger.go)、[tests](../platform/core/strategy/kil_qb_configuration_experience_ledger_test.go)；`KILQB07Config`、`KILQB07Context`、`KILQB07Receipt`、`KILQB07Lookup`。当前两 blob `82dca51ba791d393210bda8226cc9521838a3155` / `b051ff80edbcf8763aa7066b34216a48602638e2` 匹配 [PR #1346 独立累计回执](https://github.com/huliye24/emergenzix/issues/938#issuecomment-8159196856)，合并树 `537d4a7168afdd6dfedf57fa6acfe4573c2d5397`，记录 test/vet/build=0/0/0。 | 这是已独立验收的 standalone synthetic 同预算经验契约，代码限制 context scope 为 SYNTHETIC_DEVELOPMENT，不能扩大为实际市场泛化/训练资格，也不能无条件复用新 regime。 |
| 实际运行/整合与下一问 | [feedback_to_github.py](../ops/orchestration/feedback_to_github.py) 的 `collect`/`body` 是事实报告入口；[#1437](https://github.com/huliye24/emergenzix/issues/1437) 2026-12-29 00:10 UTC 来自既有工程反馈，非可执行任务；[#953 VI01](https://github.com/huliye24/emergenzix/issues/953) [整合检查点](https://github.com/huliye24/emergenzix/issues/953#issuecomment-8153110807) 记独立组件与纵切待证。 | 旧日报中的 worker/service/branch 快照不证明当前任何服务正在运行；不恢复已暂停推理，不派卡。没有执行完整真实闭环或供应独立新观察，故由 [#1469](https://github.com/huliye24/emergenzix/issues/1469) 在前置合格后核验已有 #1138 循环，未证为 HOLD。 |

重复复用查验：本快照未发现本文件或同名开放 PR，现有 Data First 准入已定义资产产出与最小必要设施，RHEO daily 已规定存量/WAIT、独立复验。此文填补的是父计划要求的**单一问题、七项硬门槛、五种互斥决定和现有契约的静态核验映射**，不替代两份旧文件，也不实现新调用入口。另见 [Draft PR #1506](https://github.com/huliye24/emergenzix/pull/1506) 的模型优先研究原则，作为方向参考，不视为研发分支上已合入的文档效力。

## 6. 边界演练（全部为假设情景，不是新实验/实盘结果）

| 场景 | 结论与理由 | 后续行动/停止条件 |
|---|---|---|
| 只是想加一个指标，以求更多图表，找不到独立主问题、新证据 | WAIT（无新材料、不可证伪）。 | 等到出现具体模型缺口或反例，已有可回答能力优先。 |
| 已有经审核、来源可用的新证据，显示两个指标是完全相同的变换，新增版本不改变研究判断 | NO_NEW_CODE。 | 记录重复/无增量理由、保留旧原始资料，停止该提案。 |
| 有新合法观察需要解释，已验证现有模块和同口径版本足以回答该限定诊断，并已核实相同范围的数据/时间/允许用途 | REUSE_EXISTING。 | 引用原模块和证据，若真实使用 gates 未齐或仅合成调用，则仅限合成事实，不外推；停止重复实现。 |
| 需要真正的历史 L2 深度或 ETF 同口径期初 AUM，但当前只有汇总成交代理，历史可用时点也未知 | WAIT（数据/权利/PIT 不满足）。 | 依 #83、#1016、#1138/#1139 核实来源权利、PIT和完整成熟样本；不下载或虚构替代分母、不新建数据系统。 |
| “趋势会延续，因为市场本质如此”，经济重要但没有定义 episode、时点、反证或检验阈值 | WAIT（暂不可证伪）。 | 明确事件边界、共同世界、竞争解释、时间/指标与证伪条件；不得先开发一个假设该结论的信号。 |
| 一项已独立审查且授权的新增冻结样本，可用现有 KHS/KRA 同世界和适用成本/risk 对照，对固定 BTC 状态假说做新验证 | EXPERIMENT_ONLY。 | 预注册主效应和停止规则，使用既有评估入口；留存所有臂和未知。无增益有效也停止，前置实际门缺则 WAIT。 |
| 有明确合成反例证明某既有候选不能区分迟到/已可用，当前实际源/历史回执均已核实、没有重叠未审卡、现有机制无法表达此最小需求，全部门适合限定代码验收 | NEW_TASK，仅是最小候选建议。 | 若有原卡则仅原卡限定修复；明确白名单/单位/PIT 测试和独立 KTB，若未核实依赖、已有未审 PR 或超范围则 WAIT。不生成真实交易信号。 |
| 已有原卡 Draft 正在等待独立审阅，即使其开发测试绿、旧日报写 done，或者同一 holdout 已反复使用 | WAIT。 | 先核对当前 head/tree、已有卡与独立真实证据；保留原失败次数。用已污染的 OOS 不得声称新增收益，等待预注册新样本。 |
| 真实候选在冻结风险预算下虽有收益提升却破坏生存约束，负面结果已独立复核 | NO_NEW_CODE（拒绝提案，保留负证据）。 | 不提高杠杆/放宽阈值以追求表观表现；仅在新可证伪问题和门槛齐全时考虑下一轮。 |

## 7. 现有 RHEO 循环中的一次选择与停止

不添加任何定时器或守护进程。沿 #1138 已有 T101/T102/T89、DATA-FEEDBACK 读入最新实际报告/独立回执；完成已有日循环的一次评审即可。历史时间表或旧 worker 说明不是重启/改配置的指令。一个 UTC 日/仪器及交易场所/冻结数据版本/实验协议 = 已有逻辑记录；重试只记真实 attempt 不增加独立样本。沿用已有每日结果与周复核，不弄第二份研究管线。

当前举证：此次仅 GitHub 静态读回，#1138 的真实一日管线仍 HOLD，DI01 的完整性记录与失败源观测不代表新成熟样本，E0 权利及可用时间仍未证；故当前 **真实市场研究准入 = WAIT**。研究主管可继续本次已授权文档审计，不等于生成新市场实验或修改现有调度。解除条件是取得已有链路的授权真实完整日/PIT 证据、冻结原始与规范化 manifest、可复现真实重放与独立 KTB，并核对原 task board/dependency gate 或由 owner 给出明确独立范围。未核实施验前保持 STAGED，不改标签、不 claim、不安排新任务。

最小后续审计使用已有 #1466（claim 生命周期）、#1467（冻结比较）、#1468（负面知识与复用）、#1469（现有循环完整证据）；例如 #1466 的 DA22 指针/版本和证据可用性缺口、#1467 的 #121 非空冻结身份/权威回执缺口、#1468 的 #1027 reference/compatibility 缺口。其后若静态缺口获独立确认并需修订，应优先原契约的最小明确范围及反例（例如已有实现/测试对），不在本卡新增实现或立即另建 Issue。没有范围及前置验收不得派发后续卡。

工作成果衡量的是：可复现证据是否新增，是否排除一种错误解释或记录了可靠否定结果，模型适用范围/不确定性是否更明确，是否减少重复实验与不必要复杂度，何时能够合理 WAIT。代码量、Issue 关闭数、模型调用数、功能数、任务或策略数均不是研究进步指标。真实市场有效性、合成工程验收、尚未成熟的前瞻和实盘批准始终分开。

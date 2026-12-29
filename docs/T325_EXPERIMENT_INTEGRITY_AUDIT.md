# T325.3｜实验预注册、基线与样本外完整性审计

对应 [#1467 / T900.1467](https://github.com/huliye24/emergenzix/issues/1467)，父计划 [#1464](https://github.com/huliye24/emergenzix/issues/1464)。本文件是人工审计与接口映射候选，不启动实验、不增设 evaluator/registry/scheduler、不授予真实数据读取、Paper 调参、资金配置或交易权限。沿用 [T325.1](T325_RESEARCH_QUESTION_GATE.md) 的一次研究问题与 WAIT 规则，在已通过研究问题准入后核验实验本身，不重复定义任务准入制度。沿用 [T249](T249_CAUSAL_EXPERIMENTAL_VALIDITY.md) 的因果/反证与负面对照原则、[#1138](https://github.com/huliye24/emergenzix/issues/1138) 唯一 RHEO 研究循环。

**基线和审计范围。** 2026-12-29，对 `agent/ksl-20261224` 的静态读回 初次 head `5a0490d436695c1828f7561fdeb5a95dfbf72258` / tree `cf6f5c95362edb183750e94969f993e13c2a152b`；交付前目标更新至 head `5ec386fef5d9ab4ac83443b7e520642020db3a07` / tree `34de59544f180bcd61d3f47154491fc876970c92`，compare 确认仅 VI02 两份 `platform/core/historical/vi02_factor_pool.go`、`vi02_factor_pool_test.go`，以下被审源/测试不变。当前文件/测试、原卡、合并提交及历史公开回执见 §5。代码存在、测试源码存在、独立 KTB 记录、实际运行、真实市场证据五者分开。本次只通过 GitHub 静态读回，没有执行任何代码、访问数据/账户/节点或重新运行 KTB。旧受测树仅证明相应历史版本，当前文件与旧 blob 相等也不等于当前累计树已独立测试。没有回执的步骤不得从文档、标签或合并推断为完成。

## 1. 以 #121 为比较基础，不越过冻结设计

原 [#121](https://github.com/huliye24/emergenzix/issues/121) 规定同一冻结未见窗口中的候选与基线，独立证据、预注册效果阈值和风险限制。现有 [CompareStrategyRepair](../platform/core/historical/ksl_strategy_repair_comparison.go) 接收 baseline/candidate 的 `ComparisonInput` 与 caller supplied threshold。候选与基线必须版本不同、机会及评估规则同世界；以**配对候选净优势区间**判断，不以两个孤立策略的最好结果比较。

设预注册最小有意义净优势为 δ，已核验的配对区间为 [L,U]，所有其他门与两个 arm 的固定风险限制均通过时：

| 现有 #121 结果 | 允许的研究解释 |
|---|---|
| improvement（L>δ） | 候选在这份冻结设计中具有限定的增量证据，待独立研究验收；不证明普遍规律、未来收益或策略资格 |
| worse（U≤δ） | 未达到预注册最小优势；若 U<0，可为负向差异证据；否则“不足/无增益”，不是无条件劣势 |
| inconclusive（L≤δ<U） | 证据跨过门槛，尚未能判断；不得将重新调参后看同一 holdout 称为新独立实验 |
| risk_regression | 即使收益有利，基线或候选风险门不满足，否决该比较的候选接受 |
| invalid | 输入、设计或可核验性不满足；保存具体失败原因，而非补值或算成零表现 |

- 区分真正的零差异、无增益、证据不足与无效实验。若需证明“统计等效/无实质差异”，必须事先定义等效界（双侧）及适当检验，#121 的单一效果下限并非等效检验。
- 不能只凭 `ComparisonInput.EvidenceVerified=true`、`RiskSatisfied=true` 或一组由调用者给来的 interval 得出实际独立验收。真实身份、时点、计算、风险与完整性来自现有 KHS/KRA/KTB 证据链；本合同只比较已核实输入。

## 2. 运行前冻结清单与 split 边界

沿用 [JLM1471Manifest](../platform/core/historical/jlm_experiment_manifest.go) 、 [HistExperimentKey](../platform/core/historical/hist_experiment_key.go) 及 [KRAEX07Manifest](../platform/core/strategy/kra_ex_paired_experiment_gate.go)，加上现有预注册材料与独立回执引用。以下是现有记录的必核字段，不新建 schema 或存储。预注册时间必须为可追溯的 UTC 实际冻结时点，严格早于 holdout 开始与首次评估；不得用可修改的日期字符串或事后哈希证明先前已冻结。

| 冻结什么 | 如何在现有体系验证 |
|---|---|
| 研究假设/版本、竞争解释与否证条件 | #121 的共同 HypothesisID 与 #1471 的 HypothesisID/PreregistrationID。将实际冻结时点、问题 scope、主指标、效果下限 δ、等效界（若采用）、置信度/估计法、最低配对样本、停止条件和假设族内容绑定现有预注册资料 ID/哈希；不是调用时自由参数 |
| 数据与时点 | 明确授权源、rights/用途、资产合约、venue、字段单位、source version、raw/normalized hash、point-in-time event/close/observed/available、decision cutoff、label maturity；#1471 绑定数据、特征及 rights/source 引用。实际 source receipts 独立复验，不以哈希格式代替权利 |
| 样本与基线 | 固定 train/development、validation、sealed OOS、Paper-forward 用途；精确 UTC 半开区间、标签预测期、purge/embargo、候选/基线/负面对照、固定可比机会与资产集合、初始权益、seed、fixture、stratum/regime；同一逻辑实验的重试不增加独立样本 |
| 模型、参数和执行 | code revision、engine/strategy version、feature order/spec/parameters/cost digest，费用、滑点、资金费率、执行假设、无交易/拒绝规则、风险护栏。相同资本及风险预算下比较；不能用放宽风险或不同费用制造改善 |
| 证据与统计约束 | 固定最低 support（#121 内最低 30，研究可以更严；不能被其默认阈值替代）、coverage/denominator、主次指标、误差/相关性处理、同批候选族及多重检验方案、停机规则、未知/无效原因、独立 KTB 最终验收边界。对相关时间/资产/重复 seed 采用事前定义的聚类或区块方法，禁止伪造独立样本 |

分割使用时必须记录实验用途和访问边界：

1. **DEVELOPMENT**：仅已授权的训练/开发样本，可试验特征、参数及候选；所有失败试验及选择过程留存。用期间可见数据生成特征，不能从后面样本提取预测变量。
2. **VALIDATION**：限定评审后进行预注册的开发期模型选择和阈值核对；已参与选择的 validation 不再是未见证据。固定算法及选择预算，报告实际候选族及使用次数。
3. **SEALED OOS**：仅专门授权的独立评估者按冻结规则执行一次；训练、搜索、阈值选择和候选修订不得读取 sealed payload 或结果反馈。若使用结果选模型/回填假设，即废弃它作为独立 holdout，保留原记录和污染标记；重新冻结新的不重叠授权未见区间，不能通过新 attempt 冒充新样本。
4. **PAPER-FORWARD**：固定版本在独立批准的前瞻环境记录真实时钟下的观察/预测及自然成熟标签，仅供独立前瞻评估，本文件不创建账号或启动环境，也不授予数据访问。禁止用 Paper 结果作为训练、选特征、阈值追溯修订或 sealed holdout 代理。#1471 的 Split 只有 DEVELOPMENT/VALIDATION/SEALED_OOS；不得将不存在的 Paper 枚举或实现补入本卡，Paper 是随后单独授权门。

Purge/embargo 必须明确**标签区间**而非仅 bar 起点。例：预测区间 [t,t+h)，训练标签产生期不得和 validation/SEALED 标签区间或其 embargo 保护区重叠；冻结格点为 [start,end)，end 恰好相等不在此窗口。按 [#83 E0](https://github.com/huliye24/emergenzix/issues/83) 的 TRAIN/DEVELOPMENT/SEALED_TEST 元数据契约核验 maximum horizon purge 和额外 embargo，已知边界重叠、负/零 horizon、未来/迟到、重复或不完整数据都拒绝或 HOLD；真实数据许可/完整覆盖独立验收。见 §5 原有 KHS 的静态缺口，不能仅调用旧函数即宣布整段无泄漏。

## 3. 同世界、配对设计与完整性

**KHS → KRA → KTB 的既有职责顺序；每一步只引用冻结输入和实际审计记录：**

- **KHS** 使用已验证输入时间、特征、标签与成本证据构成共同 eligible asset×UTC 键交集（[#686 EX08](https://github.com/huliye24/emergenzix/issues/686)），不依据盈亏或评分筛样本；固定每个 arm 的期望、供给、缺失、未知、按原因排除、交集、共同覆盖损失。记录被排除记录，不能把因某 arm 失败而删去的机会当作双方未发生交易。即使交集构建成功，也需证明候选与基线共享样本、最低配对支持、数据许可及时间语义。
- **KRA** 通过 [#684 EX01](https://github.com/huliye24/emergenzix/issues/684) WorldManifest 冻结同一世界身份、资产/行情事件流、窗口、cost、execution、margin、funding/slippage、benchmark、scenario 与 seed；补充引用必须可核对起始资本、risk budget、持仓限制、执行时点及费用单位、报价/成交/流动性等模型假设。仅 candidate 明确预注册的策略差异允许不同；不能借“相同 name”使用不同 world 或成本。
- **完整性**：先以 [#207 H57](https://github.com/huliye24/emergenzix/issues/207) SeedVariantCensus 对现有冻结 seed×variant 设计核验期望/失败/no_observation/缺失/未知及 complete-pair 数；随后 [#692 EX07](https://github.com/huliye24/emergenzix/issues/692) KRAEX07EvaluateGate 校验全部 arm×seed×fixture cell，同 world/data/time/cost/evaluation schema/attempt，receipt ID 唯一且没有 early stop。#1471 的无结果预注册 preflight 只能 HOLD。完整矩阵 COMPARABLE 仅为比较资格，不等于统计显著或经济优势。
- **对照口径**：同一资产/venue 集、时段、机会 cohort、起始资本，资金费率、费用、滑点、市场流动性与成交/部分成交/拒绝/无交易假设、风险预算、含现金收益。若某个对照不交易（如全现金），零交易费用来自无换仓，不得单独为候选免成本或隐去失败。已合并 [#1474 SN10](https://github.com/huliye24/emergenzix/issues/1474) 合成 replay 使用同一 universe/时间/资本/收益和 cost、同再平衡日程比较 candidate/equal/cash；初始全现金、含现金 L1 半换手，扣费后增长，目标与漂移分离，费用事件与期末权益明确，显式现金收益包括零，拒绝迟至再平衡的旧 mark。它是**具体合成会计反例**，不是通用第二 evaluator，更不是 #1138 的真实 BTC 成交模拟或经济验收。
- **KTB** 按原卡允许文件、当前 version/head/tree、完整归档及 SHA、明确 gofmt/测试命令/实际 exit、独立非实施者评审、最新累计树与 merge preview 等既有门独立验收。旧测试树通过、改代码后的 local test、wrapper exit 或“all packages”不证明另一树。真实研究需额外验证原始授权输入、冻结实际 artifact/feature/label 和 outcome 复算；不得用合成 KTB 代码通过代替真实样本外表现。

## 4. 结果记录、多人/多次实验与停止规则

在现有证据记录中保留全量冻结尝试（logical key/attempt）、world/cohort/matrix、所有配对格、实际可用时刻、样本计数及 exclusions、初始资金与成本组成、gross/net/风险/不确定性、解释范围和反证、独立回执或 UNKNOWN。不存在成熟数据时记录 PENDING；未读回的测试、哈希、权限、成本、数据缺口、失败臂为 UNKNOWN/HOLD，**不是零**。不同 attempt 或重复观察同一组冻结数据不能作为独立样本扩大 N。保持原始记录与结论版本，手工补充、更改假设不得覆盖历史。

预注册假设族包括所有拟检验候选、指标/窗口、方向和控制，使用 [#154 Holm](https://github.com/huliye24/emergenzix/issues/154) 原始 records API 前核对完整成员与 p 值有效性，保留失败/无观测项的原因；不因为缺 p 或差结果删除 arm 后重新缩小 M。需等待的族仍 HOLD，不能用虚构 p 值对齐。Holm adjusted p 与效果区间、风险和经济结果分开；不能将 adjusted rejection 当成交易资格。统计样本的相关结构（重复 seed、相邻时段、同资产/共同冲击）和预先冻结的配对推断方法需独立核对。树/代码通过不是统计 power 或样本内/样本外证据。

| 边界情景（均为审计示例） | 判定及保留 |
|---|---|
| 预注册时间不存在、为零、晚于或等于 holdout 起点；同一 holdout 已参与选择 | INVALID；保存时间/污染证据。新冻结的未见区间在授权后才能评估，不重跑旧数据求胜 |
| KHS feature 缺失、可用时间晚于决策；预测 label 仍未成熟 | UNKNOWN/PENDING；保留 expected denominator、日期与原因，等待合法成熟数据；不能填零 |
| 同世界 key、seed/fixture/cost/cohort/风险预算不匹配，或实际部署执行口径不同 | INVALID；不得作 paired improvement；保留两个独立记录 |
| 候选/基线配对数低于预注册下限，或缺失/失败 arm；完整矩阵未达到要求 | KRA HOLD/审计 UNKNOWN；#121 对小样本返回 invalid。只记录完整性及 support 缺口；即使其余 arms 都赢也不得计算排名 |
| 完整合规设计且净效果区间跨过 δ | INCONCLUSIVE；保留估计值与限制，是否追加全新冻结样本由现有准入决定 |
| 合规配对的 U≤δ、无增益、显著负收益或风险违反 | 无增量/负证据或 risk_regression；保留所有失败和风险证据，不重复修改门槛 |
| 净配对下界超过 δ 且风险合规、统计方案及独立真实门均通过 | 只允许限定范围的候选研究证据；不从这一步晋级 Paper/实盘，不自动配置资金或改风险 |
| 一项合成反例确定某旧 replay 漏扣成本，在修复后 KTB 通过 | 工程证据；并不授予真实实验统计、交易成本估计或策略能力。记录“合成通过 / 真实 HOLD” |

## 5. 现有实现、测试与证据抽查

下表中精确 blob pair 为当前快照**源 / 测试**，逐一与对应合并提交的同名文件核对一致；旧回执仅作对应历史受测树的证据，不把批次通过提升为逐卡全面正确。若无完整独立证明则保持 HOLD，尤其是以下静态反例。

| 复用契约与文件 | 合并、实际已记录证据和测试 | 局限/未决门 |
|---|---|---|
| #121 [comparison](../platform/core/historical/ksl_strategy_repair_comparison.go)、[test](../platform/core/historical/ksl_strategy_repair_comparison_test.go)；`ComparisonInput` / `CompareStrategyRepair` | `aa045ee486c48aea6889639962611bb35168e8eb` / `e8e444e3e981700242ba70997ec794f484f4fc4e`。 [PR #861](https://github.com/huliye24/emergenzix/pull/861) merged `c4fceef2e53c506e88210d4b3d245326803f22d8` tree `9c082e83c602c53727d635b06a18fdc4ac09640e`，[独立 KTB 历史回执](https://github.com/huliye24/emergenzix/issues/121#issuecomment-8089819516) 报专项/full test/vet/build PASS。Tests 包含 interval crossing、risk regression、late prereg、holdout reuse、unknown evidence；fixture 使用 time.Now。 | 非执行静态反例：两 arm 都设置空 `CohortID/CostModelID`、仅一方空 Version、`time.Time{}` prereg、不同但均≥30 样本数、caller EvidenceVerified/RiskSatisfied 布尔值仍可能进入 improvement（如其余输入合规、配对 lower>threshold）。threshold 本身并未绑定 prereg ID；未核风险预算/实际来源收据，也未保证 UTC。必须先独立核验完整冻结身份/有效时间/真实配对样本/风险与证据，HOLD 不直接放行；§6 最小原卡修复建议。 |
| #1471 [manifest](../platform/core/historical/jlm_experiment_manifest.go)、[test](../platform/core/historical/jlm_experiment_manifest_test.go)；`Validate`、`LogicalKey`、`BindAttempt`、`Maturity`、`JLM1471PairedMatrixDigest` | `09d1e0efb367c9d8ef8a19b223883f339ebf135b` / `67c2d395edcadeb500e02fbff3a9d801bfb09f00`，[PR #1497](https://github.com/huliye24/emergenzix/pull/1497) merged `08b07487ee496d5a871a664eda6f9b281f1dda31`; 实际独立 KTB cumulative tree `08cec3d3759ec93633769153984d893f152a392e`，2026-12-29 06:44:14Z，12包 test/vet/build 0/0/0，archive `02907e1a04cc0ba7aefce491185cefabb3c14606b56021eaf3f7540c18d418eb`。TestJLM1471KeyReuseAndImmutable、FrozenIdentitySensitivity、PairedMatrixBinding、Maturity、StrictJSON。 | 逻辑设计与 attempt 分离，maturity 只 MATURE_METADATA_ONLY，不证明事实或运行。PreregistrationID 不是预注册实际时点签收，manifest 未独立证明数据读取授权和统计假设/族完整；需冻结原材料及出处、补充现有独立证据。 |
| #679 PIT [KHS as-of](../platform/core/historical/khs_ex_asof_join.go)、[test](../platform/core/historical/khs_ex_asof_join_test.go)；`KHSEx679Join`（非 legacy AsOfJoin） | `67dfba7aadcec048d9fea93bb46058900e209dd1` / `1c3588568acd42926ca8efe48b5e749fea2a09eb`，[PR #1258](https://github.com/huliye24/emergenzix/pull/1258) merged `59b31ad6c1a7ee0c79d8adbf1d94567e1fc18937` tree `16eb9f25aaa7c24223f22e72bab6608a24e1f2a8`；[#953 复核](https://github.com/huliye24/emergenzix/issues/953#issuecomment-8153110807) 记录独立累计 KTB 0/0/0。TestKHSEx679ActualArrivalAndEqual、DailyCloseNoSubstitution、UnknownNoForwardFill 等6专项。 | 只对 caller 提供的正确 source/arrival metadata 做冻结 as-of 匹配，hash 不等于来源证明；真实许可、来源时钟、布点完整性独立。禁止拿 ordinal Bar-only helper 替代。 |
| #681 [purge/embargo](../platform/core/historical/khs_ex_purge_embargo.go)、[test](../platform/core/historical/khs_ex_purge_embargo_test.go)；`PurgeOverlaps` | `b482cc5df6b5c93d2c30669d4c285f269427bf97` / `e9973b3bd34058c0a45acf53a94db5a1b0ff591b`，[PR #871](https://github.com/huliye24/emergenzix/pull/871), tree `312416c25d97e46a16b6f23d01551fcbedd37023`；[历史回执](https://github.com/huliye24/emergenzix/issues/681#issuecomment-8090224509) KTB recovery passed；Tests TestEmbargo、ValidationOverlap、SealedReuse、HalfOpenBoundary。 | 静态：非 sealed 标记的训练窗口即使与 sealed 区间相交，也不走 `w.Sealed && overlap` 分支；若无 validation overlap 并在 now−embargo 之后则可能留下。具体未运行反例：训练 [Jan 2, Jan 3)、sealed [Jan 2, Jan 4)、now=Jan 3、embargo=48h，训练标记 Sealed=false 且 validation 为空，按源码各分支仍通过。旧 embargo 是相对 now 的最早起点检查，不是每边界的标签 gap，不检查负 duration 及对照区间合法性。不得将此旧 API 的通过当作独立 chronological split gate。 |
| #683 [forward labels](../platform/core/historical/khs_ex_forward_labels.go)、[test](../platform/core/historical/khs_ex_forward_labels_test.go)；`KHSEX05BuildForwardReturnLabels` | `2c429db2196cd4aa8e0a0491432957b5283e8abf` / `883abf456dfe219d10fe020f637a78d5a851cf45`，[PR #1126](https://github.com/huliye24/emergenzix/pull/1126) merged `936f538fa1c0a3c1db3d11f9ce92e5fc16cbf50f` tree `8a810a6b0e0168cf6462cbcbdebcb7b98b7182c1`，[批次回执](https://github.com/huliye24/emergenzix/issues/683#issuecomment-8122946090) KTB test/vet/build reported pass（批次 50 tasks）；simple/log/invalid prices/misaligned/random tests。 | 静态：horizon=0 可得到同一 bar 的 valid zero，负 horizon 可能回查历史；sorted copy 不拒绝重复（timeIndex 后值覆盖），极端有限正价的 ratio 可能溢出或下溢而仍 Valid=true；具体未运行反例：两时点 X=1、Y=2，h=0 搜索 X 自身输出 valid 0；logReturn 下 X=最小正 subnormal、Y=MaxFloat64 则 Y/X 溢出，但 Valid 仍由代码设为 true。缺实际 label available_at。须把它限制为数学/历史 helper，不能证明标签已成熟或真实可用，无效则 HOLD。 |
| #686 [matched cohort](../platform/core/historical/khs_ex_matched_cohort.go)、[test](../platform/core/historical/khs_ex_matched_cohort_test.go)；`KHSEX08BuildCohort` | `b30c3234dd9604ee20aee76fd7c47da4001ffe2b` / `cf346263f21cf6c28acda5ee93e7ca73e66bb1ad`，同 [PR #1126](https://github.com/huliye24/emergenzix/pull/1126) 历史合并 tree，[批次回执](https://github.com/huliye24/emergenzix/issues/686#issuecomment-8122943910)，Tests MissingAssetTimeInOneArm、EmptyIntersection、ZeroEligibleSeparateFromUnknown、SchemaMismatchRejected、DuplicateAndConflictRejected、BoundsRejected、ShuffledDeterministicOutput。 | 交集具原因/denominator；当前 grid 对 WindowEnd 使用 ts.After，恰等 end 可能纳入（未运行边界：冻结 [Jan 1, Jan 2)，grid=Jan 2，ts.After(end)=false）。人工边界必须先按 #1471 半开窗口严格核对；单个 availability 及 flags 不能证明逐决策特征/结果时点、真实来源完整性。 |
| #684 [world manifest](../platform/core/strategy/kra_ex_world_manifest.go)、[test](../platform/core/strategy/kra_ex_world_manifest_test.go)；`NewWorldManifest`/`Hash` | `68800cbd141b53127e4055c0907eb7676fb28368` / `959b67be4c396647b441abe4ab8a7f54d8765da8`，[PR #873](https://github.com/huliye24/emergenzix/pull/873), tree `e7aa88632852bc99e1a35707e441d2d5bc9a0814`，[KTB 回执](https://github.com/huliye24/emergenzix/issues/684#issuecomment-8090258605)，HashDeterministic、HashChangeOnCost、ValidateMissing。 | 字符串非空检查不是语义/sha/UTC 校验，公开字段可变且 Hash 不调用 Validate；需要冻结 canonical manifest、可信输入引用并核对等风险/等资本，不利用任意非空字符串或哈希格式当真实世界。 |
| #207 [seed census](../platform/core/historical/research_seed_variant_census.go)、[test](../platform/core/historical/research_seed_variant_census_test.go)；`SeedVariantCensus` | `e30030f32d3ec0b176172654b88b18ec8e075b80` / `b905654494388d33eefa2a7a1b90c37be54beb9e`，[PR #285](https://github.com/huliye24/emergenzix/pull/285) merged tree `9a348638dc72f42f8abf967ff9e93a3f20e4aae5`，记录集成 archive `23fff6fd605494b8f43dcb3c724416e492a25905c536d5d9cb47f93c3ee22695`、12包 test/vet pass；旧 [worker 回执](https://github.com/huliye24/emergenzix/issues/207#issuecomment-8038664543) 是未知 wrapper，不代替独立 KTB。TestSeedVariantCensus。 | 仅冻结 seed×variant 的 census，Evidence 非空不等于权威源，CompletePairs 不等于统计独立或市场胜率。不能以 census 成功替代每个 KRA arm×seed×fixture 的实际 outcome 核对。 |
| #692 [paired experiment gate](../platform/core/strategy/kra_ex_paired_experiment_gate.go)、[test](../platform/core/strategy/kra_ex_paired_experiment_gate_test.go)；`KRAEX07EvaluateGate` | `af94b351645a5258af8ce6980090daa3ae9e3df0` / `aa3d879b639cb6df16fdef55c5f6e17feb9b1c99`，同 [PR #1126](https://github.com/huliye24/emergenzix/pull/1126) 合并树，[批次回执](https://github.com/huliye24/emergenzix/issues/692#issuecomment-8122936606)，Tests ComparableHappyPath、WrongWorld、MismatchedBinding、EarlyStop、FailedArmKept、MissingSeedHold、DuplicatesAndBounds、ExactReplayAndImmutability。 | 静态：receipt AvailableAtUTC 仅检查非零 UTC，未要求 ≥ observed-through，未绑定独立 evaluation cutoff；完整 receipt 可能宣称早于结束已可用（ObservedThroughUTC=WindowEnd 但 AvailableAtUTC=WindowStart 且早于 WindowEnd）；OutcomeDigest/CompletenessEvidenceID 是 caller IDs，不是权威读取/哈希验证。必须先外层核验实际成熟时间、来源与完整性，COMPARABLE 不足以判为已验证真实结果。 |
| #154 [Holm](../platform/core/historical/research_holm_adjustment.go)、[test](../platform/core/historical/research_holm_adjustment_test.go)；`T900x154HolmAdjustRecords` | `55a08643d88aa144542b9b601d36018de0399318` / `048a6a730fb26558268657258a1a6e4d67436ed4`，[PR #1218](https://github.com/huliye24/emergenzix/pull/1218) merged `89a50f5c228eb45503c9e83a1687930acd721d05` tree `85d1dadbacaab8639538d20b10a3a95d66507184`，[独立复验回执](https://github.com/huliye24/emergenzix/issues/154#issuecomment-8149281204) 指7专项+全量 test/vet/build 通过，空白 ID/原始重复记录修复。 | 只对 caller 给来的完整族调整，原始 p 的有效性、真实相关结构、族冻结与未删失败成员仍独立。 |
| #1474 [SN10 replay](../platform/core/historical/sn10_sturdy_replay.go)、[test](../platform/core/historical/sn10_sturdy_replay_test.go) | `cd6c092606b1ba658e11a33b395b0013d26825d6` / `c50054456de612dbcd7cd7e7974e54b24b5c261a`。[PR #1526](https://github.com/huliye24/emergenzix/pull/1526) merged `735eca68076425b2d62a21f301e97207ad73b267`, exact cumulative tree `5a36e6f9861d81485f032df715b25eec815a251d`, 2026-12-29 07:34:05Z independent CPU KTB 12包 test/vet/build 0/0/0、archive `49a121281223bf0dcf65f4911a9b1a91f853c740d34d1f24eab78afc4a4eaa13`；Tests DriftTurnoverCash、CostReversesGrossAdvantage、NonrepresentablePositiveFrictionOrDrift、ModeledCostDrawdown、RebalanceUsesAvailableMarksOnly。 | 已验收的合成工程反例；V2 logical key 是 caller 绑定，费用模型是明确合成简化，不等于真实盘口/成交、perpetual funding/risk/模型有效性；真实 #1138 数据与成本门仍 HOLD。 |

## 6. 审计结论与最小后续范围

本快照未发现同名文件或等价开放 PR。现有 #1465 文档已详细给出问题准入和复用映射；本文件补上 #121 的冻结输入/阈值判定、同世界矩阵与样本外隔离、完整失败族的独立证据检查以及真实 HOLD；**不另建评价器**。

本轮结论：**工程层接口存在、部分合成契约有严格独立历史 KTB，但真正配对未见市场研究＝HOLD/WAIT。** [#83 回执](https://github.com/huliye24/emergenzix/issues/83#issuecomment-8175647544) 明示真实 E0 未完成；[#1138 的源观测回执](https://github.com/huliye24/emergenzix/issues/1138#issuecomment-8153981138) 是失败源获取/完整性证据，不是新增市场样本。即使 VI02 新增离线集成接口，它不是此处真实样本链路或全部原语缺口的证明。没有真实授权完整市场世界、PIT、冻结有效成本、成熟评价结果与独立复验，不将现有合成 fixture 或已合并 issue 解释为投资价值。

最小后续仅在原卡或已有整合卡独立授权范围内：若主管确认静态反例，分别复核 #121 的非空身份/共同冻结预注册时点、配对样本数、阈值/risk 与独立证据绑定；#681 的实际 label purge/embargo/sealed overlap；#683 的 horizon/唯一时间/有限 label/available-at；#686 半开 window；#684 的不可变世界身份与验证；#692 的 observed-through/available/review cutoff 和实际独立 completeness 绑定。先证明现有 #1471、KHS typed PIT、E0、原始审计节点能否在外围强制这些门，不能则经原范围批准做最小修复及反例，而非复制通用框架；不自动重开、建卡、扩大代码白名单。实际 KHS/KRA/Paper 整合继续由 [#953](https://github.com/huliye24/emergenzix/issues/953)、VI03/VI04 的既有范围与独立真实 E0 决定。[#1468](https://github.com/huliye24/emergenzix/issues/1468) 负面知识继承与 [#1469](https://github.com/huliye24/emergenzix/issues/1469) 真实闭环仍各自验收，不因本文交付而宣称启动或完成。

只有在冻结预注册、真实输入许可/时点、共同世界/配对分母、风险/费用与完整性、可复算实际结果和独立 KTB 全部通过后，才允许在既有 #121 合同的限定意义内判定候选研究结果；任何未决结果保存明确原因及下一步 WAIT。保持现有调度/权限/真实数据/风险/实盘门不变。

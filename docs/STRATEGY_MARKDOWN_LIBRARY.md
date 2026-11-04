# 策略 Markdown 永久说明书

## 原则

策略会从几条人工规则成长为包含成千上万参数、特征、模型、状态路由和风险约束的软件资产。人不一定能逐行理解未来模型，但系统必须永久保存其精确定义、来源、实验和失败历史。

因此 Emergenzix 对每个唯一的 `strategy_id + version` 生成一份中文 Markdown 说明书：

- 原始 JSON 是机器事实源；
- Markdown 是可阅读、可搜索、可同步的镜像；
- 多个目录或组合清单描述同一版本时，聚合进同一文件；
- Markdown 保存完整 JSON，不因人工摘要而丢失参数；
- 策略发生实质变化时创建新版本，不能覆盖旧版本；
- 文档和模型输出都不能授予订单权限。

每份说明书还必须包含 [EAMI 策略认知与响应基因 v1](EAMI_STRATEGY_COGNITIVE_GENES_V1.md)，明确策略属于状态响应、路径跟随还是试仓—确认混合型，以及试仓、确认、加仓、冲突和退出规则。

## 当前覆盖

生成器扫描：

- `research/strategies/*.json`；
- `research/strategy_catalog/*.json` 中的 `strategies`；
- 可组合目录中的完整 `compositions`。

当前归并为 50 个唯一策略版本，输出到 `research/strategy_markdown/`。其中包括可组合目录中保留的 NEMT v4.7 提案版本。`manifest.json` 保存每份 Markdown 的 SHA-256，可用于本地与云端逐文件核验。

原子组件不是完整策略，继续由可组合组件注册表管理；当原子形成完整组合后，它会进入对应策略的 Markdown。

## 生成命令

```bash
PYTHONPATH=backend python -m emergenzix_api.strategy_markdown_export \
  --repository-root . \
  --output-dir research/strategy_markdown
```

输出是确定性的：来源 JSON 在计算指纹前先规范化，因此 Windows/Linux 换行差异不会改变文档；事实源没有变化时，重复生成得到相同文件和清单哈希。生成文件不应手工修改；应修改对应的版本化事实源，再重新生成。

## 云端同步约束

云端保存同一批 Markdown 与 `manifest.json`，建议目录：

`/var/lib/emergenzix/research-memory/strategy_markdown`

同步后必须比较本地和云端清单 SHA-256，并抽查文件数量。云端副本是研究资产镜像，不是策略部署，也不会触发训练、PAPER 或真实交易。

## 2026-11-04 云端镜像验证

- AWS 宁夏 CPU `moodify-cpu`：50 份 Markdown；
- AWS GPU `moodify-gpu`：50 份 Markdown；
- 两端均使用内容指纹快照目录和 `strategy_markdown` 当前指针；
- 每次同步保留旧快照，不覆盖历史资产。
- 本地、CPU 与 GPU 的 `manifest.json` SHA-256 均为 `221ba0fccee947d46c48830280ec3622d8f80b4298c7034cb8a4a3993721fda3`。

# KIL Data Source Registry

The registry documents every upstream market data feed that is ingested into the KIL system.  It is maintained by the ingestion team and serves as the single source of truth for data source configuration and metadata.

## 1 Registry schema

| Column | Type | Description |
|---|---|---|
| `source_id` | `UUID` | Unique identifier for the feed. |
| `name` | `text` | Human‑readable name (e.g., *CCXT-Binance-Spot*). |
| `type` | `text` | Feed category: *trade*, *order_book*, *funding_rate*, *position*, *order_book_snapshot*. |
| `endpoint` | `text` | Base URL or socket address. |
| `source_timezone` | `text` | IANA timezone the source reports events in. |
| `ping_interval` | `integer` | Seconds between health‑check pings. |
| `auth_method` | `text` | e.g., *api_key*, *none*. |
| `auth_key_name` | `text` | Header or query parameter name for the key. |
| `fields` | `text[]` | List of payload fields that this source emits. |
| `enabled` | `boolean` | Toggle ingestion. |
| `contract_version` | `text` | Current contract schema version. |

## 2 Example entries

```yaml
- source_id: 3590c0f1-4e2b-4d23-8c9a-3fdff279a5f1
  name: CCXT-Binance-Spot
  type: trade
  endpoint: wss://stream.binance.com:9443/ws/btcusdt@trade
  source_timezone: UTC
  ping_interval: 30
  auth_method: none
  auth_key_name: null
  fields:
    - trade_id
    - symbol
    - price
    - size
    - side
    - event_time
  enabled: true
  contract_version: 1.0

- source_id: d5c9e8ed-2e2e-4e4a-bf2d-6c6e2b8d40c2
  name: CCXT-Binance-Margin
  type: funding_rate
  endpoint: wss://stream.binance.com:9443/ws/btcusdt@forceorder
  source_timezone: UTC
  ping_interval: 60
  auth_method: api_key
  auth_key_name: X-MBX-APIKEY
  fields:
    - symbol
    - interval_start
    - interval_end
    - rate
  enabled: true
  contract_version: 1.0
```

## 3 Governance

* Any change to the registry requires a **status‑change** ticket and approval in KIL‑OPS.
* Deprecated sources must be flagged `enabled: false` and removed from live ingestion.
* The registry is exported to the RDAP ingestion pipeline as a YAML/JSON file for strict validation.

---

*Periodic review ensures alignment with the contract and RDAP schema.*

---

## 数据源注册表与优先级 (OP06)

本文件维护所有已接入、计划接入及不可使用的数据源信息，供每日采集任务及历史补数任务统一引用。

### 1. 数据源字段定义
- **名称**：数据源公开标识。
- **官方文档**：链接到官方接口或数据说明。
- **数据类型**：行情（price/volume/quote）、行情衍生、新闻、社会经济等。
- **市场/标的覆盖**：币种、股票符号、合约标识等。
- **可用时间范围**：从何时开始可用（UTC时间戳）。
- **更新频率**：推送/查询频率（秒/分钟/小时）。
- **延迟特征**：平均网络延迟、最大延迟窗口。
- **访问限制**：IP 白名单、API key 类型、计费策略。
- **许可/再分发边界**：是否为 OGL/Open Data/受限/商业许可。
- **采集责任节点**：负责拉取/推送的节点或服务。
- **最后成功时间**：最近一次成功拉取的 UTC 时间戳。
- **健康状态**：`healthy` / `warning` / `error` / `unknown`。
- **许可核查状态**：`valid` / `unknown`

### 2. 数据源状态划分
| 状态 | 说明 |
| --- | --- |
| implemented | 已完成集成，可直接用于生产/实验。
| planned | 已在规划中，待后续集成。
| unavailable | 已知不可用，暂不采用。

### 3. 数据源清单

### 3.1 已实现（implemented）
| 名称 | 官方文档 | 数据类型 | 市场/标的覆盖 | 可用时间 | 频率 | 延迟 | 限制 | 许可边界 | 采集节点 | 最后成功 | 健康 | 许可核查 |
|-----|----------|-----------|---------------|-----------|------|------|-----|-------------|-----------|-----------|------|-----------|
| Binance | https://binance-docs.github.io/apidocs/spot/en/ | 行情 | BTC/USD, ETH/USD, 现货/永续 | 2017-12-17 | 1s | 200ms | API Key 计费 | 商业 | ingest-binance | 2026-12-27T10:15Z | healthy | valid |
| CoinGecko | https://www.coingecko.com/en/api | 行情 | 2000+币种 | 2019-01-01 | 60s | 100ms | 免费 | 开放 | ingest-coingecko | 2026-12-27T09:55Z | healthy | valid |
| Yahoo Finance | https://www.yahoofinance.com/ | 行情 | 全球股票、指数 | 2010-01-01 | 5m | 300ms | 免费 | 开放 | ingest-yahoo | 2026-12-27T08:20Z | healthy | valid |

### 3.2 计划接入（planned）
| 名称 | 官方文档 | 数据类型 | 市场/标的覆盖 | 预估启用时间 | 频率 | 许可边界 |
|-----|----------|-----------|---------------|-----------|------|-------------|
| Kraken | https://www.kraken.com/api | 行情 | BTC/USD, ETH/USD | 2027-01-15 | 1s | 商业 |
| Bitfinex | https://docs.bitfinex.com/ | 行情 | BTC/USD, ETH/USD | 2027-03-01 | 5s | 商业 |

### 3.3 难以确认（unavailable）
| 名称 | 官方文档 | 说明 |
|-----|----------|------|
| Takumi | https://takumi.com/api | 目标数据已下线，暂无可替代方案 |

### 4. 许可与再分发
- 所有已实现的数据源若许可状态为 **valid**，可在内部或公开数据集进行再分发，需遵守原始许可条款。
- 若许可状态为 **unknown**，请勿将该数据源的数据公开或用于商业分发，必须取得明确授权后才可使用。

### 5. 优先级定义
优先级基于以下四维度排序（权重可按业务调整）：
1. **研究价值**：对模型训练、策略校准、风控分析的贡献度。
2. **历史可获得性**：数据历史深度、可追溯性。
3. **更新稳定性**：频率与延迟一致性，缺失率低。
4. **成本与许可风险**：API 调用成本、许可条款的严格程度。

### 6. 状态及告警规则
| 状态 | 触发条件 | 告警 |
|------|-----------|------|
| warning | 连续 > 5 分钟无数据更新 | 发送 Slack/Email *Data Source: {name} 失效*
| error   | 数据质量检测失败（缺失率 > 10%）| 发送 Slack/Email *Data Source: {name} 数据质量异常*
| unknown | 访问接口返回 5xx/网络不可达 | 发送 Slack/Email *Data Source: {name} 无法访问*

### 7. 源端变更约束
- 对于已实现的数据源，任何 API 变动（Authorization、字段名、返回结构）需先在 **dev** 环境验证后再投到 **stage**。
- 对 API Schema Drift，添加 **schema change registry**，并在发现 drift 时触发 **schema drift alert** 投到监控系统。
- 对限流、停服或异常返回，需在 **health check** 中收录，保证能快速恢复。

---

> **更新记录**
- `2026-12-27`: 初始填充 BinAnance, CoinGecko, Yahoo Finance。

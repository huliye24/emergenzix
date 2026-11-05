# 4 小时多空对决实时报告

## 当前实现

`emergenzix_api.market_duel_report` 从 Binance USD-M 公共 REST 接口读取：

- 已完成的 BTCUSDT 4h K 线；
- 1000 档可见买卖盘；
- 最近 1000 条聚合成交及主动方向；
- 当前与前一 4h 未平仓量；
- 资金费率；
- 全市场账户、头部账户、头部持仓多空比；
- 4h 主动买卖比例。

报告同时给出 K 线结构支撑/阻力和可见盘口墙。多空比分是固定权重的证据指数，不是上涨或下跌概率，也不是交易信号。

## 运行

```bash
cd backend
python -m emergenzix_api.market_duel_report \
  --symbol BTCUSDT \
  --output-dir /var/lib/emergenzix/reports/market-duel
```

每次运行写入一份带 UTC 时间的 JSON 与 Markdown。JSON 保存输入快照和报告指纹；输出不可用于授权 PAPER、TESTNET 或 LIVE 订单。

## 边界

- 挂单可以撤销，单个深度快照不能证明持续支撑或阻力。
- OI 增加不能单独识别新开仓方向。
- 多空账户比描述拥挤，不预测下一根 K 线。
- 当前版本没有订单权限，也不读取账户或私有 API。

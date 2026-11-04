# EAMI 虚拟市场数据库

## 目的

虚拟 K 线是长期研究资产。一个市场一旦生成并通过内容哈希验证，就可以被不同策略、不同模型代际反复使用，不应因为一次实验结束而丢弃。

数据库使用 SQLite 保存：

- 不可变批次及源文件 SHA-256；
- 每局虚拟市场的完整 K 线、场景、随机种子和内容 SHA-256；
- 批次与市场的固定顺序关系；
- 每次随机抽样使用的种子、场景过滤条件和市场哈希清单。

数据库表具有禁止更新和删除的触发器。增加新市场应创建新批次，不覆盖旧批次。

## 导入已有市场

```bash
PYTHONPATH=backend python ops/synthetic_benchmark_cli.py \
  --database runtime/synthetic-benchmarks.sqlite3 import \
  --source episodes.jsonl.gz \
  --batch-id synthetic-btc-4h-s1-2000
```

导入会逐局重新计算 canonical SHA-256。任意 K 线被修改、批次 ID 指向不同内容、批次内部重复市场，都会拒绝整个事务。

## 查看库存

```bash
PYTHONPATH=backend python ops/synthetic_benchmark_cli.py \
  --database runtime/synthetic-benchmarks.sqlite3 stats
```

## 随机调取

```bash
PYTHONPATH=backend python ops/synthetic_benchmark_cli.py \
  --database runtime/synthetic-benchmarks.sqlite3 sample \
  --count 100 \
  --random-seed 20261104 \
  --output runtime/samples/experiment-001.jsonl.gz
```

可以重复传入 `--profile CRASH`、`--profile RANGE` 等条件，只从指定场景抽样。相同数据库、条件、数量和随机种子会返回相同顺序的市场，并得到相同 `sample_sha256`。

每次抽样自动进入 `synthetic_samples` 不可变账本。输出旁边同时生成 manifest，实验记录应保存其 `sample_sha256`，而不是只写“随机抽取 100 局”。

## 当前云端资产

- 数据库：`/var/lib/emergenzix/synthetic-v1/benchmark-library.sqlite3`
- 首批资产：`synthetic-btc-4h-s1-2000`
- 唯一市场：2000 局
- 周期：BTCUSDT 4h
- 源文件 SHA-256：`1dd6b37c47c3b1814fd97fefaa82d5f0ce899c46497814c2a36080503906e30f`

这套数据库只保存研究市场，不包含交易所凭证，也不授予 PAPER、TESTNET 或 LIVE 下单权限。

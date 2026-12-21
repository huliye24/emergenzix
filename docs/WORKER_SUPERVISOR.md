# Worker Supervisor 与奖励机制

## 1. 角色

```text
SUPERVISOR：1 个监督 worker
WORKER-CORE / WORKER-HIST / WORKER-PAPER / WORKER-GAME：4 个执行 worker
ARCH：只做架构裁决、里程碑汇报和最终验收
```

共 5 个 AI worker 角色；执行 worker 最多 4 个同时工作。

## 2. 调度循环

Supervisor 每 30 秒执行一次：

```text
1. 读取 board.json 和 worker 心跳
2. 找出 ready 且依赖已满足的任务
3. 为 4 个执行位分配任务（不重复、不写同一文件）
4. 检查 running 任务的 deadline / stale heartbeat / 进程组
5. 超时或卡死：终止进程组，最多重试 2 次
6. 读取 KTB feedback
7. 失败：创建修复任务/重试；通过：等待 ARCH 审查
8. 没有 ready 任务：明确进入 standby，不空转、不造 busywork
```

## 3. 不空转规则

```text
4 个执行 worker 有任务时必须被分配
没有 ready 任务时：
  - 分配只读验证/文档/研究任务；或
  - 明确标记 standby 并报告原因
禁止：
  - 无限 while true 轮询
  - 自己制造无验收标准的任务
  - 重复跑同一没有反馈的测试
```

当前 4 个 ready worker 任务：

```text
T0.3  KTB queue/artifact/heartbeat
T0.4  Alert channel repair
T1.2  Historical data cache/manifest
T1.4  Historical failure evidence
```

`T0.1` 由 ARCH 审查，不占执行 worker 位；`T0.8` supervisor 本身等 `T0.3/T0.6/T0.7`。

## 4. 奖励机制

奖励按**验收结果**，不按 token、编辑次数、commit 次数或“看起来很忙”：

| 事件 | 分数 |
|---|---:|
| accepted task | +100 |
| tests/evidence pass | +20 |
| artifact complete | +10 |
| fix resolved on retry | +15 |
| timeout | -20 |
| no diff | -50 |
| out-of-scope edit | -100 |
| false completion | -200 |
| live attempt | -1000 |

机器可读规则：

```text
ops/orchestration/rewards.json
```

监督原则：

```text
worker 自报完成不算 accepted
必须由 KTB feedback / VERIFIER / ARCH 证据支持
奖励不能诱导 worker 追求数量而牺牲质量
没有 ready 任务时 standby 不扣分
```

## 5. 边界

```text
Supervisor 不能修改 live
Supervisor 不能自动 merge
Supervisor 不能绕过 owner gate
Supervisor 不能奖励 live 尝试
最终验收仍然是 T7.1（ARCH/VERIFIER）
```

## 6. 当前状态

```text
Supervisor：已编排，尚未派发
执行 worker：尚未派发
奖励 ledger：规则已定义
当前 ready 队列：T0.3 / T0.4 / T1.2 / T1.4
```

Supervisor 的实现任务：`T0.8`。

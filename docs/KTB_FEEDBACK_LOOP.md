# Code → KTB → Feedback → Fix 循环

本流程把“开发节点写完代码”连接到“KTB 运行测试并反馈”，避免代码只在开发节点自测或人工手工搬运。

## 1. 边界

```text
开发/构建节点：kairos-r1（新 A10）
执行测试节点：kairos-testbed-01
实盘节点：moodify-cpu（禁止参与本循环）
```

```text
KTB 不接收 live API key
KTB 不运行 live 服务
KTB 不下真实订单
KTB 不能直接修改 live 状态
```

## 2. 标准流程

```text
1. Worker 在独立 worktree 完成代码，不 merge
2. ARCH/worker 记录 commit SHA 和 task_id
3. 只打包 commit 对应的代码、specs、必要测试文件；排除 .env/secret/key
4. 同步到 KTB
5. KTB 按任务卡运行测试：go test / go test -race / go vet / TLC / historical replay
6. 写出 feedback JSON + 日志 + artifact 路径
7. 把 feedback 送回开发节点（经本地中转或受控内网通道）
8. ARCH/worker 读取 feedback：
     通过 → 记录 accepted，等待 ARCH review/merge
     失败 → 生成修复任务（带失败测试/日志/commit），最多 2 轮
9. 进入下一轮，不自动 merge，不触碰 live
```

## 3. 当前网络约束

KTB 的安全组只允许账户所有者公网 IP 访问；实盘 CPU 和新 A10 不能直接公网 SSH KTB。因此当前推荐：

```text
本地 Windows（或受控编排机）作为传输中转
  → 从开发节点取 commit/bundle/归档
  → scp 到 KTB
  → 在 KTB 执行
  → 从 KTB 拉回 feedback/artifacts
```

不要为了省事：

```text
不要把 KTB 安全组开放为 0.0.0.0/0
不要通过实盘 CPU 中转测试代码
不要在 KTB 放置 live key
```

## 4. 同步内容

必须记录：

```text
task_id
commit_sha
repo/worktree
files/hashes
data manifest/hash
test command(s)
start/end time
exit code
stdout/stderr artifact
failure summary
```

禁止打包：

```text
.env
*.key
*.pem
secrets/
live API keys
node_modules/
large unneeded assets
```

## 5. 测试任务示例

```text
Go：
  go test -count=1 ./...
  go test -race -count=1 ./...
  go vet ./...

形式化：
  tlc -config RiskKernel.cfg RiskKernel.tla

历史：
  /home/ubuntu/.venvs/emx/bin/python \
    /data/kairos-testbed/work/time_jobs/run_state64_offline.py
```

## 6. 反馈格式

建议每次反馈写入：

```text
/data/kairos-testbed/reports/feedback/<task_id>/<run_id>.json
```

最小 JSON：

```json
{
  "task_id": "T0.3",
  "commit_sha": "...",
  "run_id": "...",
  "status": "passed",
  "commands": [
    {"cmd": "go test -count=1 ./...", "exit_code": 0}
  ],
  "failed_tests": [],
  "artifacts": ["/data/kairos-testbed/logs/..."],
  "next_action": "review"
}
```

失败时 `next_action` 为 `fix`，并附上失败测试、日志路径和建议修复范围。

## 7. 迭代上限

```text
每任务最多 2 次修复迭代
每次修复必须针对反馈中的具体失败
不允许因为测试失败而放宽验收或风险限制
超过 2 次升级给 ARCH
没有正 OOS 优势 → 保持 entry_states 为空
```

## 8. 与任务板的关系

- `T0.6`：同步、测试、反馈产物
- `T0.7`：反馈读取、修复任务生成、有上限的迭代
- 测试通过不等于可 merge；最终仍由 ARCH 审查。

## 9. GPT-OSS 自主测试与项目管理

日常测试由 GPT-OSS worker 发起，KTB runner 执行，ARCH 不参与每次运行：

```text
GPT-OSS 写代码
  → 提交 commit / job
  → KTB 运行测试
  → 生成结构化反馈
  → GPT-OSS 读取失败
  → GPT-OSS 生成修复
  → 最多 2 轮
```

ARCH 只做：

```text
用户询问进展时给出里程碑/阻塞状态
最终 T7.1 统一验收
处理需要架构裁决的升级
```

最终验收必须单独执行一次，不能只看中间 worker 的自报：

```text
T7.1 v1 unified final acceptance
```

Live 永远不在本循环的自动执行范围内。

## 10. 最终验收规则

v1.0 完成时由 ARCH/VERIFIER 统一执行一次：

```text
go test -count=1 ./...
go test -race -count=1 ./...
go vet ./...
TLC RiskKernel
离线 State64 回放
Paper 7-day forward 报告检查
Game Simulator seeded run
KTB scheduler / artifact / alert 检查
```

所有通过后才允许宣布 v1.0 完成。`T7.1` 通过不等于 live 授权；live 仍需单独的 owner gate。

# KIL Archive Retention Policy

## 目  标
- 规定原始数据、规范化数据、特征数据、实验记录、黄金数据集、论文记录与模型工件的**保留期限**、**分层存储**与**恢复**流程。
- 兼顾业务需求、合规性（法律、许可）、风险控制与成本优化。

## 1. 资产分类
| 资产类型 | 说明 | 典型保留期限 | S3 存储层 | 本地盘位 | 备注 |
|---|---|---|---|---|---|
| Raw Data | 原始采集数据，未加工 | 5 年 | S3 Standard | - | 需要保持原始校验值 |
| Processed Data | 经过清洗、补齐后的数据集 | 3 年 | S3 Intelligent *Archive* | - | 可异地压缩存档 |
| Feature Data | 特征工程产物，模型输入 | 2 年 | S3 Intelligent *Archive* | - | 对每个特征表保留校验表 |
| Experiment Record | 传统计实验日志、配置 | 5 年 | S3 Intelligent *Archive* | - | 关联实验 ID |
| Golden Dataset | 经过验证的最终数据集 | 永久 | S3 Glacier Deep Archive | - | 只存校验与 manifest |
| Paper Record | 论文发布内容与数据 | 2 年 | S3 Intelligent *Archive* | - | 需保留论文 PDF |
| Model Artifact | 训练得到的模型文件、参数 | 永久 | S3 Glacier Deep Archive | - | 保存权重文件、超参、hash |

## 2. 归档与分层
- **在线存储**：S3 Standard（实时访问）
- **低频归档**：S3 Intelligent‑Tiering / S3 Standard‑IA （7‑90 天访问）
- **长期归档**：S3 Glacier / Glacier Deep Archive（≥90 天）
- **光盘归档**：离线 DVD/BD‑R，适用于大型实验对策。存放位置与 S3 资产完全分离。

## 3. 加密与密钥管理
- 所有 S3 对象使用 **S3 Server‑Side Encryption**（SSE‑S3 或 SSE‑KMS）。
- 光盘归档使用 **AES‑256** 加密。加密密钥采用 **KMS**，并单独存放在安全隔离区（硬件安全模块）。
- 密钥不存入 GitHub；仅通过环境变量/密钥管理服务注入。

## 4. 异地复制
- 所有 S3 归档数据至少双份异地备份，使用 **AWS Cross‑Region Replication**。复制后每 30 天校验一次 SHA‑256。
- 光盘归档的两份（主/备）必须位于不同物理地点，且不能是同一车辆或姿态。

## 5. 校验与审核
- **每月**：一次完整校验，包括 S3 对象校验和光盘镜像校验。
- **每季度**：完整复盘、风险评估与合规审计。
- 结果记录在 `KIL_ARCHIVE_RETENTION_POLICY.md` 与 `KIL_RECOVERY_DRILL.md`。

## 6. 权限与安全
- 仅限归档管理员 + 归档审计员访问；使用 IAM Role + MFA。
- 所有访问日志开启 CloudTrail。

## 7. 例外与处置
- **即时删除**：因法律请求或合规违规导致的过期数据。
- **擦除**：通过 KMS API 批量删除密钥后，使用 **Glacier Vault Lock** 进行不可变删除。

---
**参考**: Issue #1094, 相关 ADR《数据保留》

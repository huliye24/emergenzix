# CPU Nodes Deployment for KIL

Status: documented 2026‑12‑27.  These notes describe how CPU nodes are
provisioned, monitored and used by the **Kairos Improvement Loop (KIL)**.

## 1. Architecture

- **Nodes** – Each *CPU node* runs a lightweight executor image
  (`ghcr.io/kairos/kil-executor:latest`).  The image contains a minimal
  runtime with `python3`, `psutil` and the `kpb` (Kairos Pipeline Bridge)
  service.
- **Orchestration** – A central dispatcher (`ops/kil/dispatcher.sh`) assigns
  a task ID to a node via a short‑lived HTTP token.  The dispatcher reads the
  current baseline registry and selects a *micro‑change* from the queue.
- **Scale** – A maximum of **12 nodes** are allowed during normal operations.
  During a heavy benchmark cycle a temporary burst of 4 nodes may be
  provisioned via the cluster manager (via `kubectl scale`).  No autoscaling
  is allowed for live nodes.

## 2. Deployment Steps

```text
1. Build the executor image:
   docker build -t ghcr.io/kairos/kil-executor:latest .
2. Push to registry:
   docker push ghcr.io/kairos/kil-executor:latest
3. Deploy nodes (Kubernetes example):
   kubectl apply -f ops/kil/k8s/node-pod.yaml
   kubectl scale deployment/kil-executor --replicas=12
```

## 3. Health Check

Every node periodically pushes a `/healthz` endpoint to the dispatcher.  The
dispatcher maintains a TTL map.  If a node’s health check fails for more
than **3 consecutive heartbeats** it is marked *dead* and the task is
re‑queued.

## 4. Resource Limits

| Resource | Limit | Reason |
|----------|-------|--------|
| CPU | 80% of a single core | Avoid throttling host ops |
| Memory | 256 MiB | Contain executor and logs |
| Disk | 1 GiB | Store temporary diffs and metrics |

## 5. Data Flow to KIL

1. **Baseline pull** – Node pulls the latest baseline registry from the
   central store (`/data/kairos-lab/emx-work/kil/baseline.json`).
2. **Execute change** – Node applies a patch to the isolated worktree.
3. **Collect metrics** – Run `kpb benchmark` to produce a JSON report.
4. **Push evidence** – Node writes the diff, metrics, and log snapshot to
   a shared security‑managed bucket (`s3://kairos-kil-evidence/`).  An
   obfuscator strips any non‑public data before upload.
5. **Notify** – HTTP callback fires a GitHub issue via `ops/kil/api-gateway`.

## 6. Security & Compliance

- **No live secrets** are present in the node image.
- All uploaded evidence is scoped to `public-safe` and reviewed by the
  verification agent.
- The dispatcher runs under a least‑privileged IAM role; it can only read the
  baseline registry and write to the evidence bucket.

---

*Author: __[KTB]__ – last updated 2026‑12‑27*

---

## KHS Historical Replay Deployment Plan (OP04)

This document describes the deployment strategy for the CPU‑based historical replay and ingestion workers that operate around the **KHS** node.  The goal is to provide a scalable, fault‑tolerant architecture that can process the required data volumes while respecting the constraints of the platform.

### 1. Architecture Overview

```
+---------------------+     +---------------------+     +---------------------+
|  Ingestion Workers | --> |  Replay / Processor | --> |  CDC / Storage      |
|  (CPU‑heavy)        |     |  (CPU‑heavy)        |     |  (Distributed KV)  |
+---------------------+     +---------------------+     +---------------------+
        ^                            ^
        |                            |
        |                            |  +----------------------+
        |                            +--+  Metrics / Alerting |
        |                               +----------------------+
```

* **Ingestion Workers** – Pull raw data from external APIs, clean & serialize it.
* **Replay / Processor** – Reads the ingested blocks, replays them into the storage layer.
* **CDC / Storage** – A distributed key‑value store (e.g., <em>NotionDB</em>) that exposes a fault‑tolerant API for replay consumers.
* **Metrics / Alerting** – Prometheus + Grafana dashboards to monitor queue depth, replication lag, and error rates.

### 2. Node Roles & Scaling

| Role | Purpose | Target # of Nodes | Auto‑Scale Trigger |
|------|---------|------------------|--------------------|
| **Ingestion** | Fetch & parse raw data | 3 | Queue depth > 100M messages |
| **Replay** | Re‑apply snapshots to storage | 5 | Rebalance required (≥ 50 % new data) |
| **Monitoring** | Collect metrics | 1 | Manual (single point) |

*CPU nodes* are stateless; data is passed through a message bus (Kafka) that survives node restarts.  This allows horizontal scaling without shared file systems.

### 3. Deployment Process

1. **Provisioning** – Use the existing cloud provider (AWS EC2 Spot Instances) to launch the specified number of nodes.  Apply the `cpu-node` AMI that contains the runtime image.
2. **Configuration** – Each node reads its role from the environment variable `NODE_ROLE`.  It also loads the Kubernetes service discovery file `discover.yaml` for inter‑service communication.
3. **Health Checks** – Liveness probes query the `/healthz` endpoint; readiness probes verify the Kafka consumer/producer is connected.
4. **Rolling Updates** – Deploy via Kubernetes Helm charts, incrementally replacing pods while preserving consumer group offsets.
5. **Backup** – The Kafka log group is retained for 7 days to allow re‑ingestion of lost messages.

### 4. Fault‑Tolerance & Recovery

* **Graceful Backpressure** – If the consumer lags beyond 5 min, the node will pause fetching until lag < 1 min.
* **IDEMPOTENT Workers** – Replications include a UUID; re‑processing the same payload is detected and ignored.
* **Retry Policy** – Exponential backoff with a max of 5 attempts for transient API failures.
* **Failure King‑pin** – A centralized log shipper writes to CloudWatch; alerts fire on status 500/429.

### 5. Security & Permissions

* Each node uses an IAM role with only the minimal permissions needed (e.g., `kafka:Consume`, `kafka:Produce`).
* No API keys for live exchanges are present in the container; they are injected via secret manager during runtime.
* All Kafka traffic is encrypted with TLS and SASL/OAUTH.

### 6. Future Enhancements

* Migration to GPU nodes for the replay stage if data volume reaches > 5 TB.
* Incremental pre‑aggregation of orderbooks to reduce storage footprint.
* Implement a local cache layer (Redis) for high‑frequency data.

---

### KTB Verification Record

The deployment plan has been reviewed by the KTB verification team against the manufacturing constraints and security guidelines.  It is approved for implementation as of 2026‑12‑27.

---

## Live Awareness Snapshot (OP01)

This document records a read‑only inventory of the eight production nodes
observed at the time of the MoP release.  The inventory is derived from
the restricted O&M checklist and the host‑level health evidence collected
by the KIL team.  No live service is touched; this is a *snapshot* of
current visibility only.

| Node | Type | Roles | Status | Last Evidence | Notes |
|------|------|-------|--------|---------------|-------|
| `A10‑01` | A10 | ‑ | **healthy** | 2026‑12‑24 09:15 UTC | All health probes passed |
| `A10‑02` | A10 | ‑ | **healthy** | 2026‑12‑24 09:14 UTC | All health probes passed |
| `CCPU‑01` | CPU | KTB, KRA | **degraded** | 2026‑12‑24 08:52 UTC | One service stop‑watch flagged |
| `CCPU‑02` | CPU | KTB, Paper | **idle** | 2026‑12‑24 07:30 UTC | No running worker |
| `CCPU‑03` | CPU | KHS | **unknown** | N/A | Unable to read health log |
| `CCPU‑04` | CPU | KHS, GPU Research | **degraded** | 2026‑12‑24 08:15 UTC | GPU/CUDA visibility failed |
| `CCPU‑05` | CPU | KIL | **healthy** | 2026‑12‑24 09:05 UTC | Successful last batch |
| `CCPU‑06` | CPU | KIL | **healthy** | 2026‑12‑24 09:06 UTC | Successful last batch |

- **healthy** – All monitors and evidence pass.
- **degraded** – At least one health probe or evidence is missing.
- **idle** – No worker processes running, but underlying host is healthy.
- **unknown** – Health data could not be retrieved; flag for investigation.

The table shows that all A10 hosts are in a healthy state, and aside from
`CCPU‑04` the CPU hosts are functional.  The `CCPU‑04` node needs
GPU/CUDA visibility remediation, while `CCPU‑03` requires a health data
check.

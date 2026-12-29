# T332.1 — A10 topology and scientific-compute readiness audit (#1509)

**Disposition: read-only inventory observed; scientific GPU readiness HOLD / NOT RUN.** This is a bounded hardware and software snapshot for the existing [T332 program #1508](https://github.com/huliye24/emergenzix/issues/1508), not a resource reservation, benchmark, CUDA execution, Chronos/Reho installation or new scheduler. Scope is the original single allowed document. Research baseline `agent/ksl-20261224`, commit `cbc4301415efbdd1fd34b3d6ecbbbb724ac23026`, tree `27ed5b5faf37986690ad89a9f0af744133aa6f4e`.

## 1. Evidence provenance and historical comparison

- **Historical, 2026-12-27:** [KIL-DAP A10 feasibility report](../../docs/KIL_DAP_A10_GPU_FEASIBILITY.md), snapshot blob `401dec2651277a168adf119e13b79736d1cbbe64`. That single-node probe observed one A10G, 23,028 MiB total / 19,835 MiB used, driver 580.196.07, GPT-OSS and Ray head active, reported GPT-OSS-20B/vLLM TP=2, missing system-Python torch/transformers/peft and 405G available in /data. It correctly concluded training/QLoRA feasibility HOLD; no training or CUDA benchmark. Preserve it unchanged. Historical TP=2 describes that service arrangement, not a current verified tensor-parallel run.
- **Current bounded observation:** 2026-12-29 **09:43:45–09:44:31 UTC** (17:43:45–17:44:31 UTC+8), an authorized supervisor used an existing Windows SSH session for three read-only probe groups on both nodes. Each group returned wrapper exit 0 on both A/B (six observed group completions). Evidence reference: supervisor's same-window read-only receipt; underlying host/identifier-rich receipt retained privately. No private endpoint, hostname, full GPU UUID, credential, environment contents or account information included here. The document author did not repeat probes; this is transcription of the observed receipt, not an independently executed test.
- **Identity:** two distinct observed hostnames and two distinct GPU UUIDs, consistent with the existing CLOUD_HOSTS inventory. In this shareable record label them A and B, retain only UUID suffixes. No address/hostname disclosed. Both are different cloud instances, each with **one** A10G, not two cards on one server or one unified memory pool.
- **Timing and sources:** every table below refers to this same short observation window; per-command precise timestamp/exit not supplied for each individual command. Record group exits only. In particular a service-status check reporting inactive is not a proof that code returns process exit 0 individually. The reported private receipts are observations, not authenticated reservation/service health or cross-node throughput receipts.

### 2. GPU hardware, occupancy and driver snapshot

Source: `date -u`, `hostname`, read-only `nvidia-smi` GPU query (name/count/UUID/total, used and free memory/utilization, driver, compute capability), status header, compute-application query. Node identification and comparison are from the same window above.

| Field | A | B |
|---|---:|---:|
| GPU model / count | NVIDIA A10G / 1 | NVIDIA A10G / 1 |
| GPU UUID (redacted suffix) | …53ccdabd | …3db3de93 |
| Total reported VRAM | 23,028 MiB | 23,028 MiB |
| Used at query | 0 MiB | 0 MiB |
| Free reported separately | 22,588 MiB | 22,590 MiB |
| GPU utilization at query | 4% | 0% |
| NVIDIA driver | 580.196.07 | 595.112.07 |
| Compute capability | 8.6 | 8.6 |
| Driver-supported CUDA version (status header) | 13.0 | 13.2 |
| Compute-application query | Empty | Empty |
| CUDA executable smoke test | NOT RUN | NOT RUN |
| CUDA toolkit and loaded runtime version | UNKNOWN | UNKNOWN |

These are the separate query fields exactly as reported, not a claim that total minus used equals available usable allocation. An empty compute-app listing and near-zero utilization at one instant do not exclude graphics/driver reservation, concurrent or impending work; they do not guarantee available resources later. The driver CUDA value is a driver capability indication, not the installed CUDA toolkit, loaded CUDA runtime, device availability through PyTorch, or a tested program. Two independent memory pools cannot be claimed as 48 GB unified VRAM. Device fragmentation, usable allocation under a particular framework and cross-node overhead are unmeasured.

### 3. Host and software environment

Source: `nproc`, `free`, `df`, `uname`, `os-release`, Python version and read-only package metadata via `importlib.metadata`; bounded checks of existing executable paths and version strings. These are current snapshot values, not contractual allocations.

| Field | A | B |
|---|---:|---:|
| Logical CPU count | 16 | 4 |
| RAM total / available | 63,587 / 59,846 MiB | 15,783 / 14,100 MiB |
| Root filesystem available | 83G | 61G |
| Data filesystem available | 395G | 61G (reported root/data) |
| Swap total / used | UNKNOWN (not supplied) | 32,767 / 7 MiB |
| OS | Ubuntu 24.04 | Ubuntu 24.04 |
| Kernel | 7.0.0-1021-aws | 7.0.0-1021-aws |
| System Python version | 3.12.3 | 3.12.3 |
| Docker executable/version | Not seen on checked PATH | 29.9.2 visible |
| nvcc executable | Not seen on checked PATH | Not seen on checked PATH |
| Containers/images and contents | Not enumerated | Not enumerated |

Filesystem available values are reported independently; do not sum filesystems as separate capacity without mount evidence. RAM availability is a snapshot, not a memory reservation; B's swap is not GPU or native RAM capacity. The bounded executable-path check is not evidence that Docker or the toolkit are absent from an entire machine.

**Exact inspected Python contexts:**

| Context | torch | numpy | scipy | transformers | Chronos (checked metadata name) | CuPy | Numba | ray |
|---|---|---|---|---|---|---|---|---|
| A system Python | Not found | Not found | Not found | Not found | Not found | Not found | Not found | UNKNOWN |
| B system Python | Not found | Not found | Not found | Not found | Not found | Not found | Not found | UNKNOWN |
| A existing lab virtual environment (path omitted) | 2.11.0+cu128 | 2.5.5 | 1.18.1 | Not found | Not found | Not found | Not found | Not found |
| B existing auxiliary virtual environment (path omitted) | Not found | Not found | Not found | Not found | Not found | Not found | Not found | Not found |

“Not found” means package metadata absent in that inspected interpreter environment, not that the package cannot exist anywhere else or in a container. A's torch build label `+cu128` is reported package metadata; no import, CUDA kernel or device allocation test was performed, and it is not a verified loaded runtime version. vLLM's current package/build, Python interpreter used by services, compatibility of torch with the driver, optional libraries/toolkits and all uninspected environments remain UNKNOWN. No package installation, upgrade, environment mutation, container start or contents scan occurred. The production inference environment remains untouched.

**Model artifacts:** a bounded read-only directory-name search, maximum depth three, limited to the known lab-model root on both nodes and two additional known model roots on B, found no matching name for Chronos/Reho. This establishes no discovered match in that bounded scope only; existing weights under other names, other locations, cache revisions, actual install/license/model artifact digests and running inference are UNKNOWN. No model download, load or file-content read was performed. Chronos-3 as a Reho candidate remains a research proposition, not an installed model.

### 4. Existing inference service and inter-node topology

Source: `systemctl is-active` for existing GPT-OSS/Ray services; `ip -brief link` for interface status. No service restart, stop, evict, reconfiguration, process inspection beyond compute-app query, or network probe was performed.

| Item | A | B |
|---|---|---|
| emx-gpt-oss | inactive | inactive |
| Ray head | active | inactive |
| Ray worker | inactive | active |
| Observed network interface | ens5 UP | ens5 UP |
| Docker bridge status | UNKNOWN (not supplied) | observed down |
| Current vLLM allocation / TP / worker resource assignments | UNKNOWN | UNKNOWN |
| Actual inter-node bandwidth, latency, transport capability | UNKNOWN / NOT MEASURED | UNKNOWN / NOT MEASURED |

The old report's active GPT-OSS and TP=2 arrangement must not be carried forward as today's allocation. Observed inactivity and the owner's research handoff are consistent with inference paused, but do not establish absence of all processes, a permanently released reservation or complete runtime health. Ray head/worker service status does not demonstrate cluster membership, CUDA scheduling, resource availability, or a usable multi-node collective. Interface status is not measured bandwidth, latency or even verified end-to-end connectivity between the nodes. No sustained or low-load network test was made in this audit. The card allows UNKNOWN where measurement is unavailable; future measurement requires a separately suitable authorized window and must not interfere with existing workloads.

## 5. Capacity disposition and original program gates

| Question | Answer as of the observation |
|---|---|
| Same host dual A10? | No: two distinct instances each one A10G, measured identifiers, not a shared 48 GB memory pool. |
| Potential candidate for independent GPU research? | Both look lightly occupied at the observed instant. A has materially greater observed CPU/RAM/disk headroom and a visible torch metadata environment, so **A is the first candidate for a small isolated feasibility test** if approved; this is not a selection of available resources or a reservation. B is another separate candidate if independently cleared; no demonstrated designated research GPU. |
| Which card / time window is allocated for a scientific job? | UNKNOWN. Snapshot 09:43:45–09:44:31 UTC is an observation interval, not an authorized research window. Current reservations and service priorities must be verified by the existing resource controller; no job launched. |
| Existing GPT-OSS occupation? | Historical occupied on A10 probe; current both inactive with empty compute-app queries. No current verified inference TP/worker GPU allocation or release decision. |
| CUDA/PyTorch actual execution and numerical parity? | NOT RUN. Driver capability and package metadata alone are insufficient. |
| JL_CUDA six-role completion/KTB alignment or real-model readiness? | HOLD; this receipt does not establish those gates. |
| CPU/GPU benchmark results, speedup, actual utilization over job, peak memory and cost? | NOT RUN; no measured throughput, memory peak, transfer overhead, numerical comparison or speedup. |

T332.2 [#1510](https://github.com/huliye24/emergenzix/issues/1510) is the existing benchmark task, not performed here. Its first future bounded test should reuse the existing CPU reference and identical synthetic input, frozen seed/code/data/environment identity, explicit numeric tolerance and per-arm denominator; compare actual CPU and one approved single-A10 execution with warmup, elapsed/end-to-end time, host↔device transfer and peak memory. Cross-node second-A10/dual-node arm only after actual link/coordination and resource approval; never pool VRAM by arithmetic. Preserve failures/UNKNOWN and independently check KTB. Pin isolated environment distinct from existing service environments, verify device and actual installed runtime before claiming readiness; use no real data/model training or external service. Thread scheduling, GPU reservation, dependencies and the authorized resource window remain separate gates. With no actual CUDA execution evidence, no scientific performance claim can be made.

**Audit deliverable:** only `research/quant_compute/TOPOLOGY_AUDIT.md`; this document records historical and current observations, source command families and wrapper group exits (three groups × two nodes = six exit-0 groups), exact code snapshot and explicit limitations. It does not contain raw host receipts or credentials. Draft commit/tree are external GitHub review identities, not fabricated inside the file. No new CPU/GPU proof or benchmark was executed by the document author; no command outside the supervisor's existing bounded read-only probe was performed, no main writes, no queue/label changes or scheduler changes. Independent document review, exact candidate KTB check if applicable, actual GPU window approval, environment/runtime, model weights and real evidence remain distinct. T332.1 can be reviewed as inventory only; scientific execution still HOLD.

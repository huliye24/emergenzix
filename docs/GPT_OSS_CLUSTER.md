# GPT-OSS Cluster — 2 A10 GPUs

Status: both GPU nodes jointly serve GPT-OSS-20B with vLLM TP=2 over Ray,
verified 2026-12-23.

## Topology

```text
kairos-r1 (new A10, 43.193.10.182, private 172.31.6.175)
  ray-head.service             active/enabled
  emx-gpt-oss.service          active/enabled  vLLM TP=2, Ray head, 127.0.0.1:8100
  emx-gpt-oss-proxy.service    active/enabled  Responses namespace filter

moodify-gpu (old A10, 43.192.236.139, private 172.31.6.54)
  ray-worker.service           active/enabled  Ray worker, 1 GPU
```

Ray resources:

```text
2/2 GPU active; 2 nodes; no pending nodes/failures
model: gpt-oss-20b
max_model_len: 32768
gpu-memory-utilization: 0.90
```

## Model-only cleanup

- A10 `emx-gpt-oss.service` serves only `/data/kairos-lab/models/gpt-oss-20b`.
- Old A10 `iron-brain-vllm.service` is inactive/disabled; DeepSeek R1 32B AWQ
  weights were removed. `/data/kairos-lab/models` now contains only GPT-OSS.
- Old A10 Web/API/Portainer containers were stopped (restart policy disabled);
  Docker build cache 17.83GB was pruned. Disk free went from 32G to 62G.
- `mihomo.service` and Ray/Ray worker remain for network/model operation.
- No GLM, Devstral, or other model service is active on either GPU node.

## Verification

```text
ray status: 2/2 GPU, no pending/failures
GET /v1/models on 127.0.0.1:8100 -> gpt-oss-20b
GPU A10G memory used ~19.4-19.8 GiB on each node
```

## Boundaries

- GPU nodes are model-only; Paper/history remain on `kairos-paper-01` and
  `kairos-history-01`.
- Do not reintroduce GLM/Devstral/old model services on the GPU nodes.
- No live keys/orders; GPT-OSS has no order authority.

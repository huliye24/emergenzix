# Cloud Hosts — 2 GPU + 6 CPU

Status: Elastic IPs refreshed 2026-12-23; SSH aliases updated locally.

## GPU nodes — GPT-OSS only

| Alias | Public EIP | Private IP | Role |
|---|---|---|---|
| `kairos-r1` | 43.193.10.182 | 172.31.6.175 | GPT-OSS-20B vLLM TP=2 head + proxy + Ray head |
| `moodify-gpu` | 43.192.236.139 | 172.31.6.54 | GPT-OSS-20B Ray worker (1 A10 GPU) |

## CPU nodes — computation/research

| Alias | Public EIP | Private IP | Role |
|---|---|---|---|
| `moodify-cpu` | 52.83.234.254 | 172.31.43.176 | Emergenzix live (do not run research) |
| `kairos-testbed-01` | 43.193.7.143 | 172.31.8.166 | KTB testbed |
| `kairos-arena-01` | 52.83.157.95 | 172.31.22.146 | KRA game simulator |
| `kairos-kil-01` | 68.79.15.191 | 172.31.18.236 | KIL improvement loop |
| `kairos-history-01` | 43.192.2.119 | 172.31.1.177 | KHS historical simulator |
| `kairos-paper-01` | 52.83.254.82 | 172.31.0.45 | Kairos Paper forward |

## Boundaries

- GPU nodes are model-only; no Paper/history/KTB/KRA compute and no live keys.
- Live CPU is only for Emergenzix live; no research.
- Paper is paper-only; no live keys/orders.
- KHS node is provisioned/data-ready; standalone `emx-history` worker is still
  pending T131.2+ and was not started.
- A10 Paper service is stopped and disabled after migration; do not run both.
- SSH aliases and key files live in the operator workstation `~/.ssh/config`;
  no keys are committed here.

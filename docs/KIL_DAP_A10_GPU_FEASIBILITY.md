# KIL-DAP v0 DA07: A10 Single-GPU GPT-OSS Professional Learning Feasibility

Status: HOLD / blocked, 2026-12-27. This report records the actual read-only
feasibility probe; no training, QLoRA, model modification or evaluation was
performed and no success is claimed.

## 1. Actual probe (A10 model node)

Command boundary: read-only `nvidia-smi`, system Python import checks, `df`,
and systemd status. No credentials or private data were read.

Observed:

```text
GPU0: NVIDIA A10G, 23028 MiB total, 19835 MiB used at probe time
driver: 580.196.07
system Python: torch ModuleNotFoundError, transformers ModuleNotFoundError,
               peft ModuleNotFoundError
/data: 492G total, 62G used, 405G available
emx-gpt-oss.service: active; ray-head.service: active
```

The existing GPT-OSS-20B vLLM service is running TP=2; the single A10G is
already heavily occupied by that service. The system Python lacks the
training stack (torch/transformers/peft).

## 2. Feasibility conclusion

- Hardware/CUDA-level single-GPU feasibility cannot be tested while the only
  GPU is occupied by the approved GPT-OSS service.
- QLoRA comparison requires an approved small compliant dataset, a separate
  training environment and explicit owner resource authorization. None of
  those were supplied for this task.
- Base/RAG/QLoRA evaluation is therefore **HOLD**, not passed and not failed as
  an experiment. The blocker is recorded in the issue rather than fabricated.
- No profitability or trading claim follows from any feasibility result.

## 3. Required next gate

Before a real experiment:

1. owner approval for GPU time and a frozen small compliant dataset;
2. training image/venv with pinned CUDA/PyTorch/transformers/PEFT versions;
3. separate isolated GPU allocation (not shared with the live GPT-OSS service);
4. frozen independent evaluation set and budget/time limits;
5. recorded peak VRAM, elapsed time, versions, failures and results.

## 4. Decision

DA07 remains blocked/HOLD until the above resources are explicitly authorized.
This document is a truthful readiness report, not a completed training study.

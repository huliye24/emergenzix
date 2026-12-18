# 7B Model Constraints (A10G memory / advisory-only)

## Observed server (2026-12-17)

- GPU: **NVIDIA A10G**, 23,028 MiB total, ~13,559 MiB used, ~9,032 MiB free.
- One vLLM process: Qwen2.5-7B-Instruct-AWQ, `max_model_len=8192`, `gpu_memory_utilization=0.60`.
- Do not start a second model or load a larger model. Run requests sequentially; no parallel batched calls.

## Role

The model is a **low-frequency advisory**, not a trader, not an order gateway, not a stop-loss authority.

- It may suggest `HOLD / REDUCE / EXIT / ADD / ENTER_LONG / ENTER_SHORT / HIGH_RISK`.
- It cannot set quantity, stop, leverage, margin or order type.
- It cannot bypass the risk engine, hard stops, TP/trailing rules.
- Deterministic rules execute; the model opinion is logged and may be used for analysis.
- Invalid JSON, timeout, empty output, or GPU error -> `HOLD` / no advisory; deterministic rules continue.
- If price has breached the hard stop, the risk engine exits regardless of a model `HOLD`/`ADD`.

## Client-side limits

| Limit | Value |
|---|---:|
| Prompt characters | ≤ 1,200 |
| Output tokens | 128 |
| Temperature | 0.1 |
| Context | compact state only; no history, no raw klines, no huge JSON |
| 4h calls/day | 24 (4 symbols × 6 bars), only when position or setup exists |
| 15m candidate calls/day/symbol | 3 |
| 15m per-bar calls | 0; never call on every 15m bar |
| Retries | 0 (fail closed to HOLD) |
| Concurrency | 1 request at a time |

## A10 memory discipline

- Keep one vLLM instance; do not spawn another model.
- Prefer `max_model_len` 4096 or less if the service can be restarted with no disruption; current server is 8192 and uses 0.60 memory utilization.
- Bound KV cache with short prompts/max_tokens; no conversation history; no long raw-history uploads.
- If free GPU memory is low or OOM occurs, disable model calls and let deterministic rules/risk engine run.
- Log model latency/prompt size/validity; no secrets/API keys in prompts.

## Guardrails implemented

`backend/emergenzix_api/model_guard.py`:

- `compact_state` + `build_prompt`: whitelists short fields and truncates;
- `can_call`: call budgets/no calls on flat no-setup bars;
- `validate_advisory`: strips model output, rejects entry/add without deterministic setup/permission,
  blocks high-risk adds, overrides model HOLD/ADD when stop is breached;
- `ask_guarded`: guarded call wrapper; never places orders;
- tests: `backend/tests/test_model_guard.py`.

The historical model checks already logged remain research records; all future model calls should use the guarded wrapper.

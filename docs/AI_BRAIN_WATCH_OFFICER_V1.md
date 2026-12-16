# GPU Brain + CPU Watch Officer — v1

Status: **GPU-hosted LLM is live; the watch officer runs every 5 minutes in
advisory mode (read-only, never places orders).** The rule-based monitor and
guarded trailing executor still run every 5 minutes on the CPU node.

## Architecture (as requested: GPU = brain, CPU = hands)

```text
GPU node (moodify-gpu, AWS, A10G 23GB, 172.31.6.54)
  vLLM 0.35  ->  Qwen2.5-7B-Instruct-AWQ  (port 8100, 0.60 GPU mem)
      ▲  HTTP (OpenAI-compatible /v1/chat/completions)
      │  SSH tunnel: CPU 127.0.0.1:18100 -> GPU 127.0.0.1:8100
CPU node (moodify-cpu, 52.83.234.254)
  every 5 min:  refresh account/klines -> ai_position_monitor -> ai_monitor_executor (guarded)
  every 5 min:  ai_watch_officer  (sends state + owner's daily note to GPU, parses JSON)
  every 15 min: trace collect -> S3 sync
  every 6 h:    iron-horizon events
```

### GPU side

- Model already on the box (downloaded from ModelScope earlier):
  `/home/ubuntu/models/qwen2.5-7b-instruct-awq` (5.2 GB AWQ).
  Also present: `Qwen3-8B-Q4_K_M.gguf`, `Qwen3.8-27B-Heretic-Q4_K_M.gguf`,
  llama.cpp binaries, not used for this service yet.
- `/home/ubuntu/llm-brain/.venv` — vLLM 0.35.0 + torch 2.14 (CUDA available).
- `iron-brain-vllm.service` (enabled): vLLM on `:8100`, `--max-model-len 8192`,
  `--gpu-memory-utilization 0.60` (≈13 GB of 23 GB; leaves room for the other
  GPU services on the shared box).
- GPU node was rebooted once to load the upgraded 595.112 NVIDIA driver after
  the library/kernel mismatch; services came back automatically.
- Port 8000 on the GPU box is already used by the existing Emergenzix API
  container, hence vLLM on 8100.

### CPU side

- `iron-brain-tunnel.service` (enabled): persistent SSH local forward
  `127.0.0.1:18100 -> GPU 127.0.0.1:8100`; auto-restarts on drops/reboots.
- `iron-horizon-brain.timer` (`OnCalendar=*:2/5`, `Persistent=true`; 2 minutes after each monitor run):
  runs `ops/run_ai_watch_officer.sh` -> `python -m emergenzix_api.ai_watch_officer`.
- `data/user-notes/` is the owner's input channel:
  `daily-YYYY-MM-DD.md` (latest file within 7 days is sent to the model);
  a README in that directory explains the format.
- Outputs: `data/ai-monitor/brain/brain-report.{json,md}`,
  `brain-decisions-YYYY-MM.jsonl`.

## What the watch officer does

1. Builds a compact packet from the latest monitor report: regime, 24h/72h/7d/29d
   flow and returns, intel score + top items, web nodes and ages, V4h, levels,
   positions, ledger (locked profit / open risk / coverage), proposed stop,
   account risk, and the owner's daily note text.
2. Calls the GPU model with a conservative system prompt (fund flow beats news,
   conflict lowers confidence, counter-trend = low risk, no adds above 3× gross,
   stops only ratchet, strict JSON, support/resistance/stop must come from the
   supplied data).
3. Validates the JSON (stance aliases, action whitelist, confidence clamp);
   retries once on invalid JSON; then writes the report and decision log.
4. Never places orders. The guarded rule executor is still the only order path.

## First live brain output (2026-12-16 00:15 UTC)

- Model `qwen2.5-7b-instruct`, 6.3 s, prompt 4,910 tokens / completion ~450.
- Regime **down**; summary: BTC and ETH flows/structure support the down bias.
- BTCUSDT: stance **hold**, confidence 0.23, stop suggestion **46,254.98**
  (web node 44,786 × (1+3.28%)), keep both adds at 43,656 / 40,797.
- AMDUSDT: stance **reduce_or_exit**, confidence 0.822 — intel (positive) is
  against the short and there is no stock flow data.
- Risk note from the model: gross leverage 4.6× above the 3× cap; AMD has no
  flow confirmation.
- No daily note existed yet, so `user_notes_check` says it cannot confirm or
  reject the owner's view.

Note: the 7B model mostly echoed the monitor's rule reasons on the first run
(it received them as data). Its value is the extra review layer and the
daily-note cross-check; it is not yet an independent predictive model.

## Limits and next steps

- Advisory only. "GPU brain gives instruction, CPU executes" is not yet open
  for arbitrary actions. To let the brain drive orders, map its actions through
  the existing guards (move_stop / resize_stop already guarded; cancel_add,
  reduce, close, open need their own guards + owner approval).
- 7B quality: it follows the schema and numbers but reasoning is shallow; the
  larger Qwen3-8B GGUF or Qwen3.8-27B GGUF could be tested later via llama.cpp.
  GPU memory is shared with other services on that box.
- Training a custom predictive model on collected traces is a separate track:
  data history is still short (weeks), and the GPU is available for that later.
- The owner's daily notes are only read from `data/user-notes/`; upload them
  there (scp) or provide them in chat to be saved.

## Files

- `backend/emergenzix_api/ai_watch_officer.py` — state packet, model call,
  JSON extraction/validation, report + decision log, daily-note loader.
- `backend/tests/test_ai_watch_officer.py` — 6 tests (notes window, packet,
  JSON extraction, schema validation + aliases, retry, fail-closed).
- `ops/run_ai_watch_officer.sh`, `ops/systemd/iron-horizon-brain.*`,
  `ops/systemd/iron-brain-vllm.service`, `ops/systemd/iron-brain-tunnel.service`.

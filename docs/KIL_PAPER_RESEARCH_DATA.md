# KIL Paper Research Data Asset

## Purpose

Capture all **paper‑only** data generated during a forward‑research cycle so that the
results can be verified, audited, and replayed without any live market impact.

## Data Elements (one per decision)

1. **Decision Timestamp** – UTC ISO‑8601 instant when the strategy decided.
2. **Input Snapshot** –
   * Market snapshots (bid/ask, depth, VWAP, volatility) as of the decision
     instant.
   * Indicator states, risk‑model outputs, and any external feeds.
3. **Strategy / Model Version** – semantic version and hash of the code used.
4. **Simulated Order Definition** – size, side, target price, margin ratio and
   intended execution algorithm.
5. **Assumptions** –
   * Fee schedule (maker/taker, block‑level), slippage model, maximum latency.
   * “Reject” or “partial fill” probabilities.
6. **Execution Outcome** – simulation result: filled, rejected, delayed, or
   not entered. Include
   * Fill quantity
   * Fill price
   * Fees deducted
   * Slippage amount
7. **Position Trajectory** – daily PnL and exposure changes assuming the
   simulated order.
8. **Exit Reason** – manual stop, threshold, time‑based or other.
9. **Result Tags** – applied after the observation window closes:
   * `paper‑won`, `paper‑lost`, `paper‑stale`, `paper‑error`.
10. **Audit Log** – link to the snippet in the code or to the run‑time
    monitoring snapshot.

## Storage Guidelines

* All files are JSON Lines (`.jsonl`) stored under `data/paper/`. The first line
  of each file must be the decision record; subsequent lines contain related
  artefacts.
* Assets must not reference any live API keys or trade credentials.
* Time window tags are *only* added after the window is closed to avoid
  forward‑looking leaks.

## Example Record

```json
{\n  \"timestamp\": \"2026-12-26T14:23:00Z\",\n  \"order\": {\n    \"side\": \"buy\",\n    \"size\": 1.0\n  },\n  \"result\": {\n    \"status\": \"filled\"\n  }\n}\n```

---

All the assets above are *entirely paper*; the system never issues any
real orders to exchanges.

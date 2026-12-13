# Iron Horizon — Event Intake and Filtering, v1 (MVP slice)

Status: **deployed on the Ningxia CPU node and running on a 6-hour timer.
Research only: no order path, no promotion, no exchange credentials.**

This is the first slice of Project Iron Horizon: the collection and filtering
half of "Event Collection + Event Intelligence". It watches **MU, SHAZ, AMD**,
normalises company events, classifies them against the LEADING / COINCIDENT /
LAGGING chain, and writes an append-only store plus a daily digest. The causal
mapping, prediction and review layers are **not** built here.

## 1. What is deployed

| Item | Value |
|---|---|
| Host | Ningxia CPU node (`i-02d2c7bcf190ae84c`, Ubuntu 24.04, Python 3.12.3) |
| Path | `/home/ubuntu/iron-horizon/` |
| Code | `backend/emergenzix_api/iron_horizon_events.py` (stdlib only) |
| Store | `/home/ubuntu/iron-horizon/data/` |
| Timer | `iron-horizon-events.timer`, every 6 h, `Persistent=true` |
| Service | `iron-horizon-events.service`, oneshot, `--since-days 30` |

Hardening on the unit: `NoNewPrivileges`, `PrivateTmp`, `ProtectSystem=strict`,
`ProtectHome=read-only`, `ReadWritePaths=/home/ubuntu/iron-horizon/data`.

## 2. Source reachability, measured from the node (2026-12-13)

| Source | URL | Result |
|---|---|---|
| SEC ticker map | `www.sec.gov/files/company_tickers.json` | 200 |
| SEC submissions | `data.sec.gov/submissions/CIK##########.json` | 200 |
| Yahoo Finance RSS | `feeds.finance.yahoo.com/rss/2.0/headline?s=…` | 200 |
| PR Newswire RSS | `www.prnewswire.com/rss/news-releases-list.rss` | 200 |
| Seeking Alpha | `seekingalpha.com/market_currents.xml` | 200 |
| Yahoo chart API | `query1.finance.yahoo.com/v8/...` | 403 |
| Nasdaq quote API | `api.nasdaq.com/api/quote/...` | blocked |
| Google News RSS | `news.google.com/rss/search` | blocked |
| GlobeNewswire RSS | `globenewswire.com/RssFeed/...` | 403 |
| BBC Business RSS | `feeds.bbci.co.uk/news/business/rss.xml` | blocked |

A mihomo proxy listens on `127.0.0.1:7890` but the collector does not use it; the
four working sources are direct.

## 3. The three instruments

| Ticker | Company | SEC CIK | Note |
|---|---|---|---|
| `MU` | Micron Technology | 723125 | memory / HBM core case |
| `SHAZ` | SharonAI Holdings | 2068385 | AI infrastructure, listed 2026, thin news flow |
| `AMD` | Advanced Micro Devices | 2488 | accelerator demand comparison |

CIKs are pinned in code and **re-verified against the SEC map on every run**; a
change fails closed instead of silently collecting another company's filings.

## 4. Event record

Every event keeps:

`event_id`, `tickers`, `source`, `source_id`, `event_type`, `form`, `items`,
`title`, `summary`, `url`, `published_at`, `collected_at`, `category`, `topics`,
`relevance`, `materiality`, `classifier_version`, `title_fingerprint`,
`raw_sha256`, `payload`.

* `event_id` = SHA-256(source, source id, ticker, publish time, title)
* `title_fingerprint` = SHA-256(ticker, sorted title words) — per-ticker, so one
  headline mentioning two names is kept once per name
* the raw payload is written separately, content-addressed by `raw_sha256`

## 5. Filtering rules

**Topic taxonomy** (weight contributes to relevance, category feeds the chain):

| Topic | Example trigger | Category |
|---|---|---|
| HBM | `HBM3E`, `high bandwidth memory` | LEADING |
| DRAM / NAND | `DRAM`, `NAND` | COINCIDENT |
| MEMORY_PRICING | `DRAM contract pricing`, `memory ASP` | COINCIDENT |
| CAPEX / CAPACITY | `capex`, `fab`, `wafer`, `ramp` | LEADING |
| DEMAND | `orders`, `backlog`, `allocation` | LEADING |
| GUIDANCE | `raises revenue guidance` | LEADING |
| EARNINGS | `revenue`, `gross margin`, `EPS` | LAGGING |
| POLICY | `export controls`, `chip loophole`, `tariff`, `subsidy` | LEADING |
| DEAL | `$8.2bn AI deal`, `agreement`, `award` | LEADING |
| AI_DEMAND | `AI server`, `GPU`, `inference` | LEADING |
| PRODUCT | `HBM4`, `1gamma nm`, `mass production` | LEADING |
| CAPITAL_RETURN / OWNERSHIP | `buyback`, `stake`, `13D` | COINCIDENT |
| COMPETITION / SUPPLY | `market share`, `shortage`, `oversupply` | COINCIDENT |
| ANALYST / LEGAL | `downgrade`, `price target`, `lawsuit` | COINCIDENT |

**Category resolution.** Topics win; otherwise substantive 8-K items decide
(`1.01` agreement → LEADING, `2.02` results → LAGGING, `5.02` governance →
COINCIDENT, …); otherwise the form decides (`10-Q`/`10-K` → LAGGING, `144` →
INSIDER, `424B3` → FINANCING). `9.01` is excluded from the vote because it is
attached to almost every 8-K.

**Relevance** = source weight (SEC 0.55, PRN 0.45, Yahoo 0.40, SA 0.32)
+ topic bonus (capped 0.30) + form priority (8-K 0.10, 10-Q/K 0.08)
+ 0.12 when the ticker appears in the headline (RSS only), clipped to [0, 1].
Materiality: HIGH ≥ 0.75, MEDIUM ≥ 0.55, else LOW. The digest keeps ≥ 0.50 by
default.

**Dedupe** is per ticker by event id plus title fingerprint, with a 60-day
fingerprint window; a six-hourly timer therefore cannot inflate the store.

## 6. Storage layout on the node

```text
/home/ubuntu/iron-horizon/data/
  raw/<xx>/<sha256>.json          exact provider payload per event
  events/events-YYYY-MM.jsonl     append-only normalised events
  state/seen.json                 dedupe index
  state/run-<ts>.json             per-run source status, counts, classifier version
  digest/digest-YYYYMMDD.{json,md}
```

## 7. Verified behaviour

- **10 tests pass** locally and on the node (`tests/test_iron_horizon_events.py`):
  SEC item → category mapping, RSS ticker filtering, topic classification,
  category priority (leading outranks coincident; 9.01 does not dilute 2.02),
  append-only store with dedupe, failed source recorded while others survive,
  unknown ticker / bad window / CIK mismatch fail closed, digest threshold and
  duplicate-title collapse.
- **First live run (30-day window):** 30 events, 0 source failures, 30 raw
  payloads written.
- **Second run (same window):** 68 collected, 17 new, 51 duplicates — dedupe and
  append-only behaviour confirmed on the live store.
- **Third and fourth runs:** 68 collected, 0 new, 68 duplicates — idempotent.
- **Digest:** 12 events each for MU, SHAZ and AMD above the 0.50 threshold; the
  classifications include the intended evidence chain, e.g.
  `Micron Just Unleashed Up to $35 Billion in Share Buybacks` → CAPITAL_RETURN,
  `US Closes 3 China AI Chip Loopholes` → POLICY, `SharonAI 8-K (1.01, 9.01)` →
  LEADING, `SharonAI Q3 2026 Earnings Call Transcript` → LAGGING.
- **Timer:** installed, enabled, active; `systemctl list-timers` reports the next
  activation 6 h after the last one.
- Artifacts copied back: `outputs/iron-horizon/v1/digest-20261213.{md,json}` and
  `run-20261213.json`.

## 8. Known limits

- **SEC contact.** `USER_AGENT` still carries `research@example.invalid`; the SEC
  expects a reachable operator address. Replace it before relying on filings.
- **News mix.** Yahoo headlines are mostly retail/analyst commentary. They are
  useful as a market-expectation layer, not as primary evidence; primary filings
  come from EDGAR.
- **Coverage.** PR Newswire and Seeking Alpha rarely mention these three names, so
  they are near-idle today and add breadth rather than volume.
- **No SEC full-text search.** `efts.sec.gov` is reachable, but filtering it by
  CIK returned zero hits in the probe, so the module does not use it; keyword
  evidence inside 8-K exhibits is not yet extracted.
- **Window semantics.** The digest re-classifies the current collection window on
  every run, so it can be newer than the stored rows (the store keeps the
  classifier version used when each row was written). The digest is a view, not
  the evidence of record.
- **No causal layer yet.** Nothing here maps an event to an indicator forecast, a
  prediction, or a review; that is the next slice.
- **No backfill.** With a 30-day window the store starts empty; anything older
  must be collected with a larger `--since-days` (bounded to 90) before the
  database is a research asset.

## 9. Next slice (bounded)

1. **Document text.** Fetch the primary document behind each 8-K/10-Q and extract
   HBM/DRAM/capex/guidance sentences, so an event carries its evidence sentence,
   not only a title.
2. **Causal table.** `event → affected entity → indicator → direction → horizon`,
   stored as a versioned hypothesis record with falsification conditions.
3. **Prediction ledger.** Freeze the judgement at collection time (what we
   expected, by when, how it would be refuted), then review it against the
   indicator.
4. **Industry indicators.** DRAM/NAND contract price series and HBM shipment
   estimates are the missing leading indicators; they are commercial data and
   must be licensed before they enter the store.

## 10. Reproduce

```bash
# on the node
cd /home/ubuntu/iron-horizon
PYTHONPATH=backend .venv/bin/python -m pytest -q tests/test_iron_horizon_events.py
PYTHONPATH=backend .venv/bin/python -m emergenzix_api.iron_horizon_events \
  --root /home/ubuntu/iron-horizon/data --since-days 30
systemctl list-timers iron-horizon-events.timer
journalctl -u iron-horizon-events.service -n 30 --no-pager
```

From the repository, the same module runs with `--root` pointing at any writable
directory; no service definitions are required for a one-off collection.

## References

- [Project understanding for the trading team](PROJECT_UNDERSTANDING_FOR_TRADING_TEAM.md)
- [AI hardware cohort intake](DATA_LAKE_AI_HARDWARE_COHORT.md)
- [Strategy development standard](STRATEGY_DEVELOPMENT_STANDARD.md)

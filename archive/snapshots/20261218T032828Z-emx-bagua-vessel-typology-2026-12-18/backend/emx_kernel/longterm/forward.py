"""Forward research recorder for LongTrend H3 (no orders).

At each completed 4h candle: scan the radar, append new candidates with the
latest available OI confirmation, and append resolved candidate outcomes.
Every candidate/outcome is written once to an append-only hash ledger.
"""
from __future__ import annotations

from typing import Any

from ..ledger import EventLedger
from .oi_confirmation import OIConfirmationConfig, confirmed_oi, oi_change_pct, oi_series
from .outcomes import OutcomeConfig, evaluate_candidate

CANDIDATE_KIND = "LONGTERM_CANDIDATE"
OUTCOME_KIND = "LONGTERM_OUTCOME"


def candidate_oi_fields(candidate: dict[str, Any], snapshots: list[dict[str, Any]],
                         cfg: OIConfirmationConfig) -> dict[str, Any]:
    series = oi_series(snapshots, str(candidate.get("symbol")),
                       int(candidate["signal_ts"]))
    change = None
    if len(series) >= 4:
        change = oi_change_pct(series[-1], series[-4])
    return {
        "oi_threshold_pct": cfg.threshold_pct,
        "oi_snapshot_count": len(series),
        "oi_latest_snapshot_ts": int(series[-1]["ts"]) if series else None,
        "oi_change_pct": round(change, 6) if change is not None else None,
        "oi_confirmed": confirmed_oi(candidate, snapshots, cfg),
    }


def record_candidates(ledger: EventLedger, candidates: list[dict[str, Any]],
                      snapshots: list[dict[str, Any]], *, since_ts: int, now_ts: int,
                      oi_cfg: OIConfirmationConfig | None = None) -> list[dict[str, Any]]:
    cfg = oi_cfg or OIConfirmationConfig()
    existing = {e.payload.get("candidate_id") for e in ledger.events
                if e.kind == CANDIDATE_KIND}
    recorded = []
    for cand in sorted(candidates, key=lambda c: int(c["signal_ts"])):
        cid = cand.get("candidate_id")
        if not cid or cid in existing:
            continue
        if int(cand["signal_ts"]) < int(since_ts) or int(cand["signal_ts"]) > int(now_ts):
            continue
        rec = dict(cand)
        rec.update(candidate_oi_fields(cand, snapshots, cfg))
        rec["recorded_at_ts"] = int(now_ts)
        ledger.append(ts=int(now_ts), kind=CANDIDATE_KIND, payload=rec)
        existing.add(cid)
        recorded.append(rec)
    return recorded


def record_outcomes(ledger: EventLedger, h4_by_symbol: dict[str, list[dict]], *,
                    outcome_cfg: OutcomeConfig | None = None) -> list[dict[str, Any]]:
    cfg = outcome_cfg or OutcomeConfig()
    candidates = [e.payload for e in ledger.events if e.kind == CANDIDATE_KIND]
    done = {e.payload.get("candidate_id") for e in ledger.events
            if e.kind == OUTCOME_KIND}
    recorded = []
    for cand in candidates:
        cid = cand.get("candidate_id")
        if not cid or cid in done:
            continue
        bars = h4_by_symbol.get(str(cand.get("symbol")), [])
        result = evaluate_candidate(cand, bars, cfg)
        if result is None:
            continue
        if result["exit_reason"] == "timeout" and not result["horizon_complete"]:
            continue
        payload = dict(result)
        payload["oi_confirmed"] = cand.get("oi_confirmed")
        payload["oi_change_pct"] = cand.get("oi_change_pct")
        ledger.append(ts=int(result["exit_ts"]), kind=OUTCOME_KIND,
                      payload=payload)
        done.add(cid)
        recorded.append(payload)
    return recorded

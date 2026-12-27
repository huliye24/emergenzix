#!/usr/bin/env python3
"""KIL-DAP DA05: immutable golden-data release gate and version rollback.

Pure stdlib. Only synthetic/redacted metadata is expected. The gate is a
conservative publication audit, not a legal or empirical validation.
"""
from __future__ import annotations

import copy
import hashlib
import json
import re
from dataclasses import dataclass, field
from typing import Any

GRADES = {"S", "A", "B", "C", "D", "UNKNOWN"}
HASH_RE = re.compile(r"^[0-9a-f]{64}$")


@dataclass(frozen=True)
class GateDecision:
    status: str
    version: str
    reasons: tuple[str, ...] = ()
    accepted_ids: tuple[str, ...] = ()


def _sha(value: Any) -> str:
    return hashlib.sha256(json.dumps(value, sort_keys=True, separators=(",", ":")).encode()).hexdigest()


def evaluate_release(batch: dict[str, Any]) -> GateDecision:
    """Return PASS / REJECT / HOLD for a candidate release batch."""
    reasons: list[str] = []
    if not isinstance(batch, dict):
        return GateDecision("REJECT", "UNKNOWN", ("batch_not_object",))
    batch_id = batch.get("batch_id")
    version = batch.get("version")
    if not isinstance(batch_id, str) or not batch_id.strip():
        reasons.append("missing_batch_id")
    if not isinstance(version, str) or not version.strip():
        reasons.append("missing_version")
    rights = batch.get("rights")
    if not isinstance(rights, dict) or rights.get("status") != "permitted":
        reasons.append("rights_not_verified")
    records = batch.get("records")
    if not isinstance(records, list):
        reasons.append("records_missing")
        records = []
    seen: set[str] = set()
    accepted: list[str] = []
    for r in records:
        rid = r.get("id") if isinstance(r, dict) else None
        if not isinstance(rid, str) or not rid.strip():
            reasons.append("missing_record_id")
            continue
        if rid in seen:
            reasons.append(f"duplicate_record:{rid}")
            continue
        seen.add(rid)
        record_reasons: list[str] = []
        if not isinstance(r.get("content_hash"), str) or not HASH_RE.match(r["content_hash"]):
            record_reasons.append(f"invalid_content_hash:{rid}")
        if r.get("grade") not in GRADES:
            record_reasons.append(f"invalid_grade:{rid}")
        if not r.get("point_in_time_verified"):
            record_reasons.append(f"point_in_time_unverified:{rid}")
        if r.get("leakage_flag"):
            record_reasons.append(f"leakage_detected:{rid}")
        if not r.get("evaluation_isolated"):
            record_reasons.append(f"evaluation_not_isolated:{rid}")
        if r.get("claimed_independent") and not r.get("independent_receipt"):
            record_reasons.append(f"unverified_evidence:{rid}")
        if not r.get("rights_verified"):
            record_reasons.append(f"record_rights_unverified:{rid}")
        reasons.extend(record_reasons)
        if not record_reasons:
            accepted.append(rid)
    if reasons:
        status = "HOLD" if any(x in {"rights_not_verified"} for x in reasons) else "REJECT"
        return GateDecision(status, str(version or "UNKNOWN"), tuple(sorted(set(reasons))), ())
    return GateDecision("PASS", str(version), (), tuple(sorted(accepted)))


def build_manifest(batch: dict[str, Any], decision: GateDecision) -> dict[str, Any]:
    return {
        "schema": "kil-dap.golden-release.v0",
        "batch_id": batch.get("batch_id"),
        "version": decision.version,
        "status": decision.status,
        "decision": {
            "reasons": list(decision.reasons),
            "accepted_ids": list(decision.accepted_ids),
        },
        "batch_hash": _sha(batch),
        "rollback": {"previous_version": batch.get("previous_version", "NONE")},
    }


def rollback(manifests: list[dict[str, Any]], target_version: str) -> dict[str, Any]:
    """Return the newest earlier manifest; never fabricate a previous release."""
    indexed = {str(m.get("version")): m for m in manifests if isinstance(m, dict)}
    if target_version not in indexed:
        raise ValueError("unknown target version")
    order = [str(m.get("version")) for m in manifests if isinstance(m, dict)]
    pos = order.index(target_version)
    if pos == 0:
        raise ValueError("no previous version")
    return copy.deepcopy(indexed[order[pos - 1]])


def write_manifest(path, manifest: dict[str, Any]) -> None:
    from pathlib import Path
    path = Path(path)
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(json.dumps(manifest, ensure_ascii=False, indent=2, sort_keys=True) + "\n", encoding="utf-8")

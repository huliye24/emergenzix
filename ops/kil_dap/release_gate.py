#!/usr/bin/env python3
"""DA05 offline metadata gate. No publication, authorization or receipt authentication."""
from __future__ import annotations

import copy
import hashlib
import json
import re
from dataclasses import dataclass
from typing import Any

HASH_RE = re.compile(r"[0-9a-f]{64}")
ID_RE = re.compile(r"[A-Za-z0-9][A-Za-z0-9_.:-]{0,127}")
SCHEMA = "kil-dap.golden-release.v1"


@dataclass(frozen=True)
class GateDecision:
    status: str
    version: str
    reasons: tuple[str, ...] = ()
    accepted_ids: tuple[str, ...] = ()
    batch_hash: str = ""
    evidence_hash: str = ""


def _sha(value: Any) -> str:
    return hashlib.sha256(json.dumps(value, sort_keys=True, separators=(",", ":"),
                                    allow_nan=False).encode()).hexdigest()


def _hash(value: Any) -> bool:
    return isinstance(value, str) and HASH_RE.fullmatch(value) is not None


def _identity(value: Any) -> bool:
    return isinstance(value, str) and ID_RE.fullmatch(value) is not None


def receipt_binding(batch: dict[str, Any], record: dict[str, Any]) -> dict[str, Any]:
    """Exact expected metadata for an independently supplied verified reference.

    Caller must authenticate the external review before including it in the
    verification index; the digest is integrity binding, not a signature.
    """
    return {"batch_id": batch["batch_id"], "version": batch["version"],
            "record_id": record["id"], "content_hash": record["content_hash"],
            "record_hash": _sha(record), "batch_hash": _sha(batch),
            "status": "VERIFIED"}


def evaluate_release(batch: dict[str, Any],
                     verified_receipts: dict[str, dict[str, Any]] | None = None) -> GateDecision:
    """PASS means synthetic metadata checks only, not real release permission."""
    reject: list[str] = []
    hold: list[str] = []
    if not isinstance(batch, dict):
        return GateDecision("REJECT", "UNKNOWN", ("batch_not_object",))
    if verified_receipts is None:
        verified_receipts = {}
    try:
        bh, eh = _sha(batch), _sha(verified_receipts)
    except (ValueError, TypeError, OverflowError, RecursionError):
        return GateDecision("REJECT", "UNKNOWN", ("metadata_not_canonical_json",))
    version = batch.get("version")
    if not _identity(batch.get("batch_id")):
        reject.append("missing_batch_id")
    if not _identity(version) or version == "NONE":
        reject.append("missing_version")
    previous = batch.get("previous_version", "NONE")
    previous_hash = batch.get("previous_manifest_hash")
    if (not _identity(previous) or previous == version or
            (previous == "NONE" and previous_hash is not None) or
            (previous != "NONE" and not _hash(previous_hash))):
        reject.append("invalid_rollback_pointer")
    rights = batch.get("rights")
    status = rights.get("status") if isinstance(rights, dict) else None
    if status in ("denied", "revoked"):
        reject.append("rights_denied")
    elif status != "permitted":
        hold.append("rights_not_verified")
    records = batch.get("records")
    if not isinstance(records, list) or not records:
        reject.append("records_missing_or_empty")
        records = []
    if not isinstance(verified_receipts, dict):
        reject.append("receipt_index_not_object")
        verified_receipts = {}
    seen, seen_hashes, seen_receipts = set(), set(), set()
    for ordinal, r in enumerate(records):
        rid = r.get("id") if isinstance(r, dict) else None
        if not _identity(rid):
            reject.append("missing_record_id")
            continue
        label = f"record[{ordinal}]"
        if rid in seen:
            reject.append(f"duplicate_record:{label}")
        seen.add(rid)
        digest = r.get("content_hash")
        if not _hash(digest):
            reject.append(f"invalid_content_hash:{label}")
        elif digest in seen_hashes:
            reject.append(f"duplicate_content:{label}")
        else:
            seen_hashes.add(digest)
        # Golden is strictly S; A is regular data, not golden; B/C/D/UNKNOWN excluded.
        if r.get("grade") != "S":
            reject.append(f"not_golden_grade:{label}")
        for flag, expected, reason in (
            ("point_in_time_verified", True, "point_in_time_unverified"),
            ("leakage_flag", False, "leakage_detected"),
            ("evaluation_isolated", True, "evaluation_not_isolated"),
            ("rights_verified", True, "record_rights_unverified"),
            ("claimed_independent", True, "independence_unverified"),
        ):
            if r.get(flag) is not expected:
                reject.append(f"{reason}:{label}")
        ref = r.get("independent_receipt")
        if not _hash(ref):
            reject.append(f"invalid_receipt_reference:{label}")
        elif ref in seen_receipts:
            reject.append(f"duplicate_receipt:{label}")
        else:
            seen_receipts.add(ref)
            expected = None
            if _identity(batch.get("batch_id")) and _identity(version) and _hash(digest):
                expected = receipt_binding(batch, r)
            if expected is None or verified_receipts.get(ref) != expected:
                reject.append(f"unverified_evidence:{label}")
    reasons = tuple(sorted(set(reject + hold)))
    state = "REJECT" if reject else "HOLD" if hold else "PASS"
    return GateDecision(state, version if _identity(version) else "UNKNOWN",
                        reasons, tuple(sorted(seen)) if not reasons else (), bh, eh)


def build_manifest(batch: dict[str, Any], decision: GateDecision,
                   verified_receipts: dict[str, dict[str, Any]] | None = None) -> dict[str, Any]:
    actual = evaluate_release(batch, verified_receipts)
    if actual != decision or not actual.batch_hash or not actual.evidence_hash:
        raise ValueError("decision not bound to evaluated candidate and evidence")
    if not _identity(batch.get("batch_id")) or not _identity(batch.get("version")) or batch["version"] != actual.version:
        raise ValueError("invalid manifest identity")
    result = {
        "schema": SCHEMA,
        "batch_id": batch["batch_id"],
        "version": actual.version,
        "status": actual.status,
        "decision": {"reasons": list(actual.reasons), "accepted_ids": list(actual.accepted_ids)},
        "batch_hash": actual.batch_hash,
        "evidence_hash": actual.evidence_hash,
        "rollback": {"previous_version": batch.get("previous_version", "NONE"),
                     "previous_manifest_hash": batch.get("previous_manifest_hash")},
    }
    result["manifest_hash"] = _sha(result)
    if not _valid_manifest(result):
        raise ValueError("invalid manifest envelope")
    return result


_REASON_GLOBAL = {
    "missing_batch_id", "missing_version", "invalid_rollback_pointer",
    "rights_denied", "rights_not_verified", "records_missing_or_empty",
    "receipt_index_not_object", "missing_record_id",
}
_REASON_RECORD = re.compile(
    r"(?:duplicate_record|invalid_content_hash|duplicate_content|not_golden_grade|"
    r"point_in_time_unverified|leakage_detected|evaluation_not_isolated|"
    r"record_rights_unverified|independence_unverified|invalid_receipt_reference|"
    r"duplicate_receipt|unverified_evidence):record\[(?:0|[1-9][0-9]{0,19})\]"
)


def _valid_manifest(m: Any) -> bool:
    # Archive structure must be checked separately from its self-hash. No
    # unchecked fields or arbitrary reason text may enter a returned manifest.
    if not isinstance(m, dict) or set(m) != {
        "schema", "batch_id", "version", "status", "decision", "batch_hash",
        "evidence_hash", "rollback", "manifest_hash",
    } or m.get("schema") != SCHEMA:
        return False
    try:
        if not (_identity(m.get("batch_id")) and _identity(m.get("version")) and
                m["version"] != "NONE" and _hash(m.get("batch_hash")) and
                _hash(m.get("evidence_hash")) and _hash(m.get("manifest_hash"))):
            return False
        decision = m["decision"]
        if not isinstance(decision, dict) or set(decision) != {"reasons", "accepted_ids"}:
            return False
        reasons, ids = decision["reasons"], decision["accepted_ids"]
        if not isinstance(reasons, list) or not isinstance(ids, list):
            return False
        if not all(isinstance(x, str) and (x in _REASON_GLOBAL or _REASON_RECORD.fullmatch(x))
                   for x in reasons) or reasons != sorted(set(reasons)):
            return False
        if not all(_identity(x) for x in ids) or ids != sorted(set(ids)):
            return False
        if m["status"] == "PASS":
            if reasons or not ids:
                return False
        elif m["status"] == "HOLD":
            if reasons != ["rights_not_verified"] or ids:
                return False
        elif m["status"] == "REJECT":
            if not reasons or reasons == ["rights_not_verified"] or ids:
                return False
        else:
            return False
        link = m["rollback"]
        if not isinstance(link, dict) or set(link) != {"previous_version", "previous_manifest_hash"}:
            return False
        pv, ph = link["previous_version"], link["previous_manifest_hash"]
        if not _identity(pv) or pv == m["version"] or (
            ph is not None if pv == "NONE" else not _hash(ph)
        ):
            return False
        return m["manifest_hash"] == _sha({k: v for k, v in m.items() if k != "manifest_hash"})
    except (ValueError, TypeError, OverflowError, RecursionError, KeyError):
        return False


def rollback(manifests: list[dict[str, Any]], target_version: str) -> dict[str, Any]:
    """Previous PASS version in a complete, ordered, hash-linked chain.

    The caller must authenticate the archive separately; self-hashes detect
    accidental edits, not a malicious replacement of the entire history.
    """
    if not isinstance(manifests, list) or not manifests:
        raise ValueError("empty chain")
    seen = set()
    previous_version, previous_hash = "NONE", None
    target = None
    for index, m in enumerate(manifests):
        if (not _valid_manifest(m) or m.get("status") != "PASS" or
                m["version"] in seen or m.get("rollback") != {
                    "previous_version": previous_version,
                    "previous_manifest_hash": previous_hash}):
            raise ValueError("invalid release chain")
        seen.add(m["version"])
        if m["version"] == target_version:
            target = index
        previous_version, previous_hash = m["version"], m["manifest_hash"]
    if target is None or target == 0:
        raise ValueError("unknown target or no previous version")
    return copy.deepcopy(manifests[target - 1])


def write_manifest(path, manifest: dict[str, Any]) -> None:
    """Write audit metadata to a fresh path only; never overwrite history."""
    from pathlib import Path
    if not _valid_manifest(manifest):
        raise ValueError("invalid manifest")
    path = Path(path)
    path.parent.mkdir(parents=True, exist_ok=True)
    with path.open("x", encoding="utf-8") as fh:
        fh.write(json.dumps(manifest, ensure_ascii=False, indent=2, sort_keys=True,
                            allow_nan=False) + "\n")

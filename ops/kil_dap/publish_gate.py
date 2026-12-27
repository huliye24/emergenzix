#!/usr/bin/env python3
"""KIL-DAP DA09: asset rights boundaries and publication gate.

The gate distinguishes private master, internal research, licensable derivative
and public sample scopes. Unknown rights or missing approval are HOLD, never
implicitly public. Synthetic fixtures are never presented as real licensed data.
"""
from __future__ import annotations

from dataclasses import dataclass
from typing import Any

SCOPES = {"private_master", "internal_research", "licensable_derivative", "public_sample"}
DECISIONS = {"ALLOW", "HOLD", "DENY"}


@dataclass(frozen=True)
class PublishDecision:
    status: str
    reasons: tuple[str, ...] = ()


def evaluate_publish(asset: dict[str, Any], requested_scope: str, *, approval_id: str = "") -> PublishDecision:
    if requested_scope not in SCOPES:
        return PublishDecision("DENY", ("unknown_scope",))
    if not isinstance(asset, dict):
        return PublishDecision("DENY", ("asset_not_object",))
    reasons: list[str] = []
    for key in ("asset_id", "rights_status", "license", "contains_pii", "synthetic"):
        if key not in asset:
            reasons.append(f"missing:{key}")
    rights = asset.get("rights_status")
    license_name = asset.get("license")
    pii = asset.get("contains_pii")
    synthetic = asset.get("synthetic")
    if rights in (None, "", "unknown", "unverified"):
        reasons.append("rights_unknown")
    if license_name in (None, "", "unknown", "unverified"):
        reasons.append("license_unknown")
    if pii is True:
        reasons.append("pii_present")
    if requested_scope in {"licensable_derivative", "public_sample"}:
        if rights not in {"verified", "permitted"}:
            reasons.append("rights_not_publishable")
        if license_name not in {"open", "commercial", "cc-by", "cc0"}:
            reasons.append("license_not_publishable")
        if not str(approval_id).strip():
            reasons.append("owner_approval_missing")
        if asset.get("derivative_allowed") is not True:
            reasons.append("derivative_not_allowed")
        if synthetic is True and asset.get("public_sample_allowed") is not True and requested_scope == "public_sample":
            reasons.append("synthetic_sample_not_cleared")
    if requested_scope == "private_master" and rights not in {"verified", "permitted"}:
        reasons.append("master_rights_unverified")
    if requested_scope == "internal_research" and rights in {"denied", "prohibited"}:
        reasons.append("internal_use_prohibited")
    reasons = sorted(set(reasons))
    if any(r in {"unknown_scope", "asset_not_object", "pii_present", "denied"} for r in reasons):
        return PublishDecision("DENY", tuple(reasons))
    if reasons:
        return PublishDecision("HOLD", tuple(reasons))
    return PublishDecision("ALLOW", ())


def rights_template(asset_id: str) -> dict[str, Any]:
    return {
        "asset_id": asset_id,
        "owner": "UNKNOWN",
        "source_reference": "UNKNOWN",
        "rights_status": "UNKNOWN",
        "license": "UNKNOWN",
        "derivative_allowed": False,
        "public_sample_allowed": False,
        "contains_pii": "UNKNOWN",
        "retention": "UNKNOWN",
        "approval_reference": "",
        "notes": "UNKNOWN",
    }

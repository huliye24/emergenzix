#!/usr/bin/env python3
"""KIL-DAP DA02: sanitized, deterministic research data asset catalog.

Pure stdlib. It records caller-supplied metadata only and never reads private
data, credentials, network resources, or a system clock. Unknown metadata is
explicitly represented as the string UNKNOWN.
"""
from __future__ import annotations

import copy
import json
import re
from pathlib import Path
from typing import Any

SCHEMA_VERSION = "kil-dap-asset-catalog.v0"
SUPPORTED_VERSIONS = {"v0", "kil-dap-asset-catalog.v0"}
UNKNOWN = "UNKNOWN"
REQUIRED = (
    "asset_id", "source", "available_at", "version", "content_hash",
    "rights", "reproduction_cost", "dependencies", "substitutability",
)
HASH_RE = re.compile(r"^[0-9a-f]{64}$")
FORBIDDEN_KEY_RE = re.compile(r"(password|secret|token|credential|api[_-]?key)", re.I)


def _unknown(value: Any) -> str:
    if value is None or (isinstance(value, str) and not value.strip()):
        return UNKNOWN
    return str(value)


def build_catalog(records: list[dict[str, Any]], *, catalog_version: str = SCHEMA_VERSION) -> dict[str, Any]:
    """Return a deterministic sanitized catalog. Input records are not mutated."""
    if catalog_version not in SUPPORTED_VERSIONS:
        raise ValueError("unsupported catalog version")
    if not isinstance(records, list):
        raise ValueError("records must be a list")
    seen: set[str] = set()
    assets: list[dict[str, Any]] = []
    for record in records:
        if not isinstance(record, dict):
            raise ValueError("record must be an object")
        asset_id = record.get("asset_id")
        if not isinstance(asset_id, str) or not asset_id.strip():
            raise ValueError("asset_id is required")
        if asset_id in seen:
            raise ValueError(f"duplicate asset_id: {asset_id}")
        seen.add(asset_id)
        for key in record:
            if FORBIDDEN_KEY_RE.search(str(key)):
                raise ValueError(f"forbidden metadata key: {key}")
        item = {
            "asset_id": asset_id.strip(),
            "source": _unknown(record.get("source")),
            "available_at": _unknown(record.get("available_at")),
            "version": _unknown(record.get("version")),
            "content_hash": _unknown(record.get("content_hash")),
            "rights": _unknown(record.get("rights")),
            "reproduction_cost": _unknown(record.get("reproduction_cost")),
            "dependencies": sorted(str(x) for x in (record.get("dependencies") or []) if str(x)),
            "substitutability": _unknown(record.get("substitutability")),
            "evidence_refs": sorted(str(x) for x in (record.get("evidence_refs") or []) if str(x)),
            "notes": _unknown(record.get("notes")),
        }
        if isinstance(item["content_hash"], str) and item["content_hash"] != UNKNOWN:
            if not HASH_RE.match(item["content_hash"]):
                raise ValueError(f"invalid content_hash for {asset_id}")
        assets.append(item)
    assets.sort(key=lambda item: item["asset_id"])
    return {
        "schema_version": catalog_version,
        "privacy": "sanitized_metadata_only",
        "unknown": UNKNOWN,
        "assets": assets,
    }


def load_catalog(payload: dict[str, Any], *, supported_versions: set[str] | None = None) -> dict[str, Any]:
    """Read a catalog across versions; reject unknown versions and invalid shapes."""
    supported = SUPPORTED_VERSIONS if supported_versions is None else set(supported_versions)
    if not isinstance(payload, dict):
        raise ValueError("catalog must be an object")
    version = payload.get("schema_version")
    if version not in supported:
        raise ValueError(f"unsupported catalog version: {version}")
    assets = payload.get("assets")
    if not isinstance(assets, list):
        raise ValueError("assets must be a list")
    seen: set[str] = set()
    for item in assets:
        if not isinstance(item, dict):
            raise ValueError("asset must be an object")
        aid = item.get("asset_id")
        if not isinstance(aid, str) or not aid or aid in seen:
            raise ValueError("missing or duplicate asset_id")
        seen.add(aid)
        for key in REQUIRED:
            if key not in item:
                raise ValueError(f"{aid} missing {key}")
    return copy.deepcopy(payload)


def audit_substitutability(catalog: dict[str, Any]) -> dict[str, list[str]]:
    """Classify assets for descriptive audit; UNKNOWN is never silently replaced."""
    catalog = load_catalog(catalog)
    out = {"replaceable": [], "non_replaceable": [], "unknown": []}
    for item in catalog["assets"]:
        value = str(item.get("substitutability", UNKNOWN)).strip().lower()
        if value in {"replaceable", "yes", "true"}:
            out["replaceable"].append(item["asset_id"])
        elif value in {"non_replaceable", "non-replaceable", "no", "false"}:
            out["non_replaceable"].append(item["asset_id"])
        else:
            out["unknown"].append(item["asset_id"])
    return {k: sorted(v) for k, v in out.items()}


def write_catalog(path: Path, catalog: dict[str, Any]) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(json.dumps(catalog, ensure_ascii=False, indent=2, sort_keys=True) + "\n", encoding="utf-8")

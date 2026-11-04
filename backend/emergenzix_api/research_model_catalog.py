"""Fail-closed loader for source-controlled model research candidates."""

from __future__ import annotations

import hashlib
import json
import re
from pathlib import Path
from typing import Any


class ResearchModelCatalogError(ValueError):
    """Raised when a model research catalog crosses its safety boundary."""


ALLOWED_STATUSES = {
    "SOURCE_REFERENCE_ONLY",
    "REIMPLEMENTATION_REQUIRED",
    "MAPPED_TO_EXISTING_RESEARCH_RUNTIME",
}


def _canonical(value: Any) -> str:
    try:
        return json.dumps(
            value,
            ensure_ascii=False,
            sort_keys=True,
            separators=(",", ":"),
            allow_nan=False,
        )
    except (TypeError, ValueError) as exc:
        raise ResearchModelCatalogError(
            "catalog must contain finite JSON values"
        ) from exc


def load_research_model_catalog(source: Path) -> dict[str, Any]:
    payload = json.loads(source.read_text(encoding="utf-8"))
    if not isinstance(payload, dict):
        raise ResearchModelCatalogError("catalog must contain one JSON object")
    if payload.get("automatic_promotion") is not False:
        raise ResearchModelCatalogError("catalog must disable automatic promotion")
    if payload.get("order_permission") is not False:
        raise ResearchModelCatalogError("catalog must disable order permission")
    candidates = payload.get("candidates")
    if not isinstance(candidates, list) or not candidates:
        raise ResearchModelCatalogError("catalog must contain candidates")

    seen: set[tuple[str, str]] = set()
    required = {
        "candidate_id",
        "version",
        "model_family",
        "status",
        "implementation_ref",
        "intended_layer",
        "upstream_sources",
        "known_limitations",
        "automatic_promotion",
        "order_permission",
    }
    for candidate in candidates:
        if not isinstance(candidate, dict) or not required.issubset(candidate):
            raise ResearchModelCatalogError("candidate is missing required fields")
        key = (str(candidate["candidate_id"]), str(candidate["version"]))
        if any(
            re.fullmatch(r"[A-Za-z0-9][A-Za-z0-9_.-]{0,127}", value) is None
            for value in key
        ):
            raise ResearchModelCatalogError("candidate ID and version must be safe")
        if key in seen:
            raise ResearchModelCatalogError("candidate ID and version must be unique")
        seen.add(key)
        if candidate["status"] not in ALLOWED_STATUSES:
            raise ResearchModelCatalogError("invalid candidate status")
        if candidate["intended_layer"] != "MODEL_RESEARCH":
            raise ResearchModelCatalogError(
                "candidate must remain in the model research layer"
            )
        if not isinstance(candidate["upstream_sources"], list) or not candidate[
            "upstream_sources"
        ]:
            raise ResearchModelCatalogError("candidate must retain upstream sources")
        if not isinstance(candidate["known_limitations"], list) or not candidate[
            "known_limitations"
        ]:
            raise ResearchModelCatalogError("candidate must record known limitations")
        if candidate["automatic_promotion"] is not False:
            raise ResearchModelCatalogError("candidate must disable automatic promotion")
        if candidate["order_permission"] is not False:
            raise ResearchModelCatalogError("candidate must disable order permission")

    return {
        "catalog_id": payload.get("catalog_id"),
        "version": payload.get("version"),
        "candidates": candidates,
        "catalog_sha256": hashlib.sha256(
            _canonical(payload).encode("utf-8")
        ).hexdigest(),
        "automatic_promotion": False,
        "order_permission": False,
    }

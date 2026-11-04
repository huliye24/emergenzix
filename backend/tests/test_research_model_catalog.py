from pathlib import Path

import pytest

from emergenzix_api.research_model_catalog import (
    ResearchModelCatalogError,
    load_research_model_catalog,
)


CATALOG = (
    Path(__file__).parents[2]
    / "research"
    / "model_catalog"
    / "eami_qbot_model_research_candidates_v1.json"
)


def test_qbot_model_references_stay_in_research_layer():
    result = load_research_model_catalog(CATALOG)

    assert len(result["candidates"]) == 3
    assert len(result["catalog_sha256"]) == 64
    assert all(
        candidate["intended_layer"] == "MODEL_RESEARCH"
        for candidate in result["candidates"]
    )
    assert all(
        candidate["implementation_ref"] in {
            "NO_RUNTIME_IMPORT",
            "emergenzix_api.qlib_gpu_train",
        }
        for candidate in result["candidates"]
    )
    assert all(
        candidate["automatic_promotion"] is False
        and candidate["order_permission"] is False
        for candidate in result["candidates"]
    )


def test_model_catalog_fails_closed_on_order_permission(tmp_path):
    text = CATALOG.read_text(encoding="utf-8").replace(
        '"order_permission": false', '"order_permission": true', 1
    )
    unsafe = tmp_path / "unsafe.json"
    unsafe.write_text(text, encoding="utf-8")

    with pytest.raises(ResearchModelCatalogError, match="disable order permission"):
        load_research_model_catalog(unsafe)

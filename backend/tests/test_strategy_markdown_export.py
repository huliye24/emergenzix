from __future__ import annotations

import hashlib
import json
from pathlib import Path

from emergenzix_api.strategy_markdown_export import export_strategy_markdown


REPOSITORY_ROOT = Path(__file__).parents[2]


def test_every_source_controlled_strategy_gets_one_deterministic_markdown(tmp_path):
    output = tmp_path / "strategy-markdown"
    first = export_strategy_markdown(REPOSITORY_ROOT, output)
    first_manifest = (output / "manifest.json").read_bytes()
    second = export_strategy_markdown(REPOSITORY_ROOT, output)

    assert first["strategy_count"] == second["strategy_count"] == 50
    assert first["manifest_sha256"] == second["manifest_sha256"]
    assert (output / "manifest.json").read_bytes() == first_manifest
    assert len(list(output.glob("*.md"))) == 50

    manifest = json.loads(first_manifest)
    for item in manifest["documents"]:
        content = (output / item["path"]).read_bytes()
        assert hashlib.sha256(content).hexdigest() == item["sha256"]
        text = content.decode("utf-8")
        assert "## 完整机器可读定义" in text
        assert "## 认知与响应基因" in text
        assert any(mode in text for mode in (
            "STATE_RESPONSE", "PATH_FOLLOWING", "PROBE_THEN_CONFIRM"
        ))
        assert "订单权限：禁止" in text


def test_complex_and_classic_strategy_documents_retain_exact_evidence(tmp_path):
    output = tmp_path / "strategy-markdown"
    export_strategy_markdown(REPOSITORY_ROOT, output)

    turtle = (output / "base-turtle-trend__1.0.0.md").read_text(encoding="utf-8")
    fluid = (output / "eami-market-fluid-adaptive-g1__1.0.0.md").read_text(
        encoding="utf-8"
    )
    nemt = (output / "nemt-v4b__1.0.0.md").read_text(encoding="utf-8")

    assert "Donchian向上或向下突破" in turtle
    assert "`PATH_FOLLOWING`" in turtle
    assert '"velocity": 0.28' in fluid
    assert "`PROBE_THEN_CONFIRM`" in fluid
    assert "COMPOSITION" in fluid
    assert "atr_trailing" in nemt


def test_checked_in_strategy_library_matches_fresh_export(tmp_path):
    fresh = tmp_path / "strategy-markdown"
    export_strategy_markdown(REPOSITORY_ROOT, fresh)
    checked_in = REPOSITORY_ROOT / "research" / "strategy_markdown"

    assert sorted(path.name for path in fresh.iterdir()) == sorted(
        path.name for path in checked_in.iterdir()
    )
    for expected in fresh.iterdir():
        assert (checked_in / expected.name).read_bytes() == expected.read_bytes()

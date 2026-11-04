"""Render every source-controlled strategy version as deterministic Markdown."""

from __future__ import annotations

import argparse
import hashlib
import json
import re
from collections import defaultdict
from pathlib import Path
from typing import Any

from .strategy_cognitive_genes import cognitive_profile


class StrategyMarkdownError(ValueError):
    """Raised when a strategy cannot be documented without weakening safety."""


def _canonical(value: Any) -> str:
    return json.dumps(
        value,
        ensure_ascii=False,
        sort_keys=True,
        separators=(",", ":"),
        allow_nan=False,
    )


def _sha256(value: bytes) -> str:
    return hashlib.sha256(value).hexdigest()


def _safe(value: str, field: str) -> str:
    if re.fullmatch(r"[A-Za-z0-9][A-Za-z0-9_.-]{0,127}", value) is None:
        raise StrategyMarkdownError(f"{field} must be a safe identifier")
    return value


def _strategy_record(
    payload: dict[str, Any], source: Path, source_sha256: str, kind: str
) -> dict[str, Any]:
    for field in ("strategy_id", "version", "title"):
        if not payload.get(field):
            raise StrategyMarkdownError(f"strategy is missing {field}: {source}")
    if payload.get("automatic_promotion") is not False:
        raise StrategyMarkdownError(f"strategy must disable automatic promotion: {source}")
    if payload.get("order_permission") is not False:
        raise StrategyMarkdownError(f"strategy must disable order permission: {source}")
    return {
        "strategy_id": _safe(str(payload["strategy_id"]), "strategy_id"),
        "version": _safe(str(payload["version"]), "version"),
        "title": str(payload["title"]),
        "kind": kind,
        "source": source.as_posix(),
        "source_sha256": source_sha256,
        "payload": payload,
    }


def _composition_record(
    payload: dict[str, Any], source: Path, source_sha256: str
) -> dict[str, Any]:
    transformed = {
        "strategy_id": payload.get("source_strategy_id"),
        "version": payload.get("source_strategy_version"),
        "title": payload.get("title"),
        "status": "COMPOSABLE_MANIFEST",
        "hypothesis": "该记录描述策略的可组合组件清单，不单独证明策略有效。",
        "rules": {"components": payload.get("components", {})},
        "composition_id": payload.get("composition_id"),
        "compatibility_status": payload.get("compatibility_status"),
        "evidence_ref": payload.get("evidence_ref"),
        "automatic_promotion": payload.get("automatic_promotion"),
        "order_permission": payload.get("order_permission"),
        "original_composition": payload,
    }
    return _strategy_record(transformed, source, source_sha256, "COMPOSITION")


def discover_strategy_records(repository_root: Path) -> dict[tuple[str, str], list[dict[str, Any]]]:
    root = repository_root.resolve()
    grouped: dict[tuple[str, str], list[dict[str, Any]]] = defaultdict(list)
    strategy_dir = root / "research" / "strategies"
    catalog_dir = root / "research" / "strategy_catalog"

    for source in sorted(strategy_dir.glob("*.json")):
        payload = json.loads(source.read_text(encoding="utf-8"))
        if isinstance(payload, dict) and payload.get("strategy_id"):
            source_sha256 = _sha256((_canonical(payload) + "\n").encode("utf-8"))
            record = _strategy_record(
                payload,
                source.relative_to(root),
                source_sha256,
                "STANDALONE_DEFINITION",
            )
            grouped[(record["strategy_id"], record["version"])].append(record)

    for source in sorted(catalog_dir.glob("*.json")):
        payload = json.loads(source.read_text(encoding="utf-8"))
        if not isinstance(payload, dict):
            raise StrategyMarkdownError(f"catalog must contain one JSON object: {source}")
        relative = source.relative_to(root)
        source_sha256 = _sha256((_canonical(payload) + "\n").encode("utf-8"))
        for item in payload.get("strategies", []):
            record = _strategy_record(
                item, relative, source_sha256, "CATALOG_DEFINITION"
            )
            grouped[(record["strategy_id"], record["version"])].append(record)
        for item in payload.get("compositions", []):
            record = _composition_record(item, relative, source_sha256)
            grouped[(record["strategy_id"], record["version"])].append(record)

    if not grouped:
        raise StrategyMarkdownError("no source-controlled strategies were discovered")
    return dict(grouped)


def _json_block(value: Any) -> list[str]:
    return ["```json", json.dumps(value, ensure_ascii=False, indent=2, sort_keys=True), "```"]


def _list_section(title: str, values: list[Any]) -> list[str]:
    lines = [f"## {title}", ""]
    if values:
        lines.extend(f"- {value}" for value in values)
    else:
        lines.append("- 当前定义尚未提供；必须在后续实验中补充，不能自行假定。")
    return [*lines, ""]


def render_strategy_markdown(records: list[dict[str, Any]]) -> str:
    if not records:
        raise StrategyMarkdownError("strategy records cannot be empty")
    primary = records[0]
    payload = primary["payload"]
    statuses = sorted({str(item["payload"].get("status", "UNSPECIFIED")) for item in records})
    implementation = sorted({
        str(item["payload"].get("implementation_status", "UNSPECIFIED"))
        for item in records
    })
    hypotheses = list(dict.fromkeys(
        str(item["payload"].get("hypothesis", "")).strip()
        for item in records
        if item["payload"].get("hypothesis")
    ))
    rules = [item["payload"].get("rules", {}) for item in records]
    risks: list[Any] = []
    inputs: list[Any] = []
    regimes: list[Any] = []
    for item in records:
        definition = item["payload"]
        risks.extend(definition.get("principal_risks", []))
        risks.extend(definition.get("known_limitations", []))
        inputs.extend(definition.get("data_requirements", []))
        inputs.extend(definition.get("available_inputs", []))
        regimes.extend(definition.get("target_regimes", []))
    risks = list(dict.fromkeys(map(str, risks)))
    inputs = list(dict.fromkeys(map(str, inputs)))
    regimes = list(dict.fromkeys(map(str, regimes)))
    cognition = cognitive_profile(
        strategy_id=primary["strategy_id"],
        payloads=[item["payload"] for item in records],
        evidence_inputs=inputs,
    )

    lines = [
        f"# {primary['title']}",
        "",
        "> 本文件由策略事实源确定性生成。原始 JSON 是机器事实，Markdown 是可阅读、可索引、可同步的长期说明书。禁止从本文直接取得下单权限。",
        "",
        "## 身份与安全边界",
        "",
        f"- 策略 ID：`{primary['strategy_id']}`",
        f"- 版本：`{primary['version']}`",
        f"- 生命周期状态：{', '.join(statuses)}",
        f"- 实现状态：{', '.join(implementation)}",
        "- 自动晋级：禁止",
        "- 订单权限：禁止",
        "- 默认执行边界：研究/PAPER；未知状态必须失败关闭",
        "",
        "## 核心假说",
        "",
    ]
    lines.extend(f"- {item}" for item in hypotheses or ["当前定义尚未提供完整假说。"])
    lines.append("")
    lines.extend(_list_section("适用市场状态", regimes))
    lines.extend(_list_section("数据与特征输入", inputs))
    lines.extend([
        "## 认知与响应基因", "",
        f"- 认知类型：`{cognition['cognitive_mode']}`",
        f"- 分类状态：`{cognition['classification_status']}`",
        f"- 需要理解的市场证据：{', '.join(cognition['market_evidence'])}",
        f"- 是否允许提前试仓：{'是' if cognition['early_probe_allowed'] else '否'}",
        f"- 价格确认：{cognition['price_confirmation']}",
        f"- 加仓触发：{cognition['pyramiding_trigger']}",
        f"- 状态与价格冲突：{cognition['conflict_policy']}",
        f"- 退出触发：{cognition['exit_trigger']}", "",
    ])
    lines.extend(["## 规则、参数与计算", ""])
    for index, rule in enumerate(rules, start=1):
        lines.extend([f"### 来源定义 {index}", "", *_json_block(rule), ""])
    lines.extend(_list_section("风险、缺陷与失效方式", risks))

    lineage: list[str] = []
    for rule in rules:
        if isinstance(rule, dict):
            if rule.get("parent"):
                lineage.append(str(rule["parent"]))
            lineage.extend(map(str, rule.get("parents", [])))
    lines.extend(_list_section("父系与代际关系", list(dict.fromkeys(lineage))))
    lines.extend(["## 证据与验证状态", ""])
    lines.extend([
        "- 本文件不代表盈利能力已得到证明。",
        "- 回测、仿真、失败记录、PAPER 结果和样本外评价应保存在实验账本，而不是覆盖本策略版本。",
        "- 参数、输入、动作空间或执行语义发生实质变化时必须建立新版本。",
        "",
        "## 来源与内容指纹",
        "",
    ])
    for item in records:
        lines.append(
            f"- `{item['source']}` · {item['kind']} · SHA-256 `{item['source_sha256']}`"
        )
    lines.extend(["", "## 完整机器可读定义", ""])
    for index, item in enumerate(records, start=1):
        lines.extend([
            f"### 定义 {index}：{item['kind']}",
            "",
            *_json_block(item["payload"]),
            "",
        ])
    lines.extend([
        "## 持续扩展槽位",
        "",
        "后续版本应按实际证据逐步补充：数学定义、特征契约、训练参数、动作空间、仓位管理、保护性退出、费用与滑点、资金费率、异常状态、数据血缘、实验索引、失败案例、状态适用性、解释方法和退役原因。",
        "",
        "本文档只积累知识，不授予 PAPER、TESTNET 或 LIVE 订单权限。",
        "",
    ])
    return "\n".join(lines)


def export_strategy_markdown(repository_root: Path, output_dir: Path) -> dict[str, Any]:
    root = repository_root.resolve()
    target = output_dir if output_dir.is_absolute() else root / output_dir
    target.mkdir(parents=True, exist_ok=True)
    grouped = discover_strategy_records(root)
    expected: set[str] = set()
    manifest_items: list[dict[str, Any]] = []
    for (strategy_id, version), records in sorted(grouped.items()):
        filename = f"{strategy_id}__{version}.md"
        expected.add(filename)
        content = render_strategy_markdown(records).encode("utf-8")
        path = target / filename
        path.write_bytes(content)
        manifest_items.append({
            "strategy_id": strategy_id,
            "version": version,
            "path": filename,
            "sha256": _sha256(content),
            "source_count": len(records),
        })
    for stale in target.glob("*.md"):
        if stale.name not in expected:
            stale.unlink()
    manifest = {
        "schema_version": "strategy-markdown-manifest/v1",
        "strategy_count": len(manifest_items),
        "documents": manifest_items,
        "automatic_promotion": False,
        "order_permission": False,
    }
    manifest_bytes = (json.dumps(
        manifest, ensure_ascii=False, indent=2, sort_keys=True
    ) + "\n").encode("utf-8")
    (target / "manifest.json").write_bytes(manifest_bytes)
    return {
        **manifest,
        "manifest_sha256": _sha256(manifest_bytes),
        "output_dir": str(target),
    }


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--repository-root", type=Path, default=Path.cwd())
    parser.add_argument(
        "--output-dir", type=Path, default=Path("research/strategy_markdown")
    )
    args = parser.parse_args()
    result = export_strategy_markdown(args.repository_root, args.output_dir)
    print(json.dumps(result, ensure_ascii=False, indent=2, sort_keys=True))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())

"""Resumable, budget-bounded strategy reproduction session."""

from __future__ import annotations

import argparse
import copy
import hashlib
import json
import random
from datetime import datetime, timezone
from itertools import combinations
from pathlib import Path
from typing import Any

from .research_memory import ResearchMemory, ResearchMemoryError
from .strategy_breeding import BreedingError, breed_member_proposal
from .strategy_cognitive_genes import (
    GENE_VERSION,
    cognitive_profile,
    combine_cognitive_modes,
)


class DailyEvolutionError(ValueError):
    """Raised when a safe, reproducible reproduction session cannot be formed."""


MODES = (
    "PARAMETER_MUTATION",
    "CROSSOVER",
    "DEFECT_REPAIR",
    "RANDOM_EXPLORATION",
    "COMPONENT_EXPLORATION",
)
NOVELTY_AXES = (
    "multi_horizon_confirmation",
    "cost_sensitive_abstention",
    "liquidity_state_routing",
    "drawdown_memory",
    "uncertainty_scaled_position",
)
COMPONENT_SLOTS = (
    "market_state",
    "entry_exit",
    "position_sizing",
    "pyramiding",
    "protective_exit",
)


def _canonical(value: Any) -> str:
    return json.dumps(
        value,
        ensure_ascii=False,
        sort_keys=True,
        separators=(",", ":"),
        allow_nan=False,
    )


def _sha(value: bytes) -> str:
    return hashlib.sha256(value).hexdigest()


def _atomic_json(path: Path, payload: dict[str, Any]) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    temporary = path.with_suffix(path.suffix + ".tmp")
    temporary.write_text(
        json.dumps(payload, ensure_ascii=False, indent=2, sort_keys=True) + "\n",
        encoding="utf-8",
        newline="\n",
    )
    temporary.replace(path)


def _candidate_count(budget_minutes: int) -> int:
    if not 60 <= budget_minutes <= 120:
        raise DailyEvolutionError("budget_minutes must be between 60 and 120")
    return max(5, min(8, budget_minutes // 15))


def _active_members(memory: ResearchMemory) -> list[dict[str, Any]]:
    members = [
        member for member in memory.list_population_members()
        if member["current_stage"] != "RETIRED"
    ]
    if not members:
        raise DailyEvolutionError("no active population members are registered")
    stage_rank = {"CHAMPION": 0, "CHALLENGER": 1, "EXPLORER": 2}
    return sorted(
        members,
        key=lambda item: (
            stage_rank.get(item["current_stage"], 9),
            -int(item["generation"]),
            item["member_id"],
        ),
    )


def _compatible_pair(
    members: list[dict[str, Any]], rng: random.Random, seed: int
) -> tuple[dict[str, Any], dict[str, Any]]:
    pairs = [
        pair for pair in combinations(members, 2)
        if pair[0]["population_id"] == pair[1]["population_id"]
    ]
    rng.shuffle(pairs)
    for left, right in pairs:
        try:
            breed_member_proposal(
                parent_a=left,
                parent_b=right,
                child_member_id="compatibility-probe",
                child_strategy_id="compatibility-probe",
                child_strategy_version="0.0.0",
                random_seed=seed,
            )
            return left, right
        except BreedingError:
            continue
    raise DailyEvolutionError("no compatible two-parent pair is available")


def _build_plan(
    *, memory: ResearchMemory, session_id: str, budget_minutes: int,
    random_seed: int, previous_session_id: str | None,
) -> dict[str, Any]:
    members = _active_members(memory)
    rng = random.Random(random_seed)
    count = _candidate_count(budget_minutes)
    candidates: list[dict[str, Any]] = []
    for ordinal in range(1, count + 1):
        mode = MODES[(ordinal - 1) % len(MODES)]
        child_seed = random_seed * 100 + ordinal
        parent = members[rng.randrange(len(members))]
        parents = [parent["member_id"]]
        mutation: dict[str, Any]
        if mode == "CROSSOVER":
            left, right = _compatible_pair(members, rng, child_seed)
            parents = [left["member_id"], right["member_id"]]
            mutation = {
                "crossover_temperature": round(rng.uniform(0.85, 1.15), 6)
            }
        elif mode == "PARAMETER_MUTATION":
            mutation = {"evolution_scale": round(rng.uniform(0.85, 1.15), 6)}
        elif mode == "DEFECT_REPAIR":
            mutation = {
                "repair_gate": rng.choice((
                    "drawdown", "false_breakout", "cost", "regime_conflict"
                ))
            }
        elif mode == "RANDOM_EXPLORATION":
            mutation = {"novelty_axis": rng.choice(NOVELTY_AXES)}
        else:
            mutation = {"component_slot_experiment": rng.choice(COMPONENT_SLOTS)}
        slug = mode.lower().replace("_", "-")
        strategy_id = f"daily-{random_seed}-{ordinal:02d}-{slug}"
        candidates.append({
            "ordinal": ordinal,
            "mode": mode,
            "parent_member_ids": parents,
            "child_strategy_id": strategy_id,
            "child_strategy_version": "0.1.0",
            "child_member_id": f"{strategy_id}-member",
            "random_seed": child_seed,
            "mutation": mutation,
        })
    plan = {
        "protocol": "eami-daily-evolution-loop/v1",
        "session_id": session_id,
        "budget_minutes": budget_minutes,
        "random_seed": random_seed,
        "previous_session_id": previous_session_id,
        "candidate_count": len(candidates),
        "candidates": candidates,
        "evaluation_stage": "PENDING_TIERED_EVALUATION",
        "automatic_promotion": False,
        "order_permission": False,
    }
    plan["plan_sha256"] = _sha(_canonical(plan).encode("utf-8"))
    return plan


def _strategy_payload(
    plan_item: dict[str, Any], parents: list[dict[str, Any]],
    parent_definitions: list[dict[str, Any]], genome: dict[str, Any],
    action_space: dict[str, Any], target_regimes: dict[str, Any],
) -> dict[str, Any]:
    parent_names = [item["strategy_id"] for item in parents]
    cognitive_mode = combine_cognitive_modes(parent_definitions)
    return {
        "strategy_id": plan_item["child_strategy_id"],
        "version": plan_item["child_strategy_version"],
        "title": f"每日演化子代 {plan_item['ordinal']:02d} · {plan_item['mode']}",
        "status": "RESEARCH_CANDIDATE",
        "implementation_status": "GENERATED_DEFINITION_ONLY",
        "cognitive_mode": cognitive_mode,
        "cognitive_gene_version": GENE_VERSION,
        "hypothesis": (
            f"从父系 {', '.join(parent_names)} 通过 {plan_item['mode']} 产生的"
            "可验证候选；只有分层实验能够判断该变化是否有效。"
        ),
        "rules": {
            "generation_mode": plan_item["mode"],
            "parents": parent_names,
            "mutation": plan_item["mutation"],
            "genome": genome,
            "action_space": action_space,
            "inherited_parent_rules": [item.get("rules", {}) for item in parent_definitions],
        },
        "target_regimes": target_regimes.get("states", target_regimes.get("allowed", [])),
        "known_limitations": [
            "candidate has not completed the six-state arena",
            "candidate has no independent historical PAPER evidence",
            "generated novelty is not evidence of profitability",
        ],
        "execution_mode": "RESEARCH_ONLY",
        "automatic_promotion": False,
        "order_permission": False,
    }


def _load_strategy_definition(
    memory: ResearchMemory, member: dict[str, Any]
) -> dict[str, Any]:
    record = memory.get_strategy(member["strategy_id"], member["strategy_version"])
    return json.loads((memory.root / record["object_path"]).read_text(encoding="utf-8"))


def _write_child_artifacts(
    directory: Path, payload: dict[str, Any], content_sha256: str
) -> dict[str, str]:
    directory.mkdir(parents=True, exist_ok=True)
    stem = f"{payload['strategy_id']}__{payload['version']}"
    json_path = directory / f"{stem}.json"
    markdown_path = directory / f"{stem}.md"
    json_bytes = (json.dumps(
        payload, ensure_ascii=False, indent=2, sort_keys=True
    ) + "\n").encode("utf-8")
    cognition = cognitive_profile(
        strategy_id=payload["strategy_id"],
        payloads=[payload],
        evidence_inputs=list(payload.get("data_requirements", [])),
    )
    markdown = "\n".join([
        f"# {payload['title']}", "",
        "> 本策略由 EAMI Daily Evolution Loop 自动产生。精确定义保存在同目录 JSON；本文档不授予任何订单权限。", "",
        "## 身份与状态", "",
        f"- 策略 ID：`{payload['strategy_id']}`",
        f"- 版本：`{payload['version']}`",
        f"- 状态：{payload['status']}",
        f"- 实现状态：{payload['implementation_status']}",
        f"- 内容 SHA-256：`{content_sha256}`",
        "- 自动晋级：禁止", "- 订单权限：禁止", "",
        "## 认知与响应基因", "",
        f"- 认知类型：`{cognition['cognitive_mode']}`",
        f"- 是否允许提前试仓：{'是' if cognition['early_probe_allowed'] else '否'}",
        f"- 价格确认：{cognition['price_confirmation']}",
        f"- 加仓触发：{cognition['pyramiding_trigger']}",
        f"- 状态与价格冲突：{cognition['conflict_policy']}",
        f"- 退出触发：{cognition['exit_trigger']}", "",
        "## 假说", "", payload["hypothesis"], "",
        "## 完整机器可读定义", "", "```json",
        json.dumps(payload, ensure_ascii=False, indent=2, sort_keys=True),
        "```", "",
        "## 待验证", "",
        "该子代尚未完成快速筛选、6状态标准考场和历史 PAPER 回放。成功与失败结果都必须追加到研究账本。", "",
    ]).encode("utf-8")
    for path, content in ((json_path, json_bytes), (markdown_path, markdown)):
        if path.exists() and path.read_bytes() != content:
            raise DailyEvolutionError(f"child artifact conflicts with existing file: {path}")
        if not path.exists():
            path.write_bytes(content)
    return {
        "definition_json_path": str(json_path),
        "definition_json_sha256": _sha(json_bytes),
        "strategy_markdown_path": str(markdown_path),
        "strategy_markdown_sha256": _sha(markdown),
    }


def _materialize_candidate(
    memory: ResearchMemory, item: dict[str, Any], artifacts_dir: Path
) -> dict[str, Any]:
    parents = [memory.get_population_member(value) for value in item["parent_member_ids"]]
    parent_definitions = [_load_strategy_definition(memory, parent) for parent in parents]
    if item["mode"] == "CROSSOVER":
        proposal = breed_member_proposal(
            parent_a=parents[0],
            parent_b=parents[1],
            child_member_id=item["child_member_id"],
            child_strategy_id=item["child_strategy_id"],
            child_strategy_version=item["child_strategy_version"],
            random_seed=item["random_seed"],
            mutation_overrides=item["mutation"],
            created_by="eami-daily-evolution-loop-v1",
        )
        genome = proposal["genome"]
        action_space = proposal["action_space"]
        target_regimes = proposal["target_regimes"]
        mutation = proposal["mutation"]
        generation = proposal["generation"]
        population_id = proposal["population_id"]
    else:
        parent = parents[0]
        genome = copy.deepcopy(parent["genome"])
        genome.update(copy.deepcopy(item["mutation"]))
        action_space = copy.deepcopy(parent["action_space"])
        target_regimes = copy.deepcopy(parent["target_regimes"])
        mutation = {
            "operator": item["mode"],
            "source": parent["member_id"],
            "changed_genes": sorted(item["mutation"]),
            "details": copy.deepcopy(item["mutation"]),
        }
        generation = int(parent["generation"]) + 1
        population_id = parent["population_id"]

    strategy_payload = _strategy_payload(
        item, parents, parent_definitions, genome, action_space, target_regimes
    )
    strategy = memory.register_strategy_payload(strategy_payload)
    artifacts = _write_child_artifacts(
        artifacts_dir, strategy_payload, strategy["content_sha256"]
    )
    member = memory.register_population_member({
        "member_id": item["child_member_id"],
        "population_id": population_id,
        "generation": generation,
        "strategy_id": item["child_strategy_id"],
        "strategy_version": item["child_strategy_version"],
        "parent_member_ids": item["parent_member_ids"],
        "random_seed": item["random_seed"],
        "genome": genome,
        "action_space": action_space,
        "mutation": mutation,
        "target_regimes": target_regimes,
        "created_by": "eami-daily-evolution-loop-v1",
    })
    return {
        "strategy_id": strategy["strategy_id"],
        "strategy_version": strategy["version"],
        "strategy_sha256": strategy["content_sha256"],
        "member_id": member["member_id"],
        "generation": member["generation"],
        "mode": item["mode"],
        "parent_member_ids": item["parent_member_ids"],
        "current_stage": member["current_stage"],
        "evaluation_status": "PENDING_TIERED_EVALUATION",
        "automatic_promotion": False,
        "order_permission": False,
        **artifacts,
    }


def _render_markdown(report: dict[str, Any]) -> str:
    lines = [
        f"# EAMI 每日演化会话：{report['session_id']}", "",
        f"- 预算：{report['budget_minutes']} 分钟",
        f"- 随机种子：{report['random_seed']}",
        f"- 产生新策略：{report['new_strategy_count']} 个",
        f"- 上次检查点：{report['previous_session_id'] or '无'}",
        "- 当前边界：只完成繁衍与登记；分层实验待运行",
        "- 自动晋级：禁止", "- 订单权限：禁止", "",
        "## 新策略", "",
    ]
    for item in report["new_strategies"]:
        lines.append(
            f"- `{item['strategy_id']}@{item['strategy_version']}` · "
            f"{item['mode']} · 父系 {', '.join(item['parent_member_ids'])} · "
            f"{item['current_stage']}"
        )
    lines.extend([
        "", "## 下一阶段", "",
        "这些子代必须经过兼容性检查、低成本筛选、6状态标准考场和历史 PAPER 回放。一次会话只负责确保研究最终产生新策略，不授予晋级或交易权限。", "",
    ])
    return "\n".join(lines)


def run_daily_evolution(
    *, research_root: Path, budget_minutes: int, random_seed: int,
) -> dict[str, Any]:
    memory = ResearchMemory(research_root)
    memory.initialize()
    count = _candidate_count(budget_minutes)
    session_id = f"daily-evolution-{random_seed}-{budget_minutes}m"
    session_dir = memory.root / "evolution_sessions" / session_id
    plan_path = session_dir / "plan.json"
    report_path = session_dir / "report.json"
    markdown_path = session_dir / "report.md"
    strategy_artifacts = session_dir / "strategies"
    checkpoint_path = memory.root / "daily_evolution_checkpoint.json"

    previous_session_id = None
    if checkpoint_path.is_file():
        checkpoint = json.loads(checkpoint_path.read_text(encoding="utf-8"))
        previous_session_id = checkpoint.get("latest_session_id")
    if plan_path.is_file():
        plan = json.loads(plan_path.read_text(encoding="utf-8"))
        if plan["budget_minutes"] != budget_minutes or plan["random_seed"] != random_seed:
            raise DailyEvolutionError("existing session plan conflicts with request")
    else:
        plan = _build_plan(
            memory=memory,
            session_id=session_id,
            budget_minutes=budget_minutes,
            random_seed=random_seed,
            previous_session_id=previous_session_id,
        )
        _atomic_json(plan_path, plan)

    if report_path.is_file():
        report = json.loads(report_path.read_text(encoding="utf-8"))
    else:
        children = [
            _materialize_candidate(memory, item, strategy_artifacts)
            for item in plan["candidates"]
        ]
        report = {
            "protocol": "eami-daily-evolution-loop/v1",
            "session_id": session_id,
            "completed_at": datetime.now(timezone.utc).isoformat(),
            "budget_minutes": budget_minutes,
            "random_seed": random_seed,
            "previous_session_id": plan.get("previous_session_id"),
            "plan_sha256": plan["plan_sha256"],
            "new_strategy_count": len(children),
            "new_strategies": children,
            "new_hypotheses": [
                f"{item['mode']} may improve or diversify {', '.join(item['parent_member_ids'])}"
                for item in children
            ],
            "evaluation_stage": "PENDING_TIERED_EVALUATION",
            "telegram_status": "NOT_CONNECTED_IN_THIS_MICRO_TASK",
            "automatic_promotion": False,
            "order_permission": False,
        }
        report["report_sha256"] = _sha(_canonical(report).encode("utf-8"))
        _atomic_json(report_path, report)
        markdown_path.write_text(_render_markdown(report), encoding="utf-8", newline="\n")

    try:
        memory.get_simulation(session_id)
    except ResearchMemoryError:
        retained_artifacts = [plan_path, report_path, markdown_path]
        retained_artifacts.extend(sorted(strategy_artifacts.glob("*")))
        memory.record_simulation(
            run_id=session_id,
            run_kind="STRATEGY_REPRODUCTION_SESSION",
            engine="EAMI_DAILY_EVOLUTION_LOOP",
            engine_version="1.0.0",
            artifact_paths=retained_artifacts,
            parameters={
                "budget_minutes": budget_minutes,
                "random_seed": random_seed,
                "candidate_count": count,
            },
            metrics={
                "new_strategy_count": report["new_strategy_count"],
                "evaluation_stage": report["evaluation_stage"],
            },
            status="COMPLETED_REPRODUCTION_PENDING_EVALUATION",
            notes="Session ends with immutable new strategy definitions; no promotion or orders.",
            random_seed=random_seed,
        )

    _atomic_json(checkpoint_path, {
        "protocol": "eami-daily-evolution-checkpoint/v1",
        "latest_session_id": session_id,
        "report_sha256": report["report_sha256"],
        "new_strategy_count": report["new_strategy_count"],
        "automatic_promotion": False,
        "order_permission": False,
    })
    verification = memory.verify()
    if not verification["ok"]:
        raise DailyEvolutionError(f"research memory verification failed: {verification}")
    return {
        **report,
        "plan_path": str(plan_path),
        "report_path": str(report_path),
        "markdown_path": str(markdown_path),
        "checkpoint_path": str(checkpoint_path),
        "research_memory_verified": True,
    }


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--root", type=Path, required=True)
    parser.add_argument("--budget-minutes", type=int, default=90)
    parser.add_argument("--random-seed", type=int, required=True)
    args = parser.parse_args()
    result = run_daily_evolution(
        research_root=args.root,
        budget_minutes=args.budget_minutes,
        random_seed=args.random_seed,
    )
    print(json.dumps(result, ensure_ascii=False, indent=2, sort_keys=True))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())

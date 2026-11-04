"""Manage the persistent strategy library and append-only simulation ledger."""

from __future__ import annotations

import argparse
import json
from pathlib import Path

from .composable_strategy_registry import ComposableStrategyRegistry
from .research_memory import ResearchMemory


def _json_file(path: Path | None) -> dict:
    if path is None:
        return {}
    value = json.loads(path.read_text(encoding="utf-8"))
    if not isinstance(value, dict):
        raise ValueError(f"{path} must contain one JSON object")
    return value


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--root", type=Path, required=True)
    subparsers = parser.add_subparsers(dest="command", required=True)
    subparsers.add_parser("init")
    register = subparsers.add_parser("register-strategy")
    register.add_argument("--file", type=Path, required=True)
    register_catalog = subparsers.add_parser("register-catalog")
    register_catalog.add_argument("--file", type=Path, required=True)
    register_components = subparsers.add_parser("register-component-catalog")
    register_components.add_argument("--file", type=Path, required=True)
    subparsers.add_parser("list-components")
    subparsers.add_parser("list-compositions")
    subparsers.add_parser("list-strategies")
    record = subparsers.add_parser("record-simulation")
    record.add_argument("--run-id", required=True)
    record.add_argument("--run-kind", required=True)
    record.add_argument("--engine", required=True)
    record.add_argument("--engine-version", required=True)
    record.add_argument("--artifact", type=Path, action="append", required=True)
    record.add_argument("--parameters", type=Path)
    record.add_argument("--metrics", type=Path)
    record.add_argument("--status", required=True)
    record.add_argument("--notes", default="")
    record.add_argument("--strategy-id")
    record.add_argument("--strategy-version")
    record.add_argument("--dataset-ref")
    record.add_argument("--random-seed", type=int)
    record.add_argument("--initial-cash", type=float)
    subparsers.add_parser("list-simulations")
    register_member = subparsers.add_parser("register-member")
    register_member.add_argument("--file", type=Path, required=True)
    subparsers.add_parser("list-members")
    record_evaluation = subparsers.add_parser("record-evaluation")
    record_evaluation.add_argument("--file", type=Path, required=True)
    transition_member = subparsers.add_parser("transition-member")
    transition_member.add_argument("--file", type=Path, required=True)
    subparsers.add_parser("verify")
    args = parser.parse_args()
    memory = ResearchMemory(args.root)
    component_registry = ComposableStrategyRegistry(args.root)
    if args.command == "init":
        memory.initialize()
        result = {"root": str(memory.root), "initialized": True}
    elif args.command == "register-strategy":
        result = memory.register_strategy(args.file)
    elif args.command == "register-catalog":
        result = memory.register_strategy_catalog(args.file)
    elif args.command == "register-component-catalog":
        result = component_registry.register_catalog(args.file)
    elif args.command == "list-components":
        result = component_registry.list_components()
    elif args.command == "list-compositions":
        result = component_registry.list_compositions()
    elif args.command == "list-strategies":
        result = memory.list_strategies()
    elif args.command == "record-simulation":
        result = memory.record_simulation(
            run_id=args.run_id, run_kind=args.run_kind, engine=args.engine,
            engine_version=args.engine_version, artifact_paths=args.artifact,
            parameters=_json_file(args.parameters), metrics=_json_file(args.metrics),
            status=args.status, notes=args.notes, strategy_id=args.strategy_id,
            strategy_version=args.strategy_version, dataset_ref=args.dataset_ref,
            random_seed=args.random_seed, initial_cash=args.initial_cash,
        )
    elif args.command == "list-simulations":
        result = memory.list_simulations()
    elif args.command == "register-member":
        result = memory.register_population_member(_json_file(args.file))
    elif args.command == "list-members":
        result = memory.list_population_members()
    elif args.command == "record-evaluation":
        result = memory.record_population_evaluation(_json_file(args.file))
    elif args.command == "transition-member":
        result = memory.transition_population_member(_json_file(args.file))
    else:
        result = memory.verify()
    print(json.dumps(result, ensure_ascii=False, indent=2, sort_keys=True))
    return 0 if not isinstance(result, dict) or result.get("ok", True) else 1


if __name__ == "__main__":
    raise SystemExit(main())

#!/usr/bin/env python3
"""CUDA surrogate-guided evolution for residual-z-score pair candidates."""

from __future__ import annotations

import argparse
import hashlib
import json
import os
import random
import sys
from pathlib import Path
from typing import Any

import yaml

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT / "backend"))

from emergenzix_api.evolution_campaign import (  # noqa: E402
    FITNESS, build_cpu_validation_export, candidate_record, pareto_front,
    qualification_gate, validate_campaign,
)


BOUNDS = {
    "regression_bars": (120.0, 720.0),
    "entry_z": (1.1, 3.5),
    "exit_z": (0.05, 1.0),
}
PARENT = [540.0, 2.0, 0.5]
REGIMES = (
    "MEAN_REVERTING", "WEAK_REVERSION", "RANDOM_WALK", "STRUCTURAL_BREAK",
    "VOLATILITY_SHOCK", "TREND_DIVERGENCE", "FAST_REVERSAL",
    "COMMON_CRASH", "DISORDER",
)


def atomic_json(path: Path, value: object) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    temporary = path.with_suffix(path.suffix + ".tmp")
    temporary.write_text(json.dumps(value, indent=2, sort_keys=True), encoding="utf-8")
    os.replace(temporary, path)


def development_paths(torch: Any, *, seed: int, paths_per_regime: int = 32, bars: int = 1440):
    generator = torch.Generator(device="cuda").manual_seed(seed)
    left_groups, right_groups = [], []
    for regime in REGIMES:
        common = torch.randn((paths_per_regime, bars), generator=generator, device="cuda") * .009
        shock = torch.randn((paths_per_regime, bars), generator=generator, device="cuda") * .008
        phi = {
            "MEAN_REVERTING": .92, "WEAK_REVERSION": .985, "RANDOM_WALK": 1.0,
            "STRUCTURAL_BREAK": .94, "VOLATILITY_SHOCK": .94,
            "TREND_DIVERGENCE": 1.0, "FAST_REVERSAL": .55,
            "COMMON_CRASH": .92, "DISORDER": .88,
        }[regime]
        if regime == "VOLATILITY_SHOCK": shock[:, 850:1100] *= 3.0
        if regime == "COMMON_CRASH": common[:, 900:930] -= .025
        spread = torch.zeros_like(shock)
        for index in range(1, bars):
            local_phi = phi
            if regime == "DISORDER" and index % 180 < 60:
                local_phi = .995
            spread[:, index] = local_phi * spread[:, index - 1] + shock[:, index]
            if regime == "STRUCTURAL_BREAK" and index == 900:
                spread[:, index] += torch.linspace(-.8, .8, paths_per_regime, device="cuda")
            if regime == "TREND_DIVERGENCE" and index > 800:
                spread[:, index] += .0018
        common_log = torch.cumsum(common, dim=1)
        left_groups.append(100 * torch.exp(common_log))
        right_groups.append(100 * torch.exp(common_log + spread.clamp(-4, 4)))
    return torch.cat(left_groups), torch.cat(right_groups)


def rolling_sum(torch: Any, values: Any, window: int):
    prefix = torch.cat((torch.zeros_like(values[:, :1]), values.cumsum(1)), dim=1)
    result = torch.zeros_like(values)
    result[:, window - 1:] = prefix[:, window:] - prefix[:, :-window]
    return result


def evaluate(torch: Any, left: Any, right: Any, vector: list[float]):
    window, entry_z, exit_z = int(round(vector[0])), vector[1], vector[2]
    x, y = left.log(), right.log(); count = float(window)
    sx, sy = rolling_sum(torch, x, window), rolling_sum(torch, y, window)
    sxx = rolling_sum(torch, x * x, window)
    sxy = rolling_sum(torch, x * y, window)
    syy = rolling_sum(torch, y * y, window)
    denominator = sxx - sx * sx / count
    beta = torch.where(denominator > 1e-12, (sxy - sx * sy / count) / denominator, 0.0)
    alpha = (sy - beta * sx) / count
    sse = (syy + count * alpha * alpha + beta * beta * sxx
           + 2 * alpha * beta * sx - 2 * alpha * sy - 2 * beta * sxy).clamp(min=0)
    sigma = torch.sqrt(sse / max(1, window - 2))
    z = torch.where(sigma > 1e-8, (y - alpha - beta * x) / sigma, 0.0)
    direction = torch.zeros(left.shape[0], device="cuda")
    targets = torch.zeros_like(z)
    for index in range(window - 1, left.shape[1]):
        current = z[:, index]
        flat = direction == 0
        direction = torch.where(flat & (current >= entry_z), -1.0, direction)
        direction = torch.where(flat & (current <= -entry_z), 1.0, direction)
        direction = torch.where((direction != 0) & (current.abs() <= exit_z), 0.0, direction)
        targets[:, index] = direction
    start = 720
    held = targets[:, start - 1:-1]
    left_return = left[:, start:] / left[:, start - 1:-1] - 1
    right_return = right[:, start:] / right[:, start - 1:-1] - 1
    changes = torch.cat((held[:, :1].abs(), (held[:, 1:] - held[:, :-1]).abs()), 1)
    net = held * .5 * (right_return - left_return) - changes * .0015
    equity = torch.cumprod(1 + net.clamp(min=-.95), 1)
    total_return = equity[:, -1] - 1
    peak = torch.cummax(equity, 1).values
    drawdown = ((peak - equity) / peak.clamp(min=1e-9)).amax(1)
    turnover = changes.sum(1)
    rebalances = (changes > 1e-8).sum(1).float()
    regime_returns = total_return.reshape(len(REGIMES), -1)
    fitness = {
        "median_return": float(total_return.median().item()),
        "p05_return": float(torch.quantile(total_return, .05).item()),
        "max_drawdown": float(drawdown.max().item()),
        "turnover": float(turnover.mean().item()),
        "regime_coverage": float((regime_returns.median(1).values > 0).float().mean().item()),
    }
    diagnostics = {
        "median_rebalances": float(rebalances.median().item()),
        "active_path_rate": float((rebalances >= 2).float().mean().item()),
    }
    return fitness, diagnostics


def clamp(vector: list[float]) -> list[float]:
    result = [max(low, min(high, value)) for value, (low, high) in zip(vector, BOUNDS.values())]
    result[0] = float(round(result[0])); result[2] = min(result[2], result[1] - .05)
    return result


def parameters(vector: list[float]) -> dict[str, float | int]:
    return {"regression_bars": int(vector[0]), "entry_z": round(vector[1], 8),
            "exit_z": round(vector[2], 8)}


def initial_population(count: int, rng: random.Random):
    spans = [high - low for low, high in BOUNDS.values()]
    result = [(PARENT, ["cointegration-pair-residual-zscore-v1"])]
    while len(result) < count:
        result.append((clamp([base + rng.gauss(0, span * .14)
                              for base, span in zip(PARENT, spans)]),
                       ["cointegration-pair-residual-zscore-v1"]))
    return result


def next_population(torch: Any, history: list[dict[str, Any]], count: int, rng: random.Random):
    names = list(BOUNDS); lows = torch.tensor([BOUNDS[n][0] for n in names], device="cuda")
    highs = torch.tensor([BOUNDS[n][1] for n in names], device="cuda")
    x = torch.tensor([[row["parameters"][n] for n in names] for row in history], device="cuda")
    y = torch.tensor([[row["fitness"][n] for n in FITNESS] for row in history], device="cuda")
    xn = (x - lows) / (highs - lows); mean, std = y.mean(0), y.std(0).clamp(min=1e-6)
    model = torch.nn.Sequential(torch.nn.Linear(3, 64), torch.nn.GELU(),
        torch.nn.Linear(64, 64), torch.nn.GELU(), torch.nn.Linear(64, 5)).cuda()
    optimizer = torch.optim.AdamW(model.parameters(), lr=.01, weight_decay=.001)
    for _ in range(180):
        optimizer.zero_grad(set_to_none=True)
        loss = torch.nn.functional.mse_loss(model(xn), (y - mean) / std)
        loss.backward(); optimizer.step()
    parents = pareto_front(history) or history[-count:]
    spans = [high - low for low, high in BOUNDS.values()]; pool, lineage = [], []
    for _ in range(1024):
        parent = rng.choice(parents); base = [float(parent["parameters"][n]) for n in names]
        pool.append(clamp([value + rng.gauss(0, span * .08) for value, span in zip(base, spans)]))
        lineage.append([parent["candidate_id"]])
    tensor = torch.tensor(pool, device="cuda")
    predictions = model((tensor - lows) / (highs - lows))
    score = (predictions * torch.tensor([1, 1, -1, -1, 1], device="cuda")).mean(1)
    selected, seen = [], set()
    for index in torch.argsort(score, descending=True).tolist():
        key = tuple(pool[index])
        if key in seen: continue
        seen.add(key); selected.append((pool[index], lineage[index]))
        if len(selected) == count: break
    if len(selected) != count: raise RuntimeError("insufficient unique surrogate proposals")
    return selected, float(loss.item())


def run(config_path: Path, output: Path, seed: int) -> None:
    import torch
    if not torch.cuda.is_available(): raise RuntimeError("CUDA is required; CPU fallback is prohibited")
    torch.manual_seed(seed); torch.cuda.manual_seed_all(seed); random.seed(seed)
    campaign = validate_campaign(yaml.safe_load(config_path.read_text(encoding="utf-8")))
    qualification_config = campaign.get("qualification")
    if not isinstance(qualification_config, dict): raise ValueError("qualification gates are required")
    output.mkdir(parents=True, exist_ok=False); atomic_json(output / "campaign.json", campaign)
    state = {"status": "RUNNING", "generation": 0, "campaign_id": campaign["campaign_id"]}
    atomic_json(output / "state.json", state)
    left, right = development_paths(torch, seed=seed); rng = random.Random(seed)
    parent_fitness, parent_diagnostics = evaluate(torch, left, right, PARENT)
    atomic_json(output / "parent-baseline.json", {"parameters": parameters(PARENT),
        "fitness": parent_fitness, "diagnostics": parent_diagnostics})
    population = initial_population(campaign["candidate_budget"], rng); history = []
    environment = {"device": torch.cuda.get_device_name(0), "cuda": torch.version.cuda,
        "torch": torch.__version__, "development_paths": "generated-pair-regimes-v1",
        "development_regimes": list(REGIMES), "paths_per_regime": 32,
        "runner_sha256": hashlib.sha256(Path(__file__).read_bytes()).hexdigest(),
        "campaign_config_sha256": hashlib.sha256(config_path.read_bytes()).hexdigest(),
        "hidden_cpu_data_available": False}
    for generation in range(1, campaign["generation_budget"] + 1):
        records = []
        for ordinal, (vector, parent_ids) in enumerate(population):
            fitness, diagnostics = evaluate(torch, left, right, vector)
            qualification = qualification_gate(fitness=fitness, diagnostics=diagnostics,
                parent_fitness=parent_fitness, **qualification_config)
            records.append(candidate_record(campaign_id=campaign["campaign_id"],
                generation=generation, ordinal=ordinal, parent_ids=parent_ids,
                parameters=parameters(vector), fitness=fitness, diagnostics=diagnostics,
                qualification=qualification, seed=seed + generation * 10_000 + ordinal,
                environment=environment))
        history.extend(records); front_ids = [r["candidate_id"] for r in pareto_front(records)]
        eligible = [r for r in records if r["qualification"]["eligible_for_cpu_blind_validation"]]
        atomic_json(output / "generations" / f"generation-{generation:02d}.json",
            {"generation": generation, "candidate_count": len(records),
             "eligible_count": len(eligible), "pareto_front": front_ids, "candidates": records})
        state.update(generation=generation, candidate_count=len(history), eligible_count=len(eligible))
        atomic_json(output / "state.json", state)
        if generation < campaign["generation_budget"]:
            population, loss = next_population(torch, history, campaign["candidate_budget"], rng)
            state["surrogate_training_loss"] = loss; atomic_json(output / "state.json", state)
    final = history[-campaign["candidate_budget"]:]
    eligible = [r for r in final if r["qualification"]["eligible_for_cpu_blind_validation"]]
    export = build_cpu_validation_export(campaign, eligible)
    packages = output / "candidate-packages"; by_id = {r["candidate_id"]: r for r in eligible}
    for candidate_id in export["candidate_packages"]:
        atomic_json(packages / f"{candidate_id}.json", by_id[candidate_id])
    atomic_json(output / "cpu-blind-validation-queue.json", export)
    atomic_json(output / "state.json", {**state, "status": "COMPLETED",
        "cpu_queue_status": export["status"], "cpu_export_id": export["export_id"],
        "automatic_promotion": False})


def main() -> None:
    parser = argparse.ArgumentParser(); parser.add_argument("--config", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True); parser.add_argument("--seed", type=int, default=20261105)
    args = parser.parse_args(); run(args.config, args.output, args.seed)


if __name__ == "__main__": main()

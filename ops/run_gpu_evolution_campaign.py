#!/usr/bin/env python3
"""Run a bounded, CUDA-only TSMOM evolution campaign.

The GPU sees generated development regimes only. It writes frozen candidate
packages for a separate CPU blind-validation process and cannot promote or
execute a strategy.
"""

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
    validate_campaign,
)


BOUNDS = {
    "momentum_lookback": (360.0, 720.0),
    "efficiency_window": (60.0, 240.0),
    "efficiency_threshold": (0.08, 0.42),
    "volatility_window": (90.0, 300.0),
    "target_volatility": (0.08, 0.24),
}
INTEGER_PARAMETERS = {"momentum_lookback", "efficiency_window", "volatility_window"}
PARENT_VECTOR = [540.0, 120.0, 0.20, 180.0, 0.15]
REGIMES = (
    "TREND_UP", "TREND_DOWN", "RANGE", "FALSE_BREAKOUT", "DISORDER",
    "VOL_CLUSTER", "JUMP", "REVERSAL", "MIXED",
)


def atomic_json(path: Path, value: object) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    temporary = path.with_suffix(path.suffix + ".tmp")
    temporary.write_text(json.dumps(value, indent=2, sort_keys=True), encoding="utf-8")
    os.replace(temporary, path)


def development_paths(torch: Any, *, seed: int, paths_per_regime: int = 32, bars: int = 1080):
    generator = torch.Generator(device="cuda").manual_seed(seed)
    groups = []
    for regime_index, regime in enumerate(REGIMES):
        noise = torch.randn((paths_per_regime, bars), generator=generator, device="cuda")
        scale = torch.full((paths_per_regime, bars), 0.009, device="cuda")
        drift = torch.zeros((paths_per_regime, bars), device="cuda")
        if regime == "TREND_UP": drift += 0.0010
        elif regime == "TREND_DOWN": drift -= 0.0010
        elif regime == "RANGE":
            noise = noise * 0.45
        elif regime == "FALSE_BREAKOUT":
            drift[:, 500:560] += 0.006; drift[:, 560:650] -= 0.006
        elif regime == "DISORDER":
            scale *= 2.4
        elif regime == "VOL_CLUSTER":
            scale[:, 400:720] *= 3.0
        elif regime == "JUMP":
            jump_at = 520 + regime_index
            noise[:, jump_at] += torch.linspace(-8, 8, paths_per_regime, device="cuda")
        elif regime == "REVERSAL":
            drift[:, :540] += 0.0012; drift[:, 540:] -= 0.0012
        else:
            drift[:, 360:720] += 0.0008; drift[:, 720:] -= 0.0005
        log_returns = drift + noise * scale
        groups.append(log_returns)
    returns = torch.cat(groups, dim=0)
    prices = 100.0 * torch.exp(torch.cumsum(returns, dim=1))
    return prices, returns


def _rolling_sum(torch: Any, values: Any, window: int):
    prefix = torch.cat((torch.zeros_like(values[:, :1]), torch.cumsum(values, dim=1)), dim=1)
    result = torch.zeros_like(values)
    result[:, window - 1:] = prefix[:, window:] - prefix[:, :-window]
    return result


def evaluate_vector(torch: Any, prices: Any, returns: Any, vector: list[float]) -> dict[str, float]:
    momentum, efficiency_window, threshold, vol_window, target_vol = vector
    momentum = int(round(momentum)); efficiency_window = int(round(efficiency_window))
    vol_window = int(round(vol_window))
    absolute_returns = returns.abs()
    path_length = _rolling_sum(torch, absolute_returns, efficiency_window)
    displacement = torch.zeros_like(prices)
    displacement[:, efficiency_window:] = (
        torch.log(prices[:, efficiency_window:] / prices[:, :-efficiency_window]).abs()
    )
    efficiency = torch.where(path_length > 0, displacement / path_length, torch.zeros_like(path_length))
    positive = torch.zeros_like(prices, dtype=torch.bool)
    positive[:, momentum:] = prices[:, momentum:] > prices[:, :-momentum]
    squared = _rolling_sum(torch, returns * returns, vol_window)
    total = _rolling_sum(torch, returns, vol_window)
    variance = torch.clamp(squared / vol_window - (total / vol_window) ** 2, min=0)
    realized = torch.sqrt(variance) * (6 * 365) ** 0.5
    scale = torch.where(realized > 0, torch.clamp(target_vol / realized, max=1.0), 0.0)
    exposure = (positive & (efficiency >= threshold)).float() * scale
    start = max(momentum, efficiency_window, vol_window, 720)
    held = exposure[:, start - 1:-1]
    market = returns[:, start:]
    changes = torch.cat((held[:, :1].abs(), (held[:, 1:] - held[:, :-1]).abs()), dim=1)
    net = held * market - changes * 0.0015
    equity = torch.cumprod(1.0 + torch.clamp(net, min=-0.95), dim=1)
    total_return = equity[:, -1] - 1.0
    peak = torch.cummax(equity, dim=1).values
    drawdown = ((peak - equity) / torch.clamp(peak, min=1e-9)).amax(dim=1)
    turnover = changes.sum(dim=1)
    regime_returns = total_return.reshape(len(REGIMES), -1)
    coverage = (regime_returns.median(dim=1).values > 0).float().mean()
    return {
        "median_return": float(total_return.median().item()),
        "p05_return": float(torch.quantile(total_return, 0.05).item()),
        "max_drawdown": float(drawdown.max().item()),
        "turnover": float(turnover.mean().item()),
        "regime_coverage": float(coverage.item()),
    }


def clamp_vector(vector: list[float]) -> list[float]:
    result = []
    for value, (name, (low, high)) in zip(vector, BOUNDS.items()):
        bounded = max(low, min(high, value))
        result.append(float(round(bounded)) if name in INTEGER_PARAMETERS else float(bounded))
    return result


def vector_parameters(vector: list[float]) -> dict[str, float | int]:
    return {
        name: int(value) if name in INTEGER_PARAMETERS else round(value, 8)
        for name, value in zip(BOUNDS, vector)
    }


def initial_population(count: int, rng: random.Random) -> list[tuple[list[float], list[str]]]:
    result = [(PARENT_VECTOR, ["tsmom-range-vol15-540"])]
    spans = [high - low for low, high in BOUNDS.values()]
    while len(result) < count:
        vector = [base + rng.gauss(0, span * .12) for base, span in zip(PARENT_VECTOR, spans)]
        result.append((clamp_vector(vector), ["tsmom-range-vol15-540"]))
    return result


def next_population(torch: Any, history: list[dict[str, Any]], count: int, rng: random.Random):
    names = list(BOUNDS)
    lows = torch.tensor([BOUNDS[name][0] for name in names], device="cuda")
    highs = torch.tensor([BOUNDS[name][1] for name in names], device="cuda")
    x = torch.tensor([[row["parameters"][name] for name in names] for row in history], device="cuda")
    y = torch.tensor([[row["fitness"][name] for name in FITNESS] for row in history], device="cuda")
    xn = (x - lows) / (highs - lows)
    y_mean, y_std = y.mean(0), y.std(0).clamp(min=1e-6)
    yn = (y - y_mean) / y_std
    model = torch.nn.Sequential(
        torch.nn.Linear(len(names), 64), torch.nn.GELU(), torch.nn.Linear(64, 64),
        torch.nn.GELU(), torch.nn.Linear(64, len(FITNESS)),
    ).cuda()
    optimizer = torch.optim.AdamW(model.parameters(), lr=.01, weight_decay=.001)
    for _ in range(180):
        optimizer.zero_grad(set_to_none=True)
        loss = torch.nn.functional.mse_loss(model(xn), yn)
        loss.backward(); optimizer.step()
    front = pareto_front(history)
    parents = front or history[-min(count, len(history)):]
    pool_vectors, pool_parent_ids = [], []
    spans = [high - low for low, high in BOUNDS.values()]
    for _ in range(1024):
        parent = rng.choice(parents)
        base = [float(parent["parameters"][name]) for name in names]
        vector = clamp_vector([value + rng.gauss(0, span * .08) for value, span in zip(base, spans)])
        pool_vectors.append(vector); pool_parent_ids.append([parent["candidate_id"]])
    pool = torch.tensor(pool_vectors, device="cuda")
    predictions = model((pool - lows) / (highs - lows))
    direction = torch.tensor([1, 1, -1, -1, 1], device="cuda")
    score = (predictions * direction).mean(1)
    order = torch.argsort(score, descending=True).tolist()
    selected, seen = [], set()
    for index in order:
        key = tuple(pool_vectors[index])
        if key in seen: continue
        seen.add(key); selected.append((pool_vectors[index], pool_parent_ids[index]))
        if len(selected) == count: break
    if len(selected) != count:
        raise RuntimeError("surrogate could not produce a full unique generation")
    return selected, float(loss.item())


def run(config_path: Path, output: Path, seed: int) -> None:
    import torch

    if not torch.cuda.is_available():
        raise RuntimeError("CUDA is required; CPU fallback is prohibited for this campaign")
    torch.manual_seed(seed); torch.cuda.manual_seed_all(seed); random.seed(seed)
    raw = yaml.safe_load(config_path.read_text(encoding="utf-8"))
    campaign = validate_campaign(raw)
    output.mkdir(parents=True, exist_ok=False)
    atomic_json(output / "campaign.json", campaign)
    state = {"status": "RUNNING", "generation": 0, "campaign_id": campaign["campaign_id"]}
    atomic_json(output / "state.json", state)
    prices, returns = development_paths(torch, seed=seed)
    rng = random.Random(seed)
    population = initial_population(campaign["candidate_budget"], rng)
    history: list[dict[str, Any]] = []
    environment = {
        "device": str(torch.cuda.get_device_name(0)), "cuda": torch.version.cuda,
        "torch": torch.__version__, "development_paths": "generated-regimes-v1",
        "development_regimes": list(REGIMES), "paths_per_regime": 32,
        "runner_sha256": hashlib.sha256(Path(__file__).read_bytes()).hexdigest(),
        "campaign_config_sha256": hashlib.sha256(config_path.read_bytes()).hexdigest(),
        "hidden_cpu_data_available": False,
    }
    for generation in range(1, campaign["generation_budget"] + 1):
        generation_records = []
        for ordinal, (vector, parent_ids) in enumerate(population):
            fitness = evaluate_vector(torch, prices, returns, vector)
            generation_records.append(candidate_record(
                campaign_id=campaign["campaign_id"], generation=generation, ordinal=ordinal,
                parent_ids=parent_ids, parameters=vector_parameters(vector), fitness=fitness,
                seed=seed + generation * 10_000 + ordinal, environment=environment,
            ))
        history.extend(generation_records)
        front_ids = [row["candidate_id"] for row in pareto_front(generation_records)]
        atomic_json(output / "generations" / f"generation-{generation:02d}.json", {
            "generation": generation, "candidate_count": len(generation_records),
            "pareto_front": front_ids, "candidates": generation_records,
        })
        state = {**state, "generation": generation, "candidate_count": len(history),
                 "pareto_count": len(front_ids)}
        atomic_json(output / "state.json", state)
        if generation < campaign["generation_budget"]:
            population, surrogate_loss = next_population(torch, history, campaign["candidate_budget"], rng)
            state["surrogate_training_loss"] = surrogate_loss
            atomic_json(output / "state.json", state)
    final_generation = history[-campaign["candidate_budget"]:]
    export = build_cpu_validation_export(campaign, final_generation)
    packages = output / "candidate-packages"
    by_id = {row["candidate_id"]: row for row in final_generation}
    for candidate_id in export["candidate_packages"]:
        atomic_json(packages / f"{candidate_id}.json", by_id[candidate_id])
    atomic_json(output / "cpu-blind-validation-queue.json", export)
    atomic_json(output / "state.json", {**state, "status": "COMPLETED",
                "cpu_export_id": export["export_id"], "automatic_promotion": False})


def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument("--config", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--seed", type=int, default=20261105)
    args = parser.parse_args()
    run(args.config, args.output, args.seed)


if __name__ == "__main__":
    main()

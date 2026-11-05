#!/usr/bin/env python3
"""CUDA-only evolution of research Avellaneda--Stoikov parameters."""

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
    "risk_aversion_gamma": (.05, 2.0),
    "risk_horizon_steps": (12.0, 144.0),
    "minimum_spread_bps": (2.0, 50.0),
    "max_inventory": (2.0, 12.0),
}
PARENT = [.35, 48.0, 10.0, 4.0]
MARKET_FILL_DECAY_KAPPA = 400.0
MARKET_BASE_INTENSITY = .35
REGIMES = (
    "CALM_TWO_SIDED", "TREND_UP", "TREND_DOWN", "VOLATILITY_CLUSTER",
    "JUMP", "TOXIC_BUY_FLOW", "TOXIC_SELL_FLOW", "LIQUIDITY_DROUGHT",
    "DISORDER",
)


def atomic_json(path: Path, value: object) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    temporary = path.with_suffix(path.suffix + ".tmp")
    temporary.write_text(json.dumps(value, indent=2, sort_keys=True), encoding="utf-8")
    os.replace(temporary, path)


def development_paths(torch: Any, *, seed: int, paths_per_regime: int = 32, bars: int = 720):
    generator = torch.Generator(device="cuda").manual_seed(seed)
    mids, flows, liquidity = [], [], []
    for regime in REGIMES:
        noise = torch.randn((paths_per_regime, bars - 1), generator=generator, device="cuda")
        scale = torch.full_like(noise, .0015)
        drift = torch.zeros_like(noise)
        flow = torch.zeros_like(noise)
        liquid = torch.ones_like(noise)
        if regime == "TREND_UP": drift += .00045; flow += .35
        if regime == "TREND_DOWN": drift -= .00045; flow -= .35
        if regime == "VOLATILITY_CLUSTER": scale[:, 240:520] *= 4
        if regime == "JUMP":
            noise[:, 180] += 8; noise[:, 430] -= 10
        if regime == "TOXIC_BUY_FLOW": drift += .0003; flow += .9
        if regime == "TOXIC_SELL_FLOW": drift -= .0003; flow -= .9
        if regime == "LIQUIDITY_DROUGHT": liquid[:, 260:520] = .12
        if regime == "DISORDER":
            scale *= 2.5
            flow = torch.tanh(torch.randn(flow.shape, generator=generator, device="cuda") * 1.5)
            liquid[:, 180:300] = .2
        returns = drift + noise * scale
        mids.append(100 * torch.exp(torch.cat((torch.zeros((paths_per_regime, 1), device="cuda"),
                                                returns.cumsum(1)), 1)))
        flows.append(flow); liquidity.append(liquid)
    mid = torch.cat(mids); flow = torch.cat(flows); liquid = torch.cat(liquidity)
    bid_uniform = torch.rand(flow.shape, generator=generator, device="cuda")
    ask_uniform = torch.rand(flow.shape, generator=generator, device="cuda")
    return mid, flow, liquid, bid_uniform, ask_uniform


def rolling_volatility(torch: Any, mid: Any, window: int = 48):
    returns = torch.log(mid[:, 1:] / mid[:, :-1])
    prefix = torch.cat((torch.zeros_like(returns[:, :1]), returns.cumsum(1)), 1)
    squared = torch.cat((torch.zeros_like(returns[:, :1]), (returns * returns).cumsum(1)), 1)
    result = torch.full_like(returns, .001)
    for index in range(1, returns.shape[1] + 1):
        start = max(0, index - window); count = index - start
        if count >= 2:
            total = prefix[:, index] - prefix[:, start]
            total_squared = squared[:, index] - squared[:, start]
            variance = ((total_squared - total * total / count) / (count - 1)).clamp(min=1e-12)
            result[:, index - 1] = variance.sqrt()
    return result


def evaluate(torch: Any, inputs: tuple[Any, ...], vector: list[float]):
    mid, flow, liquidity, bid_uniform, ask_uniform, sigma = inputs
    gamma, risk_horizon, minimum_spread_bps, max_inventory = vector
    kappa = MARKET_FILL_DECAY_KAPPA
    max_inventory = int(round(max_inventory)); paths, steps = flow.shape
    inventory = torch.zeros(paths, device="cuda")
    cash = torch.zeros(paths, device="cuda")
    fills = torch.zeros(paths, device="cuda")
    turnover = torch.zeros(paths, device="cuda")
    limit_hits = torch.zeros(paths, device="cuda")
    adverse = torch.zeros(paths, device="cuda")
    peak = torch.zeros(paths, device="cuda"); max_drawdown = torch.zeros(paths, device="cuda")
    max_abs_inventory = torch.zeros(paths, device="cuda")
    for index in range(steps):
        current = mid[:, index]; remaining = min(float(steps - index), risk_horizon)
        reservation = torch.log(current) - inventory * gamma * sigma[:, index].square() * remaining
        spread = gamma * sigma[:, index].square() * remaining + 2 / gamma * torch.log(
            torch.tensor(1 + gamma / kappa, device="cuda"))
        spread = torch.maximum(spread, torch.tensor(minimum_spread_bps * 1e-4, device="cuda"))
        bid = torch.exp(reservation - spread / 2); ask = torch.exp(reservation + spread / 2)
        bid_distance = torch.log(current / bid).clamp(min=0)
        ask_distance = torch.log(ask / current).clamp(min=0)
        bid_rate = MARKET_BASE_INTENSITY * liquidity[:, index] * torch.exp(-kappa * bid_distance) * (1 - .75 * flow[:, index])
        ask_rate = MARKET_BASE_INTENSITY * liquidity[:, index] * torch.exp(-kappa * ask_distance) * (1 + .75 * flow[:, index])
        buy_requested = bid_uniform[:, index] < 1 - torch.exp(-bid_rate.clamp(min=0))
        sell_requested = ask_uniform[:, index] < 1 - torch.exp(-ask_rate.clamp(min=0))
        buy = buy_requested & (inventory < max_inventory)
        inventory = inventory + buy.float(); cash = cash - buy.float() * bid * 1.0002
        turnover += buy.float() * bid; fills += buy.float()
        adverse += buy.float() * (bid - mid[:, index + 1]).clamp(min=0)
        sell = sell_requested & (inventory > -max_inventory)
        inventory = inventory - sell.float(); cash = cash + sell.float() * ask * .9998
        turnover += sell.float() * ask; fills += sell.float()
        adverse += sell.float() * (mid[:, index + 1] - ask).clamp(min=0)
        limit_hits += (buy_requested & ~buy).float() + (sell_requested & ~sell).float()
        equity = cash + inventory * mid[:, index + 1]
        peak = torch.maximum(peak, equity); max_drawdown = torch.maximum(max_drawdown, peak - equity)
        max_abs_inventory = torch.maximum(max_abs_inventory, inventory.abs())
    capital = mid[:, 0] * max_inventory
    returns = (cash + inventory * mid[:, -1]) / capital
    drawdowns = max_drawdown / capital
    normalized_turnover = turnover / capital
    regime_returns = returns.reshape(len(REGIMES), -1)
    fitness = {
        "median_return": float(returns.median().item()),
        "p05_return": float(torch.quantile(returns, .05).item()),
        "max_drawdown": float(drawdowns.max().item()),
        "turnover": float(normalized_turnover.mean().item()),
        "regime_coverage": float((regime_returns.median(1).values > 0).float().mean().item()),
    }
    diagnostics = {
        "median_rebalances": float(fills.median().item()),
        "active_path_rate": float((fills >= 20).float().mean().item()),
        "median_terminal_inventory_abs": float(inventory.abs().median().item()),
        "inventory_limit_hit_rate": float((limit_hits > 0).float().mean().item()),
        "max_inventory_breach": float((max_abs_inventory > max_inventory).any().item()),
        "median_adverse_selection_loss": float((adverse / capital).median().item()),
    }
    return fitness, diagnostics


def clamp(vector: list[float]) -> list[float]:
    result = [max(low, min(high, value)) for value, (low, high) in zip(vector, BOUNDS.values())]
    result[1] = float(round(result[1])); result[3] = float(round(result[3])); return result


def parameters(vector: list[float]) -> dict[str, float | int]:
    return {"risk_aversion_gamma": round(vector[0], 8), "risk_horizon_steps": int(round(vector[1])),
            "minimum_spread_bps": round(vector[2], 8), "max_inventory": int(round(vector[3]))}


def initial_population(count: int, rng: random.Random):
    spans = [high - low for low, high in BOUNDS.values()]
    result = [(PARENT, ["avellaneda-stoikov-baseline-v1"])]
    while len(result) < count:
        result.append((clamp([base + rng.gauss(0, span * .14) for base, span in zip(PARENT, spans)]),
                       ["avellaneda-stoikov-baseline-v1"]))
    return result


def next_population(torch: Any, history: list[dict[str, Any]], count: int, rng: random.Random):
    names = list(BOUNDS); lows = torch.tensor([BOUNDS[n][0] for n in names], device="cuda")
    highs = torch.tensor([BOUNDS[n][1] for n in names], device="cuda")
    x = torch.tensor([[row["parameters"][n] for n in names] for row in history], device="cuda")
    y = torch.tensor([[row["fitness"][n] for n in FITNESS] for row in history], device="cuda")
    xn = (x - lows) / (highs - lows); mean, std = y.mean(0), y.std(0).clamp(min=1e-6)
    model = torch.nn.Sequential(torch.nn.Linear(4, 64), torch.nn.GELU(),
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
    atomic_json(output / "state.json", {"status": "RUNNING", "generation": 0,
                                          "campaign_id": campaign["campaign_id"]})
    raw_inputs = development_paths(torch, seed=seed)
    inputs = (*raw_inputs, rolling_volatility(torch, raw_inputs[0]))
    rng = random.Random(seed); parent_fitness, parent_diagnostics = evaluate(torch, inputs, PARENT)
    atomic_json(output / "parent-baseline.json", {"parameters": parameters(PARENT),
        "fitness": parent_fitness, "diagnostics": parent_diagnostics})
    population = initial_population(campaign["candidate_budget"], rng); history = []
    environment = {"device": torch.cuda.get_device_name(0), "cuda": torch.version.cuda,
        "torch": torch.__version__, "development_paths": "generated-market-making-regimes-v1",
        "development_regimes": list(REGIMES), "paths_per_regime": 32,
        "fill_model": "synthetic-bernoulli-exponential-distance-v1",
        "market_fill_decay_kappa": MARKET_FILL_DECAY_KAPPA,
        "market_base_intensity": MARKET_BASE_INTENSITY,
        "runner_sha256": hashlib.sha256(Path(__file__).read_bytes()).hexdigest(),
        "campaign_config_sha256": hashlib.sha256(config_path.read_bytes()).hexdigest(),
        "hidden_cpu_data_available": False, "order_permission": False}
    state: dict[str, Any] = {"status": "RUNNING", "generation": 0,
                             "campaign_id": campaign["campaign_id"]}
    for generation in range(1, campaign["generation_budget"] + 1):
        records = []
        for ordinal, (vector, parent_ids) in enumerate(population):
            fitness, diagnostics = evaluate(torch, inputs, vector)
            qualification = qualification_gate(fitness=fitness, diagnostics=diagnostics,
                parent_fitness=parent_fitness, **qualification_config)
            qualification["checks"]["inventory_hard_limit"] = diagnostics["max_inventory_breach"] == 0
            qualification["eligible_for_cpu_blind_validation"] = all(qualification["checks"].values())
            records.append(candidate_record(campaign_id=campaign["campaign_id"],
                generation=generation, ordinal=ordinal, parent_ids=parent_ids,
                parameters=parameters(vector), fitness=fitness, diagnostics=diagnostics,
                qualification=qualification, seed=seed + generation * 10_000 + ordinal,
                environment=environment))
        history.extend(records); eligible = [r for r in records if r["qualification"]["eligible_for_cpu_blind_validation"]]
        atomic_json(output / "generations" / f"generation-{generation:02d}.json",
            {"generation": generation, "candidate_count": len(records), "eligible_count": len(eligible),
             "pareto_front": [r["candidate_id"] for r in pareto_front(records)], "candidates": records})
        state.update(generation=generation, candidate_count=len(history), eligible_count=len(eligible))
        atomic_json(output / "state.json", state)
        if generation < campaign["generation_budget"]:
            population, loss = next_population(torch, history, campaign["candidate_budget"], rng)
            state["surrogate_training_loss"] = loss; atomic_json(output / "state.json", state)
    final = history[-campaign["candidate_budget"]:]
    eligible = [r for r in final if r["qualification"]["eligible_for_cpu_blind_validation"]]
    export = build_cpu_validation_export(campaign, eligible)
    by_id = {r["candidate_id"]: r for r in eligible}
    for candidate_id in export["candidate_packages"]:
        atomic_json(output / "candidate-packages" / f"{candidate_id}.json", by_id[candidate_id])
    atomic_json(output / "cpu-blind-validation-queue.json", export)
    atomic_json(output / "state.json", {**state, "status": "COMPLETED",
        "cpu_queue_status": export["status"], "cpu_export_id": export["export_id"],
        "automatic_promotion": False, "order_permission": False})


def main() -> None:
    parser = argparse.ArgumentParser(); parser.add_argument("--config", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True); parser.add_argument("--seed", type=int, default=20261105)
    args = parser.parse_args(); run(args.config, args.output, args.seed)


if __name__ == "__main__": main()

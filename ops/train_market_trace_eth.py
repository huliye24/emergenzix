#!/usr/bin/env python3
"""GPU PAPER research for ETH market-trace features and costed simulation.

This experiment predicts a fixed four-hour return from causally available
spot/perpetual/OI evidence. It cannot identify whether new OI is long or short.
The chronological test is evaluated once after validation-only selection.
"""

from __future__ import annotations

import argparse
import gzip
import hashlib
import json
import math
import random
import time
from pathlib import Path

import numpy as np


LOOKBACK = 16
HOLD = 16
DELAY = 2
ROUND_TRIP_COST = 0.003  # 0.075% fee + 0.075% slippage per side


def load_verified(data: Path) -> tuple[list[dict], dict]:
    manifest = json.loads(data.with_suffix(".manifest.json").read_text())
    if (manifest.get("protocol") != "eth-market-trace-15m-v1"
            or manifest.get("order_permission") is not False
            or hashlib.sha256(data.read_bytes()).hexdigest() != manifest.get("data_sha256")):
        raise ValueError("unverified research dataset")
    with gzip.open(data, "rt", encoding="utf-8") as stream:
        rows = [json.loads(line) for line in stream]
    if len(rows) != manifest["rows"] or any(
        b["open_ms"] - a["open_ms"] != 900_000 for a, b in zip(rows, rows[1:])
    ):
        raise ValueError("dataset has missing or duplicate candles")
    if any(row["available_ms"] != row["open_ms"] + DELAY * 900_000
           for row in rows):
        raise ValueError("OI availability lag changed")
    return rows, manifest


def features(rows: list[dict]) -> np.ndarray:
    result = []
    for i, row in enumerate(rows):
        prev = rows[max(0, i - 1)]
        buy, sell = row["spot_buy_usdt"], row["spot_sell_usdt"]
        fbuy, fsell = row["perp_buy_usdt"], row["perp_sell_usdt"]
        oi = row["oi_eth"]
        prior_oi = prev["oi_eth"]
        result.append([
            math.log(row["close"] / prev["close"]),
            math.log(row["high"] / row["low"]),
            (buy - sell) / (buy + sell),
            math.log1p(buy + sell),
            (fbuy - fsell) / (fbuy + fsell),
            math.log1p(fbuy + fsell),
            math.log(oi / prior_oi) if oi and prior_oi else 0.0,
        ])
    array = np.asarray(result, dtype=np.float32)
    if not np.isfinite(array).all():
        raise ValueError("nonfinite market feature")
    return array


def examples(rows: list[dict]) -> tuple[np.ndarray, np.ndarray, np.ndarray, np.ndarray]:
    signal = features(rows)
    x, y, indices, entry_time = [], [], [], []
    for i in range(LOOKBACK - 1, len(rows) - DELAY - HOLD):
        entry = i + DELAY
        exit_ = entry + HOLD
        x.append(signal[i - LOOKBACK + 1:i + 1])
        y.append(math.log(rows[exit_]["open"] / rows[entry]["open"]))
        indices.append(i)
        entry_time.append(rows[entry]["open_ms"])
    return (np.asarray(x), np.asarray(y, dtype=np.float32),
            np.asarray(indices), np.asarray(entry_time))


def chronological_split(n: int) -> tuple[np.ndarray, np.ndarray, np.ndarray]:
    first, second = int(n * .60), int(n * .80)
    train = np.arange(0, first - HOLD)
    valid = np.arange(first, second - HOLD)
    test = np.arange(second, n)
    if min(len(train), len(valid), len(test)) < 100:
        raise ValueError("insufficient disjoint chronological examples")
    return train, valid, test


def simulate(predictions: np.ndarray, realized: np.ndarray,
             thresholds: np.ndarray, *, cost=ROUND_TRIP_COST) -> dict:
    if not (len(predictions) == len(realized) == len(thresholds)):
        raise ValueError("simulation arrays differ in length")
    equity, peak, drawdown, trades = 1.0, 1.0, 0.0, []
    i = 0
    while i < len(predictions):
        direction = int(np.sign(predictions[i])) if abs(predictions[i]) >= thresholds[i] else 0
        if direction:
            gross = direction * (math.exp(float(realized[i])) - 1)
            net = gross - cost
            equity *= max(0.0, 1 + net)
            peak = max(peak, equity)
            drawdown = max(drawdown, 1 - equity / peak)
            trades.append(net)
            i += HOLD  # one position at a time; no overlapping 4h bets
        else:
            i += 1
    return {"net_return": equity - 1, "max_drawdown": drawdown,
            "trades": len(trades), "win_rate": sum(t > 0 for t in trades) / len(trades)
            if trades else 0.0, "exposure_fraction": min(1.0, len(trades) * HOLD / len(predictions))}


def train_candidate(x, y, train, valid, *, seed: int, width: int,
                    max_epochs: int, deadline: float):
    import torch
    torch.manual_seed(seed)
    random.seed(seed)
    device = torch.device("cuda")
    if not torch.cuda.is_available():
        raise RuntimeError("CUDA GPU is required")
    network = torch.nn.Sequential(
        torch.nn.Flatten(), torch.nn.Linear(x.shape[1] * x.shape[2], width),
        torch.nn.GELU(), torch.nn.Linear(width, width), torch.nn.GELU(),
        torch.nn.Linear(width, 1)).to(device)
    optimizer = torch.optim.AdamW(network.parameters(), lr=0.0005, weight_decay=0.01)
    tx, ty = torch.tensor(x[train], device=device), torch.tensor(y[train, None], device=device)
    vx, vy = torch.tensor(x[valid], device=device), torch.tensor(y[valid, None], device=device)
    best_loss, best_state, stale, best_epoch = float("inf"), None, 0, 0
    for epoch in range(max_epochs):
        if time.monotonic() >= deadline:
            break
        network.train()
        for batch in torch.randperm(len(tx), device=device).split(256):
            error = torch.nn.functional.huber_loss(network(tx[batch]), ty[batch])
            optimizer.zero_grad()
            error.backward()
            optimizer.step()
        network.eval()
        with torch.no_grad():
            loss = torch.nn.functional.huber_loss(network(vx), vy).item()
        if loss < best_loss - 1e-8:
            best_loss, stale, best_epoch = loss, 0, epoch + 1
            best_state = {k: v.detach().cpu().clone() for k, v in network.state_dict().items()}
        else:
            stale += 1
        if stale >= 20:
            break
    if best_state is None:
        raise RuntimeError("training deadline reached before an epoch completed")
    network.load_state_dict(best_state)
    return network, {"seed": seed, "width": width, "best_epoch": best_epoch,
                     "valid_huber": best_loss}


def predict(network, x: np.ndarray) -> np.ndarray:
    import torch
    network.eval()
    with torch.no_grad():
        return network(torch.tensor(x, device="cuda")).cpu().numpy().ravel()


def run(data: Path, output: Path, hours: float, max_candidates: int) -> dict:
    rows, manifest = load_verified(data)
    x, y, indices, times = examples(rows)
    train, valid, test = chronological_split(len(x))
    mean = x[train].mean(axis=(0, 1), keepdims=True)
    std = np.maximum(x[train].std(axis=(0, 1), keepdims=True), 1e-6)
    x = np.clip((x - mean) / std, -10, 10).astype(np.float32)
    deadline = time.monotonic() + hours * 3600
    candidates = []
    winner = None
    for seed in range(2026111601, 2026111601 + max_candidates):
        if time.monotonic() >= deadline:
            break
        width = (32, 64, 128)[(seed - 2026111601) % 3]
        model, info = train_candidate(x, y, train, valid, seed=seed, width=width,
                                      max_epochs=300, deadline=deadline)
        val_pred = predict(model, x[valid])
        scores = []
        for threshold in (.0025, .005, .0075, .01):
            score = simulate(val_pred, y[valid], np.full(len(valid), threshold))
            scores.append((score["net_return"] - score["max_drawdown"],
                           threshold, score))
        _, threshold, score = max(scores, key=lambda item: item[0])
        info.update({"threshold": threshold, "validation": score})
        candidates.append(info)
        rank = (score["net_return"] - score["max_drawdown"],
                -info["valid_huber"])
        if winner is None or rank > winner[0]:
            winner = (rank, model, info)
    if winner is None:
        raise RuntimeError("no candidate completed")
    selected = winner[2]
    test_pred = predict(winner[1], x[test])
    model_result = simulate(test_pred, y[test],
                            np.full(len(test), selected["threshold"]))
    always_long = simulate(np.ones(len(test)), y[test], np.zeros(len(test)))
    always_short = simulate(-np.ones(len(test)), y[test], np.zeros(len(test)))
    # A predeclared observable rule: sell-heavy spot + rising OI + falling price.
    raw = features(rows)
    rule = np.asarray([-1.0 if raw[i, 2] < -.04 and raw[i, 6] > .001
                       and raw[i, 0] < 0 else 0.0 for i in indices[test]])
    rule_result = simulate(rule, y[test], np.full(len(test), .5))
    output.mkdir(parents=True, exist_ok=True)
    import torch
    checkpoint = output / "model.pt"
    torch.save({"state_dict": winner[1].state_dict(), "feature_mean": mean,
                "feature_std": std, "selected": selected}, checkpoint)
    model_sha256 = hashlib.sha256(checkpoint.read_bytes()).hexdigest()
    report = {"protocol": "eth-market-trace-gpu-research-v1", "mode": "PAPER_RESEARCH",
              "data_sha256": manifest["data_sha256"], "data_rows": len(rows),
              "feature_semantics": "spot/perp taker flow, price, period-end OI; one-bar OI lag",
              "label": "next available open to open 4h return",
              "cost_round_trip_fraction": ROUND_TRIP_COST,
              "funding_included": False, "short_borrow_included": False,
              "drawdown_marked_at_exits_only": True,
              "split": {"train": len(train), "validation": len(valid), "test": len(test),
                        "test_first_entry_ms": int(times[test[0]]),
                        "test_last_entry_ms": int(times[test[-1]])},
              "selection": selected, "candidates": candidates,
              "test_once": {"model": model_result, "predeclared_rule": rule_result,
                            "always_long": always_long, "always_short": always_short},
              "model_sha256": model_sha256,
              "automatic_promotion": False, "position_permission": False,
              "order_permission": False}
    (output / "report.json").write_text(json.dumps(report, indent=2, sort_keys=True,
                                                  allow_nan=False) + "\n")
    return report


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--data", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--hours", type=float, default=5.0)
    parser.add_argument("--max-candidates", type=int, default=36)
    args = parser.parse_args()
    if not 0 < args.hours <= 5 or not 1 <= args.max_candidates <= 36:
        raise ValueError("training budget exceeds research limit")
    print(json.dumps(run(args.data, args.output, args.hours, args.max_candidates),
                     sort_keys=True))


if __name__ == "__main__":
    main()

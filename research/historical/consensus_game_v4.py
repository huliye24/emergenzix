#!/usr/bin/env python3
"""Consensus game v2: margin, liquidation, risk-constrained OurAgent.

Synthetic research only. No orders. Player rules are deliberately explicit and
falsifiable; this is not a price forecast.
"""
from __future__ import annotations

import argparse
import json
import math
import random
import statistics
from pathlib import Path
from typing import Any

PHASES = ("DISAGREEMENT", "SEED", "EARLY", "VALIDATION",
          "REINFORCEMENT", "FRAGILE", "DIVERGENCE", "UNWIND")


def clip(x: float, lo: float = -1.0, hi: float = 1.0) -> float:
    return max(lo, min(hi, x))


def running_mean(xs: list[float], n: int) -> float:
    return sum(xs[-n:]) / min(n, len(xs)) if xs else 0.0


class Agent:
    def __init__(self, name: str, capital: float, leverage: float = 1.0,
                 maintenance: float = 0.10):
        self.name = name
        self.capital = capital
        self.cash = capital
        self.qty = 0.0
        self.target = 0.0
        self.leverage = leverage
        self.maintenance = maintenance
        self.liquidated = False
        self.liquidations = 0

    def equity(self, price: float) -> float:
        return self.cash + self.qty * price

    def rebalance(self, target: float, price: float, fee_rate: float = 0.0) -> float:
        if self.liquidated:
            target = 0.0
        self.target = clip(target)
        eq = self.equity(price)
        if eq <= 0:
            target_qty = 0.0
        else:
            notional = min(abs(self.target) * self.capital * self.leverage,
                           eq * self.leverage)
            target_qty = math.copysign(notional, self.target) / price if self.target else 0.0
        delta = target_qty - self.qty
        self.qty = target_qty
        self.cash -= delta * price + abs(delta) * price * fee_rate
        return delta * price

    def liquidate_if_needed(self, price: float, fee_rate: float = 0.0) -> bool:
        gross = abs(self.qty) * price
        if gross > 0 and self.equity(price) < self.maintenance * gross:
            self.rebalance(0.0, price, fee_rate)
            self.liquidated = True
            self.liquidations += 1
            return True
        return False


class OurRiskAgent:
    """71u account, 5u per tranche, 20u shared risk, 4 tranches, independent stops."""

    def __init__(self):
        self.capital = 71.0
        self.cash = 71.0
        self.leverage = 4.0
        self.tranches: list[dict] = []
        self.halted = False

    def equity(self, price: float) -> float:
        return self.cash + sum(t["qty"] * price for t in self.tranches)

    def qty(self) -> float:
        return sum(t["qty"] for t in self.tranches)

    def risk(self) -> float:
        return sum(abs(t["qty"]) * abs(t["entry"] - t["stop"]) for t in self.tranches)

    def close(self, t: dict, price: float, fee_rate: float) -> float:
        q = t["qty"]
        fee = abs(q) * price * fee_rate
        self.cash += q * price - fee
        return q * price

    def close_all(self, price: float, fee_rate: float, reason: str) -> float:
        net = 0.0
        for t in list(self.tranches):
            net += self.close(t, price, fee_rate)
        self.tranches.clear()
        return net

    def step(self, price: float, ma20: float, ma50: float, ret5: float,
             ext: float, atr: float, fee_rate: float) -> float:
        if self.halted:
            return 0.0
        net = 0.0
        # Stop checks.
        kept = []
        for t in self.tranches:
            side = 1 if t["qty"] > 0 else -1
            hit = (side > 0 and price <= t["stop"]) or (side < 0 and price >= t["stop"])
            if hit:
                net += self.close(t, price, fee_rate)
            else:
                kept.append(t)
        self.tranches = kept
        # Trend invalidation exit (public observable).
        if self.tranches:
            side = 1 if self.tranches[-1]["qty"] > 0 else -1
            if (side > 0 and price < ma20) or (side < 0 and price > ma20):
                net += self.close_all(price, fee_rate, "trend_exit")
        # Global loss cap 20u.
        if self.equity(price) <= self.capital - 20.0:
            net += self.close_all(price, fee_rate, "loss_cap")
            self.halted = True
            return net
        # Public signal; no future information.
        if price > ma20 > ma50 and ret5 > 0 and -0.02 < ext < 0.08:
            side = 1
        elif price < ma20 < ma50 and ret5 < 0 and -0.08 < ext < 0.02:
            side = -1
        else:
            side = 0
        own_side = 1 if self.tranches and self.tranches[-1]["qty"] > 0 else (
            -1 if self.tranches else 0)
        can_add = False
        if not self.tranches and side != 0:
            can_add = True
        elif self.tranches and side == own_side and side != 0 and len(self.tranches) < 4:
            last = self.tranches[-1]
            can_add = (price - last["entry"]) * side >= 0.5 * atr
        if not can_add:
            return net
        risk = 5.0
        if self.risk() + risk > 20.0 + 1e-9:
            return net
        stop = price - side * 2.5 * atr
        dist = abs(price - stop)
        if dist <= 0:
            return net
        qty = risk / dist
        if qty * price > max(self.equity(price), 0.0) * self.leverage:
            return net
        q = side * qty
        self.cash -= q * price + abs(q) * price * fee_rate
        self.tranches.append({"entry": price, "stop": stop, "qty": q, "risk": risk})
        net += q * price
        return net


def simulate(seed: int, steps: int, period: int, fiat_cycle: float = 10.0,
             impact: float = 0.08, noise: float = 0.002,
             fee_rate: float = 0.0005, shock_prob: float = 0.01,
             shock_len: int = 8, depth: float = 0.35) -> dict[str, Any]:
    rng = random.Random(seed)
    price = 98.0
    prices = [price]
    values: list[float] = []
    smart = Agent("SmartMoney", 300.0)
    trend = Agent("TrendFollower", 200.0)
    late = Agent("LateEntrant", 150.0, leverage=3.0, maintenance=0.10)
    mean = Agent("MeanReversion", 100.0)
    liquidity = Agent("LiquidityProvider", 100.0)
    ours = OurRiskAgent()
    agents = [smart, trend, late, mean, liquidity]
    total_capital = sum(a.capital for a in agents) + ours.capital
    phase_counts = {p: 0 for p in PHASES}
    late_in = False
    late_peak_price = 0.0
    smart_exit_steps = 0
    late_peak = 0.0
    late_halted_steps = 0
    shock_left = 0
    shock_steps = 0

    for t in range(steps):
        value = 100.0 + fiat_cycle * math.sin(2.0 * math.pi * t / period)
        values.append(value)
        value_prev = values[-2] if len(values) > 1 else value
        ma20 = running_mean(prices, 20)
        ma50 = running_mean(prices, 50)
        ret5 = prices[-1] / prices[-6] - 1 if len(prices) > 5 else 0.0
        returns = [prices[i] / prices[i - 1] - 1 for i in range(1, len(prices))]
        atr = price * (sum(abs(r) for r in returns[-14:]) / max(1, min(14, len(returns)))) if returns else price * 0.01
        atr = max(atr, price * 0.002)
        ext = price / ma20 - 1.0 if ma20 else 0.0

        if value > value_prev and price <= value * 1.02:
            smart_target = clip((value - price) / value * 6.0 + 0.15, 0.0, 0.8)
        elif price > value * 1.03:
            # Smart money exits and takes the other side when the crowd
            # overshoots the narrative; this supplies the missing sell side.
            smart_target = -clip((price - value) / value * 6.0, 0.0, 0.8)
        else:
            smart_target = 0.0
        trend_target = clip((price / ma50 - 1.0) * 15.0, -0.8, 0.8)
        if not late_in and ret5 > 0.002 and price > ma20 and price > value * 1.03 and ext > 0.02:
            late_in = True
            late_peak_price = price
        if late_in:
            late_peak_price = max(late_peak_price, price)
            if price < late_peak_price * 0.95 or price < ma20:
                late_in = False
        late_target = 0.9 if late_in and not late.liquidated else 0.0
        mean_target = clip(-(price / ma50 - 1.0) * 5.0, -0.5, 0.5)
        liq_target = clip(-(price / ma50 - 1.0) * 2.0, -0.2, 0.2)
        if shock_left == 0 and rng.random() < shock_prob:
            shock_left = shock_len
        liq_factor = 0.4 if shock_left > 0 else 1.0
        if shock_left > 0:
            shock_left -= 1
            shock_steps += 1
        effective_fee = fee_rate * (3.0 if shock_left > 0 else 1.0)

        net = 0.0
        net += smart.rebalance(smart_target, price, effective_fee)
        net += trend.rebalance(trend_target, price, effective_fee)
        net += late.rebalance(late_target, price, effective_fee)
        net += mean.rebalance(mean_target, price, effective_fee)
        net += liquidity.rebalance(liq_target, price, effective_fee)
        net += ours.step(price, ma20, ma50, ret5, ext, atr, effective_fee)
        # Finite market depth: impact is saturating rather than unbounded.
        impact_term = impact * math.tanh((net / total_capital) / max(depth, 1e-6)) / liq_factor
        price *= 1.0 + impact_term + rng.gauss(0.0, noise)
        price = max(1.0, price)
        for a in agents:
            a.liquidate_if_needed(price, effective_fee)
        prices.append(price)

        if price > value * 1.05 and smart_target < 0.2 and late_target > 0.3:
            phase = "FRAGILE"
        elif price > value * 1.03 and smart_target < 0.1:
            phase = "DIVERGENCE"
        elif price > value * 1.01 and trend_target > 0.1:
            phase = "REINFORCEMENT" if late_target > 0.5 else "VALIDATION"
        elif smart_target > 0.1 and price <= value * 1.02:
            phase = "EARLY" if trend_target > 0 else "SEED"
        elif price < ma20 and late_target == 0.0:
            phase = "UNWIND"
        else:
            phase = "DISAGREEMENT"
        phase_counts[phase] += 1
        if smart_target < 0.2 and late_target > 0.3:
            smart_exit_steps += 1
        if late.liquidated:
            late_halted_steps += 1
        late_peak = max(late_peak, late_target)

    final_price = prices[-1]
    for a in agents:
        a.rebalance(0.0, final_price, fee_rate)
    ours.close_all(final_price, fee_rate, "end")
    return {
        "seed": seed, "steps": steps, "period": period,
        "final_price": round(final_price, 4), "final_value": round(values[-1], 4),
        "phase_counts": phase_counts, "smart_exit_steps": smart_exit_steps,
        "late_peak_exposure": round(late_peak, 3), "late_halted_steps": late_halted_steps,
        "late_liquidations": late.liquidations, "shock_steps": shock_steps,
        "agents": {a.name: {"capital": a.capital, "final_equity": round(a.equity(final_price), 4),
                            "pnl": round(a.equity(final_price) - a.capital, 4),
                            "liquidated": a.liquidated}
                   for a in agents},
        "OurRiskAgent": {"capital": 71.0, "final_equity": round(ours.equity(final_price), 4),
                         "pnl": round(ours.equity(final_price) - 71.0, 4),
                         "halted": ours.halted, "tranches": len(ours.tranches)},
    }


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--steps", type=int, default=600)
    ap.add_argument("--period", type=int, default=120)
    ap.add_argument("--seeds", type=int, default=50)
    ap.add_argument("--out", type=Path, default=Path("/data/kairos-lab/emx-dev/research/historical/consensus_runs_v2"))
    args = ap.parse_args()
    results = [simulate(s, args.steps, args.period) for s in range(args.seeds)]
    summary = {
        "simulator": "consensus-game-v4", "note": "synthetic research model; no orders",
        "steps": args.steps, "period": args.period, "seeds": args.seeds,
        "mean_final_price": round(statistics.mean(r["final_price"] for r in results), 4),
        "mean_our_pnl": round(statistics.mean(r["OurRiskAgent"]["pnl"] for r in results), 4),
        "mean_late_peak": round(statistics.mean(r["late_peak_exposure"] for r in results), 3),
        "mean_smart_exit_steps": round(statistics.mean(r["smart_exit_steps"] for r in results), 2),
        "mean_late_halted_steps": round(statistics.mean(r["late_halted_steps"] for r in results), 2),
        "mean_shock_steps": round(statistics.mean(r["shock_steps"] for r in results), 2),
        "mean_agent_pnl": {name: round(statistics.mean(r["agents"][name]["pnl"] for r in results), 4)
                           for name in results[0]["agents"]},
        "mean_liquidations": {name: round(statistics.mean(r["agents"][name]["liquidated"] for r in results), 2)
                              for name in results[0]["agents"]},
        "phase_totals": {p: sum(r["phase_counts"][p] for r in results) for p in PHASES},
        "runs": results,
    }
    args.out.mkdir(parents=True, exist_ok=True)
    path = args.out / "summary.json"
    path.write_text(json.dumps(summary, ensure_ascii=False, indent=1) + "\n", encoding="utf-8")
    print(json.dumps({k: v for k, v in summary.items() if k != "runs"}, ensure_ascii=False, indent=1))
    print("RUN", path)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())

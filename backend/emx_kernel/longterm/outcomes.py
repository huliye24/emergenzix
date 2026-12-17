"""Candidate outcome labeler for the long-term radar (research only).

Entry = next 4h open after the signal; initial stop = signal stop_distance;
target = +target_r R; horizon = fixed number of 4h bars. If stop and target are
both inside one bar, stop is treated as hit first (conservative). No orders.
"""
from __future__ import annotations

from dataclasses import dataclass
from typing import Any

H4_MS = 4 * 3600 * 1000


@dataclass(frozen=True)
class OutcomeConfig:
    target_r: float = 2.0
    horizon_bars: int = 180
    fee_bps: float = 7.0


def _bootstrap(values: list[float], samples: int = 2000, block: int = 10, seed: int = 17) -> list[float] | None:
    if len(values) < 2:
        return None
    import random
    rng = random.Random(seed)
    n = len(values)
    means = []
    for _ in range(samples):
        s = []
        while len(s) < n:
            start = rng.randrange(0, max(1, n - block + 1))
            s.extend(values[start:start + block])
        means.append(sum(s[:n]) / n)
    means.sort()
    return [round(means[int(0.025 * samples)], 6), round(means[int(0.975 * samples) - 1], 6)]


def evaluate_candidate(candidate: dict[str, Any], h4: list[dict],
                       config: OutcomeConfig | None = None) -> dict[str, Any] | None:
    c = config or OutcomeConfig()
    side = str(candidate["side"]).upper()
    if side not in ("LONG", "SHORT"):
        return None
    signal_ts = int(candidate["signal_ts"])
    stop_distance = float(candidate["stop_distance"])
    if stop_distance <= 0:
        return None
    bars = sorted(h4, key=lambda r: int(r["t"]))
    idx = next((i for i, r in enumerate(bars) if int(r["t"]) >= signal_ts), None)
    if idx is None:
        return None
    entry_bar = bars[idx]
    entry = float(entry_bar["open"])
    stop = entry - stop_distance if side == "LONG" else entry + stop_distance
    target = entry + c.target_r * stop_distance if side == "LONG" else entry - c.target_r * stop_distance
    exit_price = None
    exit_reason = "timeout"
    exit_ts = None
    exit_idx = None
    end_idx = min(len(bars) - 1, idx + c.horizon_bars)
    for k in range(idx, end_idx + 1):
        b = bars[k]
        op, hi, lo, cl = float(b["open"]), float(b["high"]), float(b["low"]), float(b["close"])
        if side == "LONG":
            if op <= stop:
                exit_price, exit_reason, exit_ts, exit_idx = op, "stop", int(b["t"]), k
                break
            if op >= target:
                exit_price, exit_reason, exit_ts, exit_idx = op, "target", int(b["t"]), k
                break
            if lo <= stop:
                exit_price, exit_reason, exit_ts, exit_idx = stop, "stop", int(b["t"]), k
                break
            if hi >= target:
                exit_price, exit_reason, exit_ts, exit_idx = target, "target", int(b["t"]), k
                break
        else:
            if op >= stop:
                exit_price, exit_reason, exit_ts, exit_idx = op, "stop", int(b["t"]), k
                break
            if op <= target:
                exit_price, exit_reason, exit_ts, exit_idx = op, "target", int(b["t"]), k
                break
            if hi >= stop:
                exit_price, exit_reason, exit_ts, exit_idx = stop, "stop", int(b["t"]), k
                break
            if lo <= target:
                exit_price, exit_reason, exit_ts, exit_idx = target, "target", int(b["t"]), k
                break
        if k == end_idx and exit_price is None:
            exit_price, exit_reason, exit_ts, exit_idx = cl, "timeout", int(b["t"]), k
    if exit_price is None:
        b = bars[-1]
        exit_price, exit_reason, exit_ts, exit_idx = float(b["close"]), "timeout", int(b["t"]), len(bars) - 1
    gross_r = ((exit_price - entry) if side == "LONG" else (entry - exit_price)) / stop_distance
    fees_r = (entry + exit_price) * c.fee_bps / 10000.0 / stop_distance
    return {
        "candidate_id": candidate.get("candidate_id"), "symbol": candidate.get("symbol"),
        "side": side, "signal_ts": signal_ts, "entry_ts": int(entry_bar["t"]),
        "entry": entry, "stop": stop, "target": target, "target_r": c.target_r,
        "exit_ts": exit_ts, "exit": exit_price, "exit_reason": exit_reason,
        "gross_r": round(gross_r, 6), "fees_r": round(fees_r, 6),
        "net_r": round(gross_r - fees_r, 6), "hit_target": exit_reason == "target",
        "bars_observed": (exit_idx - idx + 1) if exit_idx is not None else 0,
        "horizon_complete": (exit_reason != "timeout" or
                             (exit_idx is not None and exit_idx >= idx + c.horizon_bars)),
    }


def summarize(outcomes: list[dict[str, Any]]) -> dict[str, Any]:
    rs = [float(x["net_r"]) for x in outcomes]
    wins = [x for x in rs if x > 0]
    losses = [x for x in rs if x <= 0]
    return {
        "candidates": len(outcomes), "wins": len(wins), "losses": len(losses),
        "precision_at_target": round(len(wins) / len(rs), 4) if rs else 0.0,
        "eer": round(sum(rs) / len(rs), 6) if rs else 0.0,
        "eer_ci95": _bootstrap(rs),
        "total_r": round(sum(rs), 6),
        "avg_win_r": round(sum(wins) / len(wins), 6) if wins else 0.0,
        "avg_loss_r": round(sum(losses) / len(losses), 6) if losses else 0.0,
        "avg_hold_bars": round(sum((x["exit_ts"] - x["entry_ts"]) / H4_MS for x in outcomes) / len(outcomes), 3) if outcomes else 0.0,
        "wins_by_target": sum(1 for x in outcomes if x["exit_reason"] == "target"),
        "stops": sum(1 for x in outcomes if x["exit_reason"] == "stop"),
        "timeouts": sum(1 for x in outcomes if x["exit_reason"] == "timeout"),
        "analysis_only": True,
    }

#!/usr/bin/env python3
"""Causal proxy replays for the consensus-game hypotheses.

Signals use only bars at or before the signal bar; outcomes use later bars.
This is a research diagnostic, not a live entry rule.
"""
from __future__ import annotations

import argparse
import json
from pathlib import Path

from consensus_game_runner import HYPOTHESES

FORWARD_BARS = 12


def _features(rows: list[dict]) -> list[dict | None]:
    out: list[dict | None] = []
    closes: list[float] = []
    for i, row in enumerate(rows):
        closes.append(float(row["close"]))
        if i < 50:
            out.append(None)
            continue
        close = closes[i]
        ma20 = sum(closes[i - 19:i + 1]) / 20.0
        ma50 = sum(closes[i - 49:i + 1]) / 50.0
        ret5 = close / closes[i - 5] - 1.0
        # ATR proxy from recent close-to-close absolute returns.
        atr = sum(abs(closes[j] / closes[j - 1] - 1.0) for j in range(i - 13, i + 1)) / 14.0
        out.append({"close": close, "ma20": ma20, "ma50": ma50, "ret5": ret5, "atr": atr})
    return out


def _forward(rows: list[dict], i: int) -> dict:
    end = min(len(rows), i + 1 + FORWARD_BARS)
    closes = [float(row["close"]) for row in rows[i + 1:end]]
    if not closes:
        return {"return": 0.0, "max_drawdown": 0.0}
    base = float(rows[i]["close"])
    return {
        "return": closes[-1] / base - 1.0,
        "max_drawdown": min(c / base - 1.0 for c in closes),
    }


def replay(data: dict[str, tuple[list[dict], list[dict]]]) -> dict:
    results: dict[str, dict] = {}
    for symbol, (h4, _) in data.items():
        rows = sorted(h4, key=lambda r: r["close_ms"])
        features = _features(rows)
        for hypothesis in HYPOTHESES:
            out = results.setdefault(hypothesis["id"], {
                "hypothesis": hypothesis["statement"],
                "proxy": hypothesis["causal_replay"],
                "observations": 0,
                "outcomes": 0,
                "support_rate": 0.0,
                "symbols": [],
                "method": "causal proxy replay using closed 4h bars",
                "forward_bars": FORWARD_BARS,
            })
            if symbol not in out["symbols"]:
                out["symbols"].append(symbol)
            for i, f in enumerate(features):
                if f is None or i + FORWARD_BARS >= len(rows):
                    continue
                signal = False
                if hypothesis["id"] == "late_entrant_fragility":
                    signal = f["ret5"] > 0.02 and f["close"] > f["ma20"] > f["ma50"]
                elif hypothesis["id"] == "smart_exit_before_unwind":
                    signal = f["close"] / f["ma20"] - 1.0 > 0.03 and f["ret5"] > 0
                elif hypothesis["id"] == "shock_regime_amplification":
                    signal = f["atr"] > 0.015
                if not signal:
                    continue
                outcome = _forward(rows, i)
                out["observations"] += 1
                if hypothesis["id"] == "smart_exit_before_unwind":
                    supported = outcome["return"] < 0
                else:
                    supported = outcome["max_drawdown"] <= -0.03
                out["outcomes"] += int(supported)
            out["support_rate"] = (
                out["outcomes"] / out["observations"] if out["observations"] else 0.0
            )
    return {
        "source": "consensus_game_runner hypotheses",
        "note": "proxy signals for research only; not live entry_states",
        "hypotheses": results,
    }


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--cache", required=True)
    ap.add_argument("--out", required=True)
    args = ap.parse_args()
    payload = json.loads(Path(args.cache).read_text(encoding="utf-8"))
    data = {symbol: (item["h4"], item["d1"]) for symbol, item in payload["data"].items()}
    report = replay(data)
    path = Path(args.out)
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(json.dumps(report, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
    print(json.dumps(report, ensure_ascii=False, indent=2))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())

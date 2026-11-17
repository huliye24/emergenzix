#!/usr/bin/env python3
"""Run predeclared stop philosophies, select on validation, test once on holdout."""

from __future__ import annotations

import argparse
import json
from pathlib import Path

import analyze_market_trace_cycles as trace
import backtest_market_trace_rolling_long as rolling


SCHEMES = (
    "r_ladder_a2",
    "atr_after_2r_1.0",
    "atr_after_2r_1.25",
    "atr_after_2r_1.5",
    "mfe_lock_40",
    "trace_adaptive",
    "control_immediate_atr_2",
    "control_hold",
)
CANDIDATES = set(SCHEMES) - {"control_immediate_atr_2", "control_hold"}
PERIODS = {
    "development": ("2026-08-12T00:00:00+08:00", "2026-09-03T00:00:00+08:00"),
    "validation": ("2026-09-03T00:00:00+08:00", "2026-09-21T00:00:00+08:00"),
    "holdout": ("2026-09-21T00:00:00+08:00", "2026-10-15T00:00:00+08:00"),
}


def slice_with_warmup(rows, start_text, end_text):
    start, end = trace.parse_ms(start_text), trace.parse_ms(end_text)
    expected = (end - start) // trace.STEP
    if len([r for r in rows if start <= r["open_ms"] < end]) != expected:
        raise ValueError(f"incomplete interval: {start_text} to {end_text}")
    return [r for r in rows if start - 15 * 86_400_000 <= r["open_ms"] < end], start


def summary(result):
    return {k: v for k, v in result.items() if k not in {"fills", "closed_trades"}}


def run_experiment(rows):
    evidence = {}
    for period in ("development", "validation"):
        selected, start = slice_with_warmup(rows, *PERIODS[period])
        evidence[period] = {
            scheme: summary(rolling.run(selected, leverage=10,
                                        trade_start_ms=start, scheme=scheme))
            for scheme in SCHEMES
        }
    eligible = []
    for scheme in CANDIDATES:
        dev, val = evidence["development"][scheme], evidence["validation"][scheme]
        passes = (dev["net_return_percent"] > 0 and val["net_return_percent"] > 0
                  and max(dev["maximum_intrabar_drawdown_percent"],
                          val["maximum_intrabar_drawdown_percent"]) <= 15
                  and min(dev["minimum_free_margin"], val["minimum_free_margin"]) > 0)
        if passes:
            score = (min(dev["net_return_percent"], val["net_return_percent"])
                     - max(dev["maximum_intrabar_drawdown_percent"],
                           val["maximum_intrabar_drawdown_percent"]))
            eligible.append((score, scheme))
    selected_scheme = max(eligible)[1] if eligible else None
    holdout = None
    if selected_scheme:
        selected, start = slice_with_warmup(rows, *PERIODS["holdout"])
        holdout = summary(rolling.run(selected, leverage=10,
                                      trade_start_ms=start, scheme=selected_scheme))
    return evidence, selected_scheme, holdout


def render(report):
    lines = ["# 市场痕迹逐仓止损理念实验", "",
             "**PAPER_RESEARCH。开发与验证比较全部方案；最终封存区间只运行入选方案一次。**", "",
             "| 方案 | 开发收益 | 开发回撤 | 开发最大MFE | 开发到达S2 | 验证收益 | 验证回撤 | 验证最大MFE | 验证到达S2 |", 
             "| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |"]
    for scheme in SCHEMES:
        d = report["evidence"]["development"][scheme]
        v = report["evidence"]["validation"][scheme]
        lines.append(f"| {scheme} | {d['net_return_percent']:+.2f}% | {d['maximum_intrabar_drawdown_percent']:.2f}% | "
                     f"{d['maximum_mfe_r']:.2f}R | {d['stage_transitions']['S1_to_S2']} | "
                     f"{v['net_return_percent']:+.2f}% | {v['maximum_intrabar_drawdown_percent']:.2f}% | "
                     f"{v['maximum_mfe_r']:.2f}R | {v['stage_transitions']['S1_to_S2']} |")
    lines += ["", f"实验结论：`{report['conclusion']}`。",
              f"预声明安全门入选：`{report['selected_scheme'] or 'NONE'}`。", ""]
    if report["holdout"]:
        h = report["holdout"]
        lines += [f"最终封存结果：收益 {h['net_return_percent']:+.2f}%，最大回撤 "
                  f"{h['maximum_intrabar_drawdown_percent']:.2f}%，最低可用保证金 {h['minimum_free_margin']:.2f}U。", ""]
    else:
        lines += ["没有候选同时通过开发/验证安全门，因此未打开最终封存区间。", ""]
    lines += ["选择评分为 `min(开发收益, 验证收益) - max(开发回撤, 验证回撤)`；对照组不得入选。", "",
              "本实验检验止损理念是否跨区间成立，不依据最终封存结果反向调参。", ""]
    return "\n".join(lines)


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("--data", type=Path, required=True)
    p.add_argument("--json-output", type=Path, required=True)
    p.add_argument("--markdown-output", type=Path, required=True)
    a = p.parse_args()
    rows, manifest = trace.load_verified(a.data)
    evidence, selected, holdout = run_experiment(rows)
    mechanism_reached = any(
        evidence[period][scheme]["stage_transitions"]["S1_to_S2"] > 0
        for period in ("development", "validation") for scheme in CANDIDATES
    )
    conclusion = ("NO_CANDIDATE_PASSED" if mechanism_reached
                  else "INCONCLUSIVE_MECHANISM_NOT_REACHED")
    report = {"protocol": "market-trace-stop-philosophy-experiment-v1",
              "mode": "PAPER_RESEARCH", "symbol": manifest["symbol"],
              "source_dataset_sha256": manifest["data_sha256"],
              "schemes": list(SCHEMES), "candidate_schemes": sorted(CANDIDATES),
              "periods": PERIODS, "leverage_cap": 10,
              "selection_gate": {"positive_development": True, "positive_validation": True,
                                 "maximum_drawdown_percent": 15,
                                 "minimum_free_margin_above_zero": True,
                                 "score": "min(dev_return,val_return)-max(dev_drawdown,val_drawdown)"},
              "evidence": evidence, "selected_scheme": selected,
              "holdout": holdout, "conclusion": conclusion,
              "automatic_promotion": False, "position_permission": False,
              "order_permission": False}
    a.json_output.parent.mkdir(parents=True, exist_ok=True)
    a.markdown_output.parent.mkdir(parents=True, exist_ok=True)
    a.json_output.write_text(json.dumps(report, indent=2, sort_keys=True) + "\n", encoding="utf-8")
    a.markdown_output.write_text(render(report), encoding="utf-8")
    print(json.dumps({"selected_scheme": selected, "holdout": holdout}, sort_keys=True))


if __name__ == "__main__":
    main()

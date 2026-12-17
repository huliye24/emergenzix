"""50-round flow-only (no-K-indicator) evolution on the Dec 1-11, 2026 special case.

Only trace flows/OI/top-trader ratios/global ratio/funding/price-change+OI flow
context and spider-web nodes are used for signals/exits; fixed-% or web stops and
fixed-% trailing; no EMA/Donchian/RSI/ATR/channel indicators.
IS: Dec 1-6; OOS: Dec 7-11; reward = profit (geometric full-case growth BTC/ETH),
hard risk: IS/OOS returns positive, DD<=68.2%, enough trades.
"""

from __future__ import annotations

import argparse
import json
import random
import sys
import time
from datetime import UTC, datetime
from pathlib import Path
from typing import Any

ROOT = Path("/home/ubuntu/iron-horizon")
sys.path.insert(0, str(ROOT / "scripts"))
sys.path.insert(0, str(ROOT / "backend"))
import flow_sim as fs  # noqa: E402
from emergenzix_api.ai_watch_officer import _extract_json, call_brain  # noqa: E402

START = int(datetime(2026, 12, 1, tzinfo=UTC).timestamp() * 1000)
END = int(datetime(2026, 12, 12, tzinfo=UTC).timestamp() * 1000)
SPLIT = int(datetime(2026, 12, 7, tzinfo=UTC).timestamp() * 1000)
GENE_KEYS = list(fs.GENE_SPEC.keys())

SYSTEM = (
    "你是 Iron Horizon 的量化交易研究助理。本轮只研究 2026-12-01 到 2026-12-11 的比特币特殊案例。"
    "用户明确要求【无K线指标交易法】：不使用EMA、均线交叉、Donchian/唐奇安、RSI、ROC、ATR、通道等K线指标；"
    "入场/方向/退出只能来自市场痕迹与资金流：永续与现货主动买卖流、OI变化、大户持仓多空比变化、"
    "大户账户多空比变化、全局多空比、资金费率、OI与价格配合的资金流状态、蛛网接受节点；"
    "价格只用于成交、止损、移动保护、盈亏。允许否定用户的原始方法，一切只看这个特殊案例的数据。"
    "奖励函数 = 盈利：fitness = BTC与ETH在12.01-12.11期间复利增长的几何平均；"
    "硬性风控：单笔风险<=8%、止损3.5%-12%、总杠杆<=10×、样本内(12.01-12.06)与样本外(12.07-12.11)收益都必须为正、"
    "回撤<=68.2%（所有者接受）、交易数足够；回撤>68.2%或某段收益<=0判为无效。"
    "可以加仓（none/continuation/bounce/both，最多3次），但每批必须先有止损、按风险/止损距离算数量、"
    "加仓价和新均价必须在止损安全侧；也可以 max_adds=0。只输出一个 JSON 对象，不要markdown。"
)

SPEC = (
    "基因字段：flow_window:2|4|8|12|16|24; w_perp,w_spot,w_oi,w_price,w_toppos,w_topacct,w_global,w_funding,w_web: -1..1; "
    "threshold:0.15-0.8; direction:both|long_only|short_only; web_filter:true|false; stop_mode:fixed|web; "
    "stop_pct:0.035-0.12; risk_pct:0.02-0.08; max_adds:0-3; add_mode:none|continuation|bounce|both; "
    "add_flow_delta:0-0.4; add_spacing_pct:0.005-0.03; add_bounce_pct:0.005-0.03; add_min_bars:2-12; "
    "cushion_pct:0.005-0.03; min_avg_stop_gap:0-0.01; trail_pct:0-0.06; trail_start_r:0.5-1.5; "
    "be_trigger_r:0.8|1.0|1.2|99; exit_mode:flow|web|both; exit_level:0.1-0.7; "
    "partial_at_r:0|1.0|1.5|2.0; partial_frac:0|0.25|0.33|0.5; min_stop 0.035; max_stop 0.12; max_gross 10.0。"
)
SCHEMA = (
    '输出 JSON：{"idea":"中文：本轮为什么这样改/如何理解这个特殊案例/是否否定用户方法",'
    '"gene":{...全部字段...},"rules":["中文规则1","规则2"]}'
)

raw_btc = fs.load_rows("BTCUSDT"); raw_eth = fs.load_rows("ETHUSDT")
events_btc = fs.web_events(raw_btc); events_eth = fs.web_events(raw_eth)
btc = [r for r in raw_btc if START <= int(r["open_ms"]) < END]
eth = [r for r in raw_eth if START <= int(r["open_ms"]) < END]


def core_gene(raw: dict[str, Any]) -> dict[str, Any]:
    g = fs.normalize_gene(raw)
    g["w_oi"] = 0.0; g["w_toppos"] = 0.0; g["w_topacct"] = 0.0; g["w_global"] = 0.0
    g["max_adds"] = 1 if int(g["max_adds"]) <= 0 else min(2, int(g["max_adds"]))
    if g["add_mode"] == "none":
        g["add_mode"] = "both"
    return g


def evaluate(gene_raw: dict[str, Any]) -> dict[str, Any]:
    gene = core_gene(gene_raw)
    try:
        b = fs.simulate(btc, gene, events=events_btc, split_ts=SPLIT)
        e = fs.simulate(eth, gene, events=events_eth, split_ts=SPLIT)
    except Exception as exc:  # noqa: BLE001
        return {"gene": gene, "valid": False, "fitness": -99.0, "error": str(exc)[:200]}
    if "error" in b or "error" in e:
        return {"gene": gene, "valid": False, "fitness": -99.0, "error": "sim error"}
    rets = [b["is_return"], b["oos_return"], e["is_return"], e["oos_return"]]
    trades_ok = (b["is_trades"] >= 5 and b["oos_trades"] >= 3 and e["is_trades"] >= 5 and e["oos_trades"] >= 3)
    viol = 0
    if min(rets) <= 0: viol += 1
    if max(b["is_dd"], e["is_dd"]) > 0.682: viol += 1
    if max(b["oos_dd"], e["oos_dd"]) > 0.682: viol += 1
    if not trades_ok: viol += 1
    if b.get("adds", 0) < 1 or e.get("adds", 0) < 1:
        viol += 1
    profit_score = ((1 + b["total_return"]) * (1 + e["total_return"])) ** 0.5 - 1
    valid = viol == 0
    fitness = profit_score if valid else profit_score - 2.0 - 0.5 * viol
    return {"gene": gene, "valid": valid, "fitness": round(fitness, 4),
            "profit_score": round(profit_score, 4), "violations": viol,
            "btc": {k: b.get(k) for k in ("total_return", "is_return", "is_dd", "is_trades",
                                           "oos_return", "oos_dd", "oos_trades", "trades", "adds", "avg_r", "win_rate")},
            "eth": {k: e.get(k) for k in ("total_return", "is_return", "is_dd", "is_trades",
                                           "oos_return", "oos_dd", "oos_trades", "trades", "adds", "avg_r", "win_rate")}}


def compact_elite(rec: dict[str, Any]) -> dict[str, Any]:
    ev = rec["eval"]; g = rec["gene"]
    return {"fitness": ev.get("fitness"), "valid": ev.get("valid"), "profit_score": ev.get("profit_score"),
            "gene": {k: g[k] for k in GENE_KEYS},
            "btc": ev["btc"], "eth": ev["eth"]}


def compact_history(history: list[dict[str, Any]], n: int = 4) -> list[dict[str, Any]]:
    out = []
    for h in history[-n:]:
        g = h["gene"]; ev = h["eval"]
        out.append({"round": h["round"], "source": h["source"], "idea": h.get("idea", "")[:250],
                    "gene": {k: g.get(k) for k in GENE_KEYS},
                    "fitness": ev.get("fitness"), "valid": ev.get("valid"),
                    "btc": {k: ev["btc"].get(k) for k in ("is_return", "is_dd", "oos_return", "oos_dd")},
                    "eth": {k: ev["eth"].get(k) for k in ("is_return", "is_dd", "oos_return", "oos_dd")}})
    return out


def main() -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument("--rounds", type=int, default=100)
    parser.add_argument("--seed", type=int, default=20261217)
    parser.add_argument("--out", type=Path, default=ROOT / "data/research/flow50.json")
    parser.add_argument("--rounds-log", type=Path, default=ROOT / "data/research/flow50-rounds.jsonl")
    parser.add_argument("--timeout", type=float, default=75.0)
    parser.add_argument("--max-tokens", type=int, default=800)
    args = parser.parse_args()
    rng = random.Random(args.seed); t0 = time.time()
    print("case rows", len(btc), len(eth), "range", btc[0]["open_ms"], btc[-1]["open_ms"], flush=True)
    population: list[dict[str, Any]] = []

    def add_rec(rec: dict[str, Any]) -> None:
        population.append(rec)
        population.sort(key=lambda r: (1 if r["eval"].get("valid") else 0, r["eval"].get("fitness", -99)), reverse=True)
        del population[40:]

    def add_gene(gene_raw: dict[str, Any], source: str, idea: str = "", rnd: int = 0) -> dict[str, Any]:
        ev = evaluate(gene_raw)
        rec = {"round": rnd, "source": source, "idea": idea, "gene": ev["gene"], "eval": ev}
        add_rec(rec)
        return rec

    seed_default = dict(fs.DEFAULT_GENE)
    print("seed default", add_gene(seed_default, "seed_default", "default flow gene")["eval"].get("fitness"), flush=True)
    # a few deterministic flow seeds: short flow in crash / long flow in rebound / web-based
    seeds = [
        {**fs.DEFAULT_GENE, "direction": "short_only", "web_filter": True, "stop_mode": "web", "exit_mode": "web"},
        {**fs.DEFAULT_GENE, "direction": "long_only", "web_filter": False, "stop_mode": "fixed", "exit_mode": "flow"},
        {**fs.DEFAULT_GENE, "w_oi": -0.5, "w_price": -0.5, "w_perp": 0.6, "threshold": 0.25, "flow_window": 8},
        {**fs.DEFAULT_GENE, "w_toppos": -0.6, "w_topacct": -0.6, "w_web": 0.4, "web_filter": False, "threshold": 0.25},
        {**fs.DEFAULT_GENE, "stop_mode": "web", "exit_mode": "flow", "flow_window": 4, "max_adds": 2, "add_mode": "both", "risk_pct": 0.08},
    ]
    for k, sg in enumerate(seeds):
        add_gene(sg, "seed_manual", f"manual flow seed {k}")
    for k in range(22):
        add_gene(fs.sample_gene(rng), "seed_random")
    print("initial population", len(population), "valid", sum(1 for p in population if p["eval"].get("valid")), flush=True)

    history: list[dict[str, Any]] = []
    log = args.rounds_log.open("w", encoding="utf-8")

    def log_record(rec: dict[str, Any]) -> None:
        log.write(json.dumps({"round": rec.get("round"), "source": rec.get("source"), "idea": rec.get("idea"),
                              "gene": rec.get("gene"), "eval": rec["eval"]}, ensure_ascii=False) + "\n")
        log.flush()

    for rnd in range(1, args.rounds + 1):
        elites = population[:5]
        user = (
            "研究对象：2026-12-01 到 2026-12-11 的 BTC/ETH 特殊案例。"
            "阶段：12.01-12.02 高位派发/多头加杠杆；12.03-12.04 两段崩塌（零售多头拥挤、OI不降反升、perp主动卖）；"
            "12.04 23:00-12.05 13:00 最终低点（OI下降、funding转负、topAcct暴跌）；"
            "12.05-12.09 空头回补反弹到约0.5斐波那契（OI下降、topAcct下降、现货不跟）；"
            "12.09-12.11 反弹失败回落。\n"
            "用户要求：不要均线/K线指标；用市场痕迹+资金流+蛛网做单；可以否定用户原方法；"
            "研究目标是在这个特殊案例中提炼可执行的资金流交易方法，不只是参数。\n"
            "硬性滚仓要求：max_adds 1-2、add_mode continuation/bounce/both，BTC与ETH都必须实际加仓至少1次；w_oi/w_toppos/w_topacct/w_global 固定为0（9-11月历史缺失）；只用永续/现货主动流、资金费率、价格-资金流状态、蛛网节点；不要用均线/K线指标。\n"
            "奖励：盈利（本段BTC/ETH复利增长的几何平均）；样本内12.01-12.06、样本外12.07-12.11都必须正收益；"
            "回撤<=68.2%；风险<=8%；止损3.5%-12%；总杠杆<=10×。\n"
            "当前精英（前5）：\n" + json.dumps([compact_elite(e) for e in elites], ensure_ascii=False) +
            "\n最近迭代：\n" + json.dumps(compact_history(history), ensure_ascii=False) +
            "\n\n" + SPEC + "\n" + SCHEMA +
            "\n\n请提出本轮一个【纯资金流/痕迹/蛛网】基因，给出完整字段；不要使用EMA/Donchian/RSI/ATR/通道逻辑。"
        )
        model_rec = None; idea = ""
        for attempt in range(2):
            try:
                res = call_brain("http://127.0.0.1:18100", "qwen2.5-7b-instruct", SYSTEM,
                                 user if attempt == 0 else user + "\n注意：上次输出不是合法JSON，这次只输出合法JSON对象。",
                                 timeout=args.timeout, max_tokens=args.max_tokens, temperature=0.75)
                parsed = _extract_json(res.get("content") or "")
                gene = fs.normalize_gene(parsed.get("gene") or {})
                idea = str(parsed.get("idea") or "")
                model_rec = add_gene(gene, "llm", idea, rnd)
                model_rec["rules"] = parsed.get("rules") or []
                break
            except Exception as exc:  # noqa: BLE001
                print(f"round {rnd} llm attempt {attempt + 1} failed: {str(exc)[:160]}", flush=True)
                time.sleep(1)
        local_recs = []
        if elites:
            parent = elites[0]["gene"]
            for strength in (2, 4):
                local_recs.append(add_gene(fs.mutate_gene(rng, parent, strength=strength), "mutation", "", rnd))
            if len(elites) > 1:
                local_recs.append(add_gene(fs.crossover(rng, elites[0]["gene"], elites[1]["gene"]), "crossover", "", rnd))
        if rnd % 7 == 0:
            local_recs.append(add_gene(fs.sample_gene(rng), "explore", "random flow gene", rnd))
        if model_rec is not None:
            history.append(model_rec)
        history.extend(local_recs)
        for rec in ([model_rec] if model_rec else []) + local_recs:
            log_record(rec)
        ev = model_rec["eval"] if model_rec else None
        best = population[0]
        print(f"round {rnd}/{args.rounds} model={'ok' if model_rec else 'FAIL'} "
              f"model_fit={ev.get('fitness') if ev else None} model_valid={ev.get('valid') if ev else None} "
              f"best_fit={best['eval'].get('fitness')} best_valid={best['eval'].get('valid')} "
              f"best_btc={best['eval'].get('btc', {}).get('total_return')} best_eth={best['eval'].get('eth', {}).get('total_return')} "
              f"elapsed={time.time() - t0:.0f}s", flush=True)
        if rnd % 5 == 0:
            args.out.write_text(json.dumps({
                "rounds_done": rnd, "elapsed_s": round(time.time() - t0, 1),
                "population_top": [compact_elite(e) for e in population[:10]],
            }, ensure_ascii=False, indent=1), encoding="utf-8")
    final = None
    try:
        user = (
            "50轮纯资金流/蛛网迭代结束。请总结：1) 这个12.01-12.11特殊案例中，资金流最关键的信号是什么；"
            "2) 涌现出的无K线交易方法（进出场/风控/加仓/退出）；3) 是否否定用户的趋势跟随/加仓方法及原因；"
            "4) 该方法的局限。只输出JSON："
            '{"summary":"","best_method":{"name":"","rules":[""],"key_params":{}},"'
            '"rejects_user_method":"","limitations":[""]}'
            "\n精英：\n" + json.dumps([compact_elite(e) for e in population[:8]], ensure_ascii=False)
            + "\n最近记录：\n" + json.dumps(compact_history(history, 6), ensure_ascii=False)
        )
        res = call_brain("http://127.0.0.1:18100", "qwen2.5-7b-instruct", SYSTEM, user,
                         timeout=120.0, max_tokens=1100, temperature=0.3)
        final = {"content": res.get("content") or ""}
        try:
            final["parsed"] = _extract_json(final["content"])
        except Exception:  # noqa: BLE001
            pass
    except Exception as exc:  # noqa: BLE001
        final = {"error": str(exc)[:300]}
    args.out.write_text(json.dumps({
        "rounds_done": args.rounds, "elapsed_s": round(time.time() - t0, 1),
        "population_top": [compact_elite(e) for e in population[:20]],
        "final": final,
    }, ensure_ascii=False, indent=1), encoding="utf-8")
    log.close()
    print("done", args.out, flush=True)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())

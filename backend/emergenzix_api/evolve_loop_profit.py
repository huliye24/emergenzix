"""50-round evolutionary loop: GPU brain proposes, simulator evaluates, population evolves.

The model may choose any family/direction/entry/exit/add mode and may reject the owner's
trend-only/bounce-add method; only hard risk constraints remain:
stop 3.5%-12%, risk per entry <=8%, gross <=10x, costs, no lookahead, realistic execution.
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
import evolve_sim as es  # noqa: E402
from emergenzix_api.ai_watch_officer import _extract_json, call_brain  # noqa: E402

BTC = ROOT / "data/research/BTCUSDT-4h.json"
ETH = ROOT / "data/research/ETHUSDT-4h.json"
SPLIT = int(datetime(2025, 1, 1, tzinfo=UTC).timestamp() * 1000)

GENE_KEYS = [
    "family", "direction", "ema_fast", "ema_slow", "breakout", "roc_period", "roc_threshold",
    "rsi_period", "rsi_buy", "rsi_sell", "er_period", "er_min", "atr_mult", "risk_pct",
    "max_adds", "add_mode", "add_bounce_atr", "add_breakout", "add_min_bars",
    "add_spacing_atr", "min_avg_stop_gap", "cushion_pct", "trail_atr", "trail_start_r",
    "be_trigger_r", "exit_type", "exit_channel", "partial_at_r", "partial_frac",
]

SYSTEM = (
    "你是 Iron Horizon 的量化交易研究助理。本轮奖励函数以【盈利】为第一目标："
    "fitness = BTC与ETH全期(2021-2026)复利增长的几何平均；不再用风险调整收益(Calmar)压低收益。"
    "你可以保留、修改，也可以明确否定用户的趋势跟随/加仓方法——不要因为这是用户的方法就迁就；"
    "禁止编造数据或使用未来信息。"
    "允许的策略家族：trend_breakout(唐奇安突破)、ema_cross(均线交叉)、momentum(动量)、"
    "mean_reversion(RSI均值回归)、trend_pullback(趋势中回调/反弹入场)。"
    "方向：trend(只顺EMA慢线方向)、both(多空都做)、long_only、short_only。"
    "加仓：none/continuation(趋势延续)/bounce(反弹)/both；加仓不是必须，可以设 max_adds=0。"
    "硬性约束：单笔初始风险<=8%权益；止损距离3.5%-12%；总杠杆<=10×；只使用已收盘数据，下一根开盘执行；"
    "含手续费5bps+滑点2bps/边；不许未来函数。"
    "风险评估（硬约束，不再是奖励函数）：所有者明确接受最大回撤上限 68.2%（斐波那契容忍度）；"
    "只有在样本内或样本外回撤>68.2%、样本外为负或交易数过少时才判为无效。"
    "不要因为回撤在 35%-68.2% 之间就否决；允许在此范围内追求更高利润；"
    "回撤>68.2%才算“收益过高=风险过大”。"
    "输出只能是一个 JSON 对象，不要 markdown。"
)

SPEC = (
    "基因字段及范围：family: trend_breakout|ema_cross|momentum|mean_reversion|trend_pullback; "
    "direction: trend|both|long_only|short_only; ema_fast:10-80; ema_slow:80-250; breakout:10-120; "
    "roc_period:5-60; roc_threshold:0.002-0.05; rsi_period:5-30; rsi_buy:10-40; rsi_sell:60-90; "
    "er_period:20-100; er_min:0-0.4(0=关闭ER过滤); atr_mult:1.2-3.5; risk_pct:0.02-0.08; "
    "max_adds:0-3; add_mode:none|continuation|bounce|both; add_bounce_atr:1.0-3.0; add_breakout:3-20; "
    "add_min_bars:2-12; add_spacing_atr:0.8-2.5; min_avg_stop_gap:0-0.01; cushion_pct:0.005-0.03; "
    "trail_atr:1.5-4.0; trail_start_r:0.5-1.5; be_trigger_r:0.8|1.0|1.2|99; "
    "exit_type:channel|ema_cross|rsi_mid|trailing_only; exit_channel:10-60; "
    "partial_at_r:0|1.0|1.5|2.0|3.0; partial_frac:0|0.25|0.33|0.5。"
)

SCHEMA = (
    '输出 JSON：{"idea":"中文：本轮为什么这样改/是否否定用户方法","gene":{...全部字段...},'
    '"rules":["中文规则1","规则2"]}'
)

bars_btc = es.load_bars(BTC)
bars_eth = es.load_bars(ETH)


def evaluate(gene_raw: dict[str, Any]) -> dict[str, Any]:
    gene = es.normalize_gene(gene_raw)
    try:
        btc = es.simulate(bars_btc, gene, split_ts=SPLIT)
        eth = es.simulate(bars_eth, gene, split_ts=SPLIT)
    except Exception as exc:  # noqa: BLE001
        return {"gene": gene, "valid": False, "fitness": -99.0, "error": str(exc)[:200]}
    rets = [btc.get("is_return"), btc.get("oos_return"), eth.get("is_return"), eth.get("oos_return")]
    dds = [btc.get("is_dd"), btc.get("oos_dd"), eth.get("is_dd"), eth.get("oos_dd")]
    if any(x is None for x in rets + dds):
        return {"gene": gene, "valid": False, "fitness": -99.0, "error": "no split"}
    trades_ok = ((btc.get("is_trades") or 0) >= 15 and (btc.get("oos_trades") or 0) >= 8
                 and (eth.get("is_trades") or 0) >= 15 and (eth.get("oos_trades") or 0) >= 8)
    viol = 0
    if min(rets) <= 0:
        viol += 1
    if max(btc["is_dd"], eth["is_dd"]) > 0.682:
        viol += 1
    if max(btc["oos_dd"], eth["oos_dd"]) > 0.682:
        viol += 1
    if not trades_ok:
        viol += 1
    cal = {
        "btc_is": btc["is_cagr"] / max(btc["is_dd"], 0.02),
        "eth_is": eth["is_cagr"] / max(eth["is_dd"], 0.02),
        "btc_oos": btc["oos_cagr"] / max(btc["oos_dd"], 0.02),
        "eth_oos": eth["oos_cagr"] / max(eth["oos_dd"], 0.02),
    }
    profit_score = ((1.0 + btc["total_return"]) * (1.0 + eth["total_return"])) ** 0.5 - 1.0
    robust = 0.5 * min(cal["btc_is"], cal["eth_is"]) + 0.5 * min(cal["btc_oos"], cal["eth_oos"])
    risk_flag = (max(btc["is_dd"], eth["is_dd"], btc["oos_dd"], eth["oos_dd"]) > 0.682)
    valid = viol == 0
    fitness = profit_score if valid else profit_score - 2.0 - 0.5 * viol
    return {"gene": gene, "valid": valid, "fitness": round(fitness, 4),
            "profit_score": round(profit_score, 4), "robust_calmar": round(robust, 4),
            "violations": viol, "risk_flag": risk_flag,
            "calmars": {k: round(v, 3) for k, v in cal.items()},
            "btc": {k: btc.get(k) for k in ("total_return", "is_return", "is_cagr", "is_dd", "is_trades",
                                             "oos_return", "oos_cagr", "oos_dd", "oos_trades", "trades",
                                             "adds", "avg_r", "win_rate", "max_dd")},
            "eth": {k: eth.get(k) for k in ("total_return", "is_return", "is_cagr", "is_dd", "is_trades",
                                             "oos_return", "oos_cagr", "oos_dd", "oos_trades", "trades",
                                             "adds", "avg_r", "win_rate", "max_dd")}}


def compact_elite(rec: dict[str, Any]) -> dict[str, Any]:
    ev = rec["eval"]
    g = rec["gene"]
    return {
        "fitness": ev.get("fitness"), "valid": ev.get("valid"), "robust_calmar": ev.get("robust_calmar"),
        "profit_score": ev.get("profit_score"), "risk_flag": ev.get("risk_flag"), "violations": ev.get("violations"),
        "family": g["family"], "direction": g["direction"], "add_mode": g["add_mode"],
        "gene": {k: g[k] for k in GENE_KEYS},
        "btc": {k: ev["btc"].get(k) for k in ("total_return", "is_return", "is_dd", "oos_return", "oos_dd", "trades", "adds", "avg_r")},
        "eth": {k: ev["eth"].get(k) for k in ("total_return", "is_return", "is_dd", "oos_return", "oos_dd", "trades", "adds", "avg_r")},
    }


def compact_history(history: list[dict[str, Any]], n: int = 4) -> list[dict[str, Any]]:
    out = []
    for h in history[-n:]:
        g = h["gene"]
        ev = h["eval"]
        out.append({
            "round": h["round"], "source": h["source"], "idea": h.get("idea", "")[:300],
            "family": g.get("family"), "direction": g.get("direction"), "add_mode": g.get("add_mode"),
            "gene": {k: g.get(k) for k in ("family", "direction", "ema_fast", "ema_slow", "breakout",
                                            "roc_period", "roc_threshold", "rsi_period", "rsi_buy", "rsi_sell",
                                            "atr_mult", "risk_pct", "max_adds", "add_mode", "add_bounce_atr",
                                            "add_spacing_atr", "cushion_pct", "trail_atr", "trail_start_r",
                                            "be_trigger_r", "exit_type", "exit_channel", "partial_at_r", "partial_frac")},
            "fitness": ev.get("fitness"), "valid": ev.get("valid"), "risk_flag": ev.get("risk_flag"),
            "btc": {k: ev["btc"].get(k) for k in ("is_return", "is_dd", "oos_return", "oos_dd")},
            "eth": {k: ev["eth"].get(k) for k in ("is_return", "is_dd", "oos_return", "oos_dd")},
        })
    return out


def main() -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument("--rounds", type=int, default=50)
    parser.add_argument("--seed", type=int, default=20261217)
    parser.add_argument("--out", type=Path, default=ROOT / "data/research/evolve50.json")
    parser.add_argument("--rounds-log", type=Path, default=ROOT / "data/research/evolve50-rounds.jsonl")
    parser.add_argument("--timeout", type=float, default=90.0)
    parser.add_argument("--max-tokens", type=int, default=800)
    args = parser.parse_args()
    rng = random.Random(args.seed)
    t0 = time.time()

    # seed population: known method A + diverse random genes
    seed_a = {
        "family": "trend_breakout", "direction": "trend", "ema_fast": 50, "ema_slow": 200,
        "breakout": 20, "roc_period": 20, "roc_threshold": 0.01, "rsi_period": 14,
        "rsi_buy": 30, "rsi_sell": 70, "er_period": 50, "er_min": 0.0, "atr_mult": 3.0,
        "risk_pct": 0.035, "max_adds": 1, "add_mode": "both", "add_bounce_atr": 2.83,
        "add_breakout": 5, "add_min_bars": 4, "add_spacing_atr": 1.23,
        "min_avg_stop_gap": 0.002, "cushion_pct": 0.014, "trail_atr": 2.45,
        "trail_start_r": 0.53, "be_trigger_r": 1.2, "exit_type": "channel",
        "exit_channel": 60, "partial_at_r": 0.0, "partial_frac": 0.25,
    }
    population: list[dict[str, Any]] = []

    def add_rec(rec: dict[str, Any]) -> None:
        population.append(rec)
        population.sort(
            key=lambda r: (1 if r.get("eval", {}).get("valid") else 0,
                           r.get("eval", {}).get("fitness", -99)), reverse=True,
        )
        del population[40:]

    pop_keys = set()
    def add_gene(gene_raw: dict[str, Any], source: str, idea: str = "", rnd: int = 0) -> dict[str, Any]:
        ev = evaluate(gene_raw)
        rec = {"round": rnd, "source": source, "idea": idea, "gene": ev["gene"], "eval": ev}
        add_rec(rec)
        return rec

    a_rec = add_gene(seed_a, "seed_A", "known method A from round-1 review (risk 3.5%)")
    print("seed A", a_rec["eval"].get("fitness"), a_rec["eval"].get("valid"), flush=True)
    seed_high = dict(seed_a)
    seed_high["risk_pct"] = 0.08
    h_rec = add_gene(seed_high, "seed_A_highrisk", "known method A at risk 8% (profit baseline)")
    print("seed A@8%", h_rec["eval"].get("fitness"), h_rec["eval"].get("valid"),
          h_rec["eval"].get("btc", {}).get("total_return"), h_rec["eval"].get("eth", {}).get("total_return"), flush=True)
    seed_old_best = {
        "family": "trend_breakout", "direction": "trend", "ema_fast": 20, "ema_slow": 192,
        "breakout": 26, "atr_mult": 3.0, "risk_pct": 0.0343, "max_adds": 0, "add_mode": "none",
        "trail_atr": 2.8046, "trail_start_r": 0.53, "be_trigger_r": 1.2, "exit_type": "ema_cross",
        "try": 1,
    }
    seed_old_best.pop("try")
    o_rec = add_gene(seed_old_best, "seed_old_best", "best no-add trend method from previous 50 rounds")
    print("seed old best", o_rec["eval"].get("fitness"), o_rec["eval"].get("valid"), flush=True)
    for k in range(24):
        fam = ["trend_breakout", "ema_cross", "momentum", "mean_reversion", "trend_pullback"][k % 5]
        add_gene(es.sample_gene(rng, family=fam), "seed_random")
    print("initial population", len(population), "valid", sum(1 for p in population if p["eval"].get("valid")), flush=True)

    history: list[dict[str, Any]] = []
    rounds_log = args.rounds_log.open("w", encoding="utf-8")

    def log_record(rec: dict[str, Any]) -> None:
        rounds_log.write(json.dumps({"round": rec.get("round"), "source": rec.get("source"),
                                     "idea": rec.get("idea"), "gene": rec.get("gene"),
                                     "eval": {k: rec["eval"].get(k) for k in
                                              ("fitness", "valid", "risk_flag", "violations", "robust_calmar",
                                               "calmars", "btc", "eth")}},
                                    ensure_ascii=False) + "\n")
        rounds_log.flush()

    for rnd in range(1, args.rounds + 1):
        elites = population[:5]
        user = (
            "用户原始方法（可以被否定/修改）：只顺主趋势做单；每批仓位先定止损、按风险预算÷止损距离算数量；"
            "加仓可在趋势延续或反弹进行；加仓价与新均价必须留在止损安全一侧；不频繁加仓；移动止损只收紧。"
            "用户希望涌现更高级的交易模式，不局限于原系统；请大胆探索其他家族/方向，甚至否定趋势跟随或加仓。\n\n"
            "奖励规则（本轮以盈利为唯一目标）：fitness = 盈利 = BTC与ETH全期(2021-2026)复利增长的几何平均；"
            "样本内2021-2024、样本外2025-2026仍用于硬性验证：四个收益都>0、样本内/样本外回撤<=68.2%、交易数足够，"
            "否则无效。所有者接受最大回撤 68.2%，不要因回撤在 35%-68.2% 就自我否决；超过 68.2% 才是风险过大。"
            "为追求更高利润，可以（并且鼓励）在 68.2% 回撤内提高风险比例到接近 8%、使用 1-3 次加仓或 10× 杠杆；"
            "不要用 Calmar 或“太保守”去压低收益；但必须同时报告 BTC、ETH 的 IS/OOS 收益与回撤。\n\n"
            "当前精英（前5）：\n" + json.dumps([compact_elite(e) for e in elites], ensure_ascii=False) + "\n\n"
            "最近迭代：\n" + json.dumps(compact_history(history), ensure_ascii=False) + "\n\n"
            + SPEC + "\n\n" + SCHEMA
            + "\n\n请提出本轮一个基因：可以保留/突变精英，也可以换家族/方向/退出/加仓模式，"
              "甚至 max_adds=0、mean_reversion 等完全不同的模式。要给出完整字段。"
        )
        idea = ""
        model_rec = None
        for attempt in range(2):
            try:
                res = call_brain("http://127.0.0.1:18100", "qwen2.5-7b-instruct", SYSTEM,
                                 user if attempt == 0 else user + "\n注意：上次输出不是合法JSON，这次只输出合法JSON对象。",
                                 timeout=args.timeout, max_tokens=args.max_tokens, temperature=0.75)
                parsed = _extract_json(res.get("content") or "")
                gene = es.normalize_gene(parsed.get("gene") or {})
                idea = str(parsed.get("idea") or "")
                model_rec = add_gene(gene, "llm", idea, rnd)
                model_rec["rules"] = parsed.get("rules") or []
                break
            except Exception as exc:  # noqa: BLE001
                print(f"round {rnd} llm attempt {attempt + 1} failed: {str(exc)[:160]}", flush=True)
                time.sleep(1)
        # local offspring: mutations + crossover (evolutionary / ML step)
        local_recs = []
        if elites:
            parent = elites[0]["gene"]
            for strength in (2, 4):
                child = es.mutate_gene(rng, parent, strength=strength)
                local_recs.append(add_gene(child, "mutation", f"mutate strength {strength}", rnd))
            if len(elites) > 1:
                child = es.crossover(rng, elites[0]["gene"], elites[1]["gene"])
                local_recs.append(add_gene(child, "crossover", "crossover top2", rnd))
        else:
            local_recs.append(add_gene(es.sample_gene(rng), "random", "random restart", rnd))
        # occasionally inject a completely new family to keep exploration alive
        if rnd % 7 == 0:
            fam = rng.choice(["trend_breakout", "ema_cross", "momentum", "mean_reversion", "trend_pullback"])
            local_recs.append(add_gene(es.sample_gene(rng, family=fam), "explore", f"random {fam}", rnd))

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
              f"best_family={best['gene'].get('family')} best_gene={ {k: best['gene'].get(k) for k in ('family','direction','add_mode','risk_pct','max_adds','ema_slow','breakout','atr_mult','trail_atr','exit_type','exit_channel','rsi_buy','rsi_sell')} } "
              f"elapsed={time.time() - t0:.0f}s", flush=True)
        if rnd % 5 == 0:
            args.out.write_text(json.dumps({
                "rounds_done": rnd, "elapsed_s": round(time.time() - t0, 1),
                "population_top": [compact_elite(e) for e in population[:10]],
                "history": [{"round": h["round"], "source": h["source"], "idea": h.get("idea", "")[:200],
                             "gene": h["gene"], "fitness": h["eval"].get("fitness"),
                             "valid": h["eval"].get("valid")} for h in history[-20:]],
            }, ensure_ascii=False, indent=1), encoding="utf-8")

    # final synthesis from the brain
    final = None
    try:
        user = (
            "50轮迭代已经结束。下面是最终排名前8的精英（含不同家族/方向/加仓模式）与最后几轮记录。"
            "请用中文总结：1) 涌现出的最佳方法（或你否决用户方法的依据）；2) 它需要的规则/参数；"
            "3) 收益过高如何判定为风险过大（所有者接受最大回撤68.2%，超过68.2%才算过大；奖励是盈利）；"
            "4) 对用户原方法的保留/修改/否定建议；5) 如果以盈利为第一目标，模型是否愿意把风险提高到接近 8%。"
            "只输出JSON，不要markdown。\n"
            "精英：\n" + json.dumps([compact_elite(e) for e in population[:8]], ensure_ascii=False)
            + "\n最终记录：\n" + json.dumps(compact_history(history, 6), ensure_ascii=False)
            + '\n输出：{"summary":"中文总结","best_method":{"name":"","rules":[""],"key_params":{}},"'
              '"rejects_user_method":"是/否+原因","risk_rule":"","next_steps":[""]}'
        )
        res = call_brain("http://127.0.0.1:18100", "qwen2.5-7b-instruct", SYSTEM, user,
                         timeout=120.0, max_tokens=1200, temperature=0.3)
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
        "history_count": len(history),
        "history_tail": [{"round": h["round"], "source": h["source"], "idea": h.get("idea", "")[:200],
                          "gene": h["gene"], "fitness": h["eval"].get("fitness"),
                          "valid": h["eval"].get("valid")} for h in history[-40:]],
        "final": final,
    }, ensure_ascii=False, indent=1), encoding="utf-8")
    rounds_log.close()
    print("done, wrote", args.out, flush=True)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())

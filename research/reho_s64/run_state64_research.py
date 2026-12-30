#!/usr/bin/env python3
"""Reho S64-01..S64-05 isolated research runner.

No live executor, exchange, account, approval or production configuration is
modified. S64-02/03/05 are pre-registered only because the D01 data-rights gate
is HOLD; S64-01 and S64-04 run on synthetic fixtures only.
"""
from __future__ import annotations
import argparse, hashlib, json, math, os, pathlib, subprocess, sys, time
import numpy as np
import pandas as pd
HERE = pathlib.Path(__file__).resolve().parent
sys.path.insert(0, str(HERE))
import s64_core as core

ROOT = HERE.parent.parent
OUT = HERE / "s64"
DATA_RIGHTS = ROOT / "Reho_BTC_Financial_Validation_v0.1/d01/rights_clearance.json"
ZIP = pathlib.Path(os.environ.get("S64_BASELINE_ZIP", str(core.ZIP_DEFAULT)))


def now(): return time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime())
def wj(p, x): pathlib.Path(p).parent.mkdir(parents=True, exist_ok=True); pathlib.Path(p).write_text(json.dumps(x, indent=2), encoding="utf-8")
def sha(p): return hashlib.sha256(pathlib.Path(p).read_bytes()).hexdigest()


def preflight():
    exists = ZIP.exists(); zip_sha = sha(ZIP) if exists else None
    rights = json.loads(DATA_RIGHTS.read_text()) if DATA_RIGHTS.exists() else {"status": "HOLD"}
    mod, pm, cfg, _ = core.load_private(ZIP) if exists else (None, None, None, None)
    out = {"schema": "REHO-S64-PREFLIGHT-v1", "created_utc": now(), "baseline_zip": str(ZIP), "baseline_zip_exists": exists,
           "baseline_zip_sha256": zip_sha, "expected_zip_sha256": core.EXPECTED_ZIP_SHA, "zip_sha_match": zip_sha == core.EXPECTED_ZIP_SHA,
           "data_rights_status": rights.get("status", "HOLD"), "real_market_allowed": rights.get("status") == "CLEARED",
           "synthetic_scope": ["S64-01", "S64-04"], "real_market_experiments": ["S64-02", "S64-03", "S64-05"],
           "live_executor_started": False, "exchange_or_account_access": False,
           "status": "PASS_SYNTHETIC_ONLY" if exists and zip_sha == core.EXPECTED_ZIP_SHA else "HOLD"}
    wj(OUT / "preflight.json", out)
    print(json.dumps({k: out[k] for k in ["status", "zip_sha_match", "data_rights_status", "real_market_allowed"]}, indent=2))
    return out


def freeze():
    pre = json.loads((OUT / "preflight.json").read_text()) if (OUT / "preflight.json").exists() else preflight()
    files = {}
    for p in [HERE / "run_state64_research.py", HERE / "s64_core.py", HERE / "S64_PREREGISTRATION.md"]:
        if p.exists(): files[str(p.relative_to(ROOT))] = {"sha256": sha(p), "bytes": p.stat().st_size}
    # hash private baseline members, not copy their contents
    if ZIP.exists():
        import zipfile
        with zipfile.ZipFile(ZIP) as z:
            for name in ["source/state64_live.py", "source/position_management.py", "config/state64-live-config.json"]:
                files[name] = {"sha256": hashlib.sha256(z.read(name)).hexdigest(), "bytes": len(z.read(name)), "private": True}
    out = {"schema": "REHO-S64-PRE-RUN-v1", "created_utc": now(), "baseline_zip_sha256": core.EXPECTED_ZIP_SHA,
           "files": files, "real_market_rights": "HOLD", "scope": "S64-01/S64-04 synthetic fixtures; S64-02/03/05 pre-registered only"}
    wj(OUT / "PRE_RUN_MANIFEST.json", out)
    print(json.dumps({"stage": "freeze", "files": len(files), "scope": out["scope"]}, indent=2)); return out


def s64_01():
    mod, pm, cfg, zipsha = core.load_private(ZIP)
    now_ms = 1640995200000 + 300 * 86400000
    daily = core.synthetic_bars(300, 86400000, now_ms - 300 * 86400000, 20270420, daily=True)
    h4 = core.synthetic_bars(300, 4 * 3600 * 1000, now_ms - 300 * 4 * 3600 * 1000, 20270421, daily=False)
    d1 = core.synthetic_bars(300, 86400000, now_ms - 300 * 86400000, 20270422, daily=True)
    orig_d = mod._daily_state64(daily); ref_d = core.ref_daily_bits(daily)
    orig_4 = mod.state64(core.FakeAdapter(h4, d1), "ETHUSDT", h4[-1]["close_ms"]); ref_4 = core.ref_4h_bits(h4, d1)
    # causal future append test for 4h adapter; daily function has no explicit cutoff (caller must filter)
    class AllAdapter(core.FakeAdapter):
        def klines(self, symbol, interval, limit):
            rows = self.h4 if interval == "4h" else self.d1
            return 200, [[r["open_ms"], str(r["open"]), str(r["high"]), str(r["low"]), str(r["close"]), str(r["volume"]), r["close_ms"], str(r["quote_volume"]), 0, "0", str(r["taker_buy_quote"])] for r in rows]
    future = dict(h4[-1]); future["open_ms"] += 4 * 3600 * 1000; future["close_ms"] += 4 * 3600 * 1000
    future["close"] = future["close"] * 1.2; future["high"] = max(future["high"], future["close"]); future["volume"] *= 2
    a0 = core.FakeAdapter(h4, d1); a1 = AllAdapter(h4 + [future], d1)
    s0 = mod.state64(a0, "ETHUSDT", h4[-1]["close_ms"]); s1 = mod.state64(a1, "ETHUSDT", h4[-1]["close_ms"])
    # daily function without a cutoff changes when future rows are supplied; document rather than merge semantics
    daily_future = daily + [dict(daily[-1], close=daily[-1]["close"] * 1.5, high=daily[-1]["high"] * 1.5, close_ms=daily[-1]["close_ms"] + 86400000, volume=daily[-1]["volume"] * 3)]
    orig_d_future = mod._daily_state64(daily_future)
    # exit / risk counterexamples
    plan = {"take_profit_r": 2.0}
    long_tranches = [{"qty": 1.0, "entry": 100.0, "stop": 101.0, "initial_stop": 90.0, "risk": 10.0}]
    state_long = {"close": 112.0, "side": 1}
    orig_tp = mod.plan_exit_required(plan, state_long, 1, True, long_tranches)
    ref_tp = core.reference_tp(plan, state_long, 1, long_tranches)
    short_tranches = [{"qty": -1.0, "entry": 100.0, "stop": 99.0, "initial_stop": 110.0, "risk": 10.0}]
    state_short = {"close": 90.0, "side": -1}
    orig_tp_short = mod.plan_exit_required(plan, state_short, -1, True, short_tranches)
    ref_tp_short = core.reference_tp(plan, state_short, -1, short_tranches)
    orig_risk_long = pm.open_risk_usdt({"BTCUSDT": {"tranches": long_tranches}})
    ref_risk_long = core.reference_open_risk({"BTCUSDT": {"tranches": long_tranches}})
    orig_risk_short = pm.open_risk_usdt({"ETHUSDT": {"tranches": short_tranches}})
    ref_risk_short = core.reference_open_risk({"ETHUSDT": {"tranches": short_tranches}})
    # trailing breakeven after partial qty reduction
    policy = {"trailing_stop_atr": 2.5, "breakeven_at_r": 1.0}
    tr = {"qty": 0.5, "entry": 100.0, "stop": 90.0, "initial_stop": 90.0, "risk": 10.0}
    orig_trail = pm.trailing_stop_target(policy, tr, {"close": 110.0, "atr": 10.0})
    ref_trail = 100.0  # initial risk/unit = 20? see note below: initial risk 10 / initial qty 1 = 10; current qty .5 -> reference must keep initial per-unit risk
    # scale-out after partial qty reduction
    orig_scale = pm.scale_out_last_tranche({"scale_out_r": 1.0, "scale_out_fraction": .5}, {"close": 111.0}, [tr], 1)
    # synthetic reference ledger events (entry, trail, partial scale, failed gap stop, duplicate, retry)
    ledger = []; init_eq = 1000.0; cash = init_eq; realized = 0.0; fees = 0.0; qty = 0.0; entry = 0.0; stop = 0.0; initial_stop = 0.0; mark = 0.0
    def row(event, **kw):
        nonlocal cash, realized, fees, qty, entry, stop, initial_stop, mark
        tranche = {"qty": qty, "entry": entry, "stop": stop, "initial_stop": initial_stop} if qty else []
        orig = pm.open_risk_usdt({"X": {"tranches": [dict(tranche, risk=abs(entry - initial_stop) * abs(qty))]}}) if qty else 0.0
        ref = core.reference_open_risk({"X": {"tranches": [tranche]}}) if qty else 0.0
        row = {"event": event, "mark": mark, "position_qty": qty, "entry": entry, "initial_stop": initial_stop, "current_stop": stop,
               "initial_risk": abs(entry - initial_stop) * abs(qty) if qty else 0.0,
               "original_open_risk": orig, "reference_remaining_risk": ref, "risk_difference": orig - ref, "net_equity": cash + realized + qty * (mark - entry) - fees,
               "fees_paid": fees, "duplicate_ignored": kw.get("duplicate", False), "fill_status": kw.get("fill", "FILLED")}
        ledger.append(row)
    # event 1 entry
    mark = 100.0; entry = 100.0; initial_stop = 90.0; stop = 90.0; qty = 1.0; fees += .05; row("entry_long")
    # event 2 trail before/after
    mark = 112.0; stop = 101.0; row("trail_stop_to_locked_profit")
    # event 3 partial scale
    oldq = qty; qty = .6; realized += (mark - entry) * (oldq - qty); fees += .02; row("partial_reduction_40pct")
    # event 4 fill failure at gap through stop
    mark = 88.0; row("gap_fill_failed_no_change", fill="FAILED")
    # event 5 duplicate partial event ignored
    row("duplicate_partial_ignored", duplicate=True)
    # event 6 retry gap stop fills at gap price
    realized += (mark - entry) * qty; qty = 0.0; fees += .03; row("gap_stop_retry_filled")
    pd.DataFrame(ledger).to_csv(OUT / "s64_01_reference_ledger.csv", index=False)
    out = {"schema": "REHO-S64-01-v1", "created_utc": now(), "baseline_zip_sha256": zipsha,
           "separate_definitions": {"btc_daily_label": orig_d["label"], "btc_daily_bits": orig_d["bits"], "btc_daily_reference_match": orig_d["label"] == ref_d["label"],
                                    "eth_4h_label": orig_4["label"], "eth_4h_bits": orig_4["bits"], "eth_4h_reference_match": orig_4["label"] == ref_4["label"],
                                    "semantics_note": "BTC daily uses close-location and 200/20+50/5 daily trends; ETH 4h uses taker-flow and 200/20+4h trends; labels are not interchangeable."},
           "causal_checks": {"eth_4h_future_bar_ignored": s0["label"] == s1["label"], "daily_function_has_no_internal_cutoff": orig_d["label"] != orig_d_future["label"],
                             "note": "_daily_state64 uses supplied rows; caller must provide only rows with close_ms<=decision cutoff. state64 itself filters close_ms<=now_ms."},
           "counterexamples": {"plan_exit_long_original": bool(orig_tp), "plan_exit_long_reference_initial_R": bool(ref_tp),
                               "plan_exit_short_original": bool(orig_tp_short), "plan_exit_short_reference_initial_R": bool(ref_tp_short),
                               "open_risk_long_original": orig_risk_long, "open_risk_long_reference": ref_risk_long,
                               "open_risk_short_original": orig_risk_short, "open_risk_short_reference": ref_risk_short,
                               "trailing_after_partial_original": orig_trail, "trailing_after_partial_reference_expected": ref_trail,
                               "scale_out_after_partial_original": bool(orig_scale),
                               "notes": ["plan_exit_required take-profit R is computed from current stops; trailing stop above entry shrinks weighted_risk and changes the initial R threshold.",
                                         "open_risk_usdt uses abs(entry-stop); a stop beyond entry is counted as positive open risk, while reference remaining risk is max(0, sign*(entry-stop)).",
                                         "trailing_stop_target and scale_out_last_tranche divide tranche risk by current qty; after partial reductions the per-unit risk changes."]},
           "ledger_rows": len(ledger), "synthetic_only": True}
    wj(OUT / "s64_01_results.json", out)
    print(json.dumps({"S64-01": "SYNTHETIC_ONLY", "daily_match": orig_d["label"] == ref_d["label"], "eth_match": orig_4["label"] == ref_4["label"],
                      "plan_exit_diff": bool(orig_tp) != bool(ref_tp), "risk_diff_long": orig_risk_long - ref_risk_long}, indent=2))
    return out


def s64_04():
    mod, pm, cfg, zipsha = core.load_private(ZIP)
    min_notional = {"BTCUSDT": 50.0, "ETHUSDT": 20.0}; step = {"BTCUSDT": .001, "ETHUSDT": .001}
    price = {"BTCUSDT": 45000.0, "ETHUSDT": 1500.0}; lev = {"BTCUSDT": 20, "ETHUSDT": 15}
    equity_levels = [5.0, 9.69909972, 29.5, 100.0, 1000.0, 10000.0]; atr_fracs = [.005, .01, .02, .05]
    feas = []
    for sym in ["BTCUSDT", "ETHUSDT"]:
        for eq in equity_levels:
            r_trade = min(float(cfg["tranche_risk_usdt"]), float(cfg["risk_per_trade_pct"]) * eq)
            r_open = min(float(cfg["risk_budget_usdt"]), float(cfg["max_open_risk_pct"]) * eq)
            loss_lim = min(float(cfg["loss_limit_usdt"]), float(cfg["max_session_loss_pct"]) * eq)
            for af in atr_fracs:
                stop_dist = price[sym] * af * float(cfg["stop_atr"]); raw_qty = r_trade / stop_dist if stop_dist > 0 else 0
                qty = math.floor((raw_qty / step[sym]) + 1e-9) * step[sym] if raw_qty > 0 else 0.0
                notional = qty * price[sym]; executable = qty > 0 and notional >= min_notional[sym]
                reason = "OK" if executable else ("QTY_BELOW_STEP" if raw_qty < step[sym] else "BELOW_MIN_NOTIONAL")
                feas.append({"symbol": sym, "equity_usdt": eq, "atr_fraction": af, "stop_distance_usdt": stop_dist,
                             "risk_per_trade_cap_usdt": r_trade, "open_risk_cap_usdt": r_open, "loss_limit_cap_usdt": loss_lim,
                             "qty_raw": raw_qty, "qty_rounded": qty, "notional_usdt": notional, "min_notional_usdt": min_notional[sym],
                             "leverage_cap": lev[sym], "executable": executable, "reason": reason})
    fd = pd.DataFrame(feas); fd.to_csv(OUT / "s64_04_feasibility.csv", index=False)
    # cost-in-R grid
    costs = []
    for sym in ["BTCUSDT", "ETHUSDT"]:
        for af in [.01, .02]:
            stop_dist = price[sym] * af * float(cfg["stop_atr"])
            for bps in [0, 2, 5, 7, 10, 20]:
                costs.append({"symbol": sym, "atr_fraction": af, "cost_bps_per_side": bps,
                              "round_trip_cost_R": 2 * bps / 10000 * price[sym] / stop_dist})
    pd.DataFrame(costs).to_csv(OUT / "s64_04_cost_sensitivity.csv", index=False)
    # deterministic synthetic path, same R sequence for all equity levels; costs/base, fill failure, gap
    rng = np.random.default_rng(20270420); rseq = rng.normal(0.10, 1.0, 120)
    path_rows = []; summaries = []
    for eq0 in equity_levels:
        for cost_bps in [0, 7, 20]:
            cash = eq0; peak = eq0; maxdd = 0.0; fills = 0; skipped = 0; fill_fail = 0; gaps = 0; risk_over = 0
            loss_lim = min(float(cfg["loss_limit_usdt"]), float(cfg["max_session_loss_pct"]) * eq0)
            halted = False; halted_at = None
            for j, r in enumerate(rseq):
                sym = "BTCUSDT"; af = .01; stop_dist = price[sym] * af * float(cfg["stop_atr"])
                risk = min(float(cfg["tranche_risk_usdt"]), float(cfg["risk_per_trade_pct"]) * cash)
                rawq = risk / stop_dist; qty = math.floor(rawq / .001 + 1e-9) * .001
                if qty <= 0 or qty * price[sym] < min_notional[sym]: skipped += 1; path_rows.append({"equity_start": eq0, "cost_bps": cost_bps, "trade": j, "action": "SKIP_NOTIONAL", "equity": cash}); continue
                if j % 10 == 0: fill_fail += 1; path_rows.append({"equity_start": eq0, "cost_bps": cost_bps, "trade": j, "action": "FILL_FAILED", "equity": cash}); continue
                cost_r = 2 * cost_bps / 10000 * price[sym] / stop_dist
                pnl = (r - cost_r) * risk
                if r < 0 and j % 17 == 0: pnl -= 0.25 * risk; gaps += 1
                if abs(min(0, pnl)) > risk * 1.05: risk_over += 1
                cash += pnl; fills += 1; peak = max(peak, cash); maxdd = max(maxdd, (peak - cash) / peak if peak > 0 else 0)
                path_rows.append({"equity_start": eq0, "cost_bps": cost_bps, "trade": j, "r": float(r), "pnl": cash - (path_rows[-1]["equity"] if path_rows else eq0), "equity": cash, "action": "FILLED"})
                if cash - eq0 <= -loss_lim: halted = True; halted_at = j; break
            summaries.append({"equity_start": eq0, "cost_bps": cost_bps, "final_equity": cash, "total_return_pct": (cash / eq0 - 1) * 100,
                              "max_drawdown_pct": maxdd * 100, "fills": fills, "skipped": skipped, "fill_failures": fill_fail, "gap_events": gaps,
                              "risk_overrun_count": risk_over, "halted": halted, "halted_at_trade": halted_at, "loss_limit_usdt": loss_lim})
    pd.DataFrame(path_rows).to_csv(OUT / "s64_04_synthetic_path.csv", index=False); pd.DataFrame(summaries).to_csv(OUT / "s64_04_summary.csv", index=False)
    out = {"schema": "REHO-S64-04-v1", "created_utc": now(), "baseline_zip_sha256": zipsha,
           "current_equity_usdt": 9.69909972, "feasibility_rows": len(feas),
           "current_equity_executable_any": bool(fd[(fd.equity_usdt == 9.69909972) & (fd.atr_fraction == .01)].executable.any()),
           "current_equity_note": "At current equity (9.6991 USDT) and 1%/4h ATR, the risk-sized quantity is below the exchange minimum notional on both BTC and ETH at 2.5 ATR stop; no minimum is reduced and no size is forced.",
           "cost_grid_note": "Costs are synthetic assumptions; real fee/slippage/funding evidence is HOLD and not claimed.",
           "synthetic_path_note": "One deterministic synthetic R sequence, 120 opportunities; fill failures 10%, gap losses on every 17th loss; not new market samples and not real performance.",
           "feasibility_csv": "s64/s64_04_feasibility.csv", "cost_csv": "s64/s64_04_cost_sensitivity.csv", "summary_csv": "s64/s64_04_summary.csv"}
    wj(OUT / "s64_04_results.json", out)
    print(json.dumps({"S64-04": "SYNTHETIC_ONLY", "rows": len(feas), "current_equity_executable_any": out["current_equity_executable_any"]}, indent=2))
    return out


def preregistered(exp):
    rights = json.loads(DATA_RIGHTS.read_text()) if DATA_RIGHTS.exists() else {"status": "HOLD"}
    out = {"schema": "REHO-S64-PREREG-v1", "experiment": exp, "created_utc": now(), "status": "HOLD_DATA_RIGHTS",
           "executed": False, "data_rights": rights.get("status", "HOLD"),
           "pre_registered": True, "reason": "S64-02/03/05 require licensed real BTC data and D01-D; only S64-01/S64-04 synthetic fixtures are authorized in this run."}
    wj(OUT / f"{exp.lower().replace('-', '_')}_hold.json", out)
    print(json.dumps({"experiment": exp, "status": "HOLD", "reason": out["reason"]}, indent=2)); return out


def verify():
    req = ["s64_01_results.json", "s64_04_results.json"]
    present = {r: (OUT / r).exists() for r in req}
    ktb = json.loads((OUT / "ktb_s64_receipt.json").read_text()) if (OUT / "ktb_s64_receipt.json").exists() else {"status": "MISSING"}
    out = {"schema": "REHO-S64-VERIFY-v1", "created_utc": now(), "synthetic_outputs": present,
           "ktb_receipt": ktb, "status": "PASS_SYNTHETIC_ONLY" if all(present.values()) and ktb.get("status") == "PASS" else "HOLD",
           "real_market_experiments": {"S64-02": "HOLD_DATA_RIGHTS", "S64-03": "HOLD_DATA_RIGHTS", "S64-05": "HOLD_DATA_RIGHTS"},
           "live_executor_started": False, "no_exchange_or_account": True}
    wj(OUT / "verification.json", out); print(json.dumps(out, indent=2)); return out


def report():
    out = {"schema": "REHO-S64-REPORT-STATE-v1", "created_utc": now(), "status": "PARTIAL_SYNTHETIC_ONLY",
           "executed": ["S64-01 synthetic ledger", "S64-04 synthetic capital/execution"],
           "pre_registered_hold": ["S64-02", "S64-03", "S64-05"],
           "real_market_conclusion": "HOLD: D01-A rights not cleared; no real BTC financial claim.",
           "key_finding": "S64-01 found plan_exit_required changes the take-profit R threshold when the current trailing stop crosses entry, and open_risk_usdt overstates remaining risk when a stop is beyond entry. S64-04 found current equity 9.6991 USDT cannot support minimum notional for either asset at 2.5*ATR under the existing risk caps."}
    wj(OUT / "report_state.json", out); print(json.dumps(out, indent=2)); return out


def main():
    ap = argparse.ArgumentParser(); ap.add_argument("--stage", choices=["preflight", "freeze", "verify", "report"]); ap.add_argument("--experiment", choices=["S64-01", "S64-02", "S64-03", "S64-04", "S64-05"]); ap.add_argument("--resume", action="store_true")
    a = ap.parse_args()
    if a.stage:
        return {"preflight": preflight, "freeze": freeze, "verify": verify, "report": report}[a.stage]()
    if a.experiment:
        if a.experiment == "S64-01": return s64_01()
        if a.experiment == "S64-04": return s64_04()
        return preregistered(a.experiment)
    ap.error("provide --stage or --experiment")


if __name__ == "__main__":
    main()

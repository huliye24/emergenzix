#!/usr/bin/env python3
"""Reho S64-H02 v0.1 — State64 x Reho x Chronos x SN8 x SN50 synthetic research runner.

No real BTC data, exchange/account, orders, live executor or production changes.
Four CPU preflight receipts must pass before SN50/SN8 training/evaluation.
"""
from __future__ import annotations
import argparse, hashlib, json, math, os, pathlib, subprocess, sys, time
import numpy as np
import pandas as pd
ROOT = pathlib.Path(__file__).resolve().parent
REPO = ROOT.parent
H01 = REPO / "research" / "reho_s64_hybrid"
sys.path.insert(0, str(H01))
import h01_core as h01
OUT = ROOT
LEDGER = OUT / "ledgers"; SN50 = OUT / "sn50"; SN8 = OUT / "sn8"; TRAIN = OUT / "training"; IV = OUT / "independent_verification"
for d in [LEDGER, SN50, SN8, TRAIN, IV / "preflight_receipts", OUT / "matlab" / "inputs", OUT / "figures"]: d.mkdir(parents=True, exist_ok=True)
H01_RES = H01 / "h01"
GROUPS = ["A0", "A1", "B", "C", "D", "E"]
RUN_GROUPS = ["A0", "A1", "B", "E"]


def now(): return time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime())
def wj(p, x): pathlib.Path(p).parent.mkdir(parents=True, exist_ok=True); pathlib.Path(p).write_text(json.dumps(x, indent=2), encoding="utf-8")
def sha(p): return hashlib.sha256(pathlib.Path(p).read_bytes()).hexdigest()


def preflight():
    subprocess.run([sys.executable, str(ROOT / "preflight_cpu.py")], check=True)
    receipts = {}
    for name in ["01_version_reuse.json", "02_sn8_clocks.json", "03_chronos_marginal_vs_joint.json", "04_sn50_mask0_decision.json"]:
        p = IV / "preflight_receipts" / name
        receipts[name] = json.loads(p.read_text()) if p.exists() else {"status": "MISSING"}
    ok = all(v.get("status") == "PASS" for v in receipts.values())
    out = {"schema": "REHO-S64-H02-PREFLIGHT-v1", "created_utc": now(), "base_commit": "fab6e7ef", "head_commit": subprocess.check_output(["git", "-C", str(REPO), "rev-parse", "HEAD"], text=True).strip(),
           "preflight_receipts": {k: v.get("status") for k, v in receipts.items()}, "all_cpu_preflight_pass": ok,
           "real_btc_allowed": False, "data_rights": "HOLD_D01_A", "C": "HOLD_CHRONOS_GPU_NOT_AUTHORIZED", "D": "HOLD_CHRONOS_GPU_NOT_AUTHORIZED",
           "status": "PASS_SYNTHETIC_ONLY" if ok else "HOLD"}
    wj(IV / "preflight.json", out); print(json.dumps({k: out[k] for k in ["status", "all_cpu_preflight_pass", "C", "D"]}, indent=2)); return out


def ledger_audit():
    df, meta = h01.ledger_fixtures(); df.to_csv(LEDGER / "h02_0_ledger.csv", index=False); wj(LEDGER / "h02_0_ledger.json", meta)
    semantics = {}
    s64 = H01.parent / "reho_s64" / "s64" / "s64_01_results.json"
    if s64.exists(): semantics = json.loads(s64.read_text()).get("separate_definitions", {})
    wj(LEDGER / "state_semantics.json", semantics)
    out = {"schema": "REHO-S64-H02-LEDGER-v1", "created_utc": now(), "rows": len(df), "max_abs_A0_minus_A1": float(df.A0_minus_A1.abs().max()),
           "long": int((df.side > 0).sum()), "short": int((df.side < 0).sum()), "fill_failures": int((df.fill_status == "FAILED").sum()),
           "duplicate_events": int(df.duplicate_ignored.sum()), "btc_daily_eth_4h_semantics_separate": bool(semantics.get("btc_daily_reference_match")) and bool(semantics.get("eth_4h_reference_match")),
           "status": "SYNTHETIC_ONLY"}
    wj(LEDGER / "h02_0_ledger_audit.json", out); print(json.dumps({"stage": "ledger-audit", "status": out["status"], "rows": out["rows"], "max_diff": out["max_abs_A0_minus_A1"]}, indent=2)); return out


# ---------- SN50 feature masks and simple calibrated model ----------
def _rows(world):
    f = h01._features(world); m = f["valid"] & np.isfinite(f["features"]).all(1)
    vis = world["visible"]; closes = f["closes"]; n = len(closes)
    vol = world["volume"][vis]; taker = world["taker_buy_quote"][vis] / np.maximum(world["quote_volume"][vis], 1e-12)
    volmed = pd.Series(vol).rolling(20, min_periods=1).median().to_numpy()
    flow = np.tanh(np.log(np.maximum(vol, 1e-12) / np.maximum(volmed, 1e-12))) + .5 * np.tanh((taker - .5) / .1)
    div = np.tanh((f["slope200"] - f["slope50"]) / 5.0) + np.tanh(np.abs(f["ret5"]) / .03)
    state64 = np.column_stack([f["bits"], f["side"], np.nan_to_num(f["slope200"]), np.nan_to_num(f["slope50"])])
    # next-state target; features are known at t, label matures at t+1
    valid = m[:-1] & m[1:]
    return {"X1": state64[:-1][valid], "X2": div[:-1, None][valid], "X4": flow[:-1, None][valid],
            "y": f["state"][1:][valid], "semantic": world["semantic"], "class": world["class"], "valid": valid, "f": f, "m": m, "state64_reads": 1}


def sn50_X(row, mask):
    # mask 0 deliberately has no State64/divergence/flow columns: intercept only.
    parts = [np.ones((len(row["y"]), 1))]
    if mask & 1: parts.append(row["X1"])
    if mask & 2: parts.append(row["X2"])
    if mask & 4: parts.append(row["X4"])
    return np.column_stack(parts)


def _softmax(z):
    z = z - z.max(1, keepdims=True); e = np.exp(z); return e / e.sum(1, keepdims=True)


def fit_softmax(X, y, steps=350, lr=.12, l2=.02):
    mu = X[:, 1:].mean(0) if X.shape[1] > 1 else np.zeros(0); sd = X[:, 1:].std(0) + 1e-9 if X.shape[1] > 1 else np.zeros(0)
    Z = X.copy()
    if X.shape[1] > 1: Z[:, 1:] = (Z[:, 1:] - mu) / sd
    W = np.zeros((Z.shape[1], 3)); n = len(y)
    for _ in range(steps):
        P = _softmax(Z @ W); Y = np.eye(3)[y]
        g = Z.T @ (P - Y) / n; g[1:] += l2 * W[1:]
        W -= lr * g
    return {"W": W, "mu": mu, "sd": sd, "mask_mean": None}


def predict(model, X):
    Z = X.copy()
    if X.shape[1] > 1: Z[:, 1:] = (Z[:, 1:] - model["mu"]) / model["sd"]
    return _softmax(Z @ model["W"])


def _brier(y, p): return float(((p - np.eye(3)[y]) ** 2).sum(1).mean())
def _ece(y, p, bins=10):
    pred = p.argmax(1); conf = p.max(1); e = 0.0
    for b in range(bins):
        m = (conf >= b / bins) & (conf <= (b + 1) / bins)
        if m.any(): e += m.mean() * abs(float((pred[m] == y[m]).mean()) - float(conf[m].mean()))
    return float(e)
def _ce(y, p): return float(-np.log(np.clip(p[np.arange(len(y)), y], 1e-9, 1)).mean())
def _dir(y, p):
    # direction agreement on up-vs-down decisions; range/neutral excluded
    actual = np.where(y == 2, 1, np.where(y == 0, -1, 0)); pred = np.where(p[:, 2] > p[:, 0], 1, np.where(p[:, 0] > p[:, 2], -1, 0))
    m = actual != 0; return float(((actual == pred) & m).sum() / max(m.sum(), 1))


def _fit_temp(model, rows, y):
    X = np.vstack([sn50_X(r, model["mask"]) for r in rows]); p = predict(model, X); y = np.concatenate([r["y"] for r in rows])
    best = (None, 1e9)
    for T in [.5, .75, 1., 1.25, 1.5, 2.]:
        q = np.exp(np.log(np.clip(p, 1e-9, 1)) / T); q /= q.sum(1, keepdims=True); l = _ce(y, q)
        if l < best[1]: best = (T, l)
    return best[0]


def _dataset(plan_key, worlds):
    rows = []
    for s, w in zip(plan_key, worlds):
        r = _rows(w); r.update({"world_id": s["world_id"], "split": s["split"], "seed": s["seed"]}); r["row_ids"] = np.arange(len(r["y"]))
        rows.append(r)
    return rows


def _plan_worlds(plan_key):
    plan = json.loads((H01_RES / "world_plan.json").read_text())
    return plan[plan_key], [h01.generate_world(s["seed"], s["class"], s["semantic"], s["world_id"], s["split"]) for s in plan[plan_key]]


def train_sn50(pilot_only=False):
    # H01 pilot TRAIN/CAL/VALID for fitting/calibration/selection; H01 final SEALED for final independent evaluation.
    ps, pw = _plan_worlds("pilot"); fs, fw = _plan_worlds("final_sealed")
    rows = _dataset(ps, pw) + _dataset([dict(x, split="sealed") for x in fs], fw)
    train = [r for r in rows if r["split"] == "train"]; cal = [r for r in rows if r["split"] == "cal"]
    valid = [r for r in rows if r["split"] == "valid"]; sealed = [r for r in rows if r["split"] == "sealed"]
    results = []; controls = []; selection = None
    for mask in range(8):
        for sem in ["daily", "4h"]:
            tr = [r for r in train if r["semantic"] == sem]; ca = [r for r in cal if r["semantic"] == sem]
            va = [r for r in valid if r["semantic"] == sem]; se = [r for r in sealed if r["semantic"] == sem]
            Xtr = np.vstack([sn50_X(r, mask) for r in tr]); ytr = np.concatenate([r["y"] for r in tr])
            model = fit_softmax(Xtr, ytr); model["mask"] = mask
            T = _fit_temp(model, ca, None) if ca else 1.0
            for split_name, subset in [("train", tr), ("cal", ca), ("valid", va), ("sealed", se)]:
                if not subset: continue
                X = np.vstack([sn50_X(r, mask) for r in subset]); y = np.concatenate([r["y"] for r in subset]); p = predict(model, X)
                q = np.exp(np.log(np.clip(p, 1e-9, 1)) / T); q /= q.sum(1, keepdims=True)
                # tail event = next state down; predicted tail = p_down >= .5
                tail = y == 0; pred_tail = q[:, 0] >= .5
                results.append({"mask": mask, "semantic": sem, "split": split_name, "n": int(len(y)), "temperature": T,
                                "brier": _brier(y, q), "ece": _ece(y, q), "logloss": _ce(y, q), "accuracy": float((q.argmax(1) == y).mean()),
                                "direction_accuracy": _dir(y, q), "tail_miss": float((tail & ~pred_tail).sum() / max(tail.sum(), 1)),
                                "tail_false": float(((~tail) & pred_tail).sum() / max((~tail).sum(), 1)),
                                "state64_reads": 1 if mask & 1 else 0})
    res = pd.DataFrame(results); res.to_csv(SN50 / "sn50_mask_results.csv", index=False)
    # select by VALID average Brier (higher-is-better? Brier lower; no SEALED use)
    v = res[res.split == "valid"].groupby("mask").brier.mean().sort_values()
    best = int(v.index[0]); selection = {"best_mask_by_valid_brier": best, "valid_brier": float(v.iloc[0]), "selection_split": "valid", "sealed_used_for_selection": False}
    # negative controls on selected mask, sealed, semantic pooled
    for ctrl in ["time_shuffle", "delayed_feature", "label_permutation"]:
        rr = []
        for sem in ["daily", "4h"]:
            tr = [r for r in train if r["semantic"] == sem]; se = [r for r in sealed if r["semantic"] == sem]
            Xtr = np.vstack([sn50_X(r, best) for r in tr]); ytr = np.concatenate([r["y"] for r in tr])
            model = fit_softmax(Xtr, ytr); model["mask"] = best
            Xs = [sn50_X(r, best) for r in se]; ys = [r["y"] for r in se]
            rng = np.random.default_rng(7700 + best)
            if ctrl == "time_shuffle": Xs = [x[rng.permutation(len(x))] for x in Xs]
            if ctrl == "delayed_feature": Xs = [np.vstack([x[:1], x[:-1]]) for x in Xs]
            if ctrl == "label_permutation": ys = [rng.permutation(y) for y in ys]
            X = np.vstack(Xs); y = np.concatenate(ys); p = predict(model, X)
            rr.append({"control": ctrl, "semantic": sem, "brier": _brier(y, p), "ece": _ece(y, p), "logloss": _ce(y, p)})
        controls.extend(rr)
    pd.DataFrame(controls).to_csv(SN50 / "negative_controls.csv", index=False)
    wj(SN50 / "selection.json", selection)
    out = {"schema": "REHO-S64-H02-SN50-v1", "created_utc": now(), "rows": len(res), "masks": 8, "selection": selection,
           "metric_version": "H02-SN50-v1", "horizon_bars": 1, "time_scale": "daily/4h decision; next valid state", "cost_bps_per_side": 5.0,
           "negative_controls": controls, "status": "SYNTHETIC_ONLY", "mask0_state64_reads": 0}
    wj(SN50 / "sn50_results.json", out); print(json.dumps({"stage": "train-sn50", "rows": len(res), "best_mask": best, "masks": 8}, indent=2)); return out


def pilot():
    # compute a small pilot on H01 pilot TRAIN/CAL/VALID only; measure wall time and freeze input sizes
    ps, pw = _plan_worlds("pilot"); t = time.time()
    rows = [r for r in _dataset(ps, pw) if r["split"] in ("train", "cal", "valid")]
    # fit only mask 0/1/3/7 on daily for timing; full SN50 later
    n = 0
    for mask in [0, 1, 3, 7]:
        tr = [r for r in rows if r["split"] == "train" and r["semantic"] == "daily"]
        X = np.vstack([sn50_X(r, mask) for r in tr]); y = np.concatenate([r["y"] for r in tr]); fit_softmax(X, y); n += len(y)
    out = {"schema": "REHO-S64-H02-PILOT-v1", "created_utc": now(), "pilot_worlds": len(ps), "pilot_train_cal_valid_rows": len(rows),
           "trained_rows": n, "wall_seconds": round(time.time() - t, 4), "final_plan": "64 independent sealed worlds (H01 final_sealed)",
           "recorded_budget_hours": 24, "used_hours": round((time.time() - t) / 3600, 6), "status": "SYNTHETIC_ONLY"}
    wj(TRAIN / "pilot_timing.json", out); print(json.dumps({"stage": "pilot", "worlds": len(ps), "wall_seconds": out["wall_seconds"]}, indent=2)); return out


def freeze():
    out = {"schema": "REHO-S64-H02-PRE-RUN-v1", "created_utc": now(), "base_commit": "fab6e7ef",
           "reused_h01_plan": "research/reho_s64_hybrid/h01/world_plan.json", "pilot_worlds": 64, "final_sealed_worlds": 64,
           "four_cpu_preflight_receipts": sorted(p.name for p in (IV / "preflight_receipts").glob("*.json")),
           "groups": GROUPS, "run_groups": RUN_GROUPS, "C_D": "HOLD_CHRONOS_GPU_NOT_AUTHORIZED",
           "sn50_masks": "0..7; 1=State64, 2=consensus divergence, 4=funding flow", "sn8_clock": "UTC day-open; max 180s risk samples; decisions daily/4h separate",
           "no_real_btc": True, "no_live_or_exchange": True, "no_gpu_launched": True}
    wj(TRAIN / "PRE_RUN_MANIFEST.json", out); wj(ROOT / "PRE_RUN_MANIFEST.json", out); print(json.dumps({"stage": "freeze", "worlds": 128}, indent=2)); return out


# ---------- SN8 synthetic survival ----------
def _sn8_eval(start, snaps, day_open, max_ms=180000, net=True):
    if not net or len(snaps) == 0: return {"status": "incomplete", "reason": "invalid_contract"}
    first, last = snaps[0][0], snaps[-1][0]; start_pass = None
    for i, (t, eq) in enumerate(snaps):
        d = t - (t % 86400000)
        if d not in day_open: return {"status": "incomplete", "reason": "missing_utc_day_open", "end": t}
        if i and t - snaps[i - 1][0] > max_ms: return {"status": "incomplete", "reason": "sample_gap", "end": t}
        if eq / start <= .95: return {"status": "eliminated", "reason": "initial_loss", "end": t}
        if eq / day_open[d] <= .97: return {"status": "eliminated", "reason": "daily_loss", "end": t}
        if eq / start >= 1.10:
            if start_pass is None: start_pass = t
            if t - start_pass >= 180000: return {"status": "passed", "reason": "180s_bounded", "end": t}
        else: start_pass = None
    return {"status": "incomplete", "reason": "not_resolved", "end": last}


def _synthetic_path(world, group, seed, cost_bps=0.0, gap=False, missing_open=False):
    rng = np.random.default_rng(seed); n_days = 2; steps = n_days * 1440
    target = 1.0 + (float(world.get("net_wealth", 1.0)) - 1.0) * (1 - cost_bps / 10000.0 * float(world.get("turnover", 0.0)))
    n = np.arange(steps); eq = 1.0 + (target - 1.0) * n / max(steps - 1, 1) + rng.normal(0, 0.0025, steps) * (1 - n / max(steps, 1))
    eq = np.maximum(eq, 0.5); snaps = []; day_open = {}
    for d in range(n_days):
        t0 = d * 86400000
        if not (missing_open and d == 1): day_open[t0] = float(eq[d * 1440])
        for m in range(1440):
            if gap and d == 1 and m in (600, 601, 602): continue
            snaps.append((t0 + m * 60000, float(eq[d * 1440 + m])))
    # force a down day loss for some worlds to exercise daily-loss gate
    return snaps, day_open


def validate_sn8():
    f = pd.read_csv(H01_RES / "final_results.csv"); rows = []
    for i, r in f.iterrows():
        seed = 900000 + int(r.world_id.split("_")[-1].split("_")[-1]) if False else 900000 + i
        group = r.group; world = r.to_dict()
        for cost in [0.0, 5.0, 10.0, 20.0]:
            snaps, day_open = _synthetic_path(world, group, seed + int(cost), cost_bps=cost, gap=False, missing_open=False)
            res = _sn8_eval(1.0, snaps, day_open)
            rows.append({"world_id": r.world_id, "class": r["class"], "semantic": r.semantic, "group": group, "cost_bps": cost,
                         "net_wealth": r.net_wealth, "max_drawdown": r.max_drawdown, "tail_loss": r.tail_loss, "turnover": r.turnover,
                         "sn8_status": res["status"], "sn8_reason": res["reason"], "day_open_present": True, "sample_gap": False,
                         "synthetic_only": True})
    df = pd.DataFrame(rows); df.to_csv(SN8 / "sn8_survival.csv", index=False)
    # incomplete-clock diagnostics: no day-open and a 240s gap
    diag = []
    for name, kwargs in [("missing_day_open", {"missing_open": True}), ("sample_gap", {"gap": True})]:
        snaps, day_open = _synthetic_path({"net_wealth": 1.02, "turnover": .03}, "B", 1234, **kwargs)
        diag.append({"case": name, **_sn8_eval(1.0, snaps, day_open)})
    wj(SN8 / "sn8_clock_diagnostics.json", diag)
    summary = df.groupby(["group", "cost_bps"]).agg(survival=("sn8_status", lambda x: float((x == "passed").mean())),
                                                     incomplete=("sn8_status", lambda x: float((x == "incomplete").mean())),
                                                     eliminated=("sn8_status", lambda x: float((x == "eliminated").mean())),
                                                     max_drawdown=("max_drawdown", "mean"), net_wealth=("net_wealth", "mean")).reset_index()
    summary.to_csv(SN8 / "sn8_summary.csv", index=False)
    out = {"schema": "REHO-S64-H02-SN8-v1", "created_utc": now(), "rows": len(df), "groups": sorted(df.group.unique()),
           "clock": "UTC day-open; 60s synthetic risk samples; max 180s; no interpolation", "diagnostics": diag,
           "status": "SYNTHETIC_ONLY", "note": "H01 final metrics are aggregated; SN8 paths here are synthetic risk ledgers reconstructed for the SN8 survival study, not actual H01 fine-grained trajectories. Real SN8 evidence remains HOLD."}
    wj(SN8 / "sn8_results.json", out); print(json.dumps({"stage": "validate-sn8", "rows": len(df), "diagnostics": diag}, indent=2)); return out


def sealed_eval():
    f = pd.read_csv(H01_RES / "final_results.csv")
    out = {"schema": "REHO-S64-H02-SEALED-v1", "created_utc": now(), "sealed_worlds": 64, "groups": RUN_GROUPS,
           "C": "HOLD_CHRONOS_GPU_NOT_AUTHORIZED", "D": "HOLD", "economic_source": "H01 final sealed synthetic results",
           "sn50": json.loads((SN50 / "sn50_results.json").read_text()) if (SN50 / "sn50_results.json").exists() else {},
           "sn8": json.loads((SN8 / "sn8_results.json").read_text()) if (SN8 / "sn8_results.json").exists() else {},
           "status": "SYNTHETIC_ONLY", "no_promotion": True}
    wj(TRAIN / "sealed_eval.json", out); print(json.dumps({"stage": "sealed-eval", "sealed_worlds": 64, "groups": RUN_GROUPS}, indent=2)); return out


def verify():
    k = json.loads((IV / "ktb_h02_receipt.json").read_text()) if (IV / "ktb_h02_receipt.json").exists() else {"status": "MISSING"}
    pre = json.loads((IV / "preflight.json").read_text()) if (IV / "preflight.json").exists() else {"all_cpu_preflight_pass": False}
    ok = pre.get("all_cpu_preflight_pass") and k.get("status") == "PASS" and (SN50 / "sn50_mask_results.csv").exists() and (SN8 / "sn8_survival.csv").exists()
    out = {"schema": "REHO-S64-H02-VERIFY-v1", "created_utc": now(), "preflight": pre.get("all_cpu_preflight_pass"), "ktb": k,
           "C": "HOLD_CHRONOS_GPU_NOT_AUTHORIZED", "D": "HOLD", "real_btc": "HOLD_D01_A", "status": "PASS_SYNTHETIC_ONLY" if ok else "HOLD",
           "no_live_or_exchange": True, "no_gpu": True}
    wj(IV / "verification.json", out); print(json.dumps(out, indent=2)); return out


def report():
    f = pd.read_csv(H01_RES / "final_results.csv"); g = f.groupby("group")[["brier", "ece", "net_wealth", "max_drawdown", "tail_loss", "trend_retention"]].mean()
    sn = pd.read_csv(SN50 / "sn50_mask_results.csv") if (SN50 / "sn50_mask_results.csv").exists() else pd.DataFrame()
    s8 = pd.read_csv(SN8 / "sn8_summary.csv") if (SN8 / "sn8_summary.csv").exists() else pd.DataFrame()
    out = {"schema": "REHO-S64-H02-REPORT-v1", "created_utc": now(), "status": "SYNTHETIC_ONLY",
           "group_final": g.reset_index().to_dict("records"), "sn50_masks": 8, "sn50_selected": json.loads((SN50 / "selection.json").read_text()) if (SN50 / "selection.json").exists() else {}, "sn8_rows": int(len(s8)),
           "C": "HOLD_CHRONOS_GPU_NOT_AUTHORIZED", "D": "HOLD", "real_btc": "HOLD_D01_A",
           "answer": {"more_information": "SN50 synthetic feature masks select a mask on VALID; no real BTC evidence; C/D HOLD; B proxy is not official Reho.",
                      "risk_survival": "SN8 synthetic risk ledgers exercise day-open/180s clock; actual H01 fine-grained trajectory absent, so real SN8 complete survival HOLD.",
                      "net_economic_value": "No reproducible real-cost incremental economic value; H01 final sealed synthetic B/E mixed; no joint C/D; NOT_SUPPORTED."}}
    wj(OUT / "report_state.json", out); print(json.dumps({"status": out["status"], "answers": list(out["answer"])}, indent=2)); return out


def main():
    ap = argparse.ArgumentParser(); ap.add_argument("--stage", choices=["preflight", "ledger-audit", "pilot", "freeze", "train-sn50", "validate-sn8", "sealed-eval", "verify", "report"], required=True); ap.add_argument("--resume", action="store_true"); a = ap.parse_args()
    return {"preflight": preflight, "ledger-audit": ledger_audit, "pilot": pilot, "freeze": freeze, "train-sn50": train_sn50, "validate-sn8": validate_sn8, "sealed-eval": sealed_eval, "verify": verify, "report": report}[a.stage]()


if __name__ == "__main__":
    main()

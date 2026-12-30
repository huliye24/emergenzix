#!/usr/bin/env python3
"""EE02 GPU: Chronos-3-base native max probabilities (R3) and frozen REG embeddings (R4).

Reads EE02 raw trajectories, constructs the pre-registered origins, extracts
R3 probabilities and R4 embeddings, trains the L2 logistic R4 head on TRAIN only
(no Chronos weight updates), and writes long CSV/JSON receipts. CPU calibration
and evaluation are done separately.
"""
from __future__ import annotations
import argparse, csv, gc, json, os, pathlib, sys, time
import numpy as np
import torch
import torch.nn as nn

HERE = pathlib.Path(__file__).resolve(); EE02 = HERE.parents[1]
sys.path.insert(0, str(HERE))
import ee02_common as ee

LEVELS = [0.01, 0.05, 0.10, 0.25, 0.50, 0.75, 0.90, 0.95, 0.99, 0.995, 0.999]
SPLITS_NOMINAL = ["tune", "calibration", "sealed"]
SPLIT_FILE = {"train": "train_y", "tune": "tune_y", "calibration": "calibration_y", "sealed": "sealed_y"}
SHIFT_FILE = {"noise025": "noise_025_sealed_y", "noise050": "noise_050_sealed_y",
              "mech_mild": "mech_mild_sealed_y", "mech_severe": "mech_severe_sealed_y"}
NOMINAL_SETTINGS = ["primary", "L32", "L128", "h4", "h64"]


def build_origins(y, u, L, h):
    """Eligible non-overlapping origins, contexts, labels, current and future max."""
    ntraj, T = y.shape
    starts_all = np.arange(L, T - h + 1, h)
    ctx = []; labels = []; current = []; fmax = []; traj = []; starts = []
    for ti in range(ntraj):
        cur = y[ti, starts_all - 1]
        keep = starts_all[cur <= u]
        if len(keep) == 0: continue
        # future maxima for kept starts
        fut = np.stack([y[ti, s:s + h] for s in keep], axis=0)
        fm = fut.max(axis=1)
        z = y[ti, keep[:, None] - L + np.arange(L)[None, :]]
        ctx.append(z.astype("float32")); labels.append((fm > u).astype("int8")); current.append(y[ti, keep - 1].astype("float64"))
        fmax.append(fm.astype("float64")); traj.append(np.full(len(keep), ti, dtype="int16")); starts.append(keep.astype("int32"))
    return (np.concatenate(ctx), np.concatenate(labels), np.concatenate(current), np.concatenate(fmax),
            np.concatenate(traj), np.concatenate(starts))


def qprob(qvals, u):
    q = np.asarray(qvals, float); lv = np.asarray(LEVELS, float)
    order = np.argsort(q); q = q[order]; lv = lv[order]; q = np.maximum.accumulate(q)
    if u <= q[0]: return 1 - lv[0] / 2, 1 - lv[0], 1.0, "below_qmin"
    if u >= q[-1]: return (1 - lv[-1]) / 2, 0.0, 1 - lv[-1], "above_qmax"
    j = max(0, min(int(np.searchsorted(q, u, side="right") - 1), len(q) - 2))
    f = lv[j] if q[j + 1] == q[j] else lv[j] + (lv[j + 1] - lv[j]) * (u - q[j]) / (q[j + 1] - q[j])
    return 1 - f, 1 - f, 1 - f, "interpolated"


def infer_r3(pipe, ctx, L, h, u, batch=64):
    n = len(ctx); p = np.empty(n); lo = np.empty(n); hi = np.empty(n); st = []
    with torch.inference_mode():
        for s in range(0, n, batch):
            x = ctx[s:s + batch][:, None, :]
            qs, _ = pipe.predict_quantiles(x, prediction_length=h, quantile_levels=LEVELS,
                                           aggregation="max", batch_size=len(x), context_length=L,
                                           cross_learning=False)
            for i in range(len(x)):
                arr = qs[i].detach().cpu().numpy().reshape(-1)
                pp, ll, hh, status = qprob(arr, u)
                p[s + i] = pp; lo[s + i] = ll; hi[s + i] = hh; st.append(status)
    return p, lo, hi, st


def embed_r4(pipe, ctx, L, batch=128):
    out = []
    with torch.inference_mode():
        for s in range(0, len(ctx), batch):
            x = ctx[s:s + batch][:, None, :]
            embs, _ = pipe.embed(x, batch_size=len(x), context_length=L)
            # official embed: context patches, [REG], forecast patch; -2 is REG
            arr = np.stack([e[0, -2, :].detach().cpu().numpy() for e in embs], axis=0)
            out.append(arr.astype("float32"))
    return np.concatenate(out, axis=0)


def train_head(X, y, C=1.0, max_iter=40):
    """L2 logistic head on frozen embeddings; no Chroma weights are touched."""
    mean = X.mean(axis=0).astype("float32"); std = X.std(axis=0).astype("float32") + 1e-6
    device = torch.device("cuda")
    Z = torch.from_numpy(((X - mean) / std).astype("float32")).to(device)
    yy = torch.from_numpy(y.astype("float32")).to(device)
    D = Z.shape[1]
    w = torch.zeros(D, device=device, requires_grad=True)
    b = torch.zeros(1, device=device, requires_grad=True)
    opt = torch.optim.LBFGS([w, b], lr=1.0, max_iter=max_iter, tolerance_grad=1e-7,
                            tolerance_change=1e-10, history_size=10, line_search_fn="strong_wolfe")
    def closure():
        opt.zero_grad()
        logits = Z @ w + b
        loss = nn.functional.binary_cross_entropy_with_logits(logits, yy, reduction="sum") * C + 0.5 * (w * w).sum()
        loss.backward()
        return loss
    for _ in range(3):
        opt.step(closure)
    with torch.inference_mode():
        logits = Z @ w + b
        probs = torch.sigmoid(logits).cpu().numpy()
        loss = float(nn.functional.binary_cross_entropy_with_logits(logits, yy, reduction="mean").item())
    head = {"w": w.detach().cpu().numpy().astype("float32"), "b": b.detach().cpu().numpy().astype("float32"),
            "mean": mean, "std": std, "C": float(C), "n_train": int(len(X)), "n_events": int(np.sum(y)),
            "train_brier": float(np.mean((probs - y) ** 2)), "train_loss": loss, "solver": "torch LBFGS L2 logistic"}
    return head, probs


def head_predict(head, X):
    Z = (X - head["mean"]) / head["std"]
    return (1.0 / (1.0 + np.exp(-(Z @ head["w"] + head["b"])))).astype(float)


def main():
    ap = argparse.ArgumentParser(); ap.add_argument("--config", required=True); ap.add_argument("--systems", default="S01,S02,S03")
    args = ap.parse_args(); cfg = ee.load_config(args.config); data = EE02 / cfg["paths"]["data"]; outdir = EE02 / cfg["paths"]["results"]
    outdir.mkdir(parents=True, exist_ok=True)
    os.environ.setdefault("HF_HOME", cfg["chronos"]["cache_dir"]); os.environ["HF_HUB_OFFLINE"] = "1"; os.environ["TRANSFORMERS_OFFLINE"] = "1"
    from chronos import Chronos3Pipeline
    t0 = time.time(); pipe = Chronos3Pipeline.from_pretrained(cfg["chronos"]["model_id"], device_map="cuda")
    thresholds = json.loads((data / "thresholds.json").read_text())
    systems = [s.strip() for s in args.systems.split(",")]
    # ensure S01/S02 processed before S03 for source heads
    if "S03" in systems: systems = [s for s in systems if s != "S03"] + ["S03"]
    heads = {}; receipts = {}
    for system in systems:
        d = np.load(data / f"{system}.npz"); th = thresholds[system]; u = float(th["q99"])
        (outdir / f"chronos_ee02_{system}.csv").unlink(missing_ok=True)
        source_heads = {}; rows_written = 0
        rec = {"system": system, "settings": {}, "heads": []}
        if system in ("S01", "S02"):
            # primary heads first because shifted settings use them
            for setting in ["primary", "L32", "L128", "h4", "h64"]:
                st = cfg["evaluation"]["settings"][setting]; L = int(st["L"]); h = int(st["h"])
                tset = time.time()
                # R4 train embeddings/head
                y_train = d["train_y"]; ctx_tr, lab_tr, _, _, _, _ = build_origins(y_train, u, L, h)
                Xtr = embed_r4(pipe, ctx_tr, L); head, _ = train_head(Xtr, lab_tr.astype(float))
                heads[(system, setting)] = head; source_heads[setting] = head
                head_path = outdir / f"r4_head_{system}_{setting}.npz"
                np.savez_compressed(head_path, **head)
                rec["heads"].append({"setting": setting, "head": head_path.name, "n_train": len(Xtr), "n_events": int(lab_tr.sum()), "train_brier": head["train_brier"]})
                del Xtr; gc.collect()
                for split in SPLITS_NOMINAL:
                    y = d[SPLIT_FILE[split]]
                    ctx, lab, cur, fmax, traj, starts = build_origins(y, u, L, h)
                    r3p, r3lo, r3hi, r3st = infer_r3(pipe, ctx, L, h, u)
                    X = embed_r4(pipe, ctx, L); r4p = head_predict(head, X)
                    del X; gc.collect()
                    # write per-system CSV (appending via CSV handled below)
                    if "rows" not in rec: rec["rows"] = 0
                    out_csv = outdir / f"chronos_ee02_{system}.csv"
                    exists = out_csv.exists()
                    with open(out_csv, "a", newline="", encoding="utf-8") as f:
                        fields = ["system", "setting", "split", "trajectory", "start", "label", "current", "future_max",
                                  "R3_p", "R3_lower", "R3_upper", "R3_bound_status", "R4_p", "R4_p_S01", "R4_p_S02"]
                        wri = csv.DictWriter(f, fieldnames=fields, extrasaction="ignore")
                        if not exists: wri.writeheader()
                        for j in range(len(lab)):
                            wri.writerow({"system": system, "setting": setting, "split": split, "trajectory": int(traj[j]), "start": int(starts[j]),
                                          "label": int(lab[j]), "current": float(cur[j]), "future_max": float(fmax[j]),
                                          "R3_p": float(r3p[j]), "R3_lower": float(r3lo[j]), "R3_upper": float(r3hi[j]), "R3_bound_status": r3st[j],
                                          "R4_p": float(r4p[j])})
                    rows_written += len(lab); rec["rows"] = rows_written
                    rec["settings"].setdefault(setting, {})[split] = {"n": int(len(lab)), "events": int(lab.sum()), "wall_s": round(time.time() - tset, 2)}
                    if split == "sealed": rec["settings"][setting]["sealed"]["q"] = True
                    print(f"{system} {setting} {split} n={len(lab)} events={int(lab.sum())} elapsed={time.time()-tset:.1f}s", flush=True)
                rec["settings"][setting]["wall_s"] = round(time.time() - tset, 2)
            # shifts: R3 + frozen primary R4 head; sealed only
            primary_head = heads[(system, "primary")]
            for setting, file_key in SHIFT_FILE.items():
                L = 64; h = 16; y = d[file_key]; ctx, lab, cur, fmax, traj, starts = build_origins(y, u, L, h)
                r3p, r3lo, r3hi, r3st = infer_r3(pipe, ctx, L, h, u)
                X = embed_r4(pipe, ctx, L); r4p = head_predict(primary_head, X); del X; gc.collect()
                out_csv = outdir / f"chronos_ee02_{system}.csv"; exists = out_csv.exists()
                with open(out_csv, "a", newline="", encoding="utf-8") as f:
                    fields = ["system", "setting", "split", "trajectory", "start", "label", "current", "future_max",
                              "R3_p", "R3_lower", "R3_upper", "R3_bound_status", "R4_p", "R4_p_S01", "R4_p_S02"]
                    wri = csv.DictWriter(f, fieldnames=fields, extrasaction="ignore")
                    if not exists: wri.writeheader()
                    for j in range(len(lab)):
                        wri.writerow({"system": system, "setting": setting, "split": "sealed", "trajectory": int(traj[j]), "start": int(starts[j]),
                                      "label": int(lab[j]), "current": float(cur[j]), "future_max": float(fmax[j]),
                                      "R3_p": float(r3p[j]), "R3_lower": float(r3lo[j]), "R3_upper": float(r3hi[j]),
                                      "R3_bound_status": r3st[j], "R4_p": float(r4p[j])})
                rows_written += len(lab); rec["rows"] = rows_written
                rec["settings"][setting] = {"sealed": {"n": int(len(lab)), "events": int(lab.sum())}}
                print(f"{system} {setting} sealed n={len(lab)} events={int(lab.sum())}", flush=True)
        else:
            # S03: target transfer only; R3 and both source R4 primary heads; no fitting on S03
            ctx, lab, cur, fmax, traj, starts = build_origins(d["sealed_y"], u, 64, 16)
            r3p, r3lo, r3hi, r3st = infer_r3(pipe, ctx, 64, 16, u)
            X = embed_r4(pipe, ctx, 64)
            p_s01 = head_predict(heads[("S01", "primary")], X); p_s02 = head_predict(heads[("S02", "primary")], X)
            out_csv = outdir / f"chronos_ee02_{system}.csv"; exists = out_csv.exists()
            with open(out_csv, "a", newline="", encoding="utf-8") as f:
                fields = ["system", "setting", "split", "trajectory", "start", "label", "current", "future_max",
                          "R3_p", "R3_lower", "R3_upper", "R3_bound_status", "R4_p", "R4_p_S01", "R4_p_S02"]
                wri = csv.DictWriter(f, fieldnames=fields, extrasaction="ignore")
                if not exists: wri.writeheader()
                for j in range(len(lab)):
                    wri.writerow({"system": system, "setting": "primary", "split": "sealed", "trajectory": int(traj[j]), "start": int(starts[j]),
                                  "label": int(lab[j]), "current": float(cur[j]), "future_max": float(fmax[j]),
                                  "R3_p": float(r3p[j]), "R3_lower": float(r3lo[j]), "R3_upper": float(r3hi[j]),
                                  "R3_bound_status": r3st[j], "R4_p_S01": float(p_s01[j]), "R4_p_S02": float(p_s02[j])})
            rec["rows"] = int(len(lab)); rec["settings"] = {"primary": {"sealed": {"n": int(len(lab)), "events": int(lab.sum())}}}
            print(f"S03 primary sealed n={len(lab)} events={int(lab.sum())}", flush=True)
        receipts[system] = rec
    meta = {"schema": "REHO-EE02-CHRONOS-RUN-v1", "created_utc": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()),
            "model_id": cfg["chronos"]["model_id"], "snapshot": cfg["chronos"]["snapshot"], "aggregation": "max",
            "context_lengths": cfg["evaluation"]["context_lengths"], "horizons": cfg["evaluation"]["horizons"],
            "batch_size": cfg["chronos"]["batch_size"], "embed_batch_size": cfg["chronos"]["embed_batch_size"],
            "cross_learning": False, "quantile_levels": LEVELS, "wall_seconds": round(time.time() - t0, 3),
            "systems": receipts, "outputs": [f"chronos_ee02_{s}.csv" for s in systems],
            "note": "R3 native max quantile probability; R4 frozen REG embedding + L2 logistic head trained on TRAIN only; no Chronos weight updates."}
    (outdir / "chronos_ee02_receipt.json").write_text(json.dumps(meta, indent=2), encoding="utf-8")
    print(json.dumps({"done": True, "wall_seconds": meta["wall_seconds"], "systems": list(receipts)}, indent=2))


if __name__ == "__main__":
    main()

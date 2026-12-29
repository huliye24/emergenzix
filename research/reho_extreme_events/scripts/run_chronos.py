#!/usr/bin/env python3
"""EE01 available Chronos-3 zero-shot (max aggregation); HOLD for unavailable models."""
from __future__ import annotations
import argparse, json, os, pathlib, sys, time, copy
import numpy as np

sys.path.insert(0, str(pathlib.Path(__file__).resolve().parent))
import ee_common as ee

# The zero-shot path is executed in the isolated official Chronos venv on kairos-r1.
# This local/project script is safe to import even when chronos is absent.

def hold_receipt(root, mode, statuses, reason):
    rec = {"schema": "REHO-EXTREME-EVENTS-CHRONOS-HOLD-v1", "mode": mode, "status": "HOLD",
           "utc": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()), "reason": reason, "model_status": statuses}
    ee.write_json(root / "results" / f"chronos_{mode}_hold.json", rec)
    print(json.dumps(rec, indent=2)); return rec


def quantile_cdf_point(qvals, levels, u):
    q = np.asarray(qvals, dtype=float); lv = np.asarray(levels, dtype=float)
    order = np.argsort(q, kind="mergesort"); q = q[order]; lv = lv[order]
    q = np.maximum.accumulate(q)
    if u <= q[0]:
        return {"p": float(1.0 - lv[0] / 2.0), "lower": float(1.0 - lv[0]), "upper": 1.0, "status": "below_qmin"}
    if u >= q[-1]:
        return {"p": float((1.0 - lv[-1]) / 2.0), "lower": 0.0, "upper": float(1.0 - lv[-1]), "status": "above_qmax"}
    # interpolate probability at threshold u within the quantile grid
    j = int(np.searchsorted(q, u, side="right") - 1)
    j = max(0, min(j, len(q) - 2))
    if q[j + 1] == q[j]:
        f = float(lv[j])
    else:
        f = float(lv[j] + (lv[j + 1] - lv[j]) * (u - q[j]) / (q[j + 1] - q[j]))
    return {"p": float(1.0 - f), "lower": float(1.0 - f), "upper": float(1.0 - f), "status": "interpolated"}


def main():
    ap = argparse.ArgumentParser(description="EE01 Chronos-3 available zero-shot / HOLD-aware finetune")
    ap.add_argument("--config", required=True)
    ap.add_argument("--mode", choices=["zero-shot", "finetune"], required=True)
    ap.add_argument("--systems", default="S01,S02,S03")
    ap.add_argument("--max-origins", type=int, default=0, help="debug/smoke only; 0 = all")
    args = ap.parse_args()
    cfg = ee.load_config(args.config); root = ee.ROOT
    res_dir = root / cfg["paths"]["results"]; data_dir = root / cfg["paths"]["data"]
    statuses = {k: v.get("status") for k, v in cfg["chronos"]["models"].items()}
    if args.mode == "finetune":
        return hold_receipt(root, "finetune", statuses,
                            "EE02 fine-tuning is not executed in this first EE00/EE01 block: Chronos-2 weights unavailable, no network, no fine-tune budget; Chronos-3 official fine-tuning unsupported.")
    try:
        import torch
        from chronos import Chronos3Pipeline
    except Exception as exc:
        return hold_receipt(root, "zero-shot", statuses, f"Chronos package unavailable in this environment: {type(exc).__name__}: {exc}")
    if not torch.cuda.is_available():
        return hold_receipt(root, "zero-shot", statuses, "CUDA unavailable in this environment; no CPU Chronos run is substituted for the requested GPU zero-shot path.")
    cache = cfg["chronos"]["cache_dir"]
    os.environ["HF_HOME"] = cache; os.environ["HF_HUB_OFFLINE"] = "1"; os.environ["TRANSFORMERS_OFFLINE"] = "1"
    ck = cfg["chronos"]["models"]["C3_base_available"]
    if not ck.get("run"):
        return hold_receipt(root, "zero-shot", statuses, "C3_base_available is not enabled in config.")
    model_id = ck["requested_id"]
    t0 = time.time()
    pipe = Chronos3Pipeline.from_pretrained(model_id, device_map="cuda")
    # model provenance (read-only)
    snap = pathlib.Path(cache) / "hub" / ("models--" + model_id.replace("/", "--")) / "snapshots"
    info = {"schema": "REHO-EXTREME-EVENTS-CHRONOS-MODEL-v1", "model_id": model_id, "device": "cuda",
            "torch": torch.__version__, "cuda_device": torch.cuda.get_device_name(0),
            "cache_dir": cache, "load_seconds": round(time.time() - t0, 3)}
    snaps = sorted(snap.glob("*/config.json")) if snap.exists() else []
    if snaps:
        sp = snaps[-1].parent
        info["snapshot"] = sp.name
        info["config_sha256"] = ee.sha256_file(sp / "config.json")
        for w in sorted(sp.glob("*.safetensors")):
            info["weights_file"] = w.name; info["weights_bytes"] = w.stat().st_size; info["weights_sha256"] = ee.sha256_file(w)
    ee.write_json(res_dir / "chronos_model_info.json", info)
    levels = [float(x) for x in cfg["chronos"]["quantile_levels"]]
    context_length = int(cfg["chronos"]["context_length"]); pred_len = int(cfg["chronos"]["prediction_length"])
    out_records = []
    for system in [s.strip() for s in args.systems.split(",")]:
        ctx_path = data_dir / f"contexts_{system}_sealed.npz"
        if not ctx_path.exists():
            raise FileNotFoundError(ctx_path)
        d = np.load(ctx_path)
        contexts = d["contexts"].astype("float32")
        if args.max_origins and args.max_origins > 0:
            contexts = contexts[:args.max_origins]
            meta = {k: d[k][:args.max_origins] for k in ["trajectory", "start", "label", "current", "future_max"]}
        else:
            meta = {k: d[k] for k in ["trajectory", "start", "label", "current", "future_max"]}
        u = json.loads((data_dir / "thresholds.json").read_text())[system]["q99"]
        n = contexts.shape[0]
        q_store = np.empty((n, len(levels)), dtype=np.float32)
        ev_low = np.empty(n, dtype=float); ev_up = np.empty(n, dtype=float); ev_point = np.empty(n, dtype=float); status = []
        t_sys = time.time()
        for start in range(0, n, int(cfg["chronos"]["batch_size"])):
            x = contexts[start:start + int(cfg["chronos"]["batch_size"])][:, None, :]
            qs, _ = pipe.predict_quantiles(x, prediction_length=pred_len, quantile_levels=levels,
                                           aggregation="max", batch_size=len(x), context_length=context_length,
                                           cross_learning=bool(cfg["chronos"]["cross_learning"]))
            # Chronos3 returns one tensor per series; each has shape (n_variates=1, n_outputs=1, n_quantiles)
            if len(qs) != len(x):
                raise RuntimeError(f"unexpected Chronos quantile output length {len(qs)} vs {len(x)}")
            for i in range(len(x)):
                arr = qs[i].detach().cpu().numpy().reshape(-1)
                if arr.size != len(levels):
                    raise RuntimeError(f"unexpected quantile size {arr.size} vs {len(levels)}")
                q_store[start + i] = arr.astype(np.float32)
                res = quantile_cdf_point(arr, levels, u)
                ev_point[start + i] = res["p"]; ev_low[start + i] = res["lower"]; ev_up[start + i] = res["upper"]
                status.append(res["status"])
            if (start // int(cfg["chronos"]["batch_size"])) % 20 == 0:
                print(f"{system} batch {start}/{n} elapsed {time.time()-t_sys:.1f}s", flush=True)
        np.savez_compressed(res_dir / f"chronos3_base_quantiles_{system}.npz", quantiles=q_store,
                            levels=np.asarray(levels), **{k: meta[k] for k in meta})
        for j in range(n):
            out_records.append({
                "system": system, "split": "SEALED", "trajectory": int(meta["trajectory"][j]), "start": int(meta["start"][j]),
                "label": int(meta["label"][j]), "current": float(meta["current"][j]), "future_max": float(meta["future_max"][j]),
                "C3_base_available_p": float(ev_point[j]), "C3_base_available_lower": float(ev_low[j]),
                "C3_base_available_upper": float(ev_up[j]), "bound_status": str(status[j]),
                "q95_max": float(q_store[j, levels.index(0.95)]), "q99_max": float(q_store[j, levels.index(0.99)]),
                "q995_max": float(q_store[j, levels.index(0.995)]), "q999_max": float(q_store[j, levels.index(0.999)]),
                "threshold_u99": float(u),
            })
        print(f"{system} Chronos-3-base zero-shot done {n} origins in {time.time()-t_sys:.1f}s", flush=True)
    import csv
    p = res_dir / "chronos_predictions_sealed.csv"
    with p.open("w", newline="", encoding="utf-8") as f:
        w = csv.DictWriter(f, fieldnames=list(out_records[0].keys())); w.writeheader(); w.writerows(out_records)
    receipt = {
        "schema": "REHO-EXTREME-EVENTS-CHRONOS-RECEIPT-v1", "utc": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()),
        "mode": "zero-shot", "executed_models": ["C3_base_available"], "hold": {
            "C0_chronos2": "HOLD_NO_WEIGHTS_NO_NETWORK",
            "C3_mini": "HOLD_NOT_CACHED_NO_NETWORK",
            "C1_finetune": "HOLD_EE02_NOT_EXECUTED",
            "C2_frozen_head": "HOLD_EE02_NOT_EXECUTED",
            "C3_large_available": "HOLD_NOT_RUN_EE01_BUDGET",
        },
        "model_id": model_id, "device": "cuda", "context_length": context_length, "prediction_length": pred_len,
        "aggregation": "max", "cross_learning": bool(cfg["chronos"]["cross_learning"]),
        "quantile_levels": levels, "rows": len(out_records), "wall_seconds": round(time.time() - t0, 3),
        "model_info": info, "outputs": ["chronos_predictions_sealed.csv"] + [f"chronos3_base_quantiles_{s}.npz" for s in [s.strip() for s in args.systems.split(",")]],
        "note": "C3-base is an available official Chronos-3 checkpoint, not the unavailable requested chronos-3-mini. Exact requested C0/C3-mini/finetuning are HOLD; no fake results.",
    }
    ee.write_json(res_dir / "chronos_zero_shot_receipt.json", receipt)
    print(json.dumps({"done": True, "rows": len(out_records), "wall_seconds": receipt["wall_seconds"]}, indent=2))


if __name__ == "__main__":
    main()

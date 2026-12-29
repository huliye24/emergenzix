"""Bounded offline Chronos-2 fit, checkpoint round-trip and quantile score."""
import hashlib
import importlib.metadata
import itertools
import json
import math
import os
import random
import sys
import time
from pathlib import Path

from reho_r02 import trajectory

REV = "29ec3766d36d6f73f0696f85560a422f50e8498c"
SOURCE = {
    "config.json": "ef1143bfdc9c0376d9a056eefca46cb4b1ec3d0ffacd541ff56feb40fb708031",
    "model.safetensors": "ddcda3c7508bf2528087723e98a20707cc04b7f370ae275a9fd88078ddba4f42",
}


def fingerprint(root):
    result = {}
    for name in SOURCE:
        with (root / name).open("rb") as f:
            result[name] = hashlib.file_digest(f, "sha256").hexdigest()
    return result


def levels(seed):
    return list(itertools.accumulate(x for x, _ in trajectory(seed)))


def main(root):
    started = time.monotonic()
    if (root.name != REV or fingerprint(root) != SOURCE or
            importlib.metadata.version("chronos-forecasting") != "3.0.0" or
            os.getenv("HF_HUB_OFFLINE") != "1" or Path("run").exists()):
        raise ValueError("wrong source, environment or nonempty location")
    import numpy as np
    import torch
    from chronos import Chronos2Pipeline
    from transformers import TrainerCallback

    cap = 12 * 1024**3
    free, total = torch.cuda.mem_get_info()
    if total - free > 512 * 1024**2 or free < cap:
        raise RuntimeError("GPU busy")
    torch.cuda.set_per_process_memory_fraction(cap / total)
    random.seed(711)
    np.random.seed(711)
    torch.manual_seed(711)
    losses = []

    class Log(TrainerCallback):
        def on_log(self, args, state, control, logs=None, **kwargs):
            if logs and "loss" in logs:
                if not math.isfinite(logs["loss"]):
                    raise ValueError("training diverged")
                losses.append([state.global_step, logs["loss"]])

    def load(directory):
        return Chronos2Pipeline.from_pretrained(str(directory), device_map="cuda",
                                                local_files_only=True)

    train = [torch.tensor(levels(450000 + i), dtype=torch.float32) for i in range(32)]
    held = torch.tensor([levels(460000 + i)[:140] for i in range(16)], dtype=torch.float32)
    contexts = [v[:128].clone() for v in held]
    qs = [.1, .5, .9]

    def forecast(model):
        model.model.eval()
        output, _ = model.predict_quantiles(contexts, quantile_levels=qs,
                                             prediction_length=12, context_length=128,
                                             batch_size=4, cross_learning=False)
        p = torch.stack([v[0].cpu().double() for v in output])
        if p.shape != (16, 12, 3) or not p.isfinite().all() or (p.diff(dim=-1) < 0).any():
            raise ValueError("invalid forecast")
        err = held[:, 128:, None].double() - p
        q = torch.tensor(qs, dtype=torch.double)
        return p, torch.maximum(err * q, err * (q - 1)).mean().item()

    base = load(root)
    baseline, before = forecast(base)
    tuned = base.fit(inputs=train, prediction_length=12, context_length=128,
                     min_past=128, finetune_mode="full", output_dir="run",
                     num_steps=8, batch_size=4, learning_rate=1e-5,
                     seed=711, data_seed=711, callbacks=[Log()], logging_steps=1,
                     bf16=False, fp16=False, tf32=False,
                     logging_nan_inf_filter=False, disable_tqdm=True, report_to="none")
    if [i for i, _ in losses] != list(range(1, 9)):
        raise ValueError("missing step evidence")
    p, after = forecast(tuned)
    dest = Path("run/finetuned-ckpt")
    rebuilt = load(dest)
    replay, again = forecast(rebuilt)
    original = dict(base.model.named_parameters())
    changed = 0
    for name, param in rebuilt.model.named_parameters():
        saved = dict(tuned.model.named_parameters())[name]
        if not torch.equal(saved, param) or not param.isfinite().all():
            raise ValueError("checkpoint mismatch")
        changed += int(not torch.equal(param, original[name]))
    delta = (p - replay).abs().max().item()
    if not changed or delta > 1e-5 or fingerprint(root) != SOURCE:
        raise ValueError(f"round-trip failed: changed={changed}, max_diff={delta}, "
                         f"source_intact={fingerprint(root) == SOURCE}, "
                         f"attention={[m.model.config._attn_implementation for m in (tuned, rebuilt)]}")
    peak = torch.cuda.max_memory_reserved()
    secs = time.monotonic() - started
    if peak > cap or secs > 150:
        raise RuntimeError("budget exceeded")
    result = dict(revision=REV, steps=losses, tensors=len(original), changed=changed,
                  source=SOURCE, checkpoint=fingerprint(dest), seconds=secs, peak=peak,
                  prediction_change=(p-baseline).abs().max().item(), reload_error=delta,
                  before=before, after=after, reload=again, versions={
                      k: importlib.metadata.version(k) for k in
                      ("chronos-forecasting", "torch", "accelerate", "transformers")})
    Path("fit.json").write_text(json.dumps(result, allow_nan=False))
    Path("pred.json").write_text(json.dumps(dict(before=baseline.tolist(), after=p.tolist(),
                                                reload=replay.tolist()), allow_nan=False))


if __name__ == "__main__":
    main(Path(sys.argv[1]))

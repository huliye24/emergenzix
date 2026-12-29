"""Optional double precision batch replay against independent CPU aggregate scores."""
import json
import time
from pathlib import Path

from reho_r02 import estimate, trajectory


def main():
    start = time.monotonic()
    import torch
    cap = 2 * 1024**3
    free, total = torch.cuda.mem_get_info()
    if total - free > 512 * 1024**2 or free < cap:
        raise RuntimeError("GPU busy")
    torch.cuda.set_per_process_memory_fraction(cap / total)
    ref = json.loads(Path("summary.json").read_bytes())
    emission, transition = estimate()

    def tensor(x):
        return torch.tensor(x, device="cuda", dtype=torch.float64)

    means, variances = tensor(emission).T
    matrix = tensor(transition)
    output = {}
    for mode, base in (("nominal", 420000), ("stress", 430000)):
        data = tensor([list(trajectory(i, mode == "stress")) for i in range(base, base + 320)])
        obs, labels = data[:, :, 0], data[:, 32:, 1]
        prior = torch.full((320, 4), .25, device="cuda", dtype=torch.float64)
        log_l = -.5 * ((obs.unsqueeze(-1) - means).square() / variances + variances.log())
        history = []
        for ll in log_l.unbind(dim=1):
            p = (prior.log() + ll).softmax(dim=1)
            history.append(p)
            prior = p @ matrix
        states = torch.stack(history[32:], dim=1)
        prob = states[:, :, 2:].sum(dim=-1)
        direction = labels >= 2
        scores = dict(accuracy=((prob >= .5) == direction).double().mean().item(),
                      brier=(prob - direction.double()).square().mean().item(),
                      state_accuracy=(states.argmax(-1) == labels).double().mean().item())
        target = ref[mode]
        for k, value in scores.items():
            expected = target[k] if k == "state_accuracy" else target[k][0]
            if not abs(value - expected) < 1e-9:
                raise ValueError("CPU / CUDA mismatch")
        output[mode] = scores
    output.update(seconds=time.monotonic() - start, peak=torch.cuda.max_memory_reserved())
    print(json.dumps(output, allow_nan=False))


if __name__ == "__main__":
    main()

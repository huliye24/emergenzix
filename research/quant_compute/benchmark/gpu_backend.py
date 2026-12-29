"""Inert placeholder. No GPU discovery, CUDA import, driver or network call."""

def unexecuted_gpu_arms():
    return {
        "single_a10": {"status": "NOT_RUN", "reason": "resource/runtime approval absent",
                       "attempts": 0, "measurements": None, "parity": None},
        "dual_a10_workers": {"status": "NOT_RUN",
                            "reason": "distinct hosts; resource and network evidence absent",
                            "attempts": 0, "measurements": None, "parity": None},
    }


def run_gpu(*_args, **_kwargs):
    """Fail before any hardware interaction; no fallback disguised as GPU."""
    raise RuntimeError("GPU execution NOT RUN; this preparation is CPU-only")

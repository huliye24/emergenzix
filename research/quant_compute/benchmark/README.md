# T332.2 — bounded CPU reference preparation (#1510)

**Status: historical CPU synthetic smoke observed on prior head; current exact CPython 3.12.3 candidate smoke is pending independent KTB; single A10, dual A10, CUDA numerical parity and total CPU/GPU throughput comparison NOT RUN / HOLD. #1510 is not complete.** This is isolated scientific-compute scaffolding, not a market experiment, Chronos/Reho implementation, scheduler, registry, job submission or performance forecast. The [T332.1 topology inventory](../TOPOLOGY_AUDIT.md) observed two distinct hosts, one A10 each, not shared VRAM. It contains no resource approval, usable CUDA-runtime proof or measured link throughput. No GPU discovery/import, driver check, GPU package installation, model/data download, network probe, remote service access or production environment change was performed here.

## Frozen CPU fixtures and methodology

Execution baseline: exact CPython 3.12.3 (Linux stdlib only, no third-party dependencies). The existing KTB interpreter and the two previously inventoried A10 system Python versions are 3.12.3; that observation is not a CUDA/runtime execution receipt. All computations are small binary64 synthetic inputs from the explicit uint32 LCG in `cpu_reference.py`, seed **1510**. Inputs are concrete payloads, including the *caller-supplied shock arrays* in the path recurrence; a future device implementation must consume those same arrays rather than generate its own random numbers. The path recurrence is an elementary synthetic operation, not a fluid-wave equation or market simulator. The finite grid evaluates all 12 pairs without ranking/optimization. No event/available/decision market clocks apply, because there are no market observations or labels; index steps are not timestamps.

| Workload | Fixed shape and work unit |
|---|---|
| Matrix features | 64×16 input × 16×8 weights; 512 output elements |
| Independent paths | 32 independent paths × 64 explicit shocks; recurrence x[t+1] = 0.875 x[t] + shock[t]; 32 paths |
| Finite grid | 12 declared (a,b) pairs × 64 scalar samples, sum of squared residuals; 12 pairs |

The runner performs one warmup and five measured attempts *per workload*. Timing starts before fixture generation and ends after output serialization/hash; preparation includes source fixture generation and input canonical JSON/hash, compute includes validation, output stage includes canonical JSON/hash and item/unit accounting. No GPU transfers/synchronization apply to CPU; JSON/CSV report-file I/O and process bootstrap are outside the measured per-attempt interval. Median and nearest-rank p95 (only five timed attempts, so p95 is their maximum) summarize successful measured attempts, with all expected/failed/warmup counts recorded; phase medians need not sum to the median wall time. Throughput is workload-specific items / median end-to-end wall seconds, not a pooled metric or FLOP/s. Process CPU time/RSS are overall process measurements, not whole-host utilization or per-workload peaks.

Frozen elementwise numerical criterion for a future approved comparison: abs(error) ≤ 1e-12 + 1e-12 × abs(CPU reference); max absolute and relative errors are separate; relative error is undefined for exact zero reference and counted separately. The pure comparator checks shape, finite values and tolerances; self/analytic/negative tests are **CPU tests**, not achieved GPU parity. `gpu_backend.py` is deliberately inert and refuses any GPU execution; no disguised CPU fallback.

## Reproduce without installation or system changes

Use a fresh isolated scratch directory and existing exact CPython 3.12.3. Commands below are the current reproduction procedure, not an observed current-head run. Do not install/download another interpreter or relax the version gate. The historical smoke used an isolated stdlib-only venv with `--without-pip` on 3.12.16. Run from this benchmark source directory. Both output files are exclusive-create; use a fresh existing output directory to avoid replacing evidence.

```sh
python3.12 --version  # must report Python 3.12.3; stop otherwise
python3.12 -m venv --without-pip "$SCRATCH/cpu-venv"
P="$SCRATCH/cpu-venv/bin/python"
mkdir -p "$SCRATCH/receipts"
CPU=$("$P" -B -S -E -c 'import os; print(min(os.sched_getaffinity(0)))')
export TZ=UTC
ulimit -v 1048576
timeout 600s taskset -c "$CPU" "$P" -B -S -E -m unittest -v test_parity.py
timeout 600s taskset -c "$CPU" "$P" -B -S -E run_benchmarks.py --output-dir "$SCRATCH/receipts"
sha256sum "$SCRATCH/receipts/"*
```

The CLI additionally enforces a single-CPU process affinity, address-space ≤1 GiB, CPU-time and wall alarm ≤600 s; the shell also constrains the tests. These limits are process-local, not host changes. No sustained/high-memory run is requested. The runner writes `cpu_benchmark.json` (all attempt receipts and summaries, environment, code/input/result hashes, GPU NOT_RUN arms) and `cpu_attempts.csv` (one row per attempted workload; errors retain phase, input hash when available and denominator). These generated evidence files are outside the six tracked allowed paths and are not committed to the repository.

## Historical CPU-only smoke receipt (old head only)

The results, code hashes and generated artifact hashes below refer exclusively to prior head `7d11a13141db463f9be9b356e5bf997a044e845c` / tree `003c2d545bbbbf740e60114f152779629e62e540`. The current version-gate correction and added test have not been executed on the 3.12.3 runtime. Do not interpret the historical timing, code hashes, 8 tests or 18 attempts as a current-head receipt. The fixture and reference algorithm are unchanged.

2026-12-29 ~09:55 UTC, isolated assistant cloud CPU, **not** either project A10 host and **not** independent KTB. CPython 3.12.16, Linux x86_64, AMD EPYC 7763 64-Core Processor (reported CPU model; visible logical CPUs 9, process affinity 1). Observed address-space limit 1,073,741,824 bytes and CPU limit 600 s; UTC environment. Test command exit **0**: 8 tests, 0 failures, 0.071 s. Benchmark command exit **0**: 18/18 attempts (3 warmups + 15 timed), 0 failures, all repeat input/output hashes equal within workload. Actual measured aggregate benchmark wall **67.575593 ms**, process CPU **64.969102 ms**, process high-water RSS **14,336 KiB**. This tiny measurement is not a general CPU throughput estimate or a GPU speedup claim.

| Workload | Timed pass/expected | Median e2e ms | p95 e2e ms | Median prepare / compute / serialize+hash ms | Measured items/s |
|---|---:|---:|---:|---|---:|
| matrix_features | 5/5 | 3.744590 | 10.478771 | 1.862968 / 2.894498 / 0.259466 | 136,730.59 output elements |
| independent_paths | 5/5 | 4.785299 | 7.495573 | 1.675336 / 1.039066 / 1.961242 | 6,687.15 paths |
| finite_grid | 5/5 | 0.233527 | 0.477955 | 0.075091 / 0.134461 / 0.010950 | 51,385.92 pairs |

Generated artifact SHA-256 (actual local artifacts, independently rerunnable; file bytes include measured timings and thus need not match a repeat run):

- `cpu_benchmark.json`: `3935c96ab7e982cacabed261eb8cfbf9f8bc61df923862235671b9ecff2db7da`
- `cpu_attempts.csv`: `67af5705388beb17d89487f62a33c93301a494bf03c7810f13c2dd2293a35070`

Frozen payload/result SHA-256, independent of elapsed time:

| Workload | Input | CPU result |
|---|---|---|
| matrix_features | `f64792e6fd9f75d12fd89b2e356271383d575b714911526991a355c48713b297` | `702f44c35f2cea5f1ca184cc1cb882353ad873e9950882d0e061099dd3d40d89` |
| independent_paths | `3053c8cf669bb82a72b2d0133e5bb31a1dff55a613a2112c2382bb35045941da` | `cc188d30053692ab7d105d5b4abe2a8f0e04d0cfe613b0d82bdf959ddfcedeec` |
| finite_grid | `7c6b63cc70a7f66b05b1df10f071bbf7e9d7ad5c1ddcc741391e7264aaa3e064` | `4f1c7e7d4a580587e0eca1d5bc327eccb5b35d5bd5f412d7efe14bc1a42d80cd` |

Historical executable/reference/declaration SHA-256 recorded by the actual old-head run:

- `cpu_reference.py`: `ff10e1d2af050241d761315055fdab4c290cb999f895737a7788e0cf0fa7bc13`
- `gpu_backend.py`: `f0344aaf48c4c4e43ae7b2fa22618dbcd409dbb43758580585771314ed400f33`
- `requirements.txt`: `dbaf8981b1fde62cec52b41db9d9f4999bef903d6f6560dea4d84d371114fed8`
- `run_benchmarks.py`: `991201153b65ea912eed02e5822ba43171603ae12047d412e6ddd02da3c83aa4`
- `test_parity.py`: `e0bc56adcd6d449825991da5d57c6f380b0d4f842990b86f3cac4c266be166c1`

## Outstanding gates (not a successful GPU benchmark)

| Required GPU or production field | Single A10 | Dual A10 independent workers |
|---|---|---|
| Approved resource window and runtime readiness | HOLD | HOLD |
| Actual attempts (warmup/repeat/failure), run duration, median/p95, throughput, CPU comparison/speedup | NOT RUN | NOT RUN |
| Host/device transfer, calculation/kernel, synchronization, return/serialize phase timings | NOT RUN | NOT RUN |
| Peak VRAM, GPU utilization, CPU/RAM use during device run | NOT RUN | NOT RUN |
| Absolute/relative numeric parity on identical input, tolerance acceptance | NOT RUN | NOT RUN |
| Inter-node network and scheduling overhead, dual-worker aggregate throughput | N/A (single) | NOT RUN |

Do not infer performance from topology or tiny CPU measurements. A later authorized independent job must pin actual device/runtime/dependencies in a new isolated environment, reuse the CPU payloads and report all failed/missing attempts, measure true end-to-end timings and independently verify results. Cross-host dual A10 requires independent batch partitioning and measured coordination/network, never summed shared VRAM. No prechosen GPU speedup gate. Actual GPU parity, sustained benchmark, live-model readiness, real-market validity and KTB/independent validation remain separate and unachieved. Do not close #1510 from this preparatory smoke.

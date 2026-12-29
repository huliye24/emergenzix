"""Small CPU-only synthetic benchmark; no GPU execution path."""
import argparse
import csv
import hashlib
import json
import math
import os
import platform
import resource
import signal
import statistics
import sys
import time
from pathlib import Path

from cpu_reference import (ABS_TOL, REL_TOL, PRECISION, SEED, WORKLOADS,
                           build_fixture, compute, digest, work_count)
from gpu_backend import unexecuted_gpu_arms

PYTHON_VERSION = (3, 12, 3)
WARMUPS = 1
REPEATS = 5
LIMIT_BYTES = 1 << 30
LIMIT_SECONDS = 600


def require_cpu_runtime(version, implementation, system):
    """Exact isolated runtime gate, evaluated before resource or hardware work."""
    if version != PYTHON_VERSION or system != "Linux" or implementation != "CPython":
        raise RuntimeError("requires isolated CPython 3.12.3 on Linux")


def constrain_process():
    require_cpu_runtime(sys.version_info[:3], platform.python_implementation(), platform.system())
    affinity = os.sched_getaffinity(0)
    if not affinity:
        raise RuntimeError("CPU affinity unavailable")
    os.sched_setaffinity(0, {min(affinity)})
    soft, hard = resource.getrlimit(resource.RLIMIT_AS)
    cap = min(x for x in (LIMIT_BYTES, soft, hard) if x != resource.RLIM_INFINITY)
    resource.setrlimit(resource.RLIMIT_AS, (cap, hard))
    soft, hard = resource.getrlimit(resource.RLIMIT_CPU)
    cap_cpu = min(x for x in (LIMIT_SECONDS, soft, hard) if x != resource.RLIM_INFINITY)
    resource.setrlimit(resource.RLIMIT_CPU, (cap_cpu, hard))
    signal.alarm(LIMIT_SECONDS)


def attempt(name, phase, index, seed=SEED, compute_fn=compute):
    started = time.perf_counter_ns()
    cpu_started = time.process_time_ns()
    record = {"workload": name, "phase": phase, "index": index, "status": "FAIL",
              "prepare_ns": None, "compute_ns": None, "serialize_hash_ns": None,
              "input_sha256": None, "result_sha256": None, "items": None,
              "unit": None, "error": None, "failed_stage": None}
    fixture = result = None
    stage = "prepare"
    t = time.perf_counter_ns()
    try:
        t = time.perf_counter_ns()
        fixture = build_fixture(name, seed)
        record["input_sha256"] = digest(fixture)
        record["prepare_ns"] = time.perf_counter_ns() - t
        stage = "compute"
        t = time.perf_counter_ns()
        result = compute_fn(name, fixture)
        record["compute_ns"] = time.perf_counter_ns() - t
        stage = "serialize_hash"
        t = time.perf_counter_ns()
        record["result_sha256"] = digest(result)
        record["items"], record["unit"] = work_count(name, result)
        record["serialize_hash_ns"] = time.perf_counter_ns() - t
        record["status"] = "PASS"
    except Exception as exc:
        # Preserve failure denominators, no exception messages or hidden inputs.
        record["error"] = type(exc).__name__
        record["failed_stage"] = stage
        record[stage + "_ns"] = time.perf_counter_ns() - t
    record["wall_ns"] = time.perf_counter_ns() - started
    record["cpu_ns"] = time.process_time_ns() - cpu_started
    return record


def summarize(rows):
    timed = [r for r in rows if r["phase"] == "timed"]
    warm = [r for r in rows if r["phase"] == "warmup"]
    passes = [r for r in timed if r["status"] == "PASS"]
    hashes = {(r["input_sha256"], r["result_sha256"]) for r in rows
              if r["status"] == "PASS"}
    result = {
        "warmup_expected": len(warm), "warmup_failures": sum(r["status"] != "PASS" for r in warm),
        "timed_expected": len(timed), "timed_pass": len(passes),
        "timed_failures": len(timed) - len(passes),
        "repeat_hash_consistent": len(hashes) == 1 if hashes else None,
        "input_sha256": None, "result_sha256": None,
        "median_wall_ns": None, "p95_wall_ns": None,
        "median_prepare_ns": None, "median_compute_ns": None,
        "median_serialize_hash_ns": None, "throughput_items_per_second": None,
        "unit": None, "device_transfer_ns": None, "device_sync_ns": None,
    }
    if len(hashes) == 1:
        result["input_sha256"], result["result_sha256"] = next(iter(hashes))
    if passes:
        walls = sorted(r["wall_ns"] for r in passes)
        median = statistics.median(walls)
        result.update({
            "median_wall_ns": median,
            "p95_wall_ns": walls[math.ceil(.95 * len(walls)) - 1],
            "median_prepare_ns": statistics.median(r["prepare_ns"] for r in passes),
            "median_compute_ns": statistics.median(r["compute_ns"] for r in passes),
            "median_serialize_hash_ns": statistics.median(r["serialize_hash_ns"] for r in passes),
            "throughput_items_per_second": passes[0]["items"] * 1e9 / median if median > 0 else None,
            "unit": passes[0]["unit"],
        })
    return result


def _code_hashes():
    root = Path(__file__).resolve().parent
    return {name: hashlib.sha256((root / name).read_bytes()).hexdigest()
            for name in ("cpu_reference.py", "gpu_backend.py", "run_benchmarks.py",
                         "test_parity.py", "requirements.txt")}


def _cpu_model():
    # CPU-only host metadata; do not inspect hostname, devices or processes.
    try:
        with open("/proc/cpuinfo", encoding="utf-8") as f:
            for line in f:
                if line.startswith("model name"):
                    return line.split(":", 1)[1].strip()
    except (OSError, IndexError):
        pass
    return None


def run_cpu():
    begin = time.perf_counter_ns()
    cpu_begin = time.process_time_ns()
    rows = []
    grouped = {}
    for name in WORKLOADS:
        own = [attempt(name, "warmup", i) for i in range(WARMUPS)]
        own.extend(attempt(name, "timed", i) for i in range(REPEATS))
        grouped[name] = summarize(own)
        rows.extend(own)
    total_wall = time.perf_counter_ns() - begin
    total_cpu = time.process_time_ns() - cpu_begin
    success = all(s["warmup_failures"] == 0 and s["timed_failures"] == 0
                  and s["repeat_hash_consistent"] for s in grouped.values())
    return {
        "schema": "t332.2.cpu_preparation.v1", "evidence": "SYNTHETIC_ONLY",
        "status": "CPU_PREPARATION_COMPLETE" if success else "CPU_PREPARATION_FAILED",
        "seed": SEED, "precision": PRECISION,
        "preregistered_tolerance": {"abs": ABS_TOL, "rel": REL_TOL},
        "environment": {"python": platform.python_version(), "implementation": platform.python_implementation(),
                        "os": platform.system(), "machine": platform.machine(),
                        "cpu_model": _cpu_model(), "affinity_count": len(os.sched_getaffinity(0)),
                        "logical_cpu_count_visible": os.cpu_count(),
                        "address_space_limit_bytes": resource.getrlimit(resource.RLIMIT_AS)[0],
                        "cpu_limit_seconds": resource.getrlimit(resource.RLIMIT_CPU)[0]},
        "code_sha256": _code_hashes(),
        "total_benchmark_wall_ns": total_wall, "total_benchmark_cpu_ns": total_cpu,
        "process_peak_rss_kib": resource.getrusage(resource.RUSAGE_SELF).ru_maxrss,
        "expected_attempts": len(WORKLOADS) * (WARMUPS + REPEATS),
        "attempts_observed": len(rows), "failures": sum(r["status"] != "PASS" for r in rows),
        "attempts": rows, "cpu_summaries": grouped,
        "gpu_arms": unexecuted_gpu_arms(), "gpu_parity": "NOT_RUN",
        "speedup": None, "cross_node_throughput": None,
        "market_evidence": "NOT_APPLICABLE",
    }


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--output-dir", type=Path, required=True,
                        help="existing isolated artifact directory; not a registry")
    args = parser.parse_args()
    if not args.output_dir.is_dir():
        parser.error("--output-dir must already be an isolated directory")
    constrain_process()
    report = run_cpu()
    with (args.output_dir / "cpu_benchmark.json").open("x", encoding="utf-8") as f:
        json.dump(report, f, sort_keys=True, indent=2, allow_nan=False)
        f.write("\n")
    with (args.output_dir / "cpu_attempts.csv").open("x", encoding="utf-8", newline="") as f:
        writer = csv.DictWriter(f, fieldnames=list(report["attempts"][0]))
        writer.writeheader()
        writer.writerows(report["attempts"])
    print(report["status"])
    return 0 if report["status"] == "CPU_PREPARATION_COMPLETE" else 1


if __name__ == "__main__":
    raise SystemExit(main())
